package prompts

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gocode/internal/llm"
)

func TestLoadAndExpandPromptTemplate(t *testing.T) {
	dir := t.TempDir()
	promptsDir := filepath.Join(dir, ".gocode", "prompts")
	if err := os.MkdirAll(promptsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(promptsDir, "review.md"), []byte("# Review\nReview $ARGUMENTS carefully.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	templates := LoadTemplates(dir)
	got, ok := ExpandTemplate("/review the parser", templates)
	if !ok || !strings.Contains(got, "Review the parser carefully.") {
		t.Fatalf("expand: %q %v", got, ok)
	}
	got, ok = ExpandTemplate("/review", templates)
	if !ok || strings.Contains(got, "$ARGUMENTS") {
		t.Fatalf("empty args: %q %v", got, ok)
	}
	if _, ok := ExpandTemplate("/unknown", templates); ok {
		t.Fatal("unknown slash command expanded")
	}
	frontmatter := filepath.Join(promptsDir, "fix.md")
	if err := os.WriteFile(frontmatter, []byte("---\ndescription: Fix a bug\n---\nFix $ARGUMENTS.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	templates = LoadTemplates(dir)
	for _, template := range templates {
		if template.Name == "fix" {
			if template.Description != "Fix a bug" || template.Body != "Fix $ARGUMENTS.\n" {
				t.Fatalf("frontmatter: %+v", template)
			}
			break
		}
	}
}

func TestExpandMessageOnlyForOneTextPart(t *testing.T) {
	dir := t.TempDir()
	promptsDir := filepath.Join(dir, ".gocode", "prompts")
	if err := os.MkdirAll(promptsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(promptsDir, "plan.md"), []byte("# Plan\nMake a plan for $ARGUMENTS.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	msg := llm.Message{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart("/plan the API")}}
	got := ExpandMessage(dir, msg)
	if got.Text() != "# Plan\nMake a plan for the API.\n" {
		t.Fatalf("expanded message: %q", got.Text())
	}
	withImage := llm.Message{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart("/plan the API"), llm.ImagePart("image/png", []byte("x"))}}
	if got := ExpandMessage(dir, withImage); got.Text() != "/plan the API" {
		t.Fatalf("message with an attachment was expanded: %q", got.Text())
	}
}
