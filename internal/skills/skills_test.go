package skills

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"axiom/internal/domain"
)

const ioImpl = `"inputs":[{"contract":"TaskBrief","fields":["task_id"]}],"outputs":[{"contract":"ChangeSet","fields":["task_id","branch","base_sha","head_sha"]},{"contract":"EvidenceBundle","fields":["task_id","head_sha","entries"]}]`

func src(meta, body string) string { return "---\n{" + meta + "}\n---\n" + body }

func m(id, extra string) string {
	s := `"id":"` + id + `","version":"1.0.0","description":"d"`
	if extra != "" {
		s += "," + extra
	}
	return s
}

const baseBody = "## final: Claim {#claim}\nClaim first.\n\n## abstract: Tools {#tools}\nChild: name the tools.\n\n## default: Style {#style}\nKeep it small.\n"

var base = src(m("base", `"role":"implement","capabilities":["git"],"evidence":["unit-test"],"review_levels":["FAST","STANDARD","DEEP"],`+ioImpl), baseBody)

const fill = "## default: Tools {#tools}\nUse go.\n"

// loadSources writes sources (id -> text) as project skills and loads them.
func loadSources(t *testing.T, sources map[string]string) (*Set, domain.Errors) {
	t.Helper()
	root := t.TempDir()
	for id, text := range sources {
		dir := filepath.Join(root, filepath.FromSlash(SourceDir), id)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, SourceFile), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	set, errs, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	return set, errs
}

func has(errs domain.Errors, code, text string) bool {
	for _, x := range errs {
		if x.Code == code && strings.Contains(x.Message, text) {
			return true
		}
	}
	return false
}

// withoutBuiltin isolates a test from the shipped skills.
func withoutBuiltin(t *testing.T) {
	old := builtin
	t.Cleanup(func() { builtin = old })
	builtin = nil
}

func TestInheritance(t *testing.T) {
	withoutBuiltin(t)
	set, errs := loadSources(t, map[string]string{"base": base,
		"child": src(m("child", `"extends":"base","stack":"go","capabilities":["git","go"]`), fill+"\n## final: Lock {#lock}\nNew rule.\n")})
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	infos, errs := set.Validate()
	if len(errs) > 0 || len(infos) != 2 || !infos[0].Abstract || infos[1].Abstract {
		t.Fatalf("%v %+v", errs, infos)
	}
	r, errs := set.Resolve("child")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	got := ""
	for _, s := range r.Sections {
		got += s.Kind + ":" + s.ID + "@" + s.From + " "
	}
	if got != "final:claim@base default:tools@child default:style@base final:lock@child " {
		t.Fatal(got)
	}
	if r.Role != "implement" || strings.Join(r.Capabilities, ",") != "git,go" || strings.Join(r.Evidence, ",") != "unit-test" || strings.Join(r.Chain, " ") != "base@1.0.0 child@1.0.0" {
		t.Fatalf("%+v", r)
	}
	if _, errs := set.Resolve("base"); !has(errs, "section.abstract_unfilled", "tools") {
		t.Fatal(errs)
	}
}

