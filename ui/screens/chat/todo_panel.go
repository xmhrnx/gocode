package chat

import (
	"gocode/internal/tools"
	"gocode/ui/components"
)

// todoPanel shows the agent's task list above the composer while some of
// it is unfinished. Closing it hides the list until the agent writes a
// new one.
type todoPanel struct {
	tab   *ChatTab
	close *components.IconButton
}

func hasOpenTodos(todos []tools.Todo) bool {
	for _, todo := range todos {
		if todo.Status != "completed" {
			return true
		}
	}
	return false
}
