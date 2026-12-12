package shelltools

import (
	"path/filepath"
	"strings"
)

var readOnlyCommands = map[string]bool{
	"ls": true, "dir": true, "cat": true, "head": true, "tail": true,
	"less": true, "more": true, "grep": true, "egrep": true, "fgrep": true,
	"rg": true, "ag": true, "wc": true, "sort": true, "uniq": true,
	"cut": true, "tr": true, "diff": true, "cmp": true, "file": true,
	"stat": true, "pwd": true, "true": true, ":": true, "echo": true,
	"printf": true, "cd": true, "which": true, "where": true, "whereis": true,
	"type": true, "get-location": true, "get-childitem": true,
	"test-path": true, "xxd": true, "hexdump": true, "od": true,
}

var gitReadSubcommands = map[string]bool{
	"status": true, "diff": true, "log": true, "show": true,
	"rev-parse": true, "ls-files": true, "grep": true, "blame": true,
	"describe": true,
}

var goReadSubcommands = map[string]bool{
	"version": true, "env": true, "list": true, "doc": true, "help": true,
}

// ReadOnlyCommand reports whether every segment of a shell command only
// reads. It is deliberately narrower than "doesn't modify": running a test
// suite is not a read, and should follow the execute policy.
func ReadOnlyCommand(command string) bool {
	if Modifies(command) {
		return false
	}
	for _, segment := range shellSegments(command) {
		words := skipCommandPrefixes(shellWords(segment))
		if len(words) == 0 {
			continue
		}
		name := commandName(words[0])
		args := words[1:]
		switch name {
		case "export":
			if !allAssignments(args) {
				return false
			}
			continue
		case "go":
			if len(args) == 0 || !goReadSubcommands[strings.ToLower(args[0])] {
				return false
			}
			if strings.EqualFold(args[0], "env") {
				for _, arg := range args[1:] {
					if arg == "-w" || arg == "-u" {
						return false
					}
				}
			}
			continue
		case "git":
			if len(args) == 0 || !gitReadSubcommands[strings.ToLower(args[0])] {
				return false
			}
			continue
		case "sed":
			if sedWriteTargets(args) != nil {
				return false
			}
			continue
		case "find":
			if findWriteTargets(args) != nil {
				return false
			}
			continue
		case "curl", "wget":
			return false
		}
		if !readOnlyCommands[name] {
			return false
		}
	}
	return true
}

func commandName(word string) string {
	return strings.TrimSuffix(strings.ToLower(filepath.Base(word)), ".exe")
}

func allAssignments(args []string) bool {
	for _, arg := range args {
		if strings.HasPrefix(arg, "-") {
			continue
		}
		if !strings.Contains(arg, "=") {
			return false
		}
	}
	return true
}

// WritePather is implemented by tools whose calls name the paths they may
// write, as opposed to every path a shell command mentions. A read command
