package app

import (
	"context"
	"errors"

	"gocode/internal/remote/host"
	"gocode/ui/core"
)

// hostAccess is this computer's remote access, for the Remote page.
type hostAccess struct{ services *core.Services }

// Enable turns remote access on; listening starts as the settings change.
func (h hostAccess) Enable() {
	if !h.services.Settings.Phone.Enabled {
		h.services.Settings.Phone.Enabled = true
		h.services.SettingsChanged()
	}
}

// Pair shows a code for a device that will control this computer.
func (h hostAccess) Pair(ctx context.Context) (string, <-chan host.PairResult, error) {
	if h.services.Phone == nil {
		return "", nil, errors.New("remote access couldn't start on this computer")
	}
	return h.services.Phone.Pair(ctx, "")
}

// CancelPairing stops a pairing in progress.
func (h hostAccess) CancelPairing() {
	if h.services.Phone != nil {
		h.services.Phone.CancelPairing()
	}
}
