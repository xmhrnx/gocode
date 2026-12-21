package chat

import (
	"fmt"

	"gocode/internal/llm"
	"gocode/internal/providers"
)

// Keep the requested model fixed even when the user switches the selection.
// Only the UI goroutine mutates spend.
func (c *ChatTab) costMeter(def providers.Definition, model string, saveImmediately bool) func(llm.Client) llm.Client {
	models := c.services.Models
	rates := func() *llm.TokenRates { return models.Rates(def, model) }
	app := c.services.App
	priorUnpriced := c.session.Spend == (llm.Spend{}) && c.session.Usage != (llm.Usage{})
	return func(client llm.Client) llm.Client {
		return llm.MeterWithRates(client, rates, func(call llm.Spend) {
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
