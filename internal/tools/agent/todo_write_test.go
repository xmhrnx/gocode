package agenttools

import (
	"strings"
	"testing"

	"gocode/internal/tools"
)

func TestTodoWrite(t *testing.T) {
	var received []tools.Todo
	env := tools.Env{Todos: func(todos []tools.Todo) { received = todos }}
	todos := []tools.Todo{{"Write code", "completed"}, {"Test it", "in_progress"}, {"Ship", "pending"}}
	res := runTool(t, TodoWrite{}, env, todoWriteArgs{Todos: todos})
	want := "Todo list updated.\n[x] Write code\n[>] Test it\n[ ] Ship"
	if res.IsError || res.Output != want {
		t.Errorf("got %q", res.Output)
	}
	if len(received) != 3 || received[1].Status != "in_progress" {
		t.Errorf("Env.Todos got %+v", received)
	}
}

func TestTodoWriteValidates(t *testing.T) {
	tests := []struct {
		todos []tools.Todo
		want  string
	}{
		{[]tools.Todo{{"a", "done"}}, "status \"done\""},
		{[]tools.Todo{{" ", "pending"}}, "empty content"},
		{[]tools.Todo{{"a", "in_progress"}, {"b", "in_progress"}}, "exactly one"},
	}
	for _, tt := range tests {
		res := runTool(t, TodoWrite{}, tools.Env{}, todoWriteArgs{Todos: tt.todos})
		if !res.IsError || !strings.Contains(res.Output, tt.want) {
			t.Errorf("todos %+v: got %q", tt.todos, res.Output)
		}
	}
}
