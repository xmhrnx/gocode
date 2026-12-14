package settingsview

import (
	"github.com/xmhrnx/giode/v2/ui/components/toggle"

	"gocode/internal/skills"
	"gocode/ui/components"
)

// skillRow shows one skill with a switch and, for user skills, a remove
// button.
type skillRow struct {
	skill   skills.Skill
	enabled *toggle.Switch
	remove  *components.IconButton
}
