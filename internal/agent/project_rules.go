package agent

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"gocode/internal/settings"
	"gocode/internal/tools"
	filetools "gocode/internal/tools/files"
)

const maxNestedRuleBytes = 12 << 10
const maxRunRuleBytes = 48 << 10

// scopedRules discovers local instructions only after a successful project
// read. Root instructions already appear in the system prompt.
type scopedRules struct {
	seen map[string]bool
	used int
}

func (s *scopedRules) discover(cfg Config, target string) string {
	rootDir := cfg.Env.WorkDir
	if !cfg.LoadProjectRules || target == "" || rootDir == "" || !tools.InProject(cfg.Env, target) ||
		!cfg.offers(filetools.ReadFile{}) || s.used >= maxRunRuleBytes {
		return ""
	}
	info, err := os.Stat(target)
	if err != nil {
		return ""
	}
	dir := target
	if !info.IsDir() {
		dir = filepath.Dir(target)
	}
	rel, err := filepath.Rel(rootDir, dir)
	if err != nil || rel == "." {
		return ""
	}
	root, err := os.OpenRoot(rootDir)
	if err != nil {
		return ""
	}
	defer root.Close()
	if s.seen == nil {
		s.seen = map[string]bool{}
	}
	var parents []string
	for scope := rel; scope != "." && scope != ".."; scope = filepath.Dir(scope) {
		parents = append(parents, scope)
	}
	var out strings.Builder
	for i := len(parents) - 1; i >= 0 && s.used < maxRunRuleBytes; i-- {
		scope := parents[i]
		for _, name := range []string{"AGENTS.md", "CLAUDE.md"} {
			rule := filepath.Join(scope, name)
			info, err := root.Lstat(rule)
			if os.IsNotExist(err) {
				continue
			}
			if err != nil || !info.Mode().IsRegular() {
				break
			}
			if s.seen[rule] || filepath.Join(rootDir, rule) == target {
				break
			}
			args, _ := json.Marshal(map[string]string{"path": rule})
			if cfg.Permissions != nil && cfg.Permissions.Check(filetools.ReadFile{}, cfg.Env, args).Policy != settings.PolicyAllow {
				// A scoped read approval does not automatically approve another file.
				break
			}
			body := readScopedRule(root, rule, min(maxNestedRuleBytes, maxRunRuleBytes-s.used))
			if body != "" {
				s.seen[rule] = true
				s.used += len(body)
				fmt.Fprintf(&out, "\n\nGoCode scoped project instructions from %q. Apply only under %q.\n%s\nEnd scoped project instructions.", filepath.ToSlash(rule), filepath.ToSlash(scope)+"/", body)
			}
			break
		}
	}
	return out.String()
}

func readScopedRule(root *os.Root, name string, limit int) string {
	f, err := root.Open(name)
	if err != nil {
		return ""
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, int64(limit)+1))
	if err != nil || strings.IndexByte(string(data), 0) >= 0 {
		return ""
	}
	if len(data) <= limit {
		return strings.TrimSpace(strings.ToValidUTF8(string(data), "�"))
	}
	for limit > 0 && !utf8.RuneStart(data[limit]) {
		limit--
	}
	return strings.TrimSpace(strings.ToValidUTF8(string(data[:limit]), "�")) + "\n[Project instructions truncated]"
}
