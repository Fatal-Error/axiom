// Package templates embeds the files `axiom init` generates.
package templates

import (
	"embed"
	"strings"
)

// Version identifies the template set; recorded in .axiom/manifest.json.
const Version = "0.2.2" // 0.2.2: Micro work on its own branch; Micro-only adoption

//go:embed files/*
var files embed.FS

// Render returns the named template with every {{key}} replaced by vars[key].
// Values are inserted verbatim: callers escape them for the target format.
func Render(name string, vars map[string]string) (string, error) {
	raw, err := files.ReadFile("files/" + name)
	if err != nil {
		return "", err
	}
	pairs := make([]string, 0, 2*len(vars))
	for k, v := range vars {
		pairs = append(pairs, "{{"+k+"}}", v)
	}
	// one pass: a value containing {{key}} is never expanded again, whatever the map order
	return strings.NewReplacer(pairs...).Replace(string(raw)), nil
}
