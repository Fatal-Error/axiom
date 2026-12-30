package domain

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

var priorityRank = map[string]int{"P0": 0, "P1": 1, "P2": 2}

func number(taskID string) int {
	parts := strings.Split(taskID, "-")
	if len(parts) != 2 {
		return 0
	}
	digits := parts[1]
	for i, r := range digits { // leading digits only: GAT-009W sorts as 9
		if r < '0' || r > '9' {
			digits = digits[:i]
			break
		}
	}
	n, _ := strconv.Atoi(digits)
	return n
}

func modeOf(t *Task) string {
	if t.ExecutionMode == nil {
		return ""
	}
	return *t.ExecutionMode
}

func blockOf(t *Task) string {
	if t.ReviewBlock == nil {
		return ""
	}
	return *t.ReviewBlock
}

// ReadyItem is one entry in the ready list.
type ReadyItem struct {
	Kind          string `json:"kind"` // "ready" or "provisional"
	ID            string `json:"id"`
	Milestone     string `json:"milestone"`
	Priority      string `json:"priority"`
	ExecutionMode string `json:"execution_mode"`
	ReviewBlock   string `json:"review_block"`
	Title         string `json:"title"`
}

// Ready lists tasks that may be claimed now. A task is "provisional" when its
// non-DONE dependencies are all in REVIEW in the same review block (protocol:
// provisional start, same block only). FAST tasks never start provisionally
// (R9). Open blocks are capped by max_open_blocks.
func Ready(t *Tracker) []ReadyItem {
	authorized := map[string]bool{}
	for _, m := range t.AuthorizedMilestones {
		authorized[m] = true
	}
	openBlocks := map[string]bool{}
	for _, task := range t.Tasks {
		if isActive(task.Status) && blockOf(task) != "" {
			openBlocks[blockOf(task)] = true
		}
	}
	out := []ReadyItem{}
	byID := t.TaskByID()
	held := HeldByRetrospective(t)
	now := time.Now()
	for _, task := range t.Tasks {
		if task.Status != "TODO" || !authorized[task.Milestone] || held[task.Milestone] != "" || HeldByRun(t, task.Milestone, now) != "" {
			continue
		}
		waiting := []*Task{}
		unknownDep := false
		for _, dep := range task.Dependencies {
			other := byID[dep]
			if other == nil {
				// Unknown dependency can never be satisfied: not ready.
				unknownDep = true
				break
			}
			if other.Status != "DONE" {
				waiting = append(waiting, other)
			}
		}
		if unknownDep {
			continue
		}
		block := blockOf(task)
		if len(waiting) > 0 {
			// Provisional start: same review block, all waiting deps in REVIEW.
			provisionalOK := block != "" && modeOf(task) != "FAST" && len(waiting) > 0
			if provisionalOK {
				for _, w := range waiting {
					if w.Status != "REVIEW" || blockOf(w) != block {
						provisionalOK = false
						break
					}
				}
			}
			if !provisionalOK {
				continue
			}
		}
		if block != "" && !openBlocks[block] && len(openBlocks) >= t.ExecutionPolicy.MaxOpenBlocks {
			continue
		}
		kind := "ready"
		if len(waiting) > 0 {
			kind = "provisional"
		}
		out = append(out, ReadyItem{
			Kind: kind, ID: task.ID, Milestone: task.Milestone, Priority: task.Priority,
			ExecutionMode: modeOf(task), ReviewBlock: block, Title: task.Title,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		ra, okA := priorityRank[a.Priority]
		rb, okB := priorityRank[b.Priority]
		if !okA {
			ra = 99
		}
		if !okB {
			rb = 99
		}
		if ra != rb {
			return ra < rb
		}
		if a.Milestone != b.Milestone {
			return a.Milestone < b.Milestone
		}
		if number(a.ID) != number(b.ID) {
			return number(a.ID) < number(b.ID)
		}
		return a.ID < b.ID // GAT-009 before GAT-009W, deterministically
	})
	return out
}

// StatusData is the structured status payload.
type StatusData struct {
	Revision   int                 `json:"revision"`
	Counts     map[string]int      `json:"counts"`
	Milestones []MilestoneProgress `json:"milestones"`
	Active     []ActiveTask        `json:"active"`
	Ready      []ReadyItem         `json:"ready"`
	Micro      *MicroSummary       `json:"micro,omitempty"`
	RetroDue   []string            `json:"retrospectives_due,omitempty"` // closed milestones to run the milestone-retrospective skill on, now
	Reopened   []string            `json:"gates_reopened,omitempty"`     // before their retrospective was concluded: to close again
	Undecided  []Undecided         `json:"decisions_due,omitempty"`      // proposals of recorded retrospectives
	Run        *RunSummary         `json:"run,omitempty"`                // the open run
}

// MicroSummary: state of the Micro work (in Micro status, or as a hint in Macro status).
type MicroSummary struct {
	State    string `json:"state"`
	Revision int    `json:"revision,omitempty"`
}

type MilestoneProgress struct {
	ID    string `json:"id"`
	Done  int    `json:"done"`
	Total int    `json:"total"`
}

type ActiveTask struct {
	ID      string `json:"id"`
	Status  string `json:"status"`
	Mode    string `json:"execution_mode"`
	Block   string `json:"review_block"`
	Owner   string `json:"owner"`
	Blocker string `json:"blocker,omitempty"`
	ClaimID string `json:"claim_id,omitempty"` // to recover an abandoned claim (release / block with --claim)
}

func Status(t *Tracker) StatusData {
	counts := map[string]int{}
	for _, s := range t.AllowedStatuses {
		counts[s] = 0
	}
	for _, task := range t.Tasks {
		if _, ok := counts[task.Status]; ok {
			counts[task.Status]++
		}
	}
	milestones := []MilestoneProgress{}
	for _, m := range t.Milestones {
		done := 0
		for _, task := range t.Tasks {
			if task.Milestone == m.ID && task.Status == "DONE" {
				done++
			}
		}
		milestones = append(milestones, MilestoneProgress{ID: m.ID, Done: done, Total: m.TaskCount})
	}
	active := []ActiveTask{}
	for _, task := range t.Tasks {
		if isActive(task.Status) || task.Status == "BLOCKED" {
			at := ActiveTask{ID: task.ID, Status: task.Status, Mode: modeOf(task), Block: blockOf(task)}
			if task.ClaimID != nil {
				at.ClaimID = *task.ClaimID
			}
			if task.Owner != nil {
				at.Owner = *task.Owner
			}
			if task.Blocker != nil {
				at.Blocker = task.Blocker.Reason
			}
			active = append(active, at)
		}
	}
	ready := Ready(t)
	if len(ready) > 5 {
		ready = ready[:5]
	}
	return StatusData{Revision: t.Revision, Counts: counts, Milestones: milestones, Active: active, Ready: ready, RetroDue: RetrospectivesDue(t), Reopened: GatesReopened(t), Undecided: DecisionsDue(t), Run: SummarizeRun(t, time.Now())}
}

// RetrospectivesDue lists the closed milestones whose retrospective is not recorded.
func RetrospectivesDue(t *Tracker) []string {
	if r := t.ExecutionPolicy.Retrospective; r != nil {
		return r.Due
	}
	return nil
}

// GatesReopened lists the milestones that hold new plans until they close again.
func GatesReopened(t *Tracker) []string {
	if r := t.ExecutionPolicy.Retrospective; r != nil {
		return r.Reopened
	}
	return nil
}

// StartedMilestones are those with a task that was ever claimed.
func StartedMilestones(t *Tracker) map[string]bool {
	started := map[string]bool{}
	for _, task := range t.Tasks {
		if task.Started() {
			started[task.Milestone] = true
		}
	}
	return started
}

// HeldByRetrospective maps each milestone that has not started to why it may not:
// a retrospective to record, or proposals to decide on. Running milestones go
// on (D014).
func HeldByRetrospective(t *Tracker) map[string]string {
	held, why := map[string]string{}, NewPlansHeld(t)
	if why == "" {
		return held
	}
	started := StartedMilestones(t)
	for _, m := range t.Milestones {
		if !started[m.ID] {
			held[m.ID] = why
		}
	}
	return held
}

// SpecSection extracts the spec section for a task anchor from the requirements source.
// Tolerates a missing trailing newline (R16) and returns "" when the anchor is absent.
func SpecSection(specText, anchor string) string {
	start := strings.Index(specText, fmt.Sprintf(`<a id="%s"></a>`, anchor))
	if start < 0 {
		return ""
	}
	rest := specText[start+1:]
	i := strings.Index(rest, `<a id="`)
	end := len(specText)
	if i >= 0 {
		end = start + 1 + i
	}
	body := specText[start:end]
	// Drop the anchor line itself.
	parts := strings.SplitN(body, "\n", 2)
	if len(parts) < 2 {
		return ""
	}
	return strings.TrimSpace(parts[1])
}

var taskRefRe = regexp.MustCompile(`[A-Z][A-Z0-9]*-(\d{3})((?:\s*[/–]\s*\d{3})*)`)

// TaskRefs parses a line and returns the set of task numbers (any prefix, as the Lite tracker) it mentions,
// including ranges ("AXI-001–003" → 1,2,3; "AXI-001/002" → 1,2). More robust
// than the bootstrap regex: tolerates en-dashes, slashes and mixed separators.
func TaskRefs(line string) map[int]bool {
	refs := map[int]bool{}
	for _, m := range taskRefRe.FindAllStringSubmatch(line, -1) {
		prev, _ := strconv.Atoi(m[1])
		refs[prev] = true
		rest := m[2]
		for _, sepMatch := range regexp.MustCompile(`([/–])\s*(\d{3})`).FindAllStringSubmatch(rest, -1) {
			n, _ := strconv.Atoi(sepMatch[2])
			if sepMatch[1] == "–" {
				for i := prev + 1; i <= n; i++ {
					refs[i] = true
				}
			} else {
				refs[n] = true
			}
			prev = n
		}
	}
	return refs
}

// Mentions scans a markdown file for lines mentioning the given task. Table
// lines and plain prose are both matched (R12); output is capped per line.
func Mentions(path, tid string) []string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return []string{}
	}
	n := number(tid)
	out := []string{}
	for _, line := range strings.Split(string(raw), "\n") {
		if refs := TaskRefs(line); refs[n] {
			trimmed := strings.TrimSpace(line)
			runes := []rune(trimmed)
			if len(runes) > 200 {
				trimmed = string(runes[:200])
			}
			out = append(out, trimmed)
		}
	}
	return out
}

