package prompts

import (
	"strings"

	"gocode/internal/llm"
)

// ExpandTemplate replaces /name args with the template body, substituting
// $ARGUMENTS. It reports false for a slash command that isn't a template,
// so /help and ordinary text keep their meaning.
func ExpandTemplate(input string, templates []Template) (string, bool) {
	text := strings.TrimSpace(input)
	if !strings.HasPrefix(text, "/") || len(text) < 2 {
		return input, false
	}
	command, args, _ := strings.Cut(text[1:], " ")
	command = strings.ToLower(strings.TrimSpace(command))
	for _, template := range templates {
		if template.Name != command {
			continue
		}
		body := template.Body
		if strings.Contains(body, "$ARGUMENTS") {
			return strings.ReplaceAll(body, "$ARGUMENTS", args), true
		}
		body = strings.TrimRight(body, "\n")
		if strings.TrimSpace(args) != "" {
			body += "\n\n" + strings.TrimSpace(args)
		}
		return body, true
	}
	return input, false
}

// ExpandMessage expands a message that is exactly one text part beginning
// with a prompt-template command. Other messages are returned unchanged.
func ExpandMessage(workDir string, msg llm.Message) llm.Message {
	if len(msg.Parts) != 1 || msg.Parts[0].Kind != llm.PartText {
		return msg
	}
	expanded, ok := ExpandTemplate(msg.Parts[0].Text, LoadTemplates(workDir))
	if !ok {
		return msg
	}
	msg.Parts = []llm.Part{llm.TextPart(expanded)}
	return msg
}
