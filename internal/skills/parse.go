// Package skills defines, validates and resolves Axiom skills: Markdown sources
// with typed metadata, single inheritance and final/abstract/default sections.
// Skills describe how to work; they never decide a tracker transition.
package skills

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"axiom/internal/domain"
)

// Section kinds.
const (
	Final    = "final"    // mandatory rule: a child cannot redefine it
	Abstract = "abstract" // a child must fill it before the skill can be resolved
	Default  = "default"  // a child may replace it
)

// Skill origins.
const (
	OriginBuiltin = "builtin"
	OriginProject = "project"
)

// ContractRef names the fields of a contract a skill consumes or produces.
type ContractRef struct {
	Contract string   `json:"contract"`
	Fields   []string `json:"fields"`
}

// Meta is the JSON front matter. In a child an omitted list is inherited; a
// declared list must contain everything the parent declares.
type Meta struct {
	ID            string        `json:"id"`
	Version       string        `json:"version"`
	Description   string        `json:"description"`
	Purpose       string        `json:"purpose,omitempty"`
	Role          string        `json:"role,omitempty"`
	Stack         string        `json:"stack,omitempty"`
	Extends       string        `json:"extends,omitempty"`
	Requires      []string      `json:"requires,omitempty"`
	Inputs        []ContractRef `json:"inputs,omitempty"`
	Outputs       []ContractRef `json:"outputs,omitempty"`
	Prerequisites []string      `json:"prerequisites,omitempty"`
	Capabilities  []string      `json:"capabilities,omitempty"`
	Evidence      []string      `json:"evidence,omitempty"`
	ReviewLevels  []string      `json:"review_levels,omitempty"`
}

type Section struct {
	Kind  string `json:"kind"`
	ID    string `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
	From  string `json:"from"` // skill that wrote this version of the section
}

// Skill is one parsed source, before inheritance.
type Skill struct {
	Meta
	Sections     []Section
	Origin       string
	SourceSHA256 string
}

var (
	idRe      = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	versionRe = regexp.MustCompile(`^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)$`)
	sectionRe = regexp.MustCompile(`^## (final|abstract|default): (\S.*?) \{#([a-z0-9]+(?:-[a-z0-9]+)*)\}$`)
	roles     = map[string]bool{"implement": true, "review": true, "retrospective": true}
)

func e(code, format string, a ...interface{}) domain.Error {
	return domain.Error{Code: code, Message: fmt.Sprintf(format, a...)}
}

// Parse reads one source strictly. CRLF is accepted and normalized, so the hash
// does not depend on the checkout's line endings.
func Parse(raw []byte, origin string) (*Skill, domain.Errors) {
	text := strings.ReplaceAll(string(raw), "\r\n", "\n")
	if !utf8.ValidString(text) || strings.IndexFunc(text, hidden) >= 0 {
		return nil, domain.Errors{e("skill.encoding", "the source must be UTF-8 without control, invisible or non-ASCII space characters")}
	}
	sum := sha256.Sum256([]byte(text))
	s := &Skill{Origin: origin, SourceSHA256: hex.EncodeToString(sum[:])}
	rest, ok := strings.CutPrefix(text, "---\n")
	front, body, ok2 := strings.Cut(rest, "\n---\n")
	if !ok || !ok2 {
		return nil, domain.Errors{e("skill.front_matter", "the source must start with a JSON object between --- lines")}
	}
	if err := exactKeys(front); err != nil {
		return nil, domain.Errors{e("skill.front_matter", "%v", err)}
	}
	dec := json.NewDecoder(bytes.NewReader([]byte(front)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&s.Meta); err != nil {
		return nil, domain.Errors{e("skill.front_matter", "%v", err)}
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, domain.Errors{e("skill.front_matter", "trailing data after the JSON object")}
	}
	errs := s.checkMeta()
	scan := &scanner{}
	titles := map[string]bool{"purpose": true, "contract": true} // written by Render
	var cur *Section
	for n, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(line)
		if m := sectionRe.FindStringSubmatch(line); m != nil && scan.fence == "" {
			scan.prev, scan.open = "", false
			title := strings.ToLower(m[2])
			if !titleRe.MatchString(m[2]) || strings.Contains(title, "mandatory") {
				errs = append(errs, e("section.title", "%s: body line %d: a title has only letters, digits, spaces and , . : ; ( ) ' / - and not \"mandatory\", reserved for final sections", s.ID, n+1))
			}
			if titles[title] {
				errs = append(errs, e("section.title", "%s: body line %d: title %q is repeated or reserved", s.ID, n+1, m[2]))
			}
			titles[title] = true
			s.Sections = append(s.Sections, Section{Kind: m[1], Title: m[2], ID: m[3], From: s.ID})
			cur = &s.Sections[len(s.Sections)-1]
			continue
		}
		if code, why := scan.line(line); code != "" {
			errs = append(errs, e(code, "%s: body line %d: %s", s.ID, n+1, why))
		}
		if cur != nil {
			cur.Body += line + "\n"
		} else if trimmed != "" {
			errs = append(errs, e("section.outside", "%s: body line %d: text before the first section", s.ID, n+1))
		}
	}
	if scan.fence != "" {
		errs = append(errs, e("section.fence", "%s: unclosed code fence", s.ID))
	}
	seen := map[string]bool{}
	for i := range s.Sections {
		x := &s.Sections[i]
		x.Body = strings.TrimSpace(x.Body)
		if seen[x.ID] {
			errs = append(errs, e("section.duplicate", "%s: duplicate section %s", s.ID, x.ID))
		}
		seen[x.ID] = true
		if x.Body == "" {
			errs = append(errs, e("section.empty", "%s: section %s has no text", s.ID, x.ID))
		}
	}
	if len(errs) > 0 {
		return nil, errs
	}
	return s, nil
}

