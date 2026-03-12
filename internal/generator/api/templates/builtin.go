package templates

import (
	"embed"
	"fmt"
)

//go:embed *.tpl
var builtinFS embed.FS

func MustRead(name string) string {
	content, err := builtinFS.ReadFile(name)
	if err != nil {
		panic(fmt.Errorf("read builtin template %q: %w", name, err))
	}

	return string(content)
}
