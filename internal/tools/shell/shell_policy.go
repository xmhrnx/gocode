package shelltools

import (
	"encoding/json"
	"strings"

	"gocode/internal/tools"
)

// ReadOnlyCall reports whether a call only reads: a reading tool, or a
// command that doesn't look like it changes files.
func ReadOnlyCall(tool tools.Tool, raw json.RawMessage) bool {
	if tool.Access() == tools.AccessRead {
		return true
	}
	if _, ok := tool.(Bash); ok {
		var args bashArgs
		tools.SummaryArgs(raw, &args)
		return ReadOnlyCommand(args.Command)
	}
	return false
}

// writeCommands change files in the current directory tree.
var writeCommands = map[string]bool{
	"rm": true, "rmdir": true, "del": true, "erase": true, "rd": true,
	"mv": true, "move": true, "ren": true, "rename": true, "cp": true,
	"copy": true, "xcopy": true, "robocopy": true,
	"remove-item": true, "move-item": true, "copy-item": true,
	"rename-item": true, "new-item": true, "set-content": true,
	"add-content": true, "clear-content": true, "out-file": true,
	"chmod": true, "chown": true, "chgrp": true, "ln": true, "mklink": true,
	"tee": true, "truncate": true, "dd": true, "mkdir": true, "md": true,
	"touch": true, "install": true, "doas": true, "runas": true,
	"shred": true, "unlink": true, "format": true, "diskpart": true,
	"setx": true, "takeown": true,
}

// packageManagerWriteSubcommands are subcommands that change installed
// files, the project tree or the lockfile.
var packageManagerWriteSubcommands = map[string]bool{
	"install": true, "i": true, "add": true, "remove": true, "rm": true,
	"uninstall": true, "un": true, "update": true, "upgrade": true,
	"sync": true, "ci": true, "get": true, "tidy": true, "vendor": true,
}

var packageManagers = map[string]bool{
	"apt": true, "apt-get": true, "yum": true, "dnf": true, "apk": true,
	"brew": true, "choco": true, "winget": true, "pacman": true, "zypper": true,
	"npm": true, "pnpm": true, "yarn": true, "bun": true, "pip": true,
	"pip3": true, "poetry": true, "uv": true, "cargo": true, "go": true,
	"dotnet": true, "gem": true, "composer": true, "conda": true, "mamba": true,
}

// Modifies reports whether a command looks like it changes files. It
// inspects the command word of each shell segment and redirections, not
// every occurrence of a word, so `grep install file` and a command that
// names /usr/bin on PATH are not mistaken for writes.
func Modifies(command string) bool {
	for _, target := range redirectTargets(command) {
		if !ignoredWriteTarget(strings.Trim(target, `"'`)) {
			return true
		}
	}
	for _, segment := range shellSegments(command) {
		words := skipCommandPrefixes(shellWords(segment))
		if len(words) == 0 {
			continue
		}
		name := commandName(words[0])
		args := words[1:]
		switch {
		case writeCommands[name]:
			return true
		case name == "xargs":
			if Modifies(strings.Join(args, " ")) {
				return true
			}
		case name == "sed" && sedWriteTargets(args) != nil:
			return true
		case name == "find" && findWriteTargets(args) != nil:
			return true
		case name == "reg" && len(args) > 0 && isWriteSubcommand(args[0], "add", "delete", "import", "copy", "restore", "load"):
			return true
		case name == "attrib" && attribChanges(args):
			return true
		case name == "icacls" && icaclsChanges(args):
			return true
		case packageManagers[name] && len(args) > 0 && packageManagerWriteSubcommands[strings.ToLower(args[0])]:
			return true
		}
	}
	return false
}

func isWriteSubcommand(value string, values ...string) bool {
	value = strings.ToLower(strings.TrimSuffix(value, ".exe"))
	for _, candidate := range values {
		if value == candidate {
			return true
		}
	}
	return false
}

func attribChanges(args []string) bool {
	for _, arg := range args {
		if len(arg) >= 2 && (arg[0] == '+' || arg[0] == '-') && strings.ContainsAny(arg[1:], "rahsRAHS") {
			return true
		}
	}
	return false
}

func icaclsChanges(args []string) bool {
	for _, arg := range args {
		lower := strings.ToLower(arg)
		for _, flag := range []string{"/grant", "/deny", "/remove", "/reset", "/setowner"} {
			if strings.HasPrefix(lower, flag) {
				return true
			}
		}
	}
	return false
}
