package settingsview

import (
	"fmt"

	"github.com/xmhrnx/giode/v2"

	"gocode/ui/core"
	"gocode/ui/theme"
)

func phoneEntries(s *core.Services) []entry {
	p := &s.Settings.Phone
	return []entry{
		{title: "Let other devices connect", description: "Follow and steer this computer's chats from your phone or another computer running GoCode: see the agent work, send prompts, stop it and answer permission requests. " +
			"Only devices you pair can connect, over a channel encrypted end to end. No account is needed.",
			keywords: "phone mobile laptop computer remote control app android ios pair connect", control: switchControl(s, &p.Enabled)},
		{title: "Share chats by default", description: "Paired devices see every chat on this computer and can start new ones. Turn it off to share only the chats you pick, with the share button above a chat. Either way, a chat's share button can keep it from every device or limit it to some.",
			keywords: "phone mobile remote share chats default devices privacy", control: switchControl(s, &p.ShareChats)},
		{title: "Port", description: "Where GoCode listens for paired devices on your local network.",
			keywords: "phone mobile remote port", control: number(s, &p.Port, 1024, 65535)},
		{title: "Rendezvous address", description: "Lets a device away from home reach this computer while one of its chats is working. A small Worker you run on Cloudflare (see relay/README.md in GoCode's source) introduces the two, then they connect directly: no chat data goes through it. Some networks, such as many mobile carriers', don't allow direct connections. Pair devices again after changing it. Empty: the local network only.",
			keywords: "phone mobile remote relay rendezvous worker cloudflare internet away", control: text(s, &p.Relay, "https://gocode-relay.you.workers.dev", 300)},
		{title: "Pair a device", description: "Shows a code to type in GoCode on your phone, or under Remote (the screen button in the title bar) on another computer. It works once, for ten minutes.",
			keywords: "phone mobile remote pair code wormhole", control: newPairingControl(s), wide: true},
		{title: "Status", description: "Whether devices can connect now.",
			keywords: "phone mobile remote status connected relay", control: phoneStatus{s}, wide: true},
		{title: "Paired devices", description: "Phones and computers that can connect. Remove one to stop it connecting.",
			keywords: "phone mobile remote paired devices remove unpair", control: newPairedPhones(s), wide: true},
	}
}

// phoneStatus shows whether the desktop is listening, the rendezvous room
// and the phones connected.
type phoneStatus struct{ services *core.Services }

func (p phoneStatus) Layout(gtx giode.Context) giode.Dimensions {
	text, color := "Off", theme.Muted
	if host := p.services.Phone; host != nil {
		st := host.Status()
		switch {
		case st.Err != "":
			text, color = st.Err, theme.Danger
		case st.Listening:
			text = fmt.Sprintf("Listening on port %d", st.Port)
			if st.Relay {
				text += ", and in the rendezvous room"
			}
			if st.Phones > 0 {
				text += fmt.Sprintf(" · %d %s connected", st.Phones, plural(st.Phones, "device", "devices"))
				color = theme.Success
			}
		}
	}
	return giode.Text(text, giode.Styles{Color: color, FontSize: theme.Sizes.Small}).Layout(gtx)
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
