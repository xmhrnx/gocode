package plugins

import (
	"strings"

	"gocode/internal/settings"
)

// known are plugins GoCode sets up without their files, by repository or
// package name, because they ship no gocode-plugin.json.
var known = []struct {
	names    []string
	manifest settings.PluginManifest
}{
	{
		names: []string{"github.com/ranxianglei/billion-context", "billion-context"},
		manifest: settings.PluginManifest{
			Name:         "billion-context",
			Description:  "Compresses long conversations so one chat can run for days: the model folds old messages into summaries it can unfold again. Runs as a local proxy (bili) between GoCode and the provider. Needs Node.js.",
			Homepage:     "https://github.com/ranxianglei/billion-context",
			Setup:        []string{"npm", "install", "-g", "billion-context", "--prefix=~/.local"},
			SetupWindows: []string{"npm", "install", "-g", "billion-context"},
			Service: &settings.PluginService{
				Command: []string{"bili", "start"},
				Health:  "http://127.0.0.1:8787/__bili/health",
			},
			ModelProxy:         "http://127.0.0.1:8787/bili/{base_url}",
			ReplacesCompaction: true,
		},
	},
}

// Suggested are the known plugins, for the settings page to offer.
func Suggested() []settings.PluginManifest {
	out := make([]settings.PluginManifest, len(known))
	for i, k := range known {
		out[i] = k.manifest
	}
	return out
}

// lookupKnown finds a built-in description for source.
func lookupKnown(source string) (settings.PluginManifest, bool) {
	key := normalizeSource(source)
	for _, k := range known {
		for _, name := range k.names {
			if key == name {
				return k.manifest, true
			}
		}
	}
	return settings.PluginManifest{}, false
}

// normalizeSource reduces a repository URL to host/owner/repo.
func normalizeSource(source string) string {
	s := strings.ToLower(strings.TrimSpace(source))
	for _, prefix := range []string{"https://", "http://", "git+", "ssh://", "git@", "www."} {
		s = strings.TrimPrefix(s, prefix)
	}
	s = strings.Replace(s, "github.com:", "github.com/", 1)
	s = strings.TrimSuffix(strings.TrimSuffix(s, "/"), ".git")
	if parts := strings.Split(s, "/"); len(parts) > 3 && parts[0] == "github.com" {
		s = strings.Join(parts[:3], "/") // drop /tree/main/...
	}
	return s
}
