package project

import (
	"reflect"
	"strings"
	"testing"
)

func TestConfigRoundTrip(t *testing.T) {
	c := &Config{SchemaVersion: 1, Project: "naïve \"quoted\" \\ \x01 名", IntegrationBranch: "main", Tracker: "tasks.json",
		Adapters: []string{"claude", "gemini"}, Stacks: []ConfigStack{{"go", "."}, {"node", "web/app"}},
		Verify: []ConfigVerify{{"node", "web/app", "lint", []string{"npm", "run", "lint", "--", "a \"b\""}, 120}, {"go", ".", "test", []string{"go", "test", "./..."}, 0}}}
	text := c.RenderTOML()
	got, err := ParseConfigTOML(text)
	if err != nil {
		t.Fatalf("parse rendered config: %v\n%s", err, text)
	}
	if !reflect.DeepEqual(got, c) {
		t.Fatalf("round trip:\n got %+v\nwant %+v", got, c)
	}
	if got.RenderTOML() != text {
		t.Fatal("rendering must be deterministic")
	}
	empty := &Config{SchemaVersion: 1, Project: "p", IntegrationBranch: "main", Tracker: "tasks.json", Adapters: []string{}, Stacks: []ConfigStack{}, Verify: []ConfigVerify{}}
	if got, err := ParseConfigTOML(empty.RenderTOML()); err != nil || !reflect.DeepEqual(got, empty) {
		t.Fatalf("empty lists: %+v %v", got, err)
	}
}

func TestConfigParseRejects(t *testing.T) {
	base := "schema_version = 1\nproject = \"p\"\nintegration_branch = \"main\"\ntracker = \"tasks.json\"\nadapters = []\n"
	cases := map[string]string{
		"unknown key":          base + "token = \"x\"\n",
		"duplicate key":        base + "project = \"q\"\n",
		"unknown table":        base + "[secrets]\n",
		"bare value":           base + "[[stacks]]\nkind = go\npath = \".\"\n",
		"trailing text":        "project = \"p\" # c\n",
		"unterminated":         "project = \"p\n",
		"bad escape":           "project = \"a\\nb\"\n",
		"trailing comma":       "adapters = [\"a\",]\n",
		"missing comma":        "adapters = [\"a\" \"b\"]\n",
		"incomplete stack":     base + "[[stacks]]\nkind = \"go\"\n",
		"unknown stack key":    base + "[[stacks]]\nkind = \"go\"\npath = \".\"\ncmd = \"make\"\n",
		"duplicate stack key":  base + "[[stacks]]\nkind = \"go\"\nkind = \"node\"\npath = \".\"\n",
		"not an integer":       "schema_version = \"1\"\n",
		"no equals":            "project\n",
		"control char in text": "project = \"a\tb\"\n",
		"incomplete verify":    base + "[[verify]]\nstack = \"go\"\npath = \".\"\nname = \"t\"\n",
		"unknown verify key":   base + "[[verify]]\nstack = \"go\"\npath = \".\"\nname = \"t\"\nargv = [\"go\"]\nshell = \"sh\"\n",
		"verify argv string":   base + "[[verify]]\nstack = \"go\"\npath = \".\"\nname = \"t\"\nargv = \"go test\"\n",
		"verify zero timeout":  base + "[[verify]]\nstack = \"go\"\npath = \".\"\nname = \"t\"\nargv = [\"go\"]\ntimeout_seconds = 0\n",
	}
	for name, text := range cases {
		if _, err := ParseConfigTOML(text); err == nil {
			t.Errorf("%s: must be refused:\n%s", name, text)
		}
	}
}

