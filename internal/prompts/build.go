package prompts

import (
	"io"
	"os"
	"runtime"
	"strings"
	"time"
)

// Vars are the values substituted for {{name}} placeholders.
type Vars struct {
	WorkDir string
	Shell   string
}

const maxRuleFileBytes = 64 << 10

// Build fills in template and appends the user's custom rules and, when
// loadProjectRules is set, the project's rule files.
func Build(template, customRules string, vars Vars, loadProjectRules bool) string {
	var b strings.Builder
	b.WriteString(expand(template, vars))
	if rules := strings.TrimSpace(customRules); rules != "" {
		b.WriteString("\n\n# User rules\n")
		b.WriteString(rules)
	}
	if loadProjectRules && vars.WorkDir != "" {
		if root, err := os.OpenRoot(vars.WorkDir); err == nil {
			defer root.Close()
			if !appendRuleFile(&b, root, "AGENTS.md") {
				appendRuleFile(&b, root, "CLAUDE.md")
			}
			appendRuleFile(&b, root, ".gocode/rules.md")
		}
	}
	return b.String()
}

func appendRuleFile(b *strings.Builder, root *os.Root, name string) bool {
	info, err := root.Stat(name)
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	f, err := root.Open(name)
	if err != nil {
		return false
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxRuleFileBytes+1))
	if err != nil || len(data) == 0 || strings.IndexByte(string(data), 0) >= 0 {
		return false
	}
	b.WriteString("\n\n# Project instructions (" + name + ")\n")
	b.WriteString(strings.ToValidUTF8(string(data[:min(len(data), maxRuleFileBytes)]), "�"))
	if len(data) > maxRuleFileBytes {
		b.WriteString("\n[Project instructions truncated]")
	}
	return true
}

func expand(template string, vars Vars) string {
	return strings.NewReplacer(
		"{{workdir}}", vars.WorkDir,
		"{{os}}", runtime.GOOS+"/"+runtime.GOARCH,
		"{{shell}}", vars.Shell,
		"{{date}}", time.Now().Format("2006-01-02"),
	).Replace(template)
}
