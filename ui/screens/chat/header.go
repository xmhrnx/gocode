package chat

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/files"
	"github.com/xmhrnx/giode/v2/system/open"

	"gocode/ui/components"
)

// header is the bar above the transcript showing the project folder,
// which the user can change before the chat starts.
type header struct {
	tab        *ChatTab
	folder     *components.PillButton
	open       *components.IconButton
	share      *shareMenu
	compact    *components.IconButton
	desktop    *giode.ButtonElement
	desktopTip giode.Element
}

// openFolder shows the chat's folder in the file manager.
func (h *header) openFolder() {
	services, dir := h.tab.services, h.tab.session.WorkDir
	go func() {
		if err := open.Folder(context.Background(), services.App, dir); err != nil {
			services.Error("Couldn't open the folder: " + err.Error())
		}
	}()
}

func (h *header) pickFolder() {
	services := h.tab.services
	start := h.tab.session.WorkDir
	if start == "" {
		start = h.tab.projectsDir()
	}
	if info, err := os.Stat(start); err != nil || !info.IsDir() {
		start = "" // not made yet: let the system choose
	}
	go func() {
		dir, err := files.PickFolder(context.Background(), services.App, files.FolderOptions{Directory: start})
		if errors.Is(err, giode.ErrCanceled) || dir == "" {
			return
		}
		if err != nil {
			services.Error("Couldn't open the folder picker: " + err.Error())
			return
		}
		services.App.Post(func() {
			h.tab.session.WorkDir, h.tab.openedFolder = dir, true
			h.tab.changed()
		})
	}()
}

// ShortPath shows a path with the home folder as "~".
func ShortPath(path string) string { return shortPath(path) }

// shortPath shows a path with the home folder as "~".
func shortPath(path string) string {
	home, err := os.UserHomeDir()
	if err == nil && strings.HasPrefix(path, home) {
		return "~" + strings.TrimPrefix(path, home)
	}
	return filepath.Clean(path)
}

func (h *header) toggleDesktop() {
	if h.tab.computer.Enabled() {
		h.tab.computer.Disable()
	} else {
		h.tab.computer.Enable()
	}
}