func TestConfigValidate(t *testing.T) {
	good := Config{SchemaVersion: 1, Project: "p", IntegrationBranch: "feature/x", Tracker: "tasks.json",
		Adapters: []string{"copilot"}, Stacks: []ConfigStack{{"go", "."}, {"generic", "tools"}}}
	if errs := good.Validate(); len(errs) != 0 {
		t.Fatalf("valid config refused: %v", errs)
	}
	bad := Config{SchemaVersion: 2, Project: " ", IntegrationBranch: "a..b", Tracker: "../tasks.json",
		Adapters: []string{"cursor", "cursor"}, Stacks: []ConfigStack{{"cobol", "."}, {"go", "/abs"}, {"go", "x/../y"}, {"go", "/abs"}}}
	bad.Verify = []ConfigVerify{{"go", "x", "t", []string{"go"}, 0}, {"go", ".", "Bad Name", []string{""}, -1},
		{"generic", "tools", "t", []string{"make"}, MaxVerifyTimeout + 1}, {"generic", "tools", "t", []string{"a\x00"}, 0}}
	bad.Stacks = append(bad.Stacks, ConfigStack{"generic", "tools"})
	errs := strings.Join(bad.Validate(), "\n")
	for _, want := range []string{"schema_version 2", "project is required", "integration_branch", "tracker:",
		"unknown adapter \"cursor\"", "duplicate adapter", "unknown stack kind \"cobol\"", "stack path: \"/abs\"",
		"stack path: \"x/../y\"", "duplicate stack go at /abs", "no [[stacks]] entry go@x", "verify name \"Bad Name\"",
		"argv needs a program", "timeout_seconds must be", "duplicate verify \"t\" for generic@tools", "argv contains NUL"} {
		if !strings.Contains(errs, want) {
			t.Errorf("missing error %q in:\n%s", want, errs)
		}
	}
	for _, b := range []string{"", "-x", "a b", "a~1", "x.lock", "a/", "/a", "a//b", "a@{1}", "@", "a:b", "x."} {
		if validBranch(b) {
			t.Errorf("branch %q must be invalid", b)
		}
	}
}

func TestManifestStrict(t *testing.T) {
	sha := strings.Repeat("ab", 32)
	ok := `{"schema_version":1,"template_version":"0.1.0","files":[{"path":"AGENTS.md","sha256":"` + sha + `"},{"path":"docs/HANDOFF.md","sha256":"` + sha + `"}]}`
	m, err := ParseManifest([]byte(ok))
	if err != nil || len(m.Files) != 2 {
		t.Fatalf("valid manifest: %v", err)
	}
	if m, err := ParseManifest([]byte(`{"schema_version":1,"template_version":"0.1.0"}`)); err != nil || m.Files == nil {
		t.Fatalf("manifest without files: %v", err)
	}
	cases := map[string]string{
		"unknown field":  `{"schema_version":1,"template_version":"v","files":[],"extra":1}`,
		"schema":         `{"schema_version":2,"template_version":"v","files":[]}`,
		"no template":    `{"schema_version":1,"template_version":"","files":[]}`,
		"traversal":      `{"schema_version":1,"template_version":"v","files":[{"path":"../x","sha256":"` + sha + `"}]}`,
		"absolute":       `{"schema_version":1,"template_version":"v","files":[{"path":"/etc/x","sha256":"` + sha + `"}]}`,
		"backslash":      `{"schema_version":1,"template_version":"v","files":[{"path":"a\\b","sha256":"` + sha + `"}]}`,
		"bad hash":       `{"schema_version":1,"template_version":"v","files":[{"path":"a","sha256":"xyz"}]}`,
		"uppercase hash": `{"schema_version":1,"template_version":"v","files":[{"path":"a","sha256":"` + strings.ToUpper(sha) + `"}]}`,
		"unsorted":       `{"schema_version":1,"template_version":"v","files":[{"path":"b","sha256":"` + sha + `"},{"path":"a","sha256":"` + sha + `"}]}`,
		"duplicate":      `{"schema_version":1,"template_version":"v","files":[{"path":"a","sha256":"` + sha + `"},{"path":"a","sha256":"` + sha + `"}]}`,
		"trailing data":  ok + `{}`,
	}
	for name, raw := range cases {
		if _, err := ParseManifest([]byte(raw)); err == nil {
			t.Errorf("%s: must be refused", name)
		}
	}
}
