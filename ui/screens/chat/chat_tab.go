// Package chat is the agent chat screen: the transcript, the composer and
// the run that connects them to the model.
package chat

import (
	"time"

	"gocode/internal/agent"
	"gocode/internal/catalog"
	"gocode/internal/computer"
	"gocode/internal/llm"
	"gocode/internal/session"
	"gocode/internal/tools"
	"gocode/ui/core"

	"gocode/internal/toolset"
)

// ChatTab is one conversation with the agent.
type ChatTab struct {
	services *core.Services
	session  *session.Session
	model    catalog.ModelRef
	// modelCache is what modelInfo last found.
	modelCache *modelInfoCache
	// saver writes the session, one save at a time.
	saver    session.Saver
	perms    *agent.Permissions
	useTools bool
	computer *computer.Session
	// effort is this chat's reasoning effort; it starts at the default
	// from the settings.
	effort   string
	registry *tools.Registry
	// readFiles and readTimes enforce read-before-write for this chat.
	readFiles map[string]bool
	readTimes map[string]time.Time

	unsubscribe func()

	run *activeRun
	// queue holds messages sent while the agent works.
	queue           messageQueue
	todos           []tools.Todo
	notices         []notice
	results         map[string]*llm.ToolResult
	indexedMessages int
	// contextTokens is the size of the last request, for the context gauge.
	contextTokens int
	revision      int
	// openedFolder is set once the user opens a folder for the chat.
	openedFolder bool
	// toggledReasoning holds the reasoning parts the user opened or
	// folded against the setting's default, by their item group.
	toggledReasoning map[string]bool

	header     *header
	transcript *transcript
	scrollDown *scrollDownButton
	approval   *permissionCard
	composer   *composer
}

// New returns a chat tab in workDir with prompt in the composer. With no
// workDir, the chat gets a folder of its own in the projects folder when
// its first message is sent, unless the user opens one before.
func New(services *core.Services, workDir, prompt string) *ChatTab {
	sess := session.New(workDir, services.Settings.Models.Default)
	c := newTab(services, sess, prompt)
	c.openedFolder = workDir != "" // asked for by whoever opened the chat
	return c
}

// Open returns a chat tab continuing a stored session.
func Open(services *core.Services, sess *session.Session) *ChatTab {
	return newTab(services, sess, "")
}

func newTab(services *core.Services, sess *session.Session, prompt string) *ChatTab {
	c := &ChatTab{
		services: services, session: sess, computer: services.Computer.Session(), useTools: true, effort: services.Settings.Agent.ReasoningEffort,
		model:    initialModel(services, sess),
		perms:    agent.NewPermissions(agent.ModeFullAccess, services.Settings.Agent),
		registry: toolset.Default(), toggledReasoning: map[string]bool{},
		readFiles: map[string]bool{}, readTimes: map[string]time.Time{},
	}
	sess.Model = c.model.String()
	c.unsubscribe = services.OnSettingsChanged(func() {
		c.perms.SetPolicies(services.Settings.Agent)
		c.composer.applySettings()
		c.changed()
	})
	c.header = newHeader(c)
	c.transcript = newTranscript(c)
	c.scrollDown = newScrollDownButton(c)
	c.approval = newPermissionCard(c)
	c.composer = newComposer(c)
	c.composer.editor.SetText(prompt)
	c.composer.applySettings()
	return c
}

// changed marks the transcript as changed, so rows rebuild.
func (c *ChatTab) changed() {
	c.revision++
	c.services.NotifyPhones()
}

func initialModel(services *core.Services, sess *session.Session) catalog.ModelRef {
	if ref := catalog.ParseRef(sess.Model); !ref.IsZero() {
		return ref
	}
	if len(services.Settings.Models.Recent) > 0 {
		return catalog.ParseRef(services.Settings.Models.Recent[0])
	}
	return catalog.ModelRef{}
}
