package remoteui

import "gocode/ui/components"

// backButton goes to the previous screen.
func backButton(a *App) *components.IconButton {
	return components.NewIconButton("chevron-left", "Back", func() { a.router.Back() }).SetSize(20)
}
