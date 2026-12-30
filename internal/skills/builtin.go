package skills

import (
	"embed"
	"io/fs"
)

//go:embed builtin
var builtinFiles embed.FS

func init() {
	sub, err := fs.Sub(builtinFiles, "builtin")
	if err != nil {
		panic(err)
	}
	builtin = sub
}
