package skills

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// skillRoot is a folder whose subfolders are skills.
type skillRoot struct {
	dir     string
	source  Source
	project string
}

// projectSkillDirs are searched under the project root, lowest precedence
// first, so GoCode's own folder wins over compatibility sources.
var projectSkillDirs = []string{
	filepath.Join(".claude", "skills"),
	filepath.Join(".agents", "skills"),
	filepath.Join(".opencode", "skills"),
	filepath.Join(".gocode", "skills"),
}

// Discover finds user, plugin and project skills, in that precedence from
// lowest to highest. It does not look at the process's home directory.
func Discover(userDir, workDir string, pluginDirs ...string) (found []Skill, problems []Problem) {
	return discover(skillRoots(userDir, workDir, nil, pluginDirs), nil)
}

// DiscoverLocal is the application's catalog. It adds shipped skills and local
// compatibility roots. It neither loads other harnesses' config nor runs code.
func DiscoverLocal(userDir, workDir string, pluginDirs ...string) ([]Skill, []Problem) {
	home, _ := os.UserHomeDir()
	return discover(skillRoots(userDir, workDir, sharedDirs(home, os.Getenv("XDG_CONFIG_HOME")), pluginDirs), []Skill{GoCode()})
}

func sharedDirs(home, xdgConfig string) []string {
	var dirs []string
	if filepath.IsAbs(home) {
		dirs = append(dirs, filepath.Join(home, ".claude", "skills"), filepath.Join(home, ".agents", "skills"))
		if !filepath.IsAbs(xdgConfig) {
			xdgConfig = filepath.Join(home, ".config")
		}
	}
	if filepath.IsAbs(xdgConfig) {
		dirs = append(dirs, filepath.Join(xdgConfig, "opencode", "skills"))
	}
	return dirs
}

func discover(roots []skillRoot, builtins []Skill) (found []Skill, problems []Problem) {
	byName := map[string]Skill{}
	for _, skill := range builtins {
		byName[skill.Name] = skill
	}
	for _, root := range roots {
		skills, rootProblems := scanRoot(root)
		problems = append(problems, rootProblems...)
		for _, skill := range skills {
			byName[skill.Name] = skill // later roots take precedence
		}
	}
	for _, skill := range byName {
		found = append(found, skill)
	}
	sort.Slice(found, func(i, j int) bool { return found[i].Name < found[j].Name })
	return found, problems
}

// skillRoots lists the folders to scan, lowest precedence first.
func skillRoots(userDir, workDir string, sharedDirs, pluginDirs []string) []skillRoot {
	var roots []skillRoot
	for _, dir := range sharedDirs {
		roots = append(roots, skillRoot{dir: dir, source: SourceShared})
	}
	if userDir != "" {
		roots = append(roots, skillRoot{dir: userDir, source: SourceUser})
	}
	for _, dir := range pluginDirs {
		roots = append(roots, skillRoot{dir: dir, source: SourcePlugin})
	}
	if workDir != "" {
		for _, rel := range projectSkillDirs {
			roots = append(roots, skillRoot{dir: filepath.Join(workDir, rel), source: SourceProject, project: workDir})
		}
	}
	return roots
}

// scanRoot includes skills organized in category folders. A directory
// with its own SKILL.md is a skill, not another search root.
func scanRoot(root skillRoot) ([]Skill, []Problem) {
	if root.project != "" && !projectContains(root.project, root.dir) {
		return nil, nil
	}
	const maxDepth = 4
	const maxEntries = 2048
	var skills []Skill
	var problems []Problem
	seen := 0
	var scan func(string, int)
	scan = func(parent string, depth int) {
		entries, err := os.ReadDir(parent)
		if err != nil {
			if depth > 0 || !errors.Is(err, fs.ErrNotExist) {
				problems = append(problems, Problem{Dir: parent, Err: err})
			}
			return
		}
		for _, entry := range entries {
			if seen >= maxEntries {
				return
			}
			seen++
			if strings.HasPrefix(entry.Name(), ".") {
				continue
			}
			dir := filepath.Join(parent, entry.Name())
			if !entry.IsDir() && entry.Type()&fs.ModeSymlink == 0 {
				continue
			}
			if hasSkillFile(dir) {
				if root.project != "" && !projectContains(root.project, filepath.Join(dir, SkillFile)) {
					continue
				}
				skill, _, err := readSkill(dir, root.source)
				if err != nil {
					problems = append(problems, Problem{Dir: dir, Err: err})
					continue
				}
				skills = append(skills, skill)
			} else if depth < maxDepth && entry.IsDir() {
				scan(dir, depth+1)
			}
		}
	}
	scan(root.dir, 0)
	return skills, problems
}

// hasSkillFile reports whether dir (or the folder it links to) holds a
// SKILL.md file.
func hasSkillFile(dir string) bool {
	info, err := os.Stat(filepath.Join(dir, SkillFile))
	return err == nil && info.Mode().IsRegular()
}

// Do not treat project symlinks outside the checkout as installed skills.
func projectContains(project, path string) bool {
	root, err := filepath.EvalSymlinks(project)
	if err != nil {
		return false
	}
	target, err := filepath.EvalSymlinks(path)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(root, target)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
