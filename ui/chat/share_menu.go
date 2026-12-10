package chat

import (
	"slices"
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/menu"

	"gocode/internal/remote/host"
	"gocode/internal/session"
	"gocode/ui/components"
	"gocode/ui/theme"
)

// shareMenu picks who a chat is shared with through remote access: the
// default, nobody, or some paired devices.
type shareMenu struct {
	tab     *ChatTab
	menu    *menu.Menu
	button  *components.IconButton
	trigger giode.Element
	built   bool
	// devices is the paired devices the menu lists, to rebuild it when
	// they change.
	devices []host.Device
}

func newShareMenu(tab *ChatTab) *shareMenu {
	m := &shareMenu{tab: tab, menu: giode.Menu(theme.MenuStyle())}
	m.button = components.NewIconButton("share-2", "Remote access", func() {}).SetSize(15)
	m.trigger = m.menu.Trigger(m.button)
	return m
}

// visible reports whether the menu shows: while remote access is on.
func (m *shareMenu) visible() bool {
	return m.tab.services.Settings.Phone.Enabled && m.tab.services.Phone != nil
}

// rebuild lists the choices for the paired devices.
func (m *shareMenu) rebuild(devices []host.Device) {
	m.devices, m.built = devices, true
	m.menu.Clear()
	m.menu.RadioItem(m.defaultLabel(), func() bool { return m.sharing() == nil }, func() { m.set(nil) })
	m.menu.RadioItem("Not shared", func() bool { s := m.sharing(); return s != nil && s.Off }, func() { m.set(&session.Sharing{Off: true}) })
	if len(devices) > 1 {
		m.menu.Separator()
		for _, dev := range devices {
			key := dev.Key
			m.menu.CheckItem("Only with "+dev.Name, func() bool {
				s := m.sharing()
				return s != nil && !s.Off && slices.Contains(s.Devices, key)
			}, func() { m.toggle(key) })
		}
	}
}

func (m *shareMenu) defaultLabel() string {
	if m.tab.services.Settings.Phone.ShareChats {
		return "Default: every paired device"
	}
	return "Default: not shared"
}

func (m *shareMenu) sharing() *session.Sharing { return m.tab.session.Sharing }

// set changes who the chat is shared with and saves it.
func (m *shareMenu) set(s *session.Sharing) {
	m.tab.session.Sharing = s
	m.tab.save()
	m.tab.changed()
}

// toggle adds or removes a device from the chat's own list.
func (m *shareMenu) toggle(key string) {
	var devices []string
	if s := m.sharing(); s != nil && !s.Off {
		devices = slices.Clone(s.Devices)
	}
	if i := slices.Index(devices, key); i >= 0 {
		devices = slices.Delete(devices, i, i+1)
	} else {
		devices = append(devices, key)
	}
	if len(devices) == 0 {
		m.set(nil)
		return
	}
	m.set(&session.Sharing{Devices: devices})
}

// hint describes who the chat is shared with, for the tooltip.
func (m *shareMenu) hint() string {
	s := m.sharing()
	switch {
	case s == nil:
		return "Remote access: " + strings.ToLower(strings.TrimPrefix(m.defaultLabel(), "Default: "))
	case s.Off:
		return "Remote access: not shared"
	case len(s.Devices) == 0:
		return "Remote access: every paired device"
	}
	var names []string
	for _, dev := range m.devices {
		if slices.Contains(s.Devices, dev.Key) {
			names = append(names, dev.Name)
		}
	}
	return "Remote access: only " + strings.Join(names, ", ")
}

func (m *shareMenu) Layout(gtx giode.Context) giode.Dimensions {
	if !m.visible() {
		return giode.Dimensions{}
	}
	if devices := m.tab.services.Phone.Devices().List(); !m.built || !sameDevices(devices, m.devices) {
		m.rebuild(devices)
	}
	s := m.sharing()
	m.button.SetHint(m.hint()).SetActive(s != nil && !s.Off)
	if s != nil && s.Off {
		m.button.SetIcon("share-2").SetQuiet(true)
	} else {
		m.button.SetQuiet(false)
	}
	return giode.Stack(giode.Styles{}, m.trigger, m.menu).Layout(gtx)
}

func sameDevices(a, b []host.Device) bool {
	return slices.EqualFunc(a, b, func(x, y host.Device) bool { return x.Key == y.Key && x.Name == y.Name })
}
