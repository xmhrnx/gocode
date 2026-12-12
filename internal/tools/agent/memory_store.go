package agenttools

import (
	"os"
	"path/filepath"
	"strings"
)

func readMemory(abs string) ([]string, error) {
	data, err := os.ReadFile(abs)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var lines []string
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(strings.TrimPrefix(line, "-"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		lines = append(lines, line)
	}
	return lines, nil
}

func writeMemory(abs string, lines []string) error {
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return err
	}
	var b strings.Builder
	b.WriteString(memoryHeader)
	for _, line := range lines {
		b.WriteString("- ")
		b.WriteString(line)
		b.WriteString("\n")
	}
	return os.WriteFile(abs, []byte(b.String()), 0o644)
}

func memorySize(lines []string) int {
	size := len(memoryHeader)
	for _, line := range lines {
		size += len(line) + 3
	}
	return size
}

func oneLine(text string) string {
	return strings.Join(strings.Fields(text), " ")
}
