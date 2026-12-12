package settingsview

import (
	"github.com/xmhrnx/giode/v2"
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

func newSkillRow(p *skillsPage, skill skills.Skill) *skillRow {
	s := p.services
	r := &skillRow{skill: skill}
	r.enabled = giode.Input.Switch("")
	r.enabled.SetChecked(!contains(s.Settings.Skills.Disabled, skill.Name))
	r.enabled.OnChange(func(on bool) {
		disabled := remove(s.Settings.Skills.Disabled, skill.Name)
		if !on {
			disabled = append(disabled, skill.Name)
		}
		s.Settings.Skills.Disabled = disabled
		s.SettingsChanged()
	})
	r.remove = components.NewIconButton("trash-2", "Remove skill", func() {
		if err := skills.Remove(s.SkillsDir, skill.Name); err != nil {
			s.Error("Couldn't remove the skill: " + err.Error())
		}
		p.refresh()
	}).SetSize(14)
	return r
}
