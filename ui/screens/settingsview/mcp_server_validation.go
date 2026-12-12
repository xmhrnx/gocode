package settingsview

import "gocode/internal/settings"

func validateServer(existing []settings.MCPServer, server settings.MCPServer) string {
	switch {
	case server.Name == "":
		return "Give the server a name."
	case server.Command == "" && server.URL == "":
		return "Enter the command that starts the server, or its URL."
	}
	for _, other := range existing {
		if other.Name == server.Name {
			return "A server named " + server.Name + " already exists."
		}
	}
	return ""
}
