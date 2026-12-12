package settingsview

import (
	"sort"
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/input"
	"github.com/xmhrnx/giode/v2/ui/components/segmented"

	"gocode/internal/catalog"
	"gocode/internal/providers"
	"gocode/internal/secrets"
	"gocode/ui/core"
)

// providersPage lists the providers of one kind at a time (labs, hosts,
// local servers, custom ones with the form that adds them), or every
// provider matching a search.
type providersPage struct {
	services *core.Services
	rows     map[string]*providerRow
	hasKey   map[string]bool
	testing  map[string]bool
	custom   *customProviderForm
	segment  *segmented.Control
	search   *input.Input
}

// providerSegment is one tab of the page: a category of providers.
type providerSegment struct {
	label, title, category string
}

// segments are the page's tabs, in order.
var segments = []providerSegment{
	{"Labs", "Model labs", providers.CategoryCloud},
	{"Hosts", "Routers and hosts", providers.CategoryRouter},
	{"Local", "On this computer", providers.CategoryLocal},
	{"Custom", "Custom", "custom"},
}

func newProvidersPage(s *core.Services) *providersPage {
	p := &providersPage{services: s, rows: map[string]*providerRow{},
		hasKey: map[string]bool{}, testing: map[string]bool{}}
	p.custom = newCustomProviderForm(p)
	labels := make([]string, len(segments))
	for i, seg := range segments {
		labels[i] = seg.label
	}
	p.segment = giode.Input.Segmented(labels...)
	p.search = giode.Input.Text("Search providers…", fieldStyle(-1))
	p.loadKeyStatus()
	return p
}

// loadKeyStatus checks which providers have a stored key, off the UI
// goroutine since the keyring may block.
func (p *providersPage) loadKeyStatus() {
	defs := catalog.Providers(p.services.Settings)
	keys, app := p.services.Keys, p.services.App
	go func() {
		found := map[string]bool{}
		for _, def := range defs {
			_, err := keys.Get(secrets.ProviderKeyName(def.ID))
			found[def.ID] = err == nil
		}
		app.Post(func() { p.hasKey = found })
	}()
}

func (p *providersPage) find(id string) (providers.Definition, bool) {
	return catalog.Find(p.services.Settings, id)
}

// segmentRows returns the rows of category's providers that match
// query: the ones in use first, then the rest by name.
func (p *providersPage) segmentRows(defs []providers.Definition, category, query string) []giode.Element {
	var matched []providers.Definition
	for _, def := range defs {
		if def.Category == category && (query == "" || matchesProvider(def, query)) {
			matched = append(matched, def)
		}
	}
	sort.SliceStable(matched, func(i, j int) bool {
		a, b := p.inUse(matched[i].ID), p.inUse(matched[j].ID)
		if a != b {
			return a
		}
		return strings.ToLower(matched[i].Name) < strings.ToLower(matched[j].Name)
	})
	rows := make([]giode.Element, len(matched))
	for i, def := range matched {
		rows[i] = p.row(def)
	}
	return rows
}

// inUse reports whether a provider is switched on or has a key.
func (p *providersPage) inUse(id string) bool {
	ps, ok := p.services.Settings.Provider(id)
	return p.hasKey[id] || (ok && ps.Enabled)
}

func matchesProvider(def providers.Definition, query string) bool {
	return strings.Contains(strings.ToLower(def.Name), query) || strings.Contains(strings.ToLower(def.ID), query) ||
		strings.Contains(strings.ToLower(def.BaseURL), query)
}

// row returns the provider's row, creating it on first use.
func (p *providersPage) row(def providers.Definition) *providerRow {
	row, ok := p.rows[def.ID]
	if !ok {
		row = newProviderRow(p, def)
		p.rows[def.ID] = row
	}
	return row
}
