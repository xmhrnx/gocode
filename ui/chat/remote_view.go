package chat

import (
	"encoding/json"
	"strings"
	"time"

	"gocode/internal/agent"
	"gocode/internal/llm"
	"gocode/internal/remote/wire"
	"gocode/internal/session"
	"gocode/internal/tools"
)

const (
	// remoteRows is how many of the latest rows a device following a
	// chat gets; a full copy (for syncing) gets up to remoteAllRows.
	remoteRows    = 80
	remoteAllRows = 5000
	// remoteText bounds one row's text for a device.
	remoteText = 20000
)

// remoteSource is what a chat's remote view is built from: the saved
// conversation and, for a chat open in a tab, its notices and run.
type remoteSource struct {
	sess    *session.Session
	notices []notice
	run     *activeRun
	queued  int
	open    bool
	summary func(name string, args json.RawMessage) string
}

// RemoteID names the chat for devices: its session's ID.
func (c *ChatTab) RemoteID() string { return c.session.ID }

// RemoteSharing is who the chat is shared with.
func (c *ChatTab) RemoteSharing() *session.Sharing { return c.session.Sharing }

// RemoteSummary is the chat as a device's list shows it.
func (c *ChatTab) RemoteSummary() wire.ChatSummary { return c.remoteSource().summaryOf() }

// RemoteView is the chat as a device shows it: its latest rows, or with
// full every row, and the run's progress.
func (c *ChatTab) RemoteView(full bool) wire.ChatView { return c.remoteSource().view(full) }

func (c *ChatTab) remoteSource() remoteSource {
	return remoteSource{sess: c.session, notices: c.notices, run: c.run, queued: len(c.queue.texts()),
		open: true, summary: c.toolSummary}
}

// SavedSummary and SavedView are a saved chat that isn't open in a tab,
// as a device sees it.
func SavedSummary(sess *session.Session) wire.ChatSummary { return savedSource(sess).summaryOf() }

// SavedView is a saved chat's view; see SavedSummary.
func SavedView(sess *session.Session, full bool) wire.ChatView { return savedSource(sess).view(full) }

func savedSource(sess *session.Session) remoteSource {
	registry := tools.Default()
	return remoteSource{sess: sess, summary: func(name string, args json.RawMessage) string {
		if name == agent.TaskToolName {
			return agent.TaskSummary(args)
		}
		if tool, ok := registry.Lookup(name); ok {
			return tool.Summary(args)
		}
		return name
	}}
}

func (src remoteSource) summaryOf() wire.ChatSummary {
	title := src.sess.Title
	if title == "" {
		title = "New chat"
	}
	folder := "Default"
	if src.sess.WorkDir != "" {
		folder = shortPath(src.sess.WorkDir)
	}
	return wire.ChatSummary{ID: src.sess.ID, Title: title, Folder: folder, Open: src.open,
		Busy: src.run != nil, Waiting: src.run != nil && src.run.ask != nil, Updated: src.sess.Updated.UnixMilli()}
}

func (src remoteSource) view(full bool) wire.ChatView {
	view := wire.ChatView{ChatSummary: src.summaryOf(), Queued: src.queued}
	rows := src.rows()
	limit := remoteRows
	if full {
		limit = remoteAllRows
	}
	if len(rows) > limit {
		view.Earlier = len(rows) - limit
		rows = rows[len(rows)-limit:]
	}
	view.Rows = rows
	if run := src.run; run != nil {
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
			desktopOnly := requiresDesktopReview(detail)
			if desktopOnly {
				detail = clipText(detail)
			}
			view.Permission = &wire.Permission{Tool: req.Call.Name, Summary: req.Summary, Detail: detail, OneShot: req.OneShot, Review: req.Review, DesktopOnly: desktopOnly}
		}
	}
	return view
}

// rows lays the conversation and notices out as rows.
func (src remoteSource) rows() []wire.Row {
	var rows []wire.Row
	results := indexToolResults(src.sess.Messages)
	notices := src.notices
	addNotices := func(before int) {
		for len(notices) > 0 && notices[0].after <= before {
			rows = append(rows, wire.Row{Kind: wire.RowNotice, Text: notices[0].text})
			notices = notices[1:]
		}
	}
	for i, msg := range src.sess.Messages {
		addNotices(i)
		rows = src.appendRows(rows, msg, results)
	}
	addNotices(len(src.sess.Messages))
	if src.run != nil {
		rows = src.appendRows(rows, src.run.draftMessage(), results)
	}
	return rows
}

func (src remoteSource) appendRows(rows []wire.Row, msg llm.Message, results map[string]*llm.ToolResult) []wire.Row {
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
			rows = append(rows, src.toolRow(*part.ToolCall, results))
		case part.Kind == llm.PartMedia && part.Media != nil:
			rows = append(rows, wire.Row{Kind: wire.RowMedia, Text: part.Media.Name})
		case part.Kind == llm.PartProvider && part.Text != "":
			rows = append(rows, wire.Row{Kind: wire.RowNotice, Text: part.Text})
		}
	}
	return rows
}

func (src remoteSource) toolRow(call llm.ToolCall, results map[string]*llm.ToolResult) wire.Row {
	row := wire.Row{Kind: wire.RowTool, Tool: call.Name, Text: src.summary(call.Name, call.Arguments), State: wire.StateRunning}
	result := results[call.ID]
	running := src.run != nil && src.run.running[call.ID]
	if result == nil && src.run != nil {
		if finished, ok := src.run.finished[call.ID]; ok {
			result = &finished
		}
		if p := src.run.progress[call.ID]; p != nil && running {
			fraction := p.Fraction
			row.Progress, row.Detail = &fraction, p.Detail
		}
	}
	switch {
	case result != nil && result.IsError:
		row.State = wire.StateFailed
	case result != nil:
		row.State = wire.StateDone
	case !running && src.run == nil:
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

// clipText keeps a device's copy of a long text to its start.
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

// clipEnd keeps a device's copy of a long text to its end, for
// reasoning, whose latest lines matter while it streams.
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

func requiresDesktopReview(detail string) bool {
	// Do not allow approval when the phone cannot get the full details.
	return len(detail) > wire.MaxPermissionDetailBytes
}
