// Package computer lets a user grant a chat access to the local desktop.
package computer

import (
	"context"
	"image"
	"sync"
	"sync/atomic"

	"github.com/xmhrnx/giode/v2"
)

type Controller struct {
	app    *giode.App
	active atomic.Pointer[grant]
	serial sync.Mutex
	next   uint64
}

// Session belongs to a chat tab. At most one tab can hold a grant.
type Session struct {
	controller *Controller
}

type grant struct {
	owner  *Session
	ctx    context.Context
	cancel context.CancelFunc
	frame  frame
}

type frame struct {
	id      uint64
	display string
	bounds  image.Rectangle
	size    image.Point
}

func New(app *giode.App) *Controller {
	if !supported() {
		return nil
	}
	return &Controller{app: app}
}

func (c *Controller) Enabled() bool { return c != nil && c.active.Load() != nil }

func (c *Controller) Disable() {
	if c != nil {
		if g := c.active.Swap(nil); g != nil {
			g.cancel()
		}
	}
}

func (c *Controller) Session() *Session {
	if c == nil {
		return nil
	}
	return &Session{controller: c}
}

func (s *Session) activeGrant() *grant {
	if s != nil {
		if g := s.controller.active.Load(); g != nil && g.owner == s {
			return g
		}
	}
	return nil
}

func (s *Session) Enabled() bool { return s.activeGrant() != nil }

func (s *Session) Enable() {
	ctx, cancel := context.WithCancel(context.Background())
	previous := s.controller.active.Swap(&grant{owner: s, ctx: ctx, cancel: cancel})
	if previous != nil {
		previous.cancel()
	}
}

func (s *Session) Disable() {
	if g := s.activeGrant(); g != nil && s.controller.active.CompareAndSwap(g, nil) {
		g.cancel()
	}
}

func (s *Session) Tool() (Tool, bool) {
	g := s.activeGrant()
	return Tool{g}, g != nil
}

func (g *grant) valid() bool { return g.owner.controller.active.Load() == g }

type inputDevice interface {
	close()
	move(image.Point) error
	button(number int, down bool, count int) error
	scroll(dx, dy int) error
	key(chord []string) error
	text(context.Context, string) error
}
