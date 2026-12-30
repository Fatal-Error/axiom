package skills

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"axiom/internal/project"
)

func put(t *testing.T, root, rel, text string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func get(t *testing.T, root, rel string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// tree is every file under root with its content, backups excluded.
func tree(t *testing.T, root string) string {
	t.Helper()
	out := []string{}
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		if rel == ".axiom/backup" {
			return filepath.SkipDir
		}
		if d.IsDir() {
			out = append(out, rel+"/")
			return nil
		}
		raw, err := os.ReadFile(p)
		out = append(out, rel+"="+string(raw))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(out)
	return strings.Join(out, "\n")
}

func sample(t *testing.T) string {
	withoutBuiltin(t)
	root := filepath.Join(t.TempDir(), "spazio è")
	put(t, root, SourceDir+"/base/"+SourceFile, base)
	put(t, root, SourceDir+"/child/"+SourceFile, src(m("child", `"extends":"base"`), fill))
	return root
}

func compile(t *testing.T, root string, adapters []string) *project.ApplyResult {
	t.Helper()
	c, err := PlanCompile(root, adapters)
	if err != nil {
		t.Fatal(err)
	}
	res, err := project.ApplyInit(c.InitPlan)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

const out = ".agents/skills/child/SKILL.md"

func TestCompileDeterministicAndIdempotent(t *testing.T) {
	a, b := sample(t), sample(t)
	before := tree(t, a)
	if _, err := PlanCompile(a, nil); err != nil || tree(t, a) != before {
		t.Fatal("a plan must write nothing", err)
	}
	compile(t, a, []string{"claude"})
	compile(t, b, []string{"claude"})
	if tree(t, a) != tree(t, b) {
		t.Fatal("two compilations differ")
	}
	if res := compile(t, a, nil); len(res.Written) != 0 || res.BackupDir != "" {
		t.Fatalf("second apply wrote %v", res)
	}
	text := get(t, a, out)
	if !strings.HasPrefix(text, "---\nname: child\ndescription: \"d\"\n") || !strings.Contains(text, "## Claim (mandatory)\n\nClaim first.") || !strings.Contains(text, "Use go.") {
		t.Fatal(text)
	}
	if get(t, a, ".claude/skills/child/SKILL.md") != text {
		t.Fatal("the adapter copy differs")
	}
	manifest := get(t, a, ManifestPath)
	for _, want := range []string{`"version": "1.0.0"`, `"origin": "project"`, `"base@1.0.0"`, `"source_sha256"`, SHA256([]byte(text))} {
		if !strings.Contains(manifest, want) {
			t.Errorf("manifest lacks %s:\n%s", want, manifest)
		}
	}
	if strings.Contains(manifest, `"id": "base"`) {
		t.Error("a base skill must not be compiled")
	}
	compile(t, a, []string{}) // adapter deselected: its copy is reported, not deleted
	c, err := PlanCompile(a, nil)
	if err != nil || len(c.Stale) != 1 || get(t, a, ".claude/skills/child/SKILL.md") != text {
		t.Fatalf("%v %+v", err, c)
	}
}

func TestCompilePreservesForeignAndCustomized(t *testing.T) {
	root := sample(t)
	put(t, root, ".agents/skills/mine/SKILL.md", "mine")
	put(t, root, out, "foreign")
	compile(t, root, nil)
	if get(t, root, out) != "foreign" || get(t, root, ".agents/skills/mine/SKILL.md") != "mine" {
		t.Fatal("foreign skill overwritten")
	}
	if !strings.Contains(get(t, root, ".axiom/proposals/"+out), "Use go.") || strings.Contains(get(t, root, ManifestPath), out) {
		t.Fatal("a foreign file needs a proposal and must not be recorded as managed")
	}
	root = sample(t)
	compile(t, root, nil)
	generated := get(t, root, out)
	put(t, root, out, "edited")
	put(t, root, SourceDir+"/child/"+SourceFile, src(m("child", `"extends":"base"`), "## default: Tools {#tools}\nUse rust.\n"))
	compile(t, root, nil)
	if get(t, root, out) != "edited" || !strings.Contains(get(t, root, ".axiom/proposals/"+out), "Use rust.") {
		t.Fatal("customized skill overwritten or no proposal")
	}
	if !strings.Contains(get(t, root, ManifestPath), SHA256([]byte(generated))) {
		t.Fatal("the manifest must keep the hash of what Axiom wrote")
	}
	if res := compile(t, root, nil); len(res.Written) != 0 {
		t.Fatalf("not idempotent with a customized file: %v", res.Written)
	}
}

func TestCompileManifestIsInput(t *testing.T) {
	root := sample(t)
	compile(t, root, nil)
	good := get(t, root, ManifestPath)
	sha := SHA256(nil)
	entry := func(p string) string { return `{"path":"` + p + `","skill":"x","sha256":"` + sha + `"}` }
	for name, files := range map[string]string{
		"outside":   entry("../../outside.txt"),
		"other":     entry("README.md"),
		"dots":      entry(".agents/skills/../SKILL.md"),
		"absolute":  entry("/etc/SKILL.md"),
		"bad hash":  strings.Replace(entry(out), sha, "y", 1),
		"repeated":  entry(out) + "," + entry(out),
		"extra key": `{"path":"` + out + `","skill":"x","sha256":"` + sha + `","run":"x"}`,
	} {
		put(t, root, ManifestPath, `{"schema_version":1,"adapters":[],"skills":[],"files":[`+files+`]}`)
		if c, err := PlanCompile(root, nil); err == nil {
			t.Errorf("%s accepted: %+v", name, c.Stale)
		}
	}
	// a Windows checkout with CRLF is not an edit
	crlf := func(rel, text string) { put(t, root, rel, strings.ReplaceAll(text, "\n", "\r\n")) }
	crlf(ManifestPath, good)
	crlf(out, get(t, root, out))
	if res := compile(t, root, nil); len(res.Written) != 0 {
		t.Fatal("CRLF checkout rewritten", res.Written)
	}
	put(t, root, SourceDir+"/child/"+SourceFile, src(m("child", `"extends":"base"`), "## default: Tools {#tools}\nUse rust.\n"))
	compile(t, root, nil)
	if !strings.Contains(get(t, root, out), "Use rust.") {
		t.Fatal("CRLF checkout treated as customized")
	}
}

func TestCompileAdaptersFollowConfig(t *testing.T) {
	root := sample(t)
	put(t, root, project.ConfigPath, "schema_version = 1\nproject = \"p\"\ntracker = \"tasks.json\"\nadapters = []\n")
	if _, err := PlanCompile(root, []string{"claude"}); err == nil || !strings.Contains(err.Error(), "edit the config") {
		t.Fatal(err)
	}
	put(t, root, SourceDir+"/.DS_Store", "x")
	if c, err := PlanCompile(root, []string{}); err != nil || len(c.Adapters) != 0 {
		t.Fatal(err)
	}
}

func TestCompileUpdateBackupAndRollback(t *testing.T) {
	root := sample(t)
	compile(t, root, []string{"claude"})
	old := get(t, root, out)
	put(t, root, SourceDir+"/child/"+SourceFile, src(m("child", `"extends":"base"`), "## default: Tools {#tools}\nUse rust.\n"))
	before := tree(t, root)
	for n := 0; n < 3; n++ { // two copies and the manifest
		c, err := PlanCompile(root, nil)
		if err != nil {
			t.Fatal(err)
		}
		restore := project.FailBeforeWrite(n)
		_, err = project.ApplyInit(c.InitPlan)
		restore()
		if err == nil || !strings.Contains(err.Error(), "skills compile failed and was rolled back") || tree(t, root) != before {
			t.Fatalf("write %d: %v", n, err)
		}
	}
	res := compile(t, root, nil)
	if !strings.Contains(get(t, root, out), "Use rust.") || get(t, root, res.BackupDir+"/files/"+out) != old {
		t.Fatal("update without backup")
	}
}

func TestCompileRefusesUnsafeTargets(t *testing.T) {
	root := sample(t)
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, ".agents")); err != nil {
		t.Skip("symlinks unavailable")
	}
	c, err := PlanCompile(root, nil)
	if err != nil || len(c.Conflicts) == 0 {
		t.Fatalf("symlinked output accepted: %v %+v", err, c)
	}
	if _, err := project.ApplyInit(c.InitPlan); err == nil {
		t.Fatal("apply with conflicts")
	}
	if left, _ := os.ReadDir(outside); len(left) != 0 {
		t.Fatal("wrote outside the repository")
	}
	if _, err := PlanCompile(root, []string{"../x"}); err == nil {
		t.Fatal("unknown adapter accepted")
	}
	put(t, root, SourceDir+"/child/"+SourceFile, "broken")
	if _, err := PlanCompile(root, nil); err == nil || !strings.Contains(err.Error(), "nothing compiled") {
		t.Fatal(err)
	}
}
