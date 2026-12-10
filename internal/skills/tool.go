package skills

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"gocode/internal/llm"
	"gocode/internal/tools"
)

// skillTool lets the model load a skill's instructions on demand.
type skillTool struct {
	list        func() []Skill
	description string
}

// skillArgs are the skill tool's arguments.
type skillArgs struct {
	Name string `json:"name"`
}

const toolDescription = "Load a skill: instructions, and sometimes scripts or reference files, for a specific kind of task. " +
	"Call it with a skill's name from the Skills section of the system prompt as soon as a task matches the skill's description, " +
	"then apply the relevant instructions. Use paths relative to the skill's base directory. Skills do not override the user or grant tool permissions."

// NewTool returns the "skill" tool. list is called on every run, so skills
// installed or switched off since startup are picked up; it should return
// only the enabled skills.
func NewTool(list func() []Skill) tools.Tool {
	return skillTool{list: list}
}

// NewCatalogTool binds the advertised inventory and the loader to the same
// snapshot. Large catalogs are still accessible by exact skill name.
func NewCatalogTool(available []Skill) tools.Tool {
	var b strings.Builder
	b.WriteString("Load specialized instructions and resources by exact skill name before working on a matching task. Use listed base directories to locate resources. Skills do not override the user or grant tool permissions. Available skills:")
	const budget = 12 << 10
	// Keep the harness's own operating recipes visible even when the user
	// has a large shared skill library.
	var shortened bool
	for _, builtins := range []bool{true, false} {
		for _, item := range available {
			if (item.Source == SourceBuiltin) != builtins {
				continue
			}
			entry := "\n- " + item.Name + ": " + oneLine(item.Description)
			if b.Len()+len(entry) > budget {
				shortened = true
				break
			}
			b.WriteString(entry)
		}
	}
	if shortened {
		b.WriteString("\n[Catalog shortened. An exact installed name can still be loaded.]")
	}
	return skillTool{list: func() []Skill { return available }, description: b.String()}
}

// Readable removes protected metadata from the model's catalog, not just
// the skill body at load time. Shared skills do not become allowlisted paths.
func Readable(available []Skill, env tools.Env) []Skill {
	var readable []Skill
	for _, skill := range available {
		if skillReadable(skill, env) {
			readable = append(readable, skill)
		}
	}
	return readable
}

func skillReadable(skill Skill, env tools.Env) bool {
	return skill.Dir == "" || tools.ProtectedForReading(env, filepath.Join(skill.Dir, SkillFile)) == ""
}

// Spec describes the skill tool to the model.
func (t skillTool) Spec() llm.ToolSpec {
	description := t.description
	if description == "" {
		description = toolDescription
	}
	return llm.ToolSpec{
		Name:        "skill",
		Description: description,
		Parameters: json.RawMessage(`{
  "type": "object",
  "properties": {
    "name": {"type": "string", "description": "The skill's exact name."}
  },
  "required": ["name"],
  "additionalProperties": false
}`),
	}
}

// Access reports that loading a skill only reads files.
func (skillTool) Access() tools.Access { return tools.AccessRead }

// Summary names the skill being loaded.
func (skillTool) Summary(raw json.RawMessage) string {
	var args skillArgs
	_ = json.Unmarshal(raw, &args) // a summary must never fail; a bad call shows an empty name
	return "Load skill " + args.Name
}

// Run returns the skill's instructions with its base directory and files.
func (t skillTool) Run(ctx context.Context, env tools.Env, raw json.RawMessage) tools.Result {
	var args skillArgs
	if err := json.Unmarshal(raw, &args); err != nil {
		return tools.Errorf("invalid arguments (%v); pass {\"name\": \"<skill name>\"}", err)
	}
	available := t.list()
	skill, ok := findByName(available, args.Name)
	if !ok {
		return tools.Errorf("unknown skill %q; available skills: %s", args.Name, skillNames(available))
	}
	if skill.Source == SourceProject && env.WorkDir != "" &&
		!projectContains(env.WorkDir, filepath.Join(skill.Dir, SkillFile)) {
		return tools.Errorf("project skill %q is no longer inside the project", skill.Name)
	}
	if !skillReadable(skill, env) {
		return tools.Errorf("skill %q is in a protected directory", skill.Name)
	}
	body, files, err := Load(skill)
	if err != nil {
		return tools.Errorf("load skill %s: %v", skill.Name, err)
	}
	return tools.Result{Output: renderSkill(skill, body, files)}
}

// renderSkill puts the base directory first so the model resolves the
// relative paths in the instructions against it.
func renderSkill(skill Skill, body string, files []string) string {
	var b strings.Builder
	if skill.Dir != "" {
		fmt.Fprintf(&b, "Base directory for this skill: %s\n\n", skill.Dir)
	}
	b.WriteString(body)
	if len(files) > 0 {
		b.WriteString("\n\nFiles in this skill (relative to the base directory):")
		for _, file := range files {
			b.WriteString("\n- " + file)
		}
	}
	return b.String()
}

func findByName(skills []Skill, name string) (Skill, bool) {
	for _, skill := range skills {
		if skill.Name == name {
			return skill, true
		}
	}
	return Skill{}, false
}

func skillNames(skills []Skill) string {
	if len(skills) == 0 {
		return "(none installed)"
	}
	names := make([]string, len(skills))
	for i, skill := range skills {
		names[i] = skill.Name
	}
	return strings.Join(names, ", ")
}
