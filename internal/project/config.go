package project

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// ConfigSchemaVersion and ManifestSchemaVersion are bumped on incompatible changes;
// readers refuse versions they do not know (no silent migration).
const (
	ConfigSchemaVersion   = 1
	ManifestSchemaVersion = 1
	ConfigPath            = ".axiom/config.toml"
	ManifestPath          = ".axiom/manifest.json"
)

var knownAdapters = map[string]bool{"claude": true, "gemini": true, "copilot": true}

// Config is .axiom/config.toml: versioned project settings, no secrets.
type Config struct {
	SchemaVersion     int            `json:"schema_version"`
	Project           string         `json:"project"`
	IntegrationBranch string         `json:"integration_branch"`
	Tracker           string         `json:"tracker"`
	Adapters          []string       `json:"adapters"`
	Stacks            []ConfigStack  `json:"stacks"`
	Verify            []ConfigVerify `json:"verify"`
}

// ConfigVerify is one custom verification command of the profile kind@path; a
// profile with custom commands runs only those (no built-in defaults).
type ConfigVerify struct {
	Stack          string   `json:"stack"`
	Path           string   `json:"path"`
	Name           string   `json:"name"`
	Argv           []string `json:"argv"`
	TimeoutSeconds int      `json:"timeout_seconds,omitempty"` // 0: default
}

// MaxVerifyTimeout bounds timeout_seconds (one day).
const MaxVerifyTimeout = 86400

var verifyName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

// ConfigStack enables a verification profile for a directory.
type ConfigStack struct {
	Kind string `json:"kind"`
	Path string `json:"path"`
}

// ProposeConfig builds a config from a discovery without guessing: fields that
// depend on an unresolved ambiguity stay empty and are returned as open.
func ProposeConfig(d *Discovery, project string) (*Config, []string) {
	c := &Config{SchemaVersion: ConfigSchemaVersion, Project: project, IntegrationBranch: d.IntegrationBranch,
		Tracker: "tasks.json", Adapters: append([]string{}, d.Adapters...), Stacks: []ConfigStack{}, Verify: []ConfigVerify{}}
	for _, s := range d.Stacks {
		c.Stacks = append(c.Stacks, ConfigStack{Kind: s.Kind, Path: s.Path})
	}
	open := []string{}
	if c.Project == "" {
		open = append(open, "project")
	}
	if c.IntegrationBranch == "" {
		open = append(open, "integration_branch")
	}
	return c, open
}

// Validate checks a config completely; every problem is reported.
func (c *Config) Validate() []string {
	errs := []string{}
	if c.SchemaVersion != ConfigSchemaVersion {
		errs = append(errs, fmt.Sprintf("schema_version %d is not supported (expected %d)", c.SchemaVersion, ConfigSchemaVersion))
	}
	if strings.TrimSpace(c.Project) == "" {
		errs = append(errs, "project is required")
	}
	if c.IntegrationBranch != "" && !validBranch(c.IntegrationBranch) { // empty: Micro only
		errs = append(errs, fmt.Sprintf("integration_branch %q is not a valid branch name", c.IntegrationBranch))
	}
	if err := checkRel(c.Tracker); err != nil {
		errs = append(errs, "tracker: "+err.Error())
	}
	seen := map[string]bool{}
	for _, a := range c.Adapters {
		if !knownAdapters[a] {
			errs = append(errs, fmt.Sprintf("unknown adapter %q (known: claude, copilot, gemini)", a))
		}
		if seen[a] {
			errs = append(errs, fmt.Sprintf("duplicate adapter %q", a))
		}
		seen[a] = true
	}
	stacks := map[string]bool{}
	for _, s := range c.Stacks {
		if _, ok := stackMarkers[s.Kind]; !ok && s.Kind != "generic" {
			errs = append(errs, fmt.Sprintf("unknown stack kind %q", s.Kind))
		}
		if s.Path != "." {
			if err := checkRel(s.Path); err != nil {
				errs = append(errs, "stack path: "+err.Error())
			}
		}
		if stacks[s.Kind+"@"+s.Path] {
			errs = append(errs, fmt.Sprintf("duplicate stack %s at %s", s.Kind, s.Path))
		}
		stacks[s.Kind+"@"+s.Path] = true
	}
	names := map[string]bool{}
	for _, v := range c.Verify {
		id := v.Stack + "@" + v.Path
		if !stacks[id] {
			errs = append(errs, fmt.Sprintf("verify %q: no [[stacks]] entry %s", v.Name, id))
		}
		if !verifyName.MatchString(v.Name) {
			errs = append(errs, fmt.Sprintf("verify name %q must match [a-z0-9][a-z0-9_-]*", v.Name))
		}
		if names[id+" "+v.Name] {
			errs = append(errs, fmt.Sprintf("duplicate verify %q for %s", v.Name, id))
		}
		names[id+" "+v.Name] = true
		if len(v.Argv) == 0 || v.Argv[0] == "" {
			errs = append(errs, fmt.Sprintf("verify %q: argv needs a program", v.Name))
		}
		for _, a := range v.Argv {
			if strings.ContainsRune(a, 0) {
				errs = append(errs, fmt.Sprintf("verify %q: argv contains NUL", v.Name))
			}
		}
		if v.TimeoutSeconds < 0 || v.TimeoutSeconds > MaxVerifyTimeout {
			errs = append(errs, fmt.Sprintf("verify %q: timeout_seconds must be 1..%d (0 or absent: default)", v.Name, MaxVerifyTimeout))
		}
	}
	return errs
}

