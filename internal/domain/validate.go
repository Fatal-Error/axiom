package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var (
	modes       = map[string]bool{"FAST": true, "STANDARD": true, "DEEP": true}
	reviewTypes = map[string]map[string]bool{
		"FAST":     {"self": true, "block": true, "deep": true},
		"STANDARD": {"block": true, "deep": true},
		"DEEP":     {"deep": true},
	}
	active    = map[string]bool{"IN_PROGRESS": true, "REVIEW": true}
	idPattern = regexp.MustCompile(`^[A-Z][A-Z0-9]*-\d{3}[A-Z0-9]*$`) // any project prefix and suffix, as the Lite tracker (GAT-001, GAT-009W, MEM-001)
)

func isActive(status string) bool { return active[status] }

// Validate checks the full invariant set for a loaded tracker. It performs no
// writes and returns structured errors; an empty Errors value means valid.
// The requirements baseline (SHA-256 of the spec file) is verified against
// the recorded hash so an altered spec is never silently accepted.
func Validate(t *Tracker, root string) Errors { return validate(t, root, false) }

// ValidateMicro checks the single Micro work: same invariants, with the
// approval fingerprint as baseline (none while the plan is a draft).
func ValidateMicro(t *Tracker, root string) Errors { return validate(t, root, true) }

// ValidateIn validates the Macro backlog or the Micro work.
func ValidateIn(t *Tracker, root string, micro bool) Errors { return validate(t, root, micro) }

