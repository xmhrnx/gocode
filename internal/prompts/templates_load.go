package prompts

import (
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Template is a reusable prompt from .gocode/prompts or the user's config.
type Template struct {
	Name        string
	Description string
	Body        string
	Path        string
}

const maxTemplateBytes = 64 << 10

// LoadTemplates returns the prompt templates available to a project.
// Project templates override global ones with the same name.
func LoadTemplates(workDir string) []Template {
	byName := map[string]Template{}
	if dir, err := os.UserConfigDir(); err == nil {
		loadTemplateDir(byName, filepath.Join(dir, "gocode", "prompts"))
	}
	if workDir != "" {
		loadTemplateDir(byName, filepath.Join(workDir, ".gocode", "prompts"))
	}
	templates := make([]Template, 0, len(byName))
	for _, t := range byName {
		templates = append(templates, t)
	}
	sort.Slice(templates, func(i, j int) bool { return templates[i].Name < templates[j].Name })
	return templates
}

func loadTemplateDir(byName map[string]Template, dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".md") {
			continue
		}
		name := strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
		name = strings.ToLower(strings.TrimSpace(name))
		if name == "" {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		f, err := os.Open(path)
		if err != nil {
			continue
		}
		data, err := io.ReadAll(io.LimitReader(f, maxTemplateBytes+1))
		f.Close()
		if err != nil || len(data) == 0 || len(data) > maxTemplateBytes || strings.IndexByte(string(data), 0) >= 0 {
			continue
		}
		body := strings.ToValidUTF8(string(data), "")
		description, body := parseTemplateFrontmatter(body)
		if description == "" {
			description = templateDescription(body)
		}
		byName[name] = Template{Name: name, Description: description, Body: body, Path: path}
	}
}

// parseTemplateFrontmatter strips an optional leading --- block and reads
// its description. The rest is the prompt body.
func parseTemplateFrontmatter(body string) (description, prompt string) {
	body = strings.TrimPrefix(body, "\ufeff")
	if !strings.HasPrefix(body, "---\n") && !strings.HasPrefix(body, "---\r\n") {
		return "", body
	}
	rest := body[strings.Index(body, "\n")+1:]
	end := strings.Index(rest, "\n---")
	if end < 0 {
		return "", body
	}
	front := rest[:end+1]
	prompt = strings.TrimPrefix(rest[end+4:], "\n")
	for _, line := range strings.Split(front, "\n") {
		key, value, ok := strings.Cut(line, ":")
		if ok && strings.TrimSpace(strings.ToLower(key)) == "description" {
			description = strings.TrimSpace(value)
		}
	}
	return description, prompt
}

func templateDescription(body string) string {
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#") {
			return strings.TrimSpace(strings.TrimLeft(line, "#"))
		}
		return ""
	}
	return ""
}
