package settingsview

import (
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/dropdown"
	"github.com/xmhrnx/giode/v2/ui/components/input"

	"gocode/internal/providers"
	"gocode/internal/settings"
)

// customProviderForm adds a provider at any address speaking one of the
// supported APIs: a company gateway, a proxy, a server on the network.
type customProviderForm struct {
	page               *providersPage
	open               bool
	name, baseURL, key *input.Input
	models             *input.Input
	style              *dropdown.Select
	show, add, cancel  *giode.ButtonElement
}

var customStyles = []struct {
	style providers.Style
	label string
}{
	{providers.StyleOpenAI, "OpenAI-compatible"},
	{providers.StyleAnthropic, "Anthropic Messages"},
	{providers.StyleGemini, "Google Gemini"},
}

func (f *customProviderForm) submit() {
	name, baseURL := strings.TrimSpace(f.name.Text()), strings.TrimSpace(f.baseURL.Text())
	if name == "" || baseURL == "" {
		f.page.services.Error("A custom provider needs a name and a base URL.")
		return
	}
	f.page.addCustom(settings.ProviderSettings{
		Name: name, BaseURL: baseURL, Style: string(customStyles[f.style.Selected()].style),
		ExtraModels: parseModelList(f.models.Text()),
	}, strings.TrimSpace(f.key.Text()))
	for _, field := range []*input.Input{f.name, f.baseURL, f.key, f.models} {
		field.SetText("")
	}
	f.open = false
}