func validate(t *Tracker, root string, micro bool) Errors {
	var errs Errors
	err := func(code, msg string) { errs = append(errs, Error{Code: code, Message: msg}) }

	ids := map[string]bool{}
	byID := t.TaskByID()
	if len(byID) != len(t.Tasks) {
		err("schema.duplicate_id", "duplicate task ids")
	}
	for _, task := range t.Tasks {
		if task == nil || task.ID == "" {
			err("schema.id_format", "task with empty id")
			continue
		}
		if !idPattern.MatchString(task.ID) {
			err("schema.id_format", fmt.Sprintf("%q: id must match PREFIX-NNN[SUFFIX]", task.ID))
		}
		if ids[task.ID] {
			err("schema.duplicate_id", fmt.Sprintf("%s: duplicate id", task.ID))
		}
		ids[task.ID] = true
	}

	// Requirements baseline (confined to root: no path traversal).
	specPath, specErr := resolveSpecPath(root, t.RequirementsSource)
	var raw []byte
	var readErr error
	if specErr != nil {
		if errors.Is(specErr, os.ErrNotExist) {
			err("baseline.unreadable", fmt.Sprintf("requirements source %s: %v", t.RequirementsSource, specErr))
		} else {
			err("baseline.path_escape", fmt.Sprintf("requirements source %s: %v", t.RequirementsSource, specErr))
		}
	} else {
		raw, readErr = os.ReadFile(specPath)
	}
	if specErr == nil && readErr != nil {
		err("baseline.unreadable", fmt.Sprintf("requirements source %s: %v", t.RequirementsSource, readErr))
	} else if micro {
		if t.RequirementsSource != MicroRequest {
			err("micro.requirements_source", fmt.Sprintf("Micro requirements_source must be %s", MicroRequest))
		} else if len(t.AuthorizedMilestones) > 0 { // a draft has no baseline yet
			if fp, fpErr := Fingerprint(t, root); fpErr != nil || fp != t.RequirementsSHA256 {
				err("baseline.fingerprint_mismatch", fmt.Sprintf("Micro request or plan changed since approval (new fingerprint %.12s): get user approval again, then `axiom --micro approve`", fp))
			}
		}
	} else if specErr == nil {
		sum := sha256.Sum256(raw)
		if hex.EncodeToString(sum[:]) != t.RequirementsSHA256 {
			err("baseline.sha256_mismatch", "requirements baseline changed: sha256 mismatch (coordinator must review and resync)")
		}
	}
	specText := string(raw)

	// Milestone counts (file order for deterministic output).
	for _, m := range t.Milestones {
		actual := 0
		for _, task := range t.Tasks {
			if task != nil && task.Milestone == m.ID {
				actual++
			}
		}
		if actual != m.TaskCount {
			err("milestone.count_mismatch", fmt.Sprintf("%s: %d tasks, expected %d", m.ID, actual, m.TaskCount))
		}
	}

	authorized := map[string]bool{}
	for _, m := range t.AuthorizedMilestones {
		authorized[m] = true
	}

	blocks := map[string][]*Task{}
	for _, task := range t.Tasks {
		tid, status := task.ID, task.Status
		if !containsString(t.AllowedStatuses, status) {
			err("schema.status_invalid", fmt.Sprintf("%s: invalid status %s", tid, status))
		}
		if !stringsContainsAnchor(specText, tid) {
			err("spec.anchor_missing", fmt.Sprintf("%s: no specification anchor", tid))
		}
		for _, dep := range task.Dependencies {
			if _, ok := byID[dep]; !ok {
				err("dependency.unknown", fmt.Sprintf("%s: unknown dependency %s", tid, dep))
			}
		}
		if !authorized[task.Milestone] && status != "TODO" {
			err("milestone.not_authorized", fmt.Sprintf("%s: milestone %s is not authorized", tid, task.Milestone))
		}
		// R17: legacy v1 DONE records (no execution_mode) are rejected explicitly
		// instead of bypassing review/mode checks.
		if status == "DONE" && task.ExecutionMode == nil {
			err("legacy.record_rejected", fmt.Sprintf("%s: DONE record without execution_mode (v1 legacy); migrate explicitly instead of bypassing checks", tid))
		}
		// Mode/rationale/block invariants apply to every non-legacy task, including
		// nil mode (reported as invalid, never silently skipped).
		if !(status == "DONE" && task.ExecutionMode == nil) {
			var mode string
			if task.ExecutionMode != nil {
				mode = *task.ExecutionMode
			}
			if !modes[mode] {
				err("schema.mode_invalid", fmt.Sprintf("%s: execution_mode must be one of FAST, STANDARD, DEEP", tid))
			}
			if (task.Category == "") != (task.Risk == "") || strings.Contains(task.Category, "/") || task.Risk != "" && task.Risk != "low" && task.Risk != "medium" && task.Risk != "high" {
				err("schema.class", fmt.Sprintf("%s: category (without /) and risk (low, medium, high) go together", tid))
			}
			if task.ModeRationale == nil || *task.ModeRationale == "" {
				err("schema.mode_rationale_missing", fmt.Sprintf("%s: missing mode_rationale", tid))
			}
			if task.Priority != "P0" && task.Priority != "P1" && task.Priority != "P2" {
				err("schema.priority_invalid", fmt.Sprintf("%s: priority must be one of P0, P1, P2", tid))
			}
			block := task.ReviewBlock
			if (mode == "FAST") != (block == nil || *block == "") {
				err("schema.review_block_mismatch", fmt.Sprintf("%s: FAST tasks have no review_block, STANDARD/DEEP tasks need one", tid))
			}
			if block != nil && *block != "" {
				blocks[*block] = append(blocks[*block], task)
			}
		}
		if status == "TODO" && task.ClaimID != nil {
			err("state.todo_with_claim", fmt.Sprintf("%s: TODO with a live claim", tid))
		}
		if isActive(status) || status == "DONE" {
			needed := []string{"owner", "claim_id", "base_sha", "claimed_at"}
			if status != "IN_PROGRESS" {
				needed = append(needed, "head_sha")
			}
			missing := []string{}
			for _, k := range needed {
				if !taskFieldSet(task, k) {
					missing = append(missing, k)
				}
			}
			if len(missing) > 0 {
				err("state.missing_claim_fields", fmt.Sprintf("%s: %s without %s", tid, status, joinStrings(missing, ", ")))
			}
		}
		if (status == "BLOCKED") != (task.Blocker != nil) {
			err("state.blocker_mismatch", fmt.Sprintf("%s: blocker must be set exactly when BLOCKED", tid))
		}
		if isActive(status) {
			for _, dep := range task.Dependencies {
				other := byID[dep]
				if other == nil {
					continue // already reported as unknown dependency
				}
				if other.Status != "DONE" && !(isActive(other.Status) && task.ReviewBlock != nil && other.ReviewBlock != nil && *task.ReviewBlock == *other.ReviewBlock) {
					err("dependency.not_done", fmt.Sprintf("%s: dependency %s is neither DONE nor active in the same review block", tid, dep))
				}
			}
		}
		if task.Review != nil && task.Review.Result == "APPROVED" && status == "REVIEW" {
			for _, dep := range task.Dependencies {
				other := byID[dep]
				if other != nil && other.Status == "IN_PROGRESS" {
					err("review.stale_approval", fmt.Sprintf("%s: approval predates rework of a dependency; re-review required", tid))
					break
				}
			}
		}
		if status == "REVIEW" {
			uncovered := covered(task, []string{"PASS", "FAIL", "NOT_RUN"})
			if len(uncovered) > 0 {
				err("evidence.missing", fmt.Sprintf("%s: REVIEW without evidence for %s", tid, joinStrings(uncovered, ", ")))
			}
		}
		if status == "DONE" {
			if task.IntegratedSHA == nil || *task.IntegratedSHA == "" {
				err("state.missing_integrated_sha", fmt.Sprintf("%s: DONE without integrated_sha", tid))
			}
			uncovered := covered(task, []string{"PASS"})
			if len(uncovered) > 0 {
				err("evidence.missing_pass", fmt.Sprintf("%s: DONE without PASS evidence for %s", tid, joinStrings(uncovered, ", ")))
			}
			for _, dep := range task.Dependencies {
				other := byID[dep]
				if other == nil || other.Status != "DONE" {
					err("dependency.not_done", fmt.Sprintf("%s: DONE before its dependencies", tid))
					break
				}
			}
			review := task.Review
			if review == nil {
				err("review.missing", fmt.Sprintf("%s: DONE without a review record", tid))
			} else {
				if task.HeadSHA == nil || review.HeadSHA != *task.HeadSHA {
					err("review.head_mismatch", fmt.Sprintf("%s: review does not match head_sha", tid))
				}
				if review.Type == "self" {
					if review.Result != "SELF_VERIFIED" {
						err("review.self_invalid", fmt.Sprintf("%s: self review must be SELF_VERIFIED", tid))
					}
				} else {
					if review.Result != "APPROVED" || review.Reviewer == "" || (task.Owner != nil && review.Reviewer == *task.Owner) {
						err("review.not_approved", fmt.Sprintf("%s: DONE needs an APPROVED review by someone other than the owner", tid))
					}
				}
				if task.ExecutionMode != nil && !reviewTypes[*task.ExecutionMode][review.Type] {
					err("review.type_not_allowed", fmt.Sprintf("%s: review type %s not allowed for %s", tid, review.Type, *task.ExecutionMode))
				}
			}
		}
	}

	validateGovernance(t, micro, err)
	validateRetrospectives(t, err)
	validatePeople(t, micro, err)
	validateProcess(t, micro, err)

	// Gate tasks: DEEP and alone in their review block (sorted for determinism).
	gateMilestones := []string{}
	for milestone := range t.ExecutionPolicy.Gates {
		gateMilestones = append(gateMilestones, milestone)
	}
	sort.Strings(gateMilestones)
	for _, milestone := range gateMilestones {
		gateID := t.ExecutionPolicy.Gates[milestone]
		gate := byID[gateID]
		if gate == nil || gate.Milestone != milestone {
			err("gate.mismatch", fmt.Sprintf("gate %s is not a %s task", gateID, milestone))
			continue
		}
		if gate.ExecutionMode == nil || *gate.ExecutionMode != "DEEP" {
			err("gate.mode_invalid", fmt.Sprintf("gate %s must be DEEP", gateID))
		}
		if gate.ReviewBlock == nil || len(blocks[*gate.ReviewBlock]) != 1 {
			err("gate.not_alone", fmt.Sprintf("gate %s must be alone in its review block", gateID))
		}
	}

	// Review blocks must not span milestones (sorted for determinism).
	blockNames := []string{}
	for name := range blocks {
		blockNames = append(blockNames, name)
	}
	sort.Strings(blockNames)
	for _, name := range blockNames {
		members := blocks[name]
		seen := map[string]bool{}
		for _, m := range members {
			seen[m.Milestone] = true
		}
		if len(seen) > 1 {
			err("block.spans_milestones", fmt.Sprintf("review block %s spans milestones", name))
		}
	}

	// max_open_blocks.
	openBlocks := map[string]bool{}
	for _, task := range t.Tasks {
		if isActive(task.Status) && task.ReviewBlock != nil && *task.ReviewBlock != "" {
			openBlocks[*task.ReviewBlock] = true
		}
	}
	if len(openBlocks) > t.ExecutionPolicy.MaxOpenBlocks {
		err("block.max_exceeded", fmt.Sprintf("open review blocks %v exceed max_open_blocks", keysOf(openBlocks)))
	}

	// Dependency graph must be acyclic (Kahn).
	pending := map[string]map[string]bool{}
	for _, task := range t.Tasks {
		deps := map[string]bool{}
		for _, dep := range task.Dependencies {
			if _, ok := byID[dep]; ok {
				deps[dep] = true
			}
		}
		pending[task.ID] = deps
	}
	for len(pending) > 0 {
		free := []string{}
		for id, deps := range pending {
			if len(deps) == 0 {
				free = append(free, id)
			}
		}
		if len(free) == 0 {
			ids := []string{}
			for id := range pending {
				ids = append(ids, id)
			}
			sort.Strings(ids)
			err("dag.cycle", fmt.Sprintf("dependency cycle among %v", ids))
			break
		}
		for _, id := range free {
			delete(pending, id)
		}
		for _, deps := range pending {
			for _, id := range free {
				delete(deps, id)
			}
		}
	}

	return errs
}

