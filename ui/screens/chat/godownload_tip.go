package chat

import (
	"github.com/xmhrnx/giode/v2"

	"gocode/ui/components"
)

// goDownloadTip suggests GoDownload, once, under a download the agent
// made while it isn't installed.
type goDownloadTip struct {
	tab   *ChatTab
	get   *giode.PressableElement
	close *components.IconButton
	// installed is whether GoDownload was found when the row was made.
	installed bool
}

// shows reports whether the tip belongs under this row.
func (t *goDownloadTip) shows() bool {
	return !t.installed && !t.tab.services.Settings.Integrations.HideGoDownloadTip
}
