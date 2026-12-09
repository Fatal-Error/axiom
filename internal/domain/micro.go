package domain

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
)

// MicroRequest is the requirements source of the single Micro work.
const MicroRequest = ".axiom/request.md"

// planFields: task fields whose change after approval means a new plan (Lite PLAN_FIELDS).
var planFields = []string{"id", "milestone", "title", "priority", "dependencies", "specification", "deliverable",
	"acceptance_criteria", "execution_mode", "mode_rationale", "review_block"}

// Fingerprint is the approval fingerprint of a Micro plan: SHA-256 of the request
// text followed by the plan (policy, milestones, plan fields of every task) in the
// canonical JSON of the Lite tracker, so fingerprints are identical in both.
func Fingerprint(t *Tracker, root string) (string, error) {
	request, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(MicroRequest)))
	if err != nil {
		return "", err
	}
	tasks := []interface{}{}
	for _, task := range t.Tasks {
		full, err := generic(task)
		if err != nil {
			return "", err
		}
		plan := map[string]interface{}{}
		for _, k := range planFields {
			plan[k] = full.(map[string]interface{})[k]
		}
		tasks = append(tasks, plan)
	}
	policy, err := generic(t.ExecutionPolicy)
	if err != nil {
		return "", err
	}
	milestones, err := generic(t.Milestones)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	pyDump(&buf, map[string]interface{}{"policy": policy, "milestones": milestones, "tasks": tasks})
	h := sha256.New()
	h.Write(request)
	h.Write(buf.Bytes())
	return hex.EncodeToString(h.Sum(nil)), nil
}

func generic(v interface{}) (interface{}, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var out interface{}
	return out, dec.Decode(&out)
}

// pyDump writes v as Python's json.dumps(v, sort_keys=True, ensure_ascii=False).
func pyDump(b *bytes.Buffer, v interface{}) {
	switch x := v.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		b.WriteString(strconv.FormatBool(x))
	case json.Number:
		b.WriteString(x.String())
	case string:
		b.WriteByte('"')
		for _, r := range x {
			switch r {
			case '"':
				b.WriteString(`\"`)
			case '\\':
				b.WriteString(`\\`)
			case '\n':
				b.WriteString(`\n`)
			case '\r':
				b.WriteString(`\r`)
			case '\t':
				b.WriteString(`\t`)
			case '\b':
				b.WriteString(`\b`)
			case '\f':
				b.WriteString(`\f`)
			default:
				if r < 0x20 {
					fmt.Fprintf(b, `\u%04x`, r)
				} else {
					b.WriteRune(r)
				}
			}
		}
		b.WriteByte('"')
	case []interface{}:
		b.WriteByte('[')
		for i, e := range x {
			if i > 0 {
				b.WriteString(", ")
			}
			pyDump(b, e)
		}
		b.WriteByte(']')
	case map[string]interface{}:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		b.WriteByte('{')
		for i, k := range keys {
			if i > 0 {
				b.WriteString(", ")
			}
			pyDump(b, k)
			b.WriteString(": ")
			pyDump(b, x[k])
		}
		b.WriteByte('}')
	default:
		panic(fmt.Sprintf("pyDump: unexpected %T", v))
	}
}

// ErrNoMicro: --micro used where no Micro work exists.
var ErrNoMicro = errors.New("no Micro work in .axiom/: start one with `axiom --micro new`")

// TrackerPath is the state file of the Macro backlog (tasks.json) or of the
// single Micro work (.axiom/tasks.json).
func TrackerPath(root string, micro bool) string {
	if micro {
		return filepath.Join(root, ".axiom", "tasks.json")
	}
	return filepath.Join(root, "tasks.json")
}

// LoadIn loads the Macro backlog or the Micro work; .axiom must be a real
// directory, never a symlink.
func LoadIn(root string, micro bool) (*Tracker, error) {
	if micro {
		if err := CheckMicroDir(root); err != nil {
			return nil, err
		}
		if _, err := os.Stat(TrackerPath(root, true)); errors.Is(err, os.ErrNotExist) {
			return nil, ErrNoMicro
		}
	}
	return Load(TrackerPath(root, micro))
}

// CheckMicroDir refuses a symlinked .axiom (writes would land outside the checkout).
func CheckMicroDir(root string) error {
	if st, err := os.Lstat(filepath.Join(root, ".axiom")); err == nil && st.Mode()&os.ModeSymlink != 0 {
		return errors.New(".axiom must be a real directory, not a symlink")
	}
	return nil
}

// MicroState summarizes the Micro work: completed, or approved/draft with DONE count.
func MicroState(t *Tracker) string {
	done := 0
	for _, task := range t.Tasks {
		if task.Status == "DONE" {
			done++
		}
	}
	if len(t.Tasks) > 0 && done == len(t.Tasks) {
		return "completed"
	}
	state := "draft"
	if len(t.AuthorizedMilestones) > 0 {
		state = "approved"
	}
	return fmt.Sprintf("%s %d/%d DONE", state, done, len(t.Tasks))
}
