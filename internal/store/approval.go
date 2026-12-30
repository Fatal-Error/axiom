package store

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"axiom/internal/domain"
)

// PeopleList is one list of who decides that counts for a Micro plan. One that
// is there but cannot be read has no names.
type PeopleList struct {
	Where      string
	Unreadable bool
	Names      []string
}

// Beside is the Macro backlog as far as it concerns a Micro plan (what holds new
// plans, who works here) and the lists of who decides. A tasks.json that is
// absent or of something else says nothing. The list is looked for in the file
// checked out and in the one committed on the work's branch, so it does not
// depend on what is checked out: a name must be in every list that counts. The
// committed one speaks for a file that is missing, damaged or without its list.
func Beside(root, branch string) (*domain.Tracker, []PeopleList) {
	raw, _ := os.ReadFile(filepath.Join(root, "tasks.json"))
	committed, _ := GitOut(root, "show", "refs/heads/"+branch+":./tasks.json")
	t, here := backlog(raw, "tasks.json")
	c, there := backlog([]byte(committed), "tasks.json committed on "+branch)
	if t == nil {
		t = c
	}
	if t == nil {
		t = &domain.Tracker{}
	}
	lists := []PeopleList{}
	if here != nil && !(here.Unreadable && there != nil) {
		lists = append(lists, *here)
	}
	if there != nil {
		lists = append(lists, *there)
	}
	return t, lists
}

var peopleKey = regexp.MustCompile(`"authorized_people"\s*:`)

func backlog(raw []byte, where string) (*domain.Tracker, *PeopleList) {
	t := &domain.Tracker{}
	if json.Unmarshal(raw, t) != nil {
		t = nil
	}
	if t != nil && t.AuthorizedPeople != nil {
		return t, &PeopleList{Where: where, Names: t.AuthorizedPeople}
	}
	// conflict markers, a wrong type or null do not turn a list into no list
	if bytes.Contains(raw, []byte(`"execution_policy"`)) && peopleKey.Match(raw) {
		return t, &PeopleList{Where: where, Unreadable: true}
	}
	return t, nil
}

const unapprovedCode = "approval.missing"

// Unapproved says why the approval of a Micro plan is worth nothing, nil when it
// is worth something or there is none. Where somebody is listed, who approved
// must be recorded with the plan: Axiom 0.2.2 and other tools approve for
// anybody, and leave no record.
func Unapproved(root string, t *domain.Tracker) *domain.Error {
	if len(t.AuthorizedMilestones) == 0 {
		return nil
	}
	a := t.Approval
	if a != nil && strings.TrimSpace(a.By) != "" && strings.TrimSpace(a.At) != "" &&
		a.Identity == domain.IdentityDeclared && a.Fingerprint == t.RequirementsSHA256 {
		return nil
	}
	_, lists := Beside(root, t.ExecutionPolicy.IntegrationBranch)
	if len(lists) == 0 {
		return nil
	}
	return &domain.Error{Code: unapprovedCode, Message: fmt.Sprintf("the approval of this Micro plan does not say which of the people in authorized_people (%s) gave it: show the plan to one of them, then `axiom --micro approve`", lists[0].Where)}
}

// Validate is domain.ValidateIn and, in Micro, what the approval is worth.
func Validate(root string, t *domain.Tracker, micro bool) domain.Errors {
	errs := domain.ValidateIn(t, root, micro)
	if micro {
		if e := Unapproved(root, t); e != nil {
			errs = append(errs, *e)
		}
	}
	return errs
}

// Unsettled reports the errors a new approval settles: the plan changed, or
// nobody who may approve it did.
func Unsettled(e domain.Error) bool {
	return e.Code == "baseline.fingerprint_mismatch" || e.Code == unapprovedCode
}
