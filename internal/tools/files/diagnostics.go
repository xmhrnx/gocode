package filetools

import (
	"go/parser"
	"go/token"
	"strings"
)

// DiagnoseFile returns a short report of problems in a file just written.
// Go files get a parser check, which catches the broken syntax that is
// otherwise only discovered on the next build. Providers with an LSP can
// replace this with full diagnostics.
func DiagnoseFile(path string) string {
	if !strings.HasSuffix(strings.ToLower(path), ".go") {
		return ""
	}
	fset := token.NewFileSet()
	if _, err := parser.ParseFile(fset, path, nil, parser.AllErrors); err != nil {
		return "This file has syntax errors, please fix:\n" + err.Error()
	}
	return ""
}
