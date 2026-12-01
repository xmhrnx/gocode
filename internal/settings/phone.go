package settings

// Phone sets up remote access: GoCode on a phone or another computer
// following and steering this computer's chats. (The JSON key stays
// "phone" from when only phones could connect.)
type Phone struct {
	// Enabled makes the desktop listen for paired devices on the local
	// network.
	Enabled bool `json:"enabled"`
	// Port is where it listens (TCP) and answers discovery (UDP).
	Port int `json:"port"`
	// Relay is the rendezvous Worker's address, for devices away from
	// home (the JSON key is from when it relayed data);
	// empty for the local network only.
	Relay string `json:"relay"`
	// ShareChats shares chats with every paired device unless a chat
	// says otherwise.
	ShareChats bool `json:"share_chats"`
}
