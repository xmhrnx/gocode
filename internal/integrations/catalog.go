// Package integrations plugs other Giode apps into GoCode. Every Giode
// app can serve its UI to agents over MCP (Giode's GIODE_MCP), and some
// add tools of their own; GoCode finds the ones installed, starts one
// with MCP on when the agent asks to use it, and connects to it.
package integrations

// App is a Giode app GoCode can use.
type App struct {
	// ID names it in settings and its MCP tools (mcp__<id>__…).
	ID string
	// Name is the app's name, which its installed files are named after.
	Name string
	// About says what the app is, for the settings page; UseFor tells the
	// agent when to open it.
	About  string
	UseFor string
	// Repo is where it's published (github.com/<Repo>).
	Repo string
}

// Catalog is the apps GoCode knows, in the order the settings show them.
var Catalog = []App{
	{ID: "godownload", Name: "GoDownload", Repo: "xmhrnx/GoDownload",
		About:  "Fast download manager: many connections per file, resume, torrents.",
		UseFor: "downloading large files; GoCode's download tool uses it on its own when it can"},
	{ID: "designtool", Name: "Design Tool", Repo: "xmhrnx/DesignTool",
		About:  "Designs interfaces: pages, frames, components, comments.",
		UseFor: "reading or editing UI designs, and following comments people leave on them"},
	{ID: "litecode", Name: "LiteCode", Repo: "xmhrnx/LiteCode",
		About:  "Light IDE with dockable panels and Git.",
		UseFor: "showing the user code in an editor, or using the IDE's views"},
	{ID: "orchard", Name: "Orchard", Repo: "xmhrnx/orchard",
		About:  "Keeps every git repository on the computer in one place.",
		UseFor: "finding the user's other repositories and their state"},
	{ID: "gopdf", Name: "GoPDF", Repo: "xmhrnx/GoPDF",
		About:  "PDF editor.",
		UseFor: "viewing, annotating or editing PDF files"},
	{ID: "anyfile", Name: "AnyFile", Repo: "xmhrnx/anyfile",
		About:  "Tells what any file really is and explores what's inside it.",
		UseFor: "identifying unknown files and looking inside archives, images and binaries"},
	{ID: "goencode", Name: "GoEncode", Repo: "xmhrnx/goencode",
		About:  "Remuxes, encodes and transcodes audio and video.",
		UseFor: "converting or compressing audio and video files"},
	{ID: "touchup", Name: "TouchUp", Repo: "xmhrnx/touchup",
		About:  "Upscales images, video and audio with AI.",
		UseFor: "upscaling or restoring images, video and audio"},
	{ID: "sonora", Name: "Sonora", Repo: "xmhrnx/sonora",
		About:  "Text to speech and speech to text.",
		UseFor: "turning text into speech or transcribing audio"},
	{ID: "crucible", Name: "Crucible", Repo: "xmhrnx/crucible",
		About:  "Runs image and other AI models locally, without Python.",
		UseFor: "generating images or running other local AI models"},
	{ID: "goplay", Name: "GoPlay", Repo: "xmhrnx/goplay",
		About:  "Video player for almost any file or stream.",
		UseFor: "playing video or audio for the user"},
	{ID: "serverus", Name: "Serverus", Repo: "xmhrnx/serverus",
		About:  "Manages remote servers.",
		UseFor: "working with the user's remote servers"},
	{ID: "middleman", Name: "MiddleMan", Repo: "xmhrnx/middlelan",
		About:  "Network monitor: every connection and every device.",
		UseFor: "checking what's on the network and which program talks to what"},
	{ID: "easysend", Name: "EasySend", Repo: "xmhrnx/easysend",
		About:  "Sends files, folders and text between devices.",
		UseFor: "sending files to the user's other devices"},
	{ID: "mssg", Name: "Mssg", Repo: "xmhrnx/Mssg",
		About:  "End-to-end encrypted messenger.",
		UseFor: "sending a message or file to one of the user's contacts"},
	{ID: "cipherbox", Name: "Cipherbox", Repo: "xmhrnx/cipherbox",
		About:  "Cryptography toolkit: hashes, keys, encryption.",
		UseFor: "hashing, encrypting or inspecting keys and certificates"},
}

// Lookup finds an app by ID.
func Lookup(id string) (App, bool) {
	for _, app := range Catalog {
		if app.ID == id {
			return app, true
		}
	}
	return App{}, false
}

// ReleasesURL is where the app is downloaded.
func (a App) ReleasesURL() string { return "https://github.com/" + a.Repo + "/releases/latest" }
