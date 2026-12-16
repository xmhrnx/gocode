//go:build (!linux && !windows && !darwin) || android || ios || (darwin && !cgo)

package computer

import "github.com/xmhrnx/giode/v2"

func supported() bool { return false }

func openInput(*giode.App) (inputDevice, error) { return nil, giode.ErrNotSupported }
