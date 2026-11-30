package chat

import (
	"strings"
	"time"

	"gocode/internal/llm"
	"gocode/internal/remote/wire"
)

const (
	// remoteRows is how many of the latest rows a phone gets.
	remoteRows = 80
	// remoteText bounds one row's text for a phone.
	remoteText = 20000
)

// RemoteID names the chat for phones: its session's ID.
func (c *ChatTab) RemoteID() string { return c.session.ID }

// RemoteSummary is the chat as the phone's list shows it.
func (c *ChatTab) RemoteSummary() wire.ChatSummary {
	return wire.ChatSummary{ID: c.session.ID, Title: c.Title(), Folder: c.folderLabel(),
		Busy: c.run != nil, Waiting: c.pendingRequest() != nil}
}

// RemoteView is the chat as a phone shows it: the latest rows and the
// run's progress.
func (c *ChatTab) RemoteView() wire.ChatView {
	view := wire.ChatView{ChatSummary: c.RemoteSummary(), Queued: len(c.queue.texts())}
	rows := c.remoteRows()
	if len(rows) > remoteRows {
		view.Earlier = len(rows) - remoteRows
		rows = rows[len(rows)-remoteRows:]
	}
	view.Rows = rows
	if run := c.run; run != nil {
		view.Status = run.status
		if view.Status == "" {
			view.Status = "Working"
		}
		view.Seconds = int(time.Since(run.started) / time.Second)
		view.TokensPerSecond = run.shownTokensPerSecond()
		if ask := run.ask; ask != nil {
			req := ask.request
			detail := req.Preview
			if detail == "" {
				detail = string(req.Call.Arguments)
			}
			view.Permission = &wire.Permission{Tool: req.Call.Name, Summary: req.Summary, Detail: clipText(detail)}
		}
	}
	return view
}

// remoteRows lays the conversation and notices out as rows.
func (c *ChatTab) remoteRows() []wire.Row {
	var rows []wire.Row
	// The transcript's own index is only fresh while the tab is shown.
	results := indexToolResults(c.session.Messages)
	notices := c.notices
	addNotices := func(before int) {
		for len(notices) > 0 && notices[0].after <= before {
			rows = append(rows, wire.Row{Kind: wire.RowNotice, Text: notices[0].text})
			notices = notices[1:]
		}
	}
	for i, msg := range c.session.Messages {
		addNotices(i)
		rows = c.appendRemoteRows(rows, msg, results)
	}
	addNotices(len(c.session.Messages))
	if c.run != nil {
		rows = c.appendRemoteRows(rows, c.run.draftMessage(), results)
	}
	return rows
}

func (c *ChatTab) appendRemoteRows(rows []wire.Row, msg llm.Message, results map[string]*llm.ToolResult) []wire.Row {
	if msg.Role == llm.RoleUser {
		if hasUserContent(msg) {
			rows = append(rows, wire.Row{Kind: wire.RowUser, Text: clipText(userText(msg))})
		}
		return rows
	}
	for _, part := range msg.Parts {
		switch {
		case part.Kind == llm.PartText && strings.TrimSpace(part.Text) != "":
			rows = append(rows, wire.Row{Kind: wire.RowText, Text: clipText(part.Text)})
		case part.Kind == llm.PartReasoning && part.Text != "":
			rows = append(rows, wire.Row{Kind: wire.RowReasoning, Text: clipEnd(part.Text)})
		case part.Kind == llm.PartToolCall && part.ToolCall != nil:
			rows = append(rows, c.remoteToolRow(*part.ToolCall, results))
		case part.Kind == llm.PartMedia && part.Media != nil:
			rows = append(rows, wire.Row{Kind: wire.RowMedia, Text: part.Media.Name})
		case part.Kind == llm.PartProvider && part.Text != "":
			rows = append(rows, wire.Row{Kind: wire.RowNotice, Text: part.Text})
		}
	}
	return rows
}

func (c *ChatTab) remoteToolRow(call llm.ToolCall, results map[string]*llm.ToolResult) wire.Row {
	row := wire.Row{Kind: wire.RowTool, Tool: call.Name, Text: c.toolSummary(call.Name, call.Arguments), State: wire.StateRunning}
	result := results[call.ID]
	if result == nil && c.run != nil {
		if finished, ok := c.run.finished[call.ID]; ok {
			result = &finished
		}
	}
	if p := c.toolProgress(call.ID); p != nil && result == nil {
		fraction := p.Fraction
		row.Progress, row.Detail = &fraction, p.Detail
	}
	if result != nil {
		row.State = wire.StateDone
		if result.IsError {
			row.State = wire.StateFailed
		}
	} else if !c.toolRunning(call.ID) && c.run == nil {
		row.State = wire.StateFailed // never finished: the run stopped
	}
	return row
}

// userText is a user message's text, with attachments by name.
func userText(msg llm.Message) string {
	var parts []string
	for _, part := range msg.Parts {
		switch {
		case part.Kind == llm.PartText:
			parts = append(parts, part.Text)
		case part.Kind == llm.PartDocument && part.Document != nil:
			parts = append(parts, "📎 "+part.Document.Name)
		case part.Kind == llm.PartImage:
			parts = append(parts, "📎 image")
		}
	}
	return strings.Join(parts, "\n")
}

// clipText keeps a phone's copy of a long text to its start.
func clipText(text string) string {
	if len(text) <= remoteText {
		return text
	}
	cut := remoteText
	for cut > 0 && !utf8Start(text[cut]) {
		cut--
	}
	return text[:cut] + "\n…"
}

// clipEnd keeps a phone's copy of a long text to its end, for reasoning,
// whose latest lines matter while it streams.
func clipEnd(text string) string {
	if len(text) <= remoteText {
		return text
	}
	cut := len(text) - remoteText
	for cut < len(text) && !utf8Start(text[cut]) {
		cut++
	}
	return "…" + text[cut:]
}

func utf8Start(b byte) bool { return b&0xC0 != 0x80 }