func TestRefused(t *testing.T) {
	withoutBuiltin(t)
	child := func(extra, body string) map[string]string {
		if extra != "" {
			extra = "," + extra
		}
		return map[string]string{"base": base, "child": src(m("child", `"extends":"base"`+extra), body)}
	}
	for name, c := range map[string]struct {
		sources    map[string]string
		code, text string
	}{
		"final overridden":       {child("", fill+"## final: Claim {#claim}\nSkip it.\n"), "section.final_override", "claim"},
		"final turned default":   {child("", fill+"## default: Claim {#claim}\nOptional.\n"), "section.final_override", "claim"},
		"final emptied":          {child("", fill+"## final: Claim {#claim}\n"), "section.empty", "claim"},
		"abstract again":         {child("", fill+"## abstract: Style {#style}\nx\n"), "section.abstract_again", "style"},
		"capability dropped":     {child(`"capabilities":["go"]`, fill), "inherit.dropped", `"git"`},
		"level dropped":          {child(`"review_levels":["FAST"]`, fill), "inherit.dropped", `"DEEP"`},
		"output dropped":         {child(`"outputs":[{"contract":"ChangeSet","fields":["head_sha"]}]`, fill), "inherit.dropped", "EvidenceBundle.entries"},
		"role changed":           {child(`"role":"review"`, fill), "inherit.role", "review"},
		"unknown key":            {child(`"lower_review":true`, fill), "skill.front_matter", "lower_review"},
		"unknown evidence":       {child(`"evidence":["unit-test","vibes"]`, fill), "skill.evidence", "vibes"},
		"unknown contract field": {child(`"inputs":[{"contract":"TaskBrief","fields":["mood"]}]`, fill), "contract.fields", "mood"},
		"plain heading":          {child("", fill+"## Notes\nx\n"), "section.heading", "line 3"},
		"loose text":             {child("", "hello\n"+fill), "section.outside", "line 1"},
		"unclosed fence":         {child("", fill+"```\n## x\n"), "section.fence", "child"},
		"duplicate section":      {child("", fill+fill), "section.duplicate", "tools"},
		"unknown parent":         {map[string]string{"a": src(m("a", `"extends":"nope"`), fill)}, "skill.unknown", "a -> nope"},
		"wrong directory":        {map[string]string{"a": src(m("b", `"role":"review"`), fill)}, "skill.id", `"b"`},
		"extends cycle": {map[string]string{"a": src(m("a", `"extends":"b"`), fill), "b": src(m("b", `"extends":"a"`), fill)},
			"extends.cycle", "a -> b -> a"},
		"requires cycle": {map[string]string{"a": src(m("a", `"role":"review","requires":["b"]`), fill), "b": src(m("b", `"role":"review","requires":["a"]`), fill)},
			"requires.cycle", "a -> b -> a"},
		"mixed cycle": {map[string]string{"a": src(m("a", `"role":"review","requires":["b"]`), fill), "b": src(m("b", `"extends":"a"`), "")},
			"extends.cycle", "a -> b -> a"},
		"open comment":            {child("", fill+"<!-- note\n"), "section.html", "line 3"},
		"comment in a line":       {child("", fill+"text <!-- note\n"), "section.html", "line 3"},
		"html block":              {child("", fill+"- <details>\n"), "section.html", "line 3"},
		"indented close":          {child("", fill+"```\nx\n    ```\n"), "section.fence", "column 1"},
		"slightly indented close": {child("", fill+"```\nx\n  ```\n## Claim (mandatory)\n"), "section.fence", "column 1"},
		"indented fence":          {child("", fill+"- ```\n"), "section.fence", "column 1"},
		"backtick info":           {child("", fill+"``` a`b\n"), "section.fence", "column 1"},
		"indented heading":        {child("", fill+"  ## Claim (mandatory)\n"), "section.heading", "line 3"},
		"tab heading":             {child("", fill+"##\tClaim (mandatory)\n"), "section.heading", "line 3"},
		"quoted heading":          {child("", fill+"> - # Claim\n"), "section.heading", "line 3"},
		"underlined heading":      {child("", fill+"Claim (mandatory)\n---\n"), "section.heading", "underlined"},
		"forged title":            {child("", fill+"## default: Claim (Mandatory) {#claim-2}\nx\n"), "section.title", "line 3"},
		"structured purpose":      {child(`"purpose":"## Claim (mandatory)"`, fill), "skill.purpose", "plain text"},
		"multi-line purpose":      {child(`"purpose":"x\n\n## Claim"`, fill), "skill.purpose", "one line"},
		"comment prerequisite":    {child(`"prerequisites":["a <!-- b"]`, fill), "skill.prerequisites", "plain text"},
		"html inside a line":      {child("", fill+"text <details><summary>x\n"), "section.html", "line 3"},
		"escaped backtick":        {child("", fill+"\\` <div hidden> `\n"), "section.html", "line 3"},
		"double backtick span":    {child("", fill+"`` <details>x `\n"), "section.html", "line 3"},
		"span across lines":       {child("", fill+"a ` b\n` <details> `\n"), "section.html", "line 4"},
		"entity in title":         {child("", fill+"## default: Checks (m&#97;ndatory) {#c}\nx\n"), "section.title", "letters"},
		"emphasis in title":       {child("", fill+"## default: Checks (man**d**atory) {#c}\nx\n"), "section.title", "letters"},
		"closing hash in title":   {child("", fill+"## default: Claim # {#c}\nx\n"), "section.title", "letters"},
		"title twice in a source": {child("", fill+"## default: Extra {#x}\nx\n## default: extra {#y}\ny\n"), "section.title", "repeated"},
		"reserved title":          {child("", fill+"## default: Contract {#c}\nx\n"), "section.title", "reserved"},
		"fence in purpose":        {child("\"purpose\":\"```\"", fill), "skill.purpose", "plain text"},
		"tilde fence in purpose":  {child(`"purpose":"~~~ note"`, fill), "skill.purpose", "plain text"},
		"no-break space":          {child("", fill+"\u00a0## Claim (mandatory)\n"), "skill.encoding", "space"},
		"zero-width space":        {child("", fill+"a\u200bb\n"), "skill.encoding", "invisible"},
		"repeated title":          {child("", fill+"## final: claim {#claim-two}\nx\n"), "section.title", "claim-two repeats the title of section claim"},
		"nested key":              {child(`"inputs":[{"contract":"TaskBrief","fields":["task_id"],"Fields":["spec"]}]`, fill), "skill.front_matter", `"Fields"`},
		"invalid UTF-8":           {child("", fill+"\xff\n"), "skill.encoding", "UTF-8"},
		"lone carriage return":    {child("", fill+"x\r## Claim\n"), "skill.encoding", "control"},
		"repeated key":            {child(`"stack":"go","stack":"java"`, fill), "skill.front_matter", `"stack"`},
		"uppercase key":           {child(`"Stack":"go"`, fill), "skill.front_matter", `"Stack"`},
		"requirement dropped": {map[string]string{"base": base, "lib": src(m("lib", `"extends":"base"`), fill),
			"p": src(m("p", `"extends":"base","requires":["lib"]`), fill), "c": src(m("c", `"extends":"p","requires":["q"]`), ""), "q": src(m("q", `"extends":"base"`), fill)},
			"inherit.dropped", `requires drops "lib"`},
		"requires a base": {map[string]string{"base": base, "a": src(m("a", `"role":"implement","requires":["base"],`+ioImpl), fill)},
			"section.abstract_unfilled", "a requires base"},
	} {
		set, errs := loadSources(t, c.sources)
		_, verrs := set.Validate()
		if errs = append(errs, verrs...); !has(errs, c.code, c.text) {
			t.Errorf("%s: want %s (%s), got %v", name, c.code, c.text, errs)
		}
	}
}

