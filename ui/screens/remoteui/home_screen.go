package remoteui

import (
	"github.com/xmhrnx/giode/v2"
)

// homeScreen lists the paired desktops.
type homeScreen struct {
	app    *App
	pair   *giode.ButtonElement
	allow  *giode.ButtonElement
	rows   map[string]*desktopRow
	scroll giode.Element
}