// validBranch applies the git check-ref-format rules relevant to branch names.
func validBranch(b string) bool {
	if b == "" || strings.HasPrefix(b, "-") || strings.HasPrefix(b, "/") || strings.HasSuffix(b, "/") ||
		strings.HasSuffix(b, ".lock") || strings.HasSuffix(b, ".") || strings.Contains(b, "..") ||
		strings.Contains(b, "//") || strings.Contains(b, "@{") || b == "@" {
		return false
	}
	for _, r := range b {
		if r < 0x20 || r == 0x7f || strings.ContainsRune(" ~^:?*[\\", r) {
			return false
		}
	}
	return true
}

// checkRel accepts a clean, slash-separated path that stays inside the root.
func checkRel(p string) error {
	if p == "" || strings.Contains(p, "\\") || path.IsAbs(p) || path.Clean(p) != p || p == "." || p == ".." || strings.HasPrefix(p, "../") {
		return fmt.Errorf("%q must be a clean relative path inside the repository", p)
	}
	return nil
}

// RenderTOML writes the config in a fixed, deterministic layout.
func (c *Config) RenderTOML() string {
	var b strings.Builder
	b.WriteString("# Axiom project configuration (versioned; never put secrets here).\n")
	fmt.Fprintf(&b, "schema_version = %d\n", c.SchemaVersion)
	fmt.Fprintf(&b, "project = %s\n", quote(c.Project))
	if c.IntegrationBranch == "" {
		b.WriteString("# no integration_branch: Micro only (`axiom init --apply --integration-branch B` adds the Macro backlog)\n")
	} else {
		fmt.Fprintf(&b, "integration_branch = %s\n", quote(c.IntegrationBranch))
	}
	fmt.Fprintf(&b, "tracker = %s\n", quote(c.Tracker))
	items := make([]string, len(c.Adapters))
	for i, a := range c.Adapters {
		items[i] = quote(a)
	}
	fmt.Fprintf(&b, "adapters = [%s]\n", strings.Join(items, ", "))
	for _, s := range c.Stacks {
		fmt.Fprintf(&b, "\n[[stacks]]\nkind = %s\npath = %s\n", quote(s.Kind), quote(s.Path))
	}
	for _, v := range c.Verify {
		argv := make([]string, len(v.Argv))
		for i, a := range v.Argv {
			argv[i] = quote(a)
		}
		fmt.Fprintf(&b, "\n[[verify]]\nstack = %s\npath = %s\nname = %s\nargv = [%s]\n", quote(v.Stack), quote(v.Path), quote(v.Name), strings.Join(argv, ", "))
		if v.TimeoutSeconds != 0 {
			fmt.Fprintf(&b, "timeout_seconds = %d\n", v.TimeoutSeconds)
		}
	}
	return b.String()
}

