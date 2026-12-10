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
	tab     *ChatTab
	folder  *components.PillButton
	open    *components.IconButton
	share   *shareMenu
	compact *components.IconButton
}

func newHeader(tab *ChatTab) *header {
	h := &header{tab: tab}
	h.folder = components.NewPillButton("folder", "Change the project folder", h.pickFolder)
	h.open = components.NewIconButton("folder-open", "Open the folder in the file manager", h.openFolder).SetSize(15)
	h.share = newShareMenu(tab)
	h.compact = components.NewIconButton("layers", "Compact the conversation: summarize it so the model has room again", tab.compactNow).SetSize(15)
	return h
}

func (h *header) Layout(gtx giode.Context) giode.Dimensions {
	h.folder.SetLabel(h.tab.folderLabel())
	return giode.Row(giode.Styles{Width: -1, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap,
		Padding: giode.Inset{Left: 12, Right: 12, Top: 6, Bottom: 2}},
		h.folder,
		h.openButton(),
		giode.Box(giode.Styles{FlexGrow: 1}),
		contextLabel(h.tab),
		h.share,
		usageLabel(h.tab),
		costLabel(h.tab),
		h.compact,
	).Layout(gtx)
}

// openButton is the open-folder button, once the chat has a folder.
func (h *header) openButton() giode.Element {
	if h.tab.session.WorkDir == "" {
		return giode.Box(giode.Styles{})
	}
	return h.open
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