func covered(task *Task, results []string) []string {
	ids := map[string]bool{}
	types := map[string]string{}
	for _, ac := range task.AcceptanceCriteria {
		types[ac.ID] = ac.EvidenceType
	}
	head := ""
	if task.HeadSHA != nil {
		head = *task.HeadSHA
	}
	for _, e := range task.Evidence {
		if e.Result == "PASS" && types[e.AcceptanceID] != "" && e.Type != types[e.AcceptanceID] {
			continue // a proof of another kind proves nothing here
		}
		if e.HeadSHA == head && containsString(results, e.Result) {
			ids[e.AcceptanceID] = true
		}
	}
	out := []string{}
	for _, ac := range task.AcceptanceCriteria {
		if !ids[ac.ID] {
			out = append(out, ac.ID)
		}
	}
	return out
}

func taskFieldSet(task *Task, field string) bool {
	switch field {
	case "owner":
		return task.Owner != nil && *task.Owner != ""
	case "claim_id":
		return task.ClaimID != nil && *task.ClaimID != ""
	case "base_sha":
		return task.BaseSHA != nil && *task.BaseSHA != ""
	case "claimed_at":
		return task.ClaimedAt != nil && *task.ClaimedAt != ""
	case "head_sha":
		return task.HeadSHA != nil && *task.HeadSHA != ""
	}
	return false
}

