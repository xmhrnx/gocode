package shelltools

import ()

import "strings"

func segmentWriteTargets(segment string) []string {
	words := shellWords(strings.TrimSpace(segment))
	words = skipCommandPrefixes(words)
	if len(words) == 0 {
		return nil
	}
	name := commandName(words[0])
	args := words[1:]
	switch {
	case name == "xargs":
		return segmentWriteTargets(strings.Join(args, " "))
	case name == "cp", name == "mv", name == "ln", name == "install":
		return lastNonFlag(args)
	case name == "rm", name == "rmdir", name == "touch", name == "truncate", name == "shred", name == "unlink":
		return nonFlag(args)
	case name == "mkdir":
		return nonFlag(args)
	case name == "chmod", name == "chown", name == "chgrp":
		return afterFirstNonFlag(args)
	case name == "tee":
		return nonFlag(args)
	case name == "sed":
		return sedWriteTargets(args)
	case name == "dd":
		return ddWriteTargets(args)
	case name == "find":
		return findWriteTargets(args)
	case name == "curl":
		return outputFlagTargets(args, "-o", "--output")
	case name == "wget":
		return outputFlagTargets(args, "-O", "--output-document")
	case name == "go", name == "gcc", name == "g++", name == "clang", name == "clang++", name == "cc", name == "c++", name == "rustc", name == "zig":
		return outputFlagTargets(args, "-o")
	}
	return nil
}

func skipCommandPrefixes(words []string) []string {
	for len(words) > 0 {
		name := strings.ToLower(words[0])
		switch {
		case strings.Contains(words[0], "=") && !strings.HasPrefix(words[0], "="):
			words = words[1:] // FOO=bar
		case name == "sudo" || name == "doas" || name == "command" || name == "builtin" || name == "nohup" || name == "time":
			words = words[1:]
		case name == "env":
			words = words[1:]
			for len(words) > 0 && (strings.Contains(words[0], "=") || strings.HasPrefix(words[0], "-")) {
				words = words[1:]
			}
		default:
			return words
		}
	}
	return words
}

func nonFlag(args []string) []string {
	var out []string
	flagsDone := false
	for _, arg := range args {
		if !flagsDone && arg == "--" {
			flagsDone = true
			continue
		}
		if !flagsDone && strings.HasPrefix(arg, "-") && arg != "-" {
			continue
		}
		out = append(out, arg)
	}
	return out
}

func afterFirstNonFlag(args []string) []string {
	rest := nonFlag(args)
	if len(rest) <= 1 {
		return nil
	}
	return rest[1:]
}

func lastNonFlag(args []string) []string {
	rest := nonFlag(args)
	if len(rest) == 0 {
		return nil
	}
	if len(rest) == 1 {
		return rest
	}
	return rest[len(rest)-1:]
}

func sedWriteTargets(args []string) []string {
	inPlace := false
	for _, arg := range args {
		if arg == "-i" || strings.HasPrefix(arg, "-i") || arg == "--in-place" || strings.HasPrefix(arg, "--in-place=") {
			inPlace = true
			break
		}
	}
	if !inPlace {
		return nil
	}
	rest := nonFlag(args)
	if len(rest) <= 1 {
		return nil
	}
	return rest[1:] // the first non-flag argument is the script
}

func ddWriteTargets(args []string) []string {
	var out []string
	for _, arg := range args {
		if strings.HasPrefix(arg, "of=") {
			out = append(out, strings.TrimPrefix(arg, "of="))
		}
	}
	return out
}

func findWriteTargets(args []string) []string {
	for i, arg := range args {
		switch arg {
		case "-delete", "-exec", "-execdir", "-ok", "-okdir":
			return nonFlag(args[:i])
		}
	}
	return nil
}

func outputFlagTargets(args []string, flags ...string) []string {
	var out []string
	for i := 0; i < len(args); i++ {
		for _, flag := range flags {
			if args[i] == flag && i+1 < len(args) {
				out = append(out, args[i+1])
				i++
				break
			}
			if strings.HasPrefix(args[i], flag+"=") {
				out = append(out, strings.TrimPrefix(args[i], flag+"="))
				break
			}
		}
	}
	return out
}

// redirectTargets returns the file of every output redirection. The
// optional descriptor and the shell operators are not part of the target.
func redirectTargets(command string) []string {
	var out []string
	var quote rune
	escaped := false
	for i := 0; i < len(command); i++ {
		r := rune(command[i])
		if escaped {
			escaped = false
			continue
		}
		if r == '\\' && quote != '\'' {
			escaped = true
			continue
		}
		if quote != 0 {
			if r == quote {
				quote = 0
			}
			continue
		}
		if r == '\'' || r == '"' || r == '`' {
			quote = r
			continue
		}
		if r != '>' {
			continue
		}
		start := i + 1
		if start < len(command) && command[start] == '>' {
			start++
		}
		if start < len(command) && command[start] == '|' {
			start++
		}
		for start < len(command) && (command[start] == ' ' || command[start] == '\t') {
			start++
		}
		if start >= len(command) {
			break
		}
		if command[start] == '&' {
			continue // >&2 duplicates a descriptor, not a file
		}
		end := start
		var targetQuote byte
		for end < len(command) {
			c := command[end]
			if targetQuote != 0 {
				if c == targetQuote {
					targetQuote = 0
				}
				end++
				continue
			}
			if c == '\'' || c == '"' {
				targetQuote = c
				end++
				continue
			}
			if c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == ';' || c == '&' || c == '|' || c == ')' || c == '(' {
				break
			}
			end++
		}
		target := command[start:end]
		if target != "" {
			out = append(out, target)
		}
		i = end - 1
	}
	return out
}
