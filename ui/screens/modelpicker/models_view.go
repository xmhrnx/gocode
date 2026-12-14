package modelpicker

func emptyModelsText(query string, loading bool) string {
	switch {
	case loading:
		return "Loading models…"
	case query != "":
		return "No models match “" + query + "”."
	}
	return "This provider lists no models. Add model IDs in Settings → Providers."
}
