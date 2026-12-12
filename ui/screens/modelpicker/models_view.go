package modelpicker

import "github.com/xmhrnx/giode/v2"

// modelRow is a choosable model; detail (the provider, for recent models)
// shows on the right.
func (p *Picker) modelRow(key, ref, model, detail string) giode.Element {
	return p.modelRows.Get(key, func() *giode.PressableElement {
		return giode.Pressable(func(s giode.PressState) giode.Element {
			return modelRowContent(model, detail, s, ref == p.current())
		}).Label(model).OnClick(func(giode.ClickEvent) { p.choose(ref) })
	})
}

func emptyModelsText(query string, loading bool) string {
	switch {
	case loading:
		return "Loading models…"
	case query != "":
		return "No models match “" + query + "”."
	}
	return "This provider lists no models. Add model IDs in Settings → Providers."
}