// ErrUnknownKey marks an unknown brief key (task or review block): callers map
// it to exit code 2 (bad input); any other error is a runtime error (exit 1).
var ErrUnknownKey = errors.New("unknown task or review block")

// BriefData is the structured brief payload for a task.
type BriefData struct {
	Kind             string         `json:"kind"` // "task" or "block"
	ID               string         `json:"id"`
	Milestone        string         `json:"milestone,omitempty"`
	Priority         string         `json:"priority,omitempty"`
	Title            string         `json:"title,omitempty"`
	Status           string         `json:"status,omitempty"`
	ExecutionMode    string         `json:"execution_mode,omitempty"`
	ReviewBlock      string         `json:"review_block,omitempty"`
	ModeRationale    string         `json:"mode_rationale,omitempty"`
	Dependencies     []DepStatus    `json:"dependencies,omitempty"`
	Spec             string         `json:"spec,omitempty"`
	Mentions         []Mention      `json:"mentions,omitempty"`
	Members          []BlockMember  `json:"members,omitempty"`
	Range            string         `json:"range,omitempty"`
	RequiredEvidence []EvidenceNeed `json:"required_evidence,omitempty"` // criteria that name a type
	Skills           []SkillUse     `json:"skills,omitempty"`            // under a skill lock: recorded at claim, else resolved now
	SkillErrors      Errors         `json:"skill_errors,omitempty"`
}

