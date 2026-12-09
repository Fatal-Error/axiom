package importer

import (
	"errors"
	"path/filepath"
	"sync"
	"testing"

	"axiom/internal/domain"
	init_ "axiom/internal/project"
)

// `axiom init --apply` and `axiom import --apply` racing on a project without
// tasks.json: at most one creates it, and whoever reports success owns it.
func TestInitAndImportRaceNeverLoseTheTracker(t *testing.T) {
	src := source(t, nil)
	for i := 0; i < 40; i++ {
		root := project(t)
		p, err := init_.PlanInit(root, init_.InitOptions{IntegrationBranch: "main"})
		if err != nil {
			t.Fatal(err)
		}
		var wg sync.WaitGroup
		var initErr, importErr error
		var rep *Report
		wg.Add(2)
		go func() { defer wg.Done(); _, initErr = init_.ApplyInit(p) }()
		go func() { defer wg.Done(); rep, importErr = ImportState(root, src, "main", true) }()
		wg.Wait()
		got, err := domain.Load(filepath.Join(root, "tasks.json"))
		if err != nil {
			t.Fatalf("round %d: tasks.json unreadable: %v", i, err)
		}
		imported := got.Revision == 42 && len(got.Tasks) == 5
		switch {
		case importErr == nil && initErr == nil:
			t.Fatalf("round %d: both init and import report writing tasks.json", i)
		case importErr == nil && (!rep.Applied || !imported):
			t.Fatalf("round %d: import reports success but tasks.json is not the migrated state", i)
		case importErr != nil && !errors.Is(importErr, ErrConflict):
			t.Fatalf("round %d: import failed for another reason: %v", i, importErr)
		case importErr != nil && imported:
			t.Fatalf("round %d: import reports a conflict but its state was written", i)
		}
	}
}
