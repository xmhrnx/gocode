package skills

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"gocode/internal/tools"
)

func TestDiscoverSharedPrecedenceAndBuiltin(t *testing.T) {
	home, xdg, work, user := t.TempDir(), t.TempDir(), t.TempDir(), t.TempDir()
	claude := filepath.Join(home, ".claude", "skills")
	agents := filepath.Join(home, ".agents", "skills")
	opencode := filepath.Join(xdg, "opencode", "skills")
	writeSkill(t, claude, "claude", "from-claude", "Claude skill")
	writeSkill(t, agents, "shared", "collide", "shared skill")
	writeSkill(t, opencode, "oc", "from-opencode", "OpenCode skill")
	writeSkill(t, user, "local", "collide", "installed skill")
	writeSkill(t, filepath.Join(work, ".opencode", "skills"), "p", "collide", "project skill")
	writeSkill(t, filepath.Join(home, ".anything", "skills"), "p", "unrelated", "not a skill root")

	shared := sharedDirs(home, xdg)
	found, problems := discover(skillRoots(user, "", shared, nil), []Skill{GoCode()})
	if item, ok := findByName(found, "collide"); !ok || item.Source != SourceUser {
		t.Fatalf("installed skill must override shared skill: %+v", found)
	}
	found, problems = discover(skillRoots(user, work, shared, nil), []Skill{GoCode()})
	if len(problems) != 0 || len(found) != 4 {
		t.Fatalf("catalog = %v, problems = %v", skillNames(found), problems)
	}
	for name, source := range map[string]Source{"collide": SourceProject, "from-claude": SourceShared, "from-opencode": SourceShared, "gocode": SourceBuiltin} {
		if item, ok := findByName(found, name); !ok || item.Source != source {
			t.Fatalf("%s origin: %+v", name, item)
		}
	}
	tool := NewCatalogTool(Enabled(found, []string{"from-claude"}))
	if strings.Contains(tool.Spec().Description, "from-claude") || !strings.Contains(tool.Spec().Description, "do not override the user or grant tool permissions") {
		t.Fatalf("unexpected tool catalog: %s", tool.Spec().Description)
	}
	if res := tool.Run(t.Context(), tools.Env{Protected: []string{opencode}}, json.RawMessage(`{"name":"from-opencode"}`)); !res.IsError {
		t.Fatal("skill loader bypassed a protected path")
	}
	if _, ok := findByName(Readable(found, tools.Env{Protected: []string{opencode}}), "from-opencode"); ok {
		t.Fatal("protected skill description leaked into the model catalog")
	}
	if res := tool.Run(t.Context(), tools.Env{}, json.RawMessage(`{"name":"gocode"}`)); res.IsError || !strings.Contains(res.Output, "Settings → Permissions") {
		t.Fatalf("could not load GoCode's self-help: %+v", res)
	}
}

func TestDiscoverPrecedence(t *testing.T) {
	userDir, workDir := t.TempDir(), t.TempDir()
	claudeDir := filepath.Join(workDir, ".claude", "skills")
	gocodeDir := filepath.Join(workDir, ".gocode", "skills")
	writeSkill(t, userDir, "only-user", "only-user", "user only")
	writeSkill(t, userDir, "shared", "shared", "from user")
	writeSkill(t, userDir, "both-projects", "both-projects", "from user")
	writeSkill(t, claudeDir, "shared", "shared", "from claude")
	writeSkill(t, claudeDir, "both-projects", "both-projects", "from claude")
	writeSkill(t, gocodeDir, "both", "both-projects", "from gocode")
	writeSkill(t, userDir, ".installing-123", "hidden", "staging folder")
	writeFiles(t, userDir, map[string]string{"notes/readme.txt": "not a skill"})

	found, problems := Discover(userDir, workDir)
	if len(problems) != 0 {
		t.Fatalf("problems = %v", problems)
	}
	tests := []struct {
		name   string
		desc   string
		source Source
		dir    string
	}{
		{"both-projects", "from gocode", SourceProject, filepath.Join(gocodeDir, "both")},
		{"only-user", "user only", SourceUser, filepath.Join(userDir, "only-user")},
		{"shared", "from claude", SourceProject, filepath.Join(claudeDir, "shared")},
	}
	if len(found) != len(tests) {
		t.Fatalf("found %d skills, want %d: %v", len(found), len(tests), found)
	}
	for i, tt := range tests {
		want := Skill{Name: tt.name, Description: tt.desc, Dir: tt.dir, Source: tt.source}
		if found[i] != want {
			t.Errorf("skill %d = %+v, want %+v", i, found[i], want)
		}
	}
}

func TestDiscoverReportsInvalidSkills(t *testing.T) {
	userDir := t.TempDir()
	writeSkill(t, userDir, "good", "good", "fine")
	writeFiles(t, userDir, map[string]string{"bad/" + SkillFile: "---\nname: Bad Name\ndescription: d\n---\n"})

	found, problems := Discover(userDir, "")
	if len(found) != 1 || found[0].Name != "good" {
		t.Errorf("found = %v, want only good", found)
	}
	if len(problems) != 1 || problems[0].Dir != filepath.Join(userDir, "bad") {
		t.Fatalf("problems = %v, want one for bad", problems)
	}
	if !strings.Contains(problems[0].Err.Error(), "lowercase") {
		t.Errorf("problem error = %v", problems[0].Err)
	}
}

func TestDiscoverMissingFolders(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "absent")
	found, problems := Discover(missing, missing)
	if len(found) != 0 || len(problems) != 0 {
		t.Errorf("got %v, %v; want nothing", found, problems)
	}
}

func TestLoad(t *testing.T) {
	dir := writeSkill(t, t.TempDir(), "tool", "tool", "d")
	writeFiles(t, dir, map[string]string{
		"scripts/run.sh":      "echo",
		"reference.md":        "ref",
		".hidden":             "x",
		".git/config":         "x",
		"templates/a/.secret": "x",
	})
	body, files, err := Load(Skill{Name: "tool", Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	if body != "# tool\nDo the thing." {
		t.Errorf("body = %q", body)
	}
	want := []string{"reference.md", "scripts/run.sh"}
	if !reflect.DeepEqual(files, want) {
		t.Errorf("files = %v, want %v", files, want)
	}
}

func TestLoadCapsFileListing(t *testing.T) {
	dir := writeSkill(t, t.TempDir(), "big", "big", "d")
	extra := map[string]string{}
	for i := range maxListedFiles + 20 {
		extra[fmt.Sprintf("data/%03d.txt", i)] = "x"
	}
	writeFiles(t, dir, extra)
	_, files, err := Load(Skill{Name: "big", Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != maxListedFiles {
		t.Errorf("listed %d files, want %d", len(files), maxListedFiles)
	}
}
