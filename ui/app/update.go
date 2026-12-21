package app

import (
	"context"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/open"
)

// installUpdate runs only from the explicit Quit and install action. Leave
// the app open if a chat started working or the installer could not open.
func (r *Root) installUpdate() {
	s := r.services
	if r.workspace.AnyBusy() {
		s.Info("Finish or stop active tasks before installing the update.")
		return
	}
	s.Updates.Prepare(func(path string) {
		if r.workspace.AnyBusy() {
			s.Info("Finish or stop active tasks before installing the update.")
			return
		}
		s.Updates.Busy, s.Updates.Status = true, "Opening installer…"
		go func() {
			ctx := context.Background()
			err := open.With(ctx, s.App, path)
			revealed := err != nil && err != giode.ErrCanceled && open.Reveal(ctx, s.App, path) == nil
			s.App.Post(func() {
				s.Updates.Busy, s.Updates.Status = false, ""
				if err == giode.ErrCanceled {
					return
				}
				if revealed {
					s.Info("Couldn’t open the installer automatically. The downloaded file is in your file manager.")
					return
				}
				if err != nil {
					s.Error("Couldn’t open the installer. " + err.Error())
					return
				}
				if !r.workspace.AnyBusy() {
					s.App.Close()
				}
			})
		}()
	})
}
