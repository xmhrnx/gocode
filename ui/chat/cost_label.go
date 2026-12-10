package chat

import (
	"fmt"

	"github.com/xmhrnx/giode/v2"

	"gocode/internal/llm"
	"gocode/internal/providers"
	"gocode/ui/theme"
)

// costMeter snapshots the requested model's rates so changing the selection
// cannot reprice calls already in flight. Only the UI goroutine mutates spend.
func (c *ChatTab) costMeter(def providers.Definition, model string, saveImmediately bool) func(llm.Client) llm.Client {
	rates := c.services.Models.Rates(def, model)
	app := c.services.App
	priorUnpriced := c.session.Spend == (llm.Spend{}) && c.session.Usage != (llm.Usage{})
	return func(client llm.Client) llm.Client {
		return llm.Meter(client, rates, func(call llm.Spend) {
			app.Post(func() {
				if priorUnpriced && c.session.Spend == (llm.Spend{}) {
					c.session.Spend.Unknown++
				}
				c.session.Spend.Add(call)
				if saveImmediately {
					c.save()
				}
				c.changed()
			})
		})
	}
}

func (c *ChatTab) costText() string {
	if !c.services.Settings.Chat.ShowTokenUsage {
		return ""
	}
	spend := c.session.Spend
	if spend.Reported == 0 && spend.Estimated == 0 && spend.Unknown == 0 {
		if c.session.Usage == (llm.Usage{}) {
			return ""
		}
		return "Cost unavailable"
	}
	return formatSpend(spend)
}

func formatSpend(spend llm.Spend) string {
	if spend.Reported+spend.Estimated == 0 {
		return "Cost unavailable"
	}
	amount := fmt.Sprintf("$%.2f", spend.USD)
	if spend.USD > 0 && spend.USD < 0.01 {
		amount = fmt.Sprintf("$%.4f", spend.USD)
		if spend.USD < 0.00005 {
			amount = "<$0.0001"
		}
	}
	if spend.Estimated > 0 {
		amount = "Est. " + amount
	}
	if spend.Unknown > 0 {
		amount += "+"
	}
	return amount
}

func costLabel(c *ChatTab) giode.Element {
	text := c.costText()
	if text == "" {
		return giode.Box(giode.Styles{})
	}
	return giode.Box(giode.Styles{Padding: giode.Inset{Left: 8}},
		giode.Text(text, giode.Styles{Color: theme.Muted, FontSize: theme.Sizes.Tiny}))
}
