package chat

// rowVersion identifies what a cached row was drawn from.
type rowVersion struct {
	content, settings, local int
}
