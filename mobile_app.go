//go:build android || ios

package main

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/securestore"
	_ "github.com/xmhrnx/giode/v2/ui/formula" // typesets the math in replies
	"gocode/internal/selfupdate"

	"gocode/assets"
	"gocode/ui/screens/remoteui"
	"gocode/ui/theme"
)

// run starts the phone app: it pairs with desktops and follows and
// steers their agents. The agent itself runs only on desktops.
func run() error {
	tuneMemory()
	securestore.Service = "dev.gocode.app"
	if err := assets.Load(); err != nil {
		return err
	}
	theme.Apply(theme.SystemID)
	theme.SetBaseSize(15, 13)
	app := giode.New(giode.Config{Title: "GoCode", Background: "theme.background", Icon: assets.AppIcon})
	selfupdate.Updates.SetEnabled(true)
	defer selfupdate.Updates.Stop()
	return app.Run(remoteui.New(app, nil).View)
}
