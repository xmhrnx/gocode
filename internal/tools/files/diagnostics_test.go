package filetools

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteReportsGoSyntaxErrors(t *testing.T) {
	env := newTestEnv(t, nil)
	env.Diagnose = DiagnoseFile
	result := runTool(t, WriteFile{}, env, writeFileArgs{Path: "broken.go", Content: "package x\nfunc f( {\n"})
	if result.IsError || !strings.Contains(result.Output, "syntax errors") {
		t.Fatalf("syntax error not reported: %+v", result)
	}
	valid := runTool(t, WriteFile{}, env, writeFileArgs{Path: "good.go", Content: "package x\n\nfunc f() {}\n"})
	if valid.IsError || strings.Contains(valid.Output, "syntax errors") {
		t.Fatalf("valid file reported: %+v", valid)
	}
}

func TestEditReportsGoSyntaxErrors(t *testing.T) {
	env := newTestEnv(t, map[string]string{"f.go": "package x\n\nfunc f() {}\n"})
	env.ReadFiles = map[string]bool{filepath.Join(env.WorkDir, "f.go"): true}
	env.Diagnose = DiagnoseFile
	result := runTool(t, EditFile{}, env, editFileArgs{Path: "f.go", OldString: "func f() {}", NewString: "func f( {"})
	if result.IsError || !strings.Contains(result.Output, "syntax errors") {
		t.Fatalf("edit syntax error not reported: %+v", result)
	}
}
