package history

import "gocode/internal/session"

func emptyText(query string, all []session.Summary) string {
	if len(all) == 0 {
		return "No chats yet. Chats are saved here as you work."
	}
	return "No chats match “" + query + "”."
}
