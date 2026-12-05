//go:build !android && !ios && (!windows || !giode_gio2)

package main

import "github.com/xmhrnx/giode"

// clearUnderlay is needed only on Windows, and only with giode's patched
// Gio, without which an underlay stops the app from starting.
func clearUnderlay() func(giode.GPUTarget) { return nil }