func (s *Skill) checkMeta() domain.Errors {
	var errs domain.Errors
	bad := func(code, format string, a ...interface{}) {
		errs = append(errs, e(code, "%s: "+format, append([]interface{}{s.ID}, a...)...))
	}
	if !idRe.MatchString(s.ID) || len(s.ID) > 64 {
		bad("skill.id", "id %q must be lowercase words joined by hyphens, at most 64 characters", s.ID)
	}
	if !versionRe.MatchString(s.Version) {
		bad("skill.version", "version %q must be MAJOR.MINOR.PATCH", s.Version)
	}
	if strings.TrimSpace(s.Description) == "" || strings.ContainsAny(s.Description, "\n\r") || len(s.Description) > 1024 {
		bad("skill.description", "description must be one line of 1-1024 bytes")
	}
	for name, list := range map[string][]string{"description": {s.Description}, "purpose": {s.Purpose}, "prerequisites": s.Prerequisites} {
		for _, v := range list { // rendered in the document: one line, no structure
			scan := &scanner{}
			code, _ := scan.line(v)
			if code != "" || scan.fence != "" || strings.ContainsAny(v, "\n\t") || strings.IndexFunc(v, hidden) >= 0 {
				bad("skill."+name, "%s must be plain text on one line", name)
			}
		}
	}
	if s.Role != "" && !roles[s.Role] || s.Role == "" && s.Extends == "" {
		bad("skill.role", "role %q must be implement, review or retrospective", s.Role)
	}
	if s.Stack != "" && !idRe.MatchString(s.Stack) {
		bad("skill.stack", "invalid stack %q", s.Stack)
	}
	for name, list := range map[string][]string{"requires": s.Requires, "prerequisites": s.Prerequisites,
		"capabilities": s.Capabilities, "evidence": s.Evidence, "review_levels": s.ReviewLevels} {
		seen := map[string]bool{}
		for _, v := range list {
			ok := strings.TrimSpace(v) != ""
			switch name {
			case "requires", "capabilities":
				ok = idRe.MatchString(v)
			case "evidence":
				ok = domain.ValidEvidenceType(v)
			case "review_levels":
				ok = domain.ValidMode(v)
			}
			if !ok {
				bad("skill."+name, "%s: invalid value %q", name, v)
			}
			if seen[v] {
				bad("skill."+name, "%s: duplicate value %q", name, v)
			}
			seen[v] = true
		}
	}
	for name, refs := range map[string][]ContractRef{"inputs": s.Inputs, "outputs": s.Outputs} {
		seen := map[string]bool{}
		for _, r := range refs {
			fields, known := Contracts[r.Contract]
			if !known {
				bad("contract.unknown", "%s: unknown contract %q", name, r.Contract)
				continue
			}
			if seen[r.Contract] {
				bad("contract.duplicate", "%s: contract %s listed twice", name, r.Contract)
			}
			seen[r.Contract] = true
			if len(r.Fields) == 0 {
				bad("contract.fields", "%s: contract %s lists no field", name, r.Contract)
			}
			for _, f := range r.Fields {
				if _, ok := fields[f]; !ok {
					bad("contract.fields", "%s: contract %s has no field %q", name, r.Contract, f)
				}
			}
		}
	}
	sortErrors(errs) // map iteration above: keep the report deterministic
	return errs
}

