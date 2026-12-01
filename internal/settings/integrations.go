package settings

// Integrations sets up the other Giode apps GoCode can use.
type Integrations struct {
	// Disabled lists the apps (by ID) the agent may not open; installed
	// apps are available otherwise.
	Disabled []string `json:"disabled,omitempty"`
	// HideGoDownloadTip stops suggesting GoDownload for downloads.
	HideGoDownloadTip bool `json:"hide_godownload_tip,omitempty"`
}
