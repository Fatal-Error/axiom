package lifecycle

import (
	"strings"

	"axiom/internal/domain"
)

// person is the only check of who may take a decision reserved to a person. The
// name must be one the owner listed: a name that is not known as an agent proves
// nothing. Who works here is refused even when listed: the agents, the
// coordinator and the owners of unfinished tasks.
//
// micro is the Micro plan being approved, t the Macro backlog beside it, empty
// if there is none. Without a list in the backlog, as before 0.3.0 or without
// `axiom init`, only who works here is refused: see macroTracker.
//
// The name is declared by the caller: Axiom cannot verify who runs the command.
func person(t *domain.Tracker, name, does string, micro ...*domain.Tracker) error {
	if strings.TrimSpace(name) == "" {
		return failf(KindInput, "only a person %s: a name is required", does)
	}
	for _, x := range append(micro, t) {
		if why := domain.WorksHere(x, name); why != "" {
			return failf(KindGate, "only a person %s, and %s %s", does, name, why)
		}
	}
	if len(micro) > 0 && t.AuthorizedPeople == nil || domain.Listed(t, name) {
		return nil
	}
	return failf(KindGate, "only a person %s, and %s is not in authorized_people of tasks.json (the owner adds a name there in an explicit commit)", does, name)
}