// quote emits a TOML basic string: only \" \\ and \uXXXX escapes, valid in both TOML and Go.
func quote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, "\\u%04X", r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// ParseConfigTOML reads the TOML subset RenderTOML produces: comments, integers,
// basic strings, arrays of strings, [[stacks]] and [[verify]] tables. Anything else, unknown
// keys and duplicate keys are errors; the result is not validated (see Validate).
func ParseConfigTOML(text string) (*Config, error) {
	c := &Config{Adapters: []string{}, Stacks: []ConfigStack{}, Verify: []ConfigVerify{}}
	seen := map[string]bool{}
	inStack, inVerify := false, false
	for n, raw := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(raw)
		where := fmt.Sprintf("line %d", n+1)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if line == "[[stacks]]" {
			c.Stacks = append(c.Stacks, ConfigStack{})
			inStack, inVerify, seen = true, false, map[string]bool{}
			continue
		}
		if line == "[[verify]]" {
			c.Verify = append(c.Verify, ConfigVerify{})
			inStack, inVerify, seen = false, true, map[string]bool{}
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("%s: expected key = value", where)
		}
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		if seen[key] {
			return nil, fmt.Errorf("%s: duplicate key %q", where, key)
		}
		seen[key] = true
		var err error
		if inVerify {
			v := &c.Verify[len(c.Verify)-1]
			switch key {
			case "stack":
				v.Stack, err = parseString(value)
			case "path":
				v.Path, err = parseString(value)
			case "name":
				v.Name, err = parseString(value)
			case "argv":
				v.Argv, err = parseStringArray(value)
			case "timeout_seconds":
				v.TimeoutSeconds, err = strconv.Atoi(value)
				if err == nil && v.TimeoutSeconds == 0 {
					err = fmt.Errorf("must be positive (omit it for the default)")
				}
			default:
				return nil, fmt.Errorf("%s: unknown key %q in [[verify]]", where, key)
			}
		} else if inStack {
			s := &c.Stacks[len(c.Stacks)-1]
			switch key {
			case "kind":
				s.Kind, err = parseString(value)
			case "path":
				s.Path, err = parseString(value)
			default:
				return nil, fmt.Errorf("%s: unknown key %q in [[stacks]]", where, key)
			}
		} else {
			switch key {
			case "schema_version":
				c.SchemaVersion, err = strconv.Atoi(value)
			case "project":
				c.Project, err = parseString(value)
			case "integration_branch":
				c.IntegrationBranch, err = parseString(value)
			case "tracker":
				c.Tracker, err = parseString(value)
			case "adapters":
				c.Adapters, err = parseStringArray(value)
			default:
				return nil, fmt.Errorf("%s: unknown key %q", where, key)
			}
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %s: %w", where, key, err)
		}
	}
	for _, s := range c.Stacks {
		if s.Kind == "" || s.Path == "" {
			return nil, fmt.Errorf("[[stacks]] needs kind and path")
		}
	}
	for _, v := range c.Verify {
		if v.Stack == "" || v.Path == "" || v.Name == "" || v.Argv == nil {
			return nil, fmt.Errorf("[[verify]] needs stack, path, name and argv")
		}
	}
	return c, nil
}

// parseString decodes a basic string with the escapes quote emits (\" \\ \uXXXX).
func parseString(v string) (string, error) {
	s, rest, err := scanString(v)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(rest) != "" {
		return "", fmt.Errorf("unexpected text after string")
	}
	return s, nil
}

