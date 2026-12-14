package settingsview

import (
	"fmt"

	"gocode/internal/providers"
)

func (p *modelsPage) visibleCount(def providers.Definition) string {
	models := p.services.Models.Models(def)
	shown := 0
	for _, model := range models {
		if !p.services.Settings.Models.IsHidden(def.ID + "/" + model.ID) {
			shown++
		}
	}
	return fmt.Sprintf("%d of %d shown", shown, len(models))
}