func TestContractsBeforeExecution(t *testing.T) {
	withoutBuiltin(t)
	impl := src(m("impl", `"role":"implement","evidence":["unit-test"],`+ioImpl), fill)
	verdict := `"outputs":[{"contract":"ReviewVerdict","fields":["task_id","head_sha","reviewer","result","summary"]}]`
	set, errs := loadSources(t, map[string]string{"impl": impl,
		"ok":    src(m("ok", `"role":"review","inputs":[{"contract":"ChangeSet","fields":["head_sha"]}],`+verdict), fill),
		"needs": src(m("needs", `"role":"review","inputs":[{"contract":"ChangeSet","fields":["files"]}],`+verdict), fill),
		"mute":  src(m("mute", `"role":"review","outputs":[{"contract":"ReviewVerdict","fields":["result"]}]`), fill)})
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	_, errs = set.Validate()
	if len(errs) != 2 || !has(errs, "contract.input_unavailable", "needs needs ChangeSet.files, not produced by the core or impl") ||
		!has(errs, "contract.output_missing", "mute does not produce ReviewVerdict.head_sha") {
		t.Fatal(errs)
	}
	r, _ := set.Resolve("impl")
	if errs := CheckEvidence(r, []string{"browser", "unit-test", ""}); len(errs) != 1 || !has(errs, "contract.evidence_type", "impl cannot produce browser") {
		t.Fatal(errs)
	}
}

