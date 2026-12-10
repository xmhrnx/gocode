package agent

import (
	"context"
	"errors"
	"strings"
	"testing"

	"gocode/internal/llm"
)

type imageFixture func(llm.Request, func(llm.Event)) error

func (f imageFixture) Stream(_ context.Context, req llm.Request, emit func(llm.Event)) error {
	return f(req, emit)
}
func (f imageFixture) ListModels(context.Context) ([]llm.ModelInfo, error) { return nil, nil }

func TestProviderImageRejectionRetriesWithSameToolText(t *testing.T) {
	img := &llm.Image{MediaType: "image/jpeg", Data: []byte{1}}
	history := []llm.Message{{Role: llm.RoleUser, Parts: []llm.Part{
		llm.ToolResultPart(llm.ToolResult{CallID: "a", Content: "Count is 1", Image: img}),
	}}}
	var tries int
	client := imageFixture(func(req llm.Request, emit func(llm.Event)) error {
		tries++
		res := req.Messages[0].Parts[0].ToolResult
		if tries == 1 && res.Image == img {
			return &llm.APIError{StatusCode: 400, Message: "image input not supported"}
		}
		if tries != 2 || res.Image != nil || !strings.Contains(res.Content, "Count is 1") {
			return errors.New("text fallback dropped the tool result or retained the image")
		}
		emit(llm.Event{Kind: llm.EventText, Text: "Confirmed"})
		return nil
	})
	if _, err := Run(t.Context(), Config{Client: client}, history, func(Event) {}); err != nil || tries != 2 {
		t.Fatalf("tries=%d, error=%v", tries, err)
	}
	if history[0].Parts[0].ToolResult.Image != img {
		t.Fatal("fallback mutated the saved conversation")
	}
}
