package skills

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"axiom/internal/project"
)

func fakePath(t *testing.T, programs ...string) {
	old := lookPath
	t.Cleanup(func() { lookPath = old })
	lookPath = func(p string) (string, error) {
		if contains(programs, p) {
			return "/bin/" + p, nil
		}
		return "", errors.New("not found")
	}
}

func TestBuiltinFamilies(t *testing.T) {
	set, errs := loadSources(t, nil)
	infos, verrs := set.Validate()
	if len(errs)+len(verrs) > 0 {
		t.Fatal(errs, verrs)
	}
	got := ""
	for _, i := range infos {
		if i.Role == "retrospective" {
			continue
		}
		got += i.ID
		if i.Abstract {
			got += "(base)"
		}
		got += " "
	}
	if got != "implement-generic implement-go implement-task(base) review-generic review-go review-task(base) " {
		t.Fatal(got)
	}
	finals := map[string]string{"implement-task": "claim branch scope verification evidence submission", "review-task": "independence commit level evidence findings"}
	for id, want := range finals {
		ids := []string{}
		for _, s := range set.Get(id).Sections {
			if s.Kind == Final {
				ids = append(ids, s.ID)
			}
		}
		if strings.Join(ids, " ") != want {
			t.Errorf("%s final sections: %v", id, ids)
		}
	}
}

func TestSelect(t *testing.T) {
	fakePath(t, "git", "go")
	set, _ := loadSources(t, nil)
	for _, role := range []string{"implement", "review"} {
		for _, level := range []string{"FAST", "STANDARD", "DEEP"} {
			s, errs := set.Select(t.TempDir(), Request{Role: role, Level: level, Stack: "go", StackSource: "test"})
			if len(errs) > 0 || s.ID != role+"-go" || s.Fallback || s.ReviewLevel != level || s.Compiled != "missing" {
				t.Fatal(errs, s)
			}
			s, errs = set.Select(t.TempDir(), Request{Role: role, Level: level, Stack: "java", StackSource: "test"})
			if len(errs) > 0 || s.ID != role+"-generic" || !s.Fallback || s.ReviewLevel != level || !strings.Contains(s.Reason, "stack java") {
				t.Fatal(errs, s)
			}
		}
	}
	for name, c := range map[string]struct {
		q          Request
		programs   []string
		code, text string
	}{
		"required specialization":    {Request{Role: "implement", Level: "DEEP", Stack: "java", Required: true}, []string{"git"}, "resolve.specialization_missing", "java"},
		"required but unknown stack": {Request{Role: "review", Level: "DEEP", StackSource: "several", Required: true}, []string{"git"}, "resolve.specialization_missing", "several"},
		"missing capability":         {Request{Role: "implement", Level: "DEEP", Stack: "go"}, []string{"git"}, "resolve.capability_missing", `"go"`},
		"browser evidence":           {Request{Role: "implement", Level: "DEEP", Stack: "go", Evidence: []string{"browser"}}, []string{"git", "go"}, "resolve.capability_missing", `"browser"`},
		"no level":                   {Request{Role: "review", Stack: "go"}, []string{"git", "go"}, "resolve.review_level", ""},
		"role":                       {Request{Role: "deploy", Level: "DEEP"}, nil, "resolve.role", "deploy"},
	} {
		fakePath(t, c.programs...)
		if s, errs := set.Select(t.TempDir(), c.q); s != nil || !has(errs, c.code, c.text) {
			t.Errorf("%s: %v %v", name, s, errs)
		}
	}
	fakePath(t, "git")
	if _, errs := set.Select(t.TempDir(), Request{Role: "implement", Level: "DEEP", Stack: "go", Capabilities: []string{"go"}}); len(errs) > 0 {
		t.Fatal("declared capability refused", errs)
	}
}

func TestSelectProjectSkills(t *testing.T) {
	fakePath(t, "git", "go")
	acme := src(m("acme-go", `"extends":"implement-go"`), "## default: Way of working {#method}\nOurs.\n")
	set, errs := loadSources(t, map[string]string{"acme-go": acme})
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	q := Request{Role: "implement", Level: "STANDARD", Stack: "go"}
	if s, errs := set.Select(t.TempDir(), q); len(errs) > 0 || s.ID != "acme-go" || s.Fallback {
		t.Fatal(errs, s)
	}
	set, _ = loadSources(t, map[string]string{"acme-go": acme, "other-go": strings.Replace(acme, "acme-go", "other-go", 1)})
	if _, errs := set.Select(t.TempDir(), q); !has(errs, "resolve.ambiguous", "acme-go, other-go") {
		t.Fatal(errs)
	}
	// evidence the skill cannot produce; then a skill for a lighter review only: refused, the level is not lowered
	withoutBuiltin(t)
	set, _ = loadSources(t, map[string]string{"few": src(m("few", `"role":"implement","stack":"go","evidence":["unit-test"],"review_levels":["DEEP"],`+ioImpl), fill)})
	if _, errs := set.Select(t.TempDir(), Request{Role: "implement", Level: "DEEP", Stack: "go", Evidence: []string{"e2e"}}); !has(errs, "contract.evidence_type", "e2e") {
		t.Fatal(errs)
	}
	verdict := `"outputs":[{"contract":"ReviewVerdict","fields":["task_id","head_sha","reviewer","result","summary"]}]`
	set, _ = loadSources(t, map[string]string{"light": src(m("light", `"role":"review","stack":"java","review_levels":["FAST"],`+verdict), fill)})
	if s, errs := set.Select(t.TempDir(), Request{Role: "review", Level: "DEEP", Stack: "java"}); s != nil || !has(errs, "resolve.review_level", "DEEP") {
		t.Fatal(s, errs)
	}
}

func TestProjectStackAndCompiledState(t *testing.T) {
	fakePath(t, "git", "go")
	root := filepath.Join(t.TempDir(), "p")
	put(t, root, project.ConfigPath, "schema_version = 1\nproject = \"p\"\ntracker = \"tasks.json\"\nadapters = []\n\n[[stacks]]\nkind = \"go\"\npath = \".\"\n\n[[stacks]]\nkind = \"compose\"\npath = \".\"\n")
	stack, source, err := ProjectStack(root)
	if err != nil || stack != "go" || source != project.ConfigPath {
		t.Fatal(stack, source, err)
	}
	compile(t, root, nil)
	set, _, _ := Load(root)
	q := Request{Role: "review", Level: "DEEP", Stack: stack}
	if s, errs := set.Select(root, q); len(errs) > 0 || s.Compiled != "current" {
		t.Fatal(errs, s)
	}
	put(t, root, ".agents/skills/review-go/SKILL.md", "edited")
	if s, _ := set.Select(root, q); s.Compiled != "outdated" {
		t.Fatal(s.Compiled)
	}
	put(t, root, project.ConfigPath, "schema_version = 1\nproject = \"p\"\ntracker = \"tasks.json\"\nadapters = []\n\n[[stacks]]\nkind = \"go\"\npath = \".\"\n\n[[stacks]]\nkind = \"node\"\npath = \"web\"\n")
	if stack, source, _ = ProjectStack(root); stack != "" || !strings.Contains(source, "go, node") {
		t.Fatal(stack, source)
	}
}