// hidden matches characters that can alter lines or structure unseen: Markdown
// knows only space and tab, Go's trimming also the others.
func hidden(r rune) bool {
	return r != '\n' && r != '\t' && r != ' ' && (unicode.IsControl(r) || unicode.IsSpace(r) || unicode.In(r, unicode.Cf, unicode.Z))
}

var (
	containerRe = regexp.MustCompile(`^(?:[ \t]|>|[-*+][ \t]|\d{1,9}[.)][ \t])*`) // indentation, quotes and list markers
	headingRe   = regexp.MustCompile(`^#{1,2}(?:[ \t]|$)`)
	underlineRe = regexp.MustCompile(`^(?:=+|-+)[ \t]*$`)
	titleRe     = regexp.MustCompile(`^[\p{L}\p{N} ,.:;()'/-]+$`) // no markup, entity or escape
	codeSpanRe  = regexp.MustCompile("`[^`]+`")
	htmlRe      = regexp.MustCompile(`<[!?/A-Za-z]`)
	autolinkRe  = regexp.MustCompile(`<https?://[^<>\s]+>`)
)

// scanner refuses body lines that would change the structure of the compiled
// document, so that sections stay sections. It is stricter than CommonMark where
// the two could disagree. The mandatory rules do not depend on it: Render puts
// them before any text a child controls.
type scanner struct {
	fence, prev string
	open        bool // the paragraph has backticks whose pairing is not certain
}

func (c *scanner) line(line string) (code, why string) {
	if c.fence != "" {
		if t := strings.TrimSpace(line); strings.HasPrefix(t, c.fence) && strings.Trim(t, c.fence[:1]) == "" {
			c.fence = ""
			if !strings.HasPrefix(line, t) {
				return "section.fence", "a closing fence must start at column 1"
			}
		}
		return "", ""
	}
	rest := line[len(containerRe.FindString(line)):]
	prev := c.prev
	c.prev = strings.TrimSpace(line)
	if c.prev == "" {
		c.open = false
	}
	c.open = c.open || strings.Contains(line, "``") || strings.Contains(line, "\\`") || strings.Count(line, "`")%2 != 0
	switch {
	case strings.HasPrefix(rest, "```") || strings.HasPrefix(rest, "~~~"):
		run := rest[:len(rest)-len(strings.TrimLeft(rest, rest[:1]))]
		if rest != line || strings.Contains(line[len(run):], "`") {
			return "section.fence", "code fences start at column 1 and have no backtick after the opening"
		}
		c.fence, c.prev = run, ""
	case headingRe.MatchString(rest):
		return "section.heading", "headings of level 1-2 must be `## final|abstract|default: Title {#id}`"
	case prev != "" && underlineRe.MatchString(strings.TrimLeft(line, " \t>")):
		return "section.heading", "underlined headings are not allowed; leave a blank line before a rule"
	case htmlRe.MatchString(visible(line, !c.open)):
		return "section.html", "HTML is only allowed inside a code fence or inline code"
	}
	return "", ""
}

// visible drops autolinks and, when their pairing is certain, inline code spans.
func visible(line string, certain bool) string {
	if certain {
		line = codeSpanRe.ReplaceAllString(line, "")
	}
	return autolinkRe.ReplaceAllString(line, "")
}

// exactKeys refuses repeated and differently cased keys, which the decoder accepts.
func exactKeys(object string) error {
	dec := json.NewDecoder(strings.NewReader(object))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return fmt.Errorf("the front matter must be a JSON object")
	}
	seen := map[string]bool{}
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return err
		}
		key, _ := t.(string)
		if seen[key] || key != strings.ToLower(key) {
			return fmt.Errorf("repeated or uppercase key %q", key)
		}
		seen[key] = true
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return err
		}
		var items []json.RawMessage // the format nests objects only inside lists
		if json.Unmarshal(value, &items) == nil {
			for _, x := range items {
				if len(x) > 0 && x[0] == '{' {
					if err := exactKeys(string(x)); err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}
