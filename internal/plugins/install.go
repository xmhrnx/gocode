package plugins

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"gocode/internal/proc"
	"gocode/internal/settings"
)

// ErrExists reports a plugin that is already installed.
var ErrExists = errors.New("a plugin with that name is already installed")

// Fetch gets a plugin from source, which is a repository URL, a folder,
// or the name of a plugin GoCode knows. A repository is cloned into a
// folder of its own under dir. Nothing is run: the setup command, if any,
// waits for the user (see RunSetup).
func Fetch(ctx context.Context, source, dir string, installed []settings.Plugin) (settings.Plugin, error) {
	source = strings.TrimSpace(source)
	if source == "" {
		return settings.Plugin{}, errors.New("enter a repository URL or a folder")
	}
	plugin := settings.Plugin{Source: source, Enabled: true}
	switch m, ok := lookupKnown(source); {
	case ok:
		plugin.Manifest = m
	case isDir(source):
		abs, err := filepath.Abs(source)
		if err != nil {
			return plugin, err
		}
		if plugin.Manifest, err = ReadDir(abs); err != nil {
			return plugin, err
		}
		plugin.Dir = abs // used in place
	default:
		m, folder, err := clone(ctx, source, dir, installed)
		if err != nil {
			return plugin, err
		}
		plugin.Manifest, plugin.Dir = m, folder
	}
	for _, p := range installed {
		if p.Manifest.Name == plugin.Manifest.Name {
			return plugin, ErrExists
		}
	}
	plugin.Ready = len(SetupCommand(plugin)) == 0
	return plugin, nil
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// clone shallow-clones a repository and reads the plugin in it.
func clone(ctx context.Context, source, dir string, installed []settings.Plugin) (settings.PluginManifest, string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return settings.PluginManifest{}, "", err
	}
	tmp, err := os.MkdirTemp(dir, ".installing-")
	if err != nil {
		return settings.PluginManifest{}, "", err
	}
	defer os.RemoveAll(tmp) // best effort: only a failed or moved copy remains
	repo := filepath.Join(tmp, "repo")
	cloneURL := source
	if !strings.Contains(source, "://") && !strings.HasPrefix(source, "git@") {
		cloneURL = "https://" + source // github.com/owner/repo
	}
	cmd := exec.CommandContext(ctx, "git", "clone", "--depth", "1", "--", cloneURL, repo)
	proc.Hide(cmd)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	if output, err := cmd.CombinedOutput(); err != nil {
		return settings.PluginManifest{}, "", fmt.Errorf("git clone %s: %w: %s", cloneURL, err, strings.TrimSpace(string(output)))
	}
	m, err := ReadDir(repo)
	if err != nil {
		return m, "", err
	}
	for _, p := range installed {
		if p.Manifest.Name == m.Name {
			return m, "", ErrExists
		}
	}
	dest := filepath.Join(dir, folderName(m.Name))
	if _, err := os.Stat(dest); err == nil {
		return m, "", ErrExists
	}
	if err := os.Rename(repo, dest); err != nil {
		return m, "", err
	}
	return m, dest, nil
}

// folderName keeps the characters a folder name can always have.
func folderName(name string) string {
	clean := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' || r == '.' {
			return r
		}
		return '-'
	}, name)
	if strings.Trim(clean, ".-") == "" {
		return "plugin"
	}
	return clean
}

// Remove deletes a plugin's files when GoCode cloned them into dir; a
// folder the user installed from is left alone.
func Remove(p settings.Plugin, dir string) error {
	if p.Dir == "" || filepath.Dir(p.Dir) != filepath.Clean(dir) {
		return nil
	}
	return os.RemoveAll(p.Dir)
}

// SetupCommand is the plugin's setup command for this system, expanded;
// nil when it has none.
func SetupCommand(p settings.Plugin) []string {
	command := p.Manifest.Setup
	if goos == "windows" && len(p.Manifest.SetupWindows) > 0 {
		command = p.Manifest.SetupWindows
	}
	return expandAll(command, p.Dir)
}

// RunSetup runs the setup command and returns its output.
func RunSetup(ctx context.Context, p settings.Plugin) (string, error) {
	command := SetupCommand(p)
	if len(command) == 0 {
		return "", nil
	}
	cmd, err := commandFor(ctx, command, p.Dir)
	if err != nil {
		return "", err
	}
	output, err := cmd.CombinedOutput()
	text := strings.TrimSpace(string(output))
	if err != nil {
		return text, fmt.Errorf("%s: %w: %s", strings.Join(command, " "), err, lastLines(text, 6))
	}
	return text, nil
}

func expandAll(args []string, dir string) []string {
	if len(args) == 0 {
		return nil
	}
	out := make([]string, len(args))
	for i, arg := range args {
		out[i] = Expand(arg, dir)
	}
	return out
}

func lastLines(text string, n int) string {
	lines := strings.Split(text, "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}