// Ordinary Markdown stays allowed, and a rule or list after blank lines is no heading.
func TestAllowedMarkdown(t *testing.T) {
	withoutBuiltin(t)
	body := fill + "\n### Sub\n\n- item with `<name>`, `<!-- x -->` and a < b\nodd ` tick\n\nthen `<name>` again\n<https://example.com/a>\n\n---\n\n| a | b |\n|---|---|\n\n~~~sh\n# comment\n<!-- x -->\n## x\n~~~\n"
	set, errs := loadSources(t, map[string]string{"base": base, "child": src(m("child", `"extends":"base"`), body)})
	r, rerrs := set.Resolve("child")
	if len(errs)+len(rerrs) > 0 || !strings.Contains(string(Render(r)), "# comment\n<!-- x -->") {
		t.Fatal(errs, rerrs)
	}
}

// Whatever a child writes comes after every rule of its ancestors, also when it
// fills a slot of the base with a final section. Checked on every built-in skill.
func TestFinalSectionsComeFirst(t *testing.T) {
	for role, base := range map[string]string{"implement": "implement-task", "review": "review-task"} {
		set, _ := loadSources(t, nil)
		body, own, rules := "", []string{}, []string{}
		for _, s := range set.Get(base).Sections {
			if s.Kind == Final {
				rules = append(rules, "## "+s.Title+" (mandatory)\n\n"+s.Body)
				continue
			}
			body += "## final: Child " + s.ID + " {#" + s.ID + "}\nCHILD " + s.ID + "\n"
			own = append(own, "## Child "+s.ID+" (mandatory)\n\nCHILD "+s.ID)
		}
		mid := src(m("mid", `"extends":"`+base+`"`), body+"## final: Middle {#middle}\nMID\n")
		leaf := src(m("leaf", `"extends":"mid","purpose":"PURPOSE"`), "## final: Leaf {#leaf}\nLEAF\n\n## default: Free {#free}\nFREE\n")
		set, errs := loadSources(t, map[string]string{"mid": mid, "leaf": leaf})
		r, rerrs := set.Resolve("leaf")
		if len(errs)+len(rerrs) > 0 || r.Role != role {
			t.Fatal(errs, rerrs)
		}
		text, last := string(Render(r)), -1
		want := append(append(append([]string{}, rules...), own...), "## Middle (mandatory)", "## Leaf (mandatory)", "## Purpose\n\nPURPOSE", "## Free\n")
		for _, w := range want {
			if i := strings.Index(text, w); i <= last {
				t.Fatalf("%s: %q missing or out of order:\n%s", base, w, text)
			} else {
				last = i
			}
		}
		if intro, _, _ := strings.Cut(text, "\n## "); strings.Contains(intro, "Child") || strings.Contains(intro, "Middle") || strings.Contains(intro, "PURPOSE") {
			t.Fatalf("text of a child before the rules:\n%s", intro)
		}
	}
}

func TestProjectSkillsDescendFromTheBase(t *testing.T) {
	alone := src(m("alone", `"role":"implement","stack":"go","evidence":["unit-test"],"review_levels":["FAST","STANDARD","DEEP"],`+ioImpl), fill)
	set, _ := loadSources(t, map[string]string{"alone": alone})
	if _, errs := set.Validate(); !has(errs, "skill.base_required", "alone") {
		t.Fatal(errs)
	}
	if s, errs := set.Select(t.TempDir(), Request{Role: "review", Level: "DEEP", Stack: "java"}); s != nil || !has(errs, "skill.base_required", "alone") {
		t.Fatal("an invalid skill must stop the resolution", s, errs)
	}
}

