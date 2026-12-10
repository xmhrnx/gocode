package chat

import (
	"context"

	"gocode/internal/catalog"
	"gocode/internal/llm"
	"gocode/internal/plugins"
	"gocode/internal/providers"
)

// modelClient returns a function that connects to def's API through the
// plugins that are on, starting their services first. The function
// blocks, so call it off the UI goroutine.
func (c *ChatTab) modelClient(def providers.Definition) func(context.Context) (llm.Client, error) {
	active := plugins.Active(c.services.Settings.Plugins)
	keys, httpClient, manager := c.services.Keys, c.services.HTTP, c.services.Plugins
	routed := plugins.RouteProvider(def, active)
	meter := c.costMeter(routed, c.model.Model, false)
	return func(ctx context.Context) (llm.Client, error) {
		if manager != nil {
			if err := manager.Ensure(ctx, active); err != nil {
				return nil, err
			}
		}
		client, err := catalog.NewClient(routed, keys, httpClient)
		if err != nil {
			return nil, err
		}
		return meter(client), nil
	}
}
