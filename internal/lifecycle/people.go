package lifecycle

import (
	"strings"

	"axiom/internal/domain"
	"axiom/internal/store"
)

// person is the check of who may take a decision reserved to a person. The name
// must be one the owner listed: a name that is not known as an agent proves
// nothing. Who works here is refused even when listed: the agents, the
// coordinator and the owners of unfinished tasks.
//
// The name is declared by the caller: Axiom cannot verify who runs the command.
func person(t *domain.Tracker, name, does string) error {
	if err := outsider(name, does, t); err != nil {
		return err
	}
	return listed(t.AuthorizedPeople, name, does, "tasks.json")
}

// approver is person for a Micro plan: the name must be in every list that
// counts beside it. Without one, as before 0.3.0 or without `axiom init`, only
// who works here is refused.
func approver(macro, plan *domain.Tracker, lists []store.PeopleList, name string) error {
	const does = "approves a plan"
	if err := outsider(name, does, plan, macro); err != nil {
		return err
	}
	for _, l := range lists {
		if l.Unreadable {
			return failf(KindGate, "only a person %s, and authorized_people of %s cannot be read: repair the file first", does, l.Where)
		}
		if err := listed(l.Names, name, does, l.Where); err != nil {
			return err
		}
	}
	return nil
}

func outsider(name, does string, in ...*domain.Tracker) error {
	if strings.TrimSpace(name) == "" {
		return failf(KindInput, "only a person %s: a name is required", does)
	}
	for _, t := range in {
		if why := domain.WorksHere(t, name); why != "" {
			return failf(KindGate, "only a person %s, and %s %s", does, name, why)
		}
	}
	return nil
}

func listed(names []string, name, does, where string) error {
	if domain.Listed(&domain.Tracker{AuthorizedPeople: names}, name) {
		return nil
	}
	return failf(KindGate, "only a person %s, and %s is not in authorized_people of %s (the owner adds a name there in an explicit commit)", does, name, where)
}
