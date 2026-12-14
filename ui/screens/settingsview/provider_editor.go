package settingsview

import (
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/input"

	"gocode/internal/providers"
)

// providerEditor edits one provider: its key, address and extra models,
// and tests the connection by listing models.
type providerEditor struct {
	page    *providersPage
	id      string
	key     *input.Input
	baseURL *input.Input
	models  *input.Input
	saveKey *giode.ButtonElement
	test    *giode.ButtonElement
	getKey  *giode.ButtonElement
	remove  *giode.ButtonElement
}

func (e *providerEditor) storeKey() {
	value := strings.TrimSpace(e.key.Text())
	if value == "" {
		return
	}
	e.key.SetText("")
	e.page.saveKey(e.id, value)
}

func keyPlaceholder(def providers.Definition) string {
	if def.KeyOptional {
		return "Optional for this server"
	}
	return "Paste your " + def.Name + " API key"
}
