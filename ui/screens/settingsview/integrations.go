package settingsview

import (
	"gocode/internal/integrations"
	"gocode/ui/core"
)

func integrationEntries(s *core.Services) []entry {
	return []entry{{
		title: "Your Giode apps",
		description: "Apps the agent can open and use when a task needs them: it drives their windows as you would, and uses the tools they add. " +
			"It asks first, like for commands. GoCode finds the ones installed; switch one off to keep the agent out of it.",
		keywords: "integrations apps giode mcp godownload design orchard gopdf anyfile goencode sonora crucible goplay serverus middleman easysend",
		wide:     true,
		control:  newIntegrationsList(s),
	}}
}

// integrationsList shows each app: what it is, whether it's installed,
// and a switch.
type integrationsList struct {
	services *core.Services
	rows     []*integrationRow
}

func newIntegrationsList(s *core.Services) *integrationsList {
	l := &integrationsList{services: s}
	for _, app := range integrations.Catalog {
		l.rows = append(l.rows, newIntegrationRow(s, app))
	}
	return l
}
