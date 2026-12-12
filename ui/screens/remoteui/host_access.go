package remoteui

import (
	"context"

	"gocode/internal/remote/host"
)

// HostAccess is this computer's own remote access, for pairing a device
// that will control it from the Remote page. Phones don't have it.
type HostAccess interface {
	// Enable turns remote access on, if it is off.
	Enable()
	// Pair shows a code for another device and reports how pairing ends.
	Pair(ctx context.Context) (code string, result <-chan host.PairResult, err error)
	// CancelPairing stops a pairing in progress.
	CancelPairing()
}
