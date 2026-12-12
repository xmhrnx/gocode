// Package prompts builds the system prompts sent to the model.
package prompts

import (
	_ "embed"
	"strings"
)

var (
	//go:embed defaults/agent.md
	defaultAgent string
	//go:embed defaults/chat.md
	defaultChat string
	//go:embed defaults/title.md
	defaultTitle string
	//go:embed defaults/compact.md
	defaultCompact string
	//go:embed defaults/subagent.md
	defaultSubagent string
	//go:embed defaults/model_gpt.md
	modelGPT string
	//go:embed defaults/model_anthropic.md
	modelAnthropic string
	//go:embed defaults/model_gemini.md
	modelGemini string
	//go:embed defaults/model_qwen.md
	modelQwen string
)

// DefaultAgent returns the built-in agent prompt.
func DefaultAgent() string { return defaultAgent }

// DefaultAgentFor returns the built-in prompt with the guidance tuned to a
// model family. Models behave best with the prompt style they were trained
// on; one generic prompt underperforms across Claude, GPT, Gemini and the
// Qwen/Kimi/GLM families.
func DefaultAgentFor(model string) string {
	lower := strings.ToLower(model)
	switch {
	case strings.Contains(lower, "gpt") || strings.Contains(lower, "o1") ||
		strings.Contains(lower, "o3") || strings.Contains(lower, "o4") ||
		strings.Contains(lower, "codex"):
		return defaultAgent + "\n\n" + modelGPT
	case strings.Contains(lower, "claude") || strings.Contains(lower, "anthropic"):
		return defaultAgent + "\n\n" + modelAnthropic
	case strings.Contains(lower, "gemini"):
		return defaultAgent + "\n\n" + modelGemini
	case strings.Contains(lower, "qwen") || strings.Contains(lower, "deepseek") ||
		strings.Contains(lower, "kimi") || strings.Contains(lower, "moonshot") ||
		strings.Contains(lower, "glm") || strings.Contains(lower, "z-ai"):
		return defaultAgent + "\n\n" + modelQwen
	}
	return defaultAgent
}

// DefaultChat returns the built-in prompt for chats without tools.
func DefaultChat() string { return defaultChat }

// DefaultTitle returns the built-in prompt that names conversations.
func DefaultTitle() string { return defaultTitle }

// DefaultCompact returns the built-in prompt that summarizes a
// conversation when its context is compacted.
func DefaultCompact() string { return defaultCompact }

// DefaultSubagent returns the section added to a sub-agent's prompt.
func DefaultSubagent() string { return defaultSubagent }

// Or returns custom unless it is blank, in which case it returns fallback.
func Or(custom, fallback string) string {
	if strings.TrimSpace(custom) == "" {
		return fallback
	}
	return custom
}
