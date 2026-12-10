package tools

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"gocode/internal/shell"
)

const maxReviewCommandBytes = 16 << 10

// BlockedCommand recognizes common high-impact requests. This catches
// accidental damage. It is not a shell parser or an OS sandbox.
func BlockedCommand(tool Tool, raw json.RawMessage) string {
	if _, ok := tool.(Bash); !ok {
		return ""
	}
	var args bashArgs
	summaryArgs(raw, &args)
	if len(args.Command) > maxReviewCommandBytes {
		return "The command is too long to review. Split it into smaller commands."
	}
	for _, r := range strings.ReplaceAll(args.Command, "\r\n", "\n") {
		if (unicode.IsControl(r) && r != '\n' && r != '\t') || unicode.Is(unicode.Cf, r) {
			return "The command contains invisible control characters and cannot be reviewed."
		}
	}
	// Compare only obvious command segments. The mandatory review applies
	// equally to commands that hide behavior in scripts, arguments or helpers.
	segments := strings.FieldsFunc(args.Command, func(r rune) bool {
		return r == '\n' || r == ';' || r == '|' || r == '&'
	})
	for _, segment := range segments {
		if command := dangerousShell.FindString(strings.TrimSpace(segment)); command != "" {
			return "GoCode blocked a destructive or elevated shell command. Use a targeted non-destructive operation, or ask the user to handle it directly."
		}
	}
	return ""
}

var dangerousShell = regexp.MustCompile(
	`(?i)^(?:[^\s]+[/\\])?(?:sudo|doas|runas|shred|diskpart|mkfs(?:\.[a-z0-9]+)?|shutdown|reboot|poweroff)(?:\.exe)?(?:\s|$)|` +
		`^(?:[^\s]+[/\\])?(?:rm|rmdir|rm\.exe)\s+(?:[^-\s][^\s]*\s+|-[^\s]+\s+)*(?:--recursive(?:\s|$)|-[a-z]*r[a-z]*(?:\s|$))|` +
		`^(?:remove-item|ri|rmdir|rd)\s+.*\s(?:-recurse|/s)(?:\s|$)|^(?:[^\s]+[/\\])?git(?:\.exe)?\s+(?:` +
		`reset\s+.*--hard(?:\s|$)|clean\s+.*(?:--force(?:\s|$)|-[a-z]*f[a-z]*(?:\s|$))|` +
		`push\s+.*(?:--force(?:-with-lease|-if-includes)?(?:[=\s]|$)|-[a-z]*f[a-z]*(?:\s|$))|` +
		`(?:restore|checkout)\s+(?:--\s+)?\.(?:\s|$))|` +
		`^(?:[^\s]+[/\\])?go(?:\.exe)?\s+env\s+(?:[^\s]+\s+)*-(?:w|u)(?:[=\s]|$)`)

func (Bash) HostAction() {}

// BashApprovalArgs omits the model's label, which does not affect execution.
func BashApprovalArgs(raw json.RawMessage) json.RawMessage {
	var args bashArgs
	if decodeArgs(raw, &args) != nil {
		return raw
	}
	args.Description = ""
	if args.WorkDir == "" {
		args.WorkDir = "."
	}
	data, _ := json.Marshal(args)
	return data
}

// Preview shows the exact command, rather than trusting its model-authored
// description as the basis for approval.
func (Bash) Preview(env Env, raw json.RawMessage) (string, error) {
	var args bashArgs
	if err := decodeArgs(raw, &args); err != nil {
		return "", err
	}
	dir, err := commandDir(env, args.WorkDir)
	if err != nil {
		return "", err
	}
	program := env.Shell
	if program == "" {
		program = shell.Default()
	}
	if real := resolveExisting(dir); real != dir {
		dir += " (resolves to " + real + ")"
	}
	if env.ProjectShell != nil {
		program += " (project write sandbox)"
	}
	return fmt.Sprintf("Working directory: %s\nShell: %s\n%s", dir, program, args.Command), nil
}
