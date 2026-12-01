package integrations

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// binary is the app's executable name as the Giode CLI writes it: its
// name without spaces and characters files can't have.
func (a App) binary() string {
	return strings.Map(func(r rune) rune {
		if strings.ContainsRune(` /\:*?"<>|`, r) {
			return -1
		}
		return r
	}, a.Name)
}

// Find returns where the app is installed, or "" when it isn't.
func Find(a App) string {
	for _, path := range candidates(a) {
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path
		}
	}
	for _, name := range []string{strings.ToLower(a.binary()), a.binary()} {
		if path, err := exec.LookPath(name); err == nil {
			return path
		}
	}
	return ""
}

// candidates are where the Giode CLI's installers put the app.
func candidates(a App) []string {
	bin, home := a.binary(), os.Getenv("HOME")
	switch runtime.GOOS {
	case "windows":
		var out []string
		for _, root := range []string{filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs"), os.Getenv("ProgramFiles")} {
			if root != "" && root != "Programs" {
				out = append(out, filepath.Join(root, a.Name, bin+".exe"))
			}
		}
		return out
	case "darwin":
		inside := filepath.Join(a.Name+".app", "Contents", "MacOS", bin)
		return []string{filepath.Join("/Applications", inside), filepath.Join(home, "Applications", inside)}
	}
	lower := strings.ToLower(bin)
	return []string{"/usr/bin/" + lower, "/usr/local/bin/" + lower, filepath.Join(home, ".local", "bin", lower),
		"/opt/" + a.Name + "/" + lower}
}