func scanString(v string) (string, string, error) {
	if !strings.HasPrefix(v, `"`) {
		return "", "", fmt.Errorf("expected a double-quoted string")
	}
	var b strings.Builder
	for i := 1; i < len(v); i++ {
		switch ch := v[i]; {
		case ch == '"':
			return b.String(), v[i+1:], nil
		case ch == '\\':
			if i+1 >= len(v) {
				return "", "", fmt.Errorf("unterminated escape")
			}
			switch v[i+1] {
			case '"', '\\':
				b.WriteByte(v[i+1])
				i++
			case 'u':
				if i+6 > len(v) {
					return "", "", fmt.Errorf("short \\u escape")
				}
				n, err := strconv.ParseUint(v[i+2:i+6], 16, 32)
				if err != nil {
					return "", "", fmt.Errorf("bad \\u escape")
				}
				b.WriteRune(rune(n))
				i += 5
			default:
				return "", "", fmt.Errorf("unsupported escape \\%c", v[i+1])
			}
		case ch < 0x20:
			return "", "", fmt.Errorf("control character in string")
		default:
			b.WriteByte(ch)
		}
	}
	return "", "", fmt.Errorf("unterminated string")
}

func parseStringArray(v string) ([]string, error) {
	if !strings.HasPrefix(v, "[") || !strings.HasSuffix(v, "]") {
		return nil, fmt.Errorf("expected an array of strings")
	}
	out := []string{}
	rest := strings.TrimSpace(v[1 : len(v)-1])
	for rest != "" {
		s, after, err := scanString(rest)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
		rest = strings.TrimSpace(after)
		if rest != "" {
			if rest[0] != ',' {
				return nil, fmt.Errorf("expected ',' between array items")
			}
			rest = strings.TrimSpace(rest[1:])
			if rest == "" {
				return nil, fmt.Errorf("trailing ',' in array")
			}
		}
	}
	return out, nil
}

// Manifest is .axiom/manifest.json: the files Axiom generated with the hash of
// the content it wrote, so later runs tell managed files (hash unchanged),
// customized files (hash differs) and foreign files (not listed) apart.
type Manifest struct {
	SchemaVersion   int            `json:"schema_version"`
	TemplateVersion string         `json:"template_version"`
	Files           []ManifestFile `json:"files"`
}

type ManifestFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

// Validate checks schema version, paths and hashes; files are sorted and unique.
func (m *Manifest) Validate() []string {
	errs := []string{}
	if m.SchemaVersion != ManifestSchemaVersion {
		errs = append(errs, fmt.Sprintf("schema_version %d is not supported (expected %d)", m.SchemaVersion, ManifestSchemaVersion))
	}
	if strings.TrimSpace(m.TemplateVersion) == "" {
		errs = append(errs, "template_version is required")
	}
	if !sort.SliceIsSorted(m.Files, func(i, j int) bool { return m.Files[i].Path < m.Files[j].Path }) {
		errs = append(errs, "files must be sorted by path")
	}
	seen := map[string]bool{}
	for _, f := range m.Files {
		if err := checkRel(f.Path); err != nil {
			errs = append(errs, "file: "+err.Error())
		}
		if seen[f.Path] {
			errs = append(errs, fmt.Sprintf("duplicate file %q", f.Path))
		}
		seen[f.Path] = true
		if b, err := hex.DecodeString(f.SHA256); err != nil || len(b) != 32 || strings.ToLower(f.SHA256) != f.SHA256 {
			errs = append(errs, fmt.Sprintf("file %q: sha256 must be 64 lowercase hex characters", f.Path))
		}
	}
	return errs
}

// ParseManifest decodes strictly (unknown fields and trailing data refused) and validates.
func ParseManifest(raw []byte) (*Manifest, error) {
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	m := &Manifest{}
	if err := dec.Decode(m); err != nil {
		return nil, fmt.Errorf("manifest: %w", err)
	}
	if dec.More() {
		return nil, fmt.Errorf("manifest: trailing data")
	}
	if m.Files == nil {
		m.Files = []ManifestFile{}
	}
	if errs := m.Validate(); len(errs) > 0 {
		return nil, fmt.Errorf("manifest: %s", strings.Join(errs, "; "))
	}
	return m, nil
}