func stringsContainsAnchor(specText, tid string) bool {
	return strings.Contains(specText, fmt.Sprintf(`<a id="%s"></a>`, strings.ToLower(tid)))
}

func containsString(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func joinStrings(list []string, sep string) string {
	return strings.Join(list, sep)
}

func keysOf(m map[string]bool) []string { return sortedKeys(m) }

func sortedKeys[V any](m map[string]V) []string {
	out := []string{}
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// resolveSpecPath confines a requirements source path to root: absolute paths,
// lexical traversal and symlink escapes are all rejected. The resolved target
// must exist as a regular file inside the repository.
func resolveSpecPath(root, rel string) (string, error) {
	if rel == "" {
		return "", fmt.Errorf("empty requirements_source")
	}
	if filepath.IsAbs(rel) {
		return "", fmt.Errorf("requirements_source must be relative to the repository root: %s", rel)
	}
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	// Lexical confinement first: rejects traversal even when the target does not exist.
	cleanRoot := filepath.Clean(rootAbs)
	joined := filepath.Join(cleanRoot, rel)
	if joined != cleanRoot && !strings.HasPrefix(joined, cleanRoot+string(os.PathSeparator)) {
		return "", fmt.Errorf("requirements_source escapes repository root: %s", rel)
	}
	// Resolve symlinks on the root so the prefix check is not bypassed by a
	// symlinked repository path or a symlinked target.
	realRoot, err := filepath.EvalSymlinks(cleanRoot)
	if err != nil {
		return "", fmt.Errorf("resolve root: %w", err)
	}
	joined = filepath.Join(realRoot, rel)
	realTarget, err := filepath.EvalSymlinks(joined)
	if err != nil {
		return "", fmt.Errorf("resolve requirements source: %w", err)
	}
	if realTarget != realRoot && !strings.HasPrefix(realTarget, realRoot+string(os.PathSeparator)) {
		return "", fmt.Errorf("requirements_source escapes repository root: %s", rel)
	}
	st, err := os.Stat(realTarget)
	if err != nil {
		return "", fmt.Errorf("stat requirements source: %w", err)
	}
	if !st.Mode().IsRegular() {
		return "", fmt.Errorf("requirements_source is not a regular file: %s", rel)
	}
	return realTarget, nil
}

// ReviewTypeAllowed reports whether a review of the given kind satisfies an execution mode.
func ReviewTypeAllowed(mode, kind string) bool { return reviewTypes[mode][kind] }

// Uncovered lists the acceptance criteria without evidence at the task head in one of results.
func Uncovered(task *Task, results ...string) []string { return covered(task, results) }

// Number is the numeric part of a task ID (backlog numbering follows dependency order).
func Number(taskID string) int { return number(taskID) }

func validateRetrospectives(t *Tracker, err func(code, msg string)) {
	r := t.ExecutionPolicy.Retrospective
	if r == nil {
		return
	}
	if r.MaxAgents < 0 || r.Rule != "" && !within([]string{r.Rule}, Rules) {
		err("retrospective.invalid", fmt.Sprintf("max_agents must be positive and rule one of %s", strings.Join(Rules, ", ")))
	}
	known, seen := map[string]bool{}, map[string]bool{}
	for _, m := range t.Milestones {
		known[m.ID] = true
	}
	check := func(m string) {
		if !known[m] || seen[m] {
			err("retrospective.invalid", fmt.Sprintf("retrospective of milestone %q: unknown milestone or listed twice", m))
		}
		seen[m] = true
	}
	for _, m := range r.Due {
		check(m)
		if gate := t.TaskByID()[t.ExecutionPolicy.Gates[m]]; gate == nil || gate.Status != "DONE" {
			err("retrospective.invalid", fmt.Sprintf("retrospective of milestone %s is due, but its gate is not DONE", m))
		}
	}
	for _, m := range r.Reopened {
		check(m)
		if gate := t.TaskByID()[t.ExecutionPolicy.Gates[m]]; gate != nil && gate.Status == "DONE" {
			err("retrospective.invalid", fmt.Sprintf("milestone %s is listed as reopened, but its gate is DONE", m))
		}
	}
	for _, x := range r.Recorded {
		check(x.Milestone)
		if x.Plan == "" || len(x.SHA256) != 64 || x.By == "" || x.At == "" {
			err("retrospective.invalid", fmt.Sprintf("retrospective of milestone %s: incomplete record", x.Milestone))
		}
		if x.Team != nil {
			voted, ok := map[[2]string]bool{}, t.RunByID(x.Team.Run) != nil && len(x.Team.Seats) > 0 && within([]string{x.Team.Rule}, Rules)
			for _, v := range x.Team.Votes {
				ok = ok && within([]string{v.Agent}, x.Team.Seats) && !voted[[2]string{v.Agent, v.Change}]
				voted[[2]string{v.Agent, v.Change}] = true
			}
			if !ok {
				err("retrospective.invalid", fmt.Sprintf("retrospective of milestone %s: a team has a run, a rule and agents, and each votes once per change", x.Milestone))
			}
		}
	}
}