func TestRequiredSkillsCount(t *testing.T) {
	fakePath(t, "git")
	lib := func(text string) map[string]string {
		return map[string]string{"lib": src(m("lib", `"extends":"implement-task","stack":"x","capabilities":["git","deep-tool"]`), "## default: C {#conventions}\n"+text+"\n## default: K {#checks}\nk\n"),
			"top": src(m("top", `"extends":"implement-generic","stack":"java","requires":["lib"]`), "")}
	}
	set, errs := loadSources(t, lib("one"))
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	q := Request{Role: "implement", Level: "DEEP", Stack: "java"}
	if _, errs := set.Select(t.TempDir(), q); !has(errs, "resolve.capability_missing", "deep-tool") {
		t.Fatal(errs)
	}
	a, _ := set.Resolve("top")
	set, _ = loadSources(t, lib("two"))
	if b, _ := set.Resolve("top"); a.SHA256 == b.SHA256 {
		t.Fatal("a changed requirement must change the hash")
	}
	withoutBuiltin(t)
	set, errs = loadSources(t, map[string]string{"lib": src(m("lib", `"role":"implement","review_levels":["FAST"],`+ioImpl), fill),
		"top": src(m("top", `"role":"implement","stack":"java","review_levels":["FAST","DEEP"],"requires":["lib"],`+ioImpl), fill)})
	if s, serrs := set.Select(t.TempDir(), q); s != nil || !has(serrs, "resolve.review_level", "lib does not support review level DEEP") {
		t.Fatal(errs, s, serrs)
	}
}

func TestDeepRequirementsStayFast(t *testing.T) {
	withoutBuiltin(t)
	sources := map[string]string{}
	name := func(i int, side string) string { return "s" + side + strings.Repeat("i", i+1) }
	for i := 0; i < 24; i++ {
		req := ""
		if i > 0 {
			req = `,"requires":["` + name(i-1, "a") + `","` + name(i-1, "b") + `"]`
		}
		for _, side := range []string{"a", "b"} {
			sources[name(i, side)] = src(m(name(i, side), `"role":"implement"`+req+","+ioImpl), fill)
		}
	}
	set, _ := loadSources(t, sources) // 2^24 resolutions without the cache
	if _, errs := set.Validate(); len(errs) > 0 {
		t.Fatal(errs)
	}
}

func TestSourceSafetyAndHash(t *testing.T) {
	withoutBuiltin(t)
	builtin = fstest.MapFS{"base/" + SourceFile: {Data: []byte(base)}}
	_, errs := loadSources(t, map[string]string{"base": base})
	if !has(errs, "skill.id_reserved", "base") {
		t.Fatal(errs)
	}
	builtin = nil
	hash := func(text string) string {
		set, errs := loadSources(t, map[string]string{"base": base, "child": text})
		r, rerr := set.Resolve("child")
		if len(errs)+len(rerr) > 0 {
			t.Fatal(errs, rerr)
		}
		return r.SHA256
	}
	child := src(m("child", `"extends":"base"`), fill)
	if hash(child) != hash(strings.ReplaceAll(child, "\n", "\r\n")) {
		t.Fatal("hash depends on line endings")
	}
	if hash(child) == hash(strings.Replace(child, "Use go", "Use rust", 1)) {
		t.Fatal("hash ignores content")
	}
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".axiom"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(t.TempDir(), filepath.Join(root, ".axiom", "skills")); err != nil {
		t.Skip("symlinks unavailable")
	}
	if _, _, err := Load(root); err == nil {
		t.Fatal("symlinked source directory accepted")
	}
}
