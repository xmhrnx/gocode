// Package updates downloads GoCode's native desktop installers from GitHub.
package updates

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/xmhrnx/giode/autoupdate"
	"io"
	"net/http"
	"os"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
)

const (
	latest    = "https://api.github.com/repos/xmhrnx/gocode/releases/latest"
	downloads = "https://github.com/xmhrnx/gocode/releases/download/"
)

var errNotPublished = errors.New("the installer is not published yet")

// releaseTag is populated by scripts/ci-build.sh for direct desktop releases.
// The fourth component, if present, is part of the tag even when Giode sets
// the app's build number from the workflow run.
var releaseTag string

type release struct {
	Tag        string  `json:"tag_name"`
	Draft      bool    `json:"draft"`
	Prerelease bool    `json:"prerelease"`
	Assets     []asset `json:"assets"`
}

type asset struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	Digest string `json:"digest"`
	URL    string `json:"browser_download_url"`
}

func version(tag string) (v [4]int, ok bool) {
	parts := strings.Split(strings.TrimPrefix(tag, "v"), ".")
	if len(parts) != 3 && len(parts) != 4 {
		return v, false
	}
	for i, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 || strconv.Itoa(n) != part {
			return v, false
		}
		v[i] = n
	}
	return v, true
}

func packageType() string {
	if autoupdate.Managed() {
		return ""
	}
	switch runtime.GOOS {
	case "windows":
		exe, err := os.Executable()
		if err == nil && !strings.Contains(strings.ToLower(exe), `\windowsapps\`) {
			return "exe"
		}
	case "darwin":
		return "dmg"
	case "linux":
		if os.Getenv("FLATPAK_ID") != "" || os.Getenv("SNAP") != "" {
			return ""
		}
		if _, err := os.Stat("/var/lib/dpkg/status"); err == nil {
			return "deb"
		}
		return "rpm"
	}
	return ""
}

func (r release) selectAsset(current, kind, arch string) (*asset, error) {
	from, valid := version(current)
	to, ok := version(r.Tag)
	if !valid || !ok || r.Draft || r.Prerelease {
		return nil, errors.New("unexpected release version")
	}
	if slices.Compare(to[:], from[:]) <= 0 {
		return nil, nil
	}
	if arch != "amd64" && arch != "arm64" {
		return nil, errors.New("unsupported architecture")
	}
	// The published package names contain three version components.
	v := regexp.QuoteMeta(fmt.Sprintf("%d.%d.%d", to[0], to[1], to[2]))
	var pattern string
	switch kind {
	case "exe":
		pattern = "GoCode-" + v + "-" + arch + `-setup\.exe`
	case "dmg":
		pattern = "GoCode-" + v + `-universal\.dmg`
	case "deb":
		pattern = "gocode_" + v + `(-[0-9]+)?_` + arch + `\.deb`
	case "rpm":
		cpu := map[string]string{"amd64": "x86_64", "arm64": "aarch64"}[arch]
		pattern = "gocode-" + v + `-[0-9]+\.` + cpu + `\.rpm`
	default:
		return nil, errors.New("unsupported package")
	}
	match := regexp.MustCompile("^" + pattern + "$")
	for _, a := range r.Assets {
		if match.MatchString(a.Name) && a.URL == downloads+r.Tag+"/"+a.Name {
			return &a, nil
		}
	}
	return nil, errNotPublished
}

func fetchRelease(ctx context.Context, client *http.Client) (release, error) {
	var r release
	resp, err := get(ctx, client, latest)
	if err != nil {
		return r, err
	}
	defer resp.Body.Close()
	err = json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&r)
	return r, err
}

func get(ctx context.Context, client *http.Client, address string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "GoCode-Updater")
	// The release metadata is the trust root. Only package downloads
	// need a redirect to GitHub's asset storage.
	c := &http.Client{Transport: client.Transport, Timeout: client.Timeout, CheckRedirect: func(next *http.Request, via []*http.Request) error {
		if address == latest || next.URL.Scheme != "https" || len(via) >= 10 {
			return http.ErrUseLastResponse
		}
		return nil
	}}
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("GitHub returned %s", resp.Status)
	}
	return resp, nil
}
