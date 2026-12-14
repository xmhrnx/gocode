package settingsview

import ()

func (t *Tab) shows(e entry, query string) bool {
	if query != "" {
		return e.matches(query)
	}
	return e.category == t.active
}
