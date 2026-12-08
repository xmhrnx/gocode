package tools

import (
	"errors"
	"regexp"
	"strings"
)

var (
	// verbatimDrive is "\\?\C:\..." or "\\.\C:\...", another way to name
	// "C:\...".
	verbatimDrive = regexp.MustCompile(`^[\\/]{2}[?.][\\/]([A-Za-z]:([\\/].*)?)$`)
	// loopbackShare is "\\localhost\C$\..." and the like: this machine's
	// own drives, reached as if over the network.
	loopbackShare = regexp.MustCompile(`(?i)^[\\/]{2}(localhost|127\.0\.0\.1|\[?::1\]?|[^\\/]*\$)[\\/]|^[\\/]{2}[^\\/]+[\\/][^\\/]*\$([\\/]|$)`)
)

// errDevicePath refuses Windows paths that name a file another way than
// its drive path, which the protected and project folders are matched
// against.
var errDevicePath = errors.New(`paths like \\?\..., \\.\... and \\localhost\C$\... aren't supported; use the drive path, such as C:\...`)

// canonicalWindowsPath turns "\\?\C:\x" into "C:\x" and refuses the other
// forms that would reach a local file under a name the permission rules
// don't recognize.
func canonicalWindowsPath(path string) (string, error) {
	if m := verbatimDrive.FindStringSubmatch(path); m != nil {
		return m[1], nil
	}
	if strings.HasPrefix(path, `\\?\`) || strings.HasPrefix(path, `\\.\`) || strings.HasPrefix(path, `//?/`) ||
		strings.HasPrefix(path, `//./`) || loopbackShare.MatchString(path) {
		return "", errDevicePath
	}
	return path, nil
}
