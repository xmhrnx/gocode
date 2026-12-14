package settingsview

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/checkbox"
	"github.com/xmhrnx/giode/v2/ui/components/input"

	"gocode/internal/catalog"
	"gocode/ui/core"
)

// modelsPage chooses which models the picker offers: a list of the
// enabled providers, and for the open one its models, searchable, each
// with a checkbox.
type modelsPage struct {
	services *core.Services
	// providerID is the provider whose models are shown; "" lists providers.
	providerID string
	search     *input.Input
	back       *giode.ButtonElement
	refresh    *giode.ButtonElement
	providers  map[string]*giode.PressableElement
	boxes      *giode.KeyedCache[string, *checkbox.Checkbox]
}

func (p *modelsPage) open(providerID string) {
	p.providerID = providerID
	p.search.SetText("")
	if providerID != "" {
		p.search.Focus()
	}
}

func (p *modelsPage) refreshOpen() {
	if def, ok := catalog.Find(p.services.Settings, p.providerID); ok {
		p.services.Models.Refresh(def)
	}
}

func modelEntries(s *core.Services) []entry {
	m := &s.Settings.Models
	return []entry{
		{title: "Model for new chats", description: "Used when a chat starts; otherwise the most recent model is used.",
			keywords: "default model new chat", control: newModelChoice(s, &m.Default, "Most recent")},
		{title: "Model for chat titles", description: "A small, fast model is plenty. Empty uses the chat's own model.",
			keywords: "title naming model cheap fast", control: newModelChoice(s, &m.TitleModel, "Same as the chat")},
		{title: "Models in the picker", description: "Open a provider and untick the models you never use, to keep the picker short.",
			keywords: "hide show visible models picker list", wide: true, control: newModelsPage(s)},
	}
}
