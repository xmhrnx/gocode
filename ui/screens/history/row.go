package history

import (
	"fmt"
	"time"

	"github.com/xmhrnx/giode/v2"

	"gocode/internal/session"
	"gocode/ui/components"
)

// row is one past chat: its title, folder and age, with a delete button.
type row struct {
	summary session.Summary
	press   *giode.PressableElement
	remove  *components.IconButton
}


// age describes how long ago t was, coarsely.
func age(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	case d < 7*24*time.Hour:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	}
	return t.Format("Jan 2, 2006")
}