// EvidenceNeed is the type of proof a criterion demands.
type EvidenceNeed struct {
	AcceptanceID string `json:"acceptance_id"`
	Type         string `json:"type"`
}

type DepStatus struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

type Mention struct {
	Label string `json:"label"`
	Line  string `json:"line"`
}

type BlockMember struct {
	ID                 string                `json:"id"`
	Title              string                `json:"title"`
	Status             string                `json:"status"`
	Mode               string                `json:"execution_mode"`
	HeadSHA            string                `json:"head_sha,omitempty"`
	Owner              string                `json:"owner,omitempty"`
	AcceptanceCriteria []AcceptanceCriterion `json:"acceptance_criteria"`
	Evidence           []Evidence            `json:"evidence"`
}

// Brief builds the brief payload for a task ID or review block. Returns an error
// when the key is neither (caller maps it to exit code 2).
func Brief(t *Tracker, root, key string) (BriefData, error) {
	byID := t.TaskByID()
	if task, ok := byID[key]; ok {
		specPath, specErr := resolveSpecPath(root, t.RequirementsSource)
		if specErr != nil {
			return BriefData{}, fmt.Errorf("requirements source: %w", specErr)
		}
		raw, err := os.ReadFile(specPath)
		if err != nil {
			return BriefData{}, fmt.Errorf("read requirements source: %w", err)
		}
		spec := SpecSection(string(raw), strings.ToLower(key))
		deps := []DepStatus{}
		for _, dep := range task.Dependencies {
			d := DepStatus{ID: dep}
			if other := byID[dep]; other != nil {
				d.Status = other.Status
			} else {
				d.Status = "UNKNOWN"
			}
			deps = append(deps, d)
		}
		mentions := []Mention{}
		for _, rel := range []struct{ label, path string }{
			{"decision", "docs/DECISIONS.md"},
			{"compat", "docs/COMPATIBILITY-MATRIX.md"},
		} {
			for _, line := range Mentions(filepath.Join(root, rel.path), key) {
				mentions = append(mentions, Mention{Label: rel.label, Line: line})
			}
		}
		mode := modeOf(task)
		block := blockOf(task)
		data := BriefData{
			Kind: "task", ID: task.ID, Milestone: task.Milestone, Priority: task.Priority,
			Title: task.Title, Status: task.Status, ExecutionMode: mode, ReviewBlock: block,
			Dependencies: deps, Spec: spec, Mentions: mentions,
		}
		if task.ModeRationale != nil {
			data.ModeRationale = *task.ModeRationale
		}
		for _, ac := range task.AcceptanceCriteria {
			if ac.EvidenceType != "" {
				data.RequiredEvidence = append(data.RequiredEvidence, EvidenceNeed{ac.ID, ac.EvidenceType})
			}
		}
		return data, nil
	}
	// Review block.
	members := []*Task{}
	for _, task := range t.Tasks {
		if blockOf(task) == key {
			members = append(members, task)
		}
	}
	if len(members) == 0 {
		return BriefData{}, fmt.Errorf("%w: %s", ErrUnknownKey, key)
	}
	bases := []string{}
	heads := []string{}
	for _, m := range members {
		if m.BaseSHA != nil && *m.BaseSHA != "" {
			bases = append(bases, *m.BaseSHA)
		}
		if m.HeadSHA != nil && *m.HeadSHA != "" {
			heads = append(heads, *m.HeadSHA)
		}
	}
	rangeStr := ""
	if len(bases) > 0 && len(heads) > 0 {
		rangeStr = bases[0] + ".." + heads[len(heads)-1]
	}
	memberData := []BlockMember{}
	for _, m := range members {
		bm := BlockMember{
			ID: m.ID, Title: m.Title, Status: m.Status, Mode: modeOf(m),
			AcceptanceCriteria: m.AcceptanceCriteria, Evidence: m.Evidence,
		}
		if m.HeadSHA != nil {
			bm.HeadSHA = *m.HeadSHA
		}
		if m.Owner != nil {
			bm.Owner = *m.Owner
		}
		memberData = append(memberData, bm)
	}
	return BriefData{Kind: "block", ID: key, Range: rangeStr, Members: memberData}, nil
}
