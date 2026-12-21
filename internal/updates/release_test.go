package updates

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixture(tag, name, data string) asset {
	return asset{Name: name, Size: int64(len(data)), Digest: fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(data))), URL: downloads + tag + "/" + name}
}

func TestSelectAsset(t *testing.T) {
	cases := []struct{ kind, arch, name string }{
		{"exe", "amd64", "GoCode-1.10.3-amd64-setup.exe"},
		{"exe", "arm64", "GoCode-1.10.3-arm64-setup.exe"},
		{"deb", "amd64", "gocode_1.10.3-19_amd64.deb"},
		{"deb", "arm64", "gocode_1.10.3-19_arm64.deb"},
		{"rpm", "amd64", "gocode-1.10.3-19.x86_64.rpm"},
		{"rpm", "arm64", "gocode-1.10.3-19.aarch64.rpm"},
		{"dmg", "arm64", "GoCode-1.10.3-universal.dmg"},
		{"dmg", "amd64", "GoCode-1.10.3-universal.dmg"},
	}
	r := release{Tag: "v1.10.3.2"}
	for _, c := range cases {
		r.Assets = append(r.Assets, fixture(r.Tag, c.name, "pkg"))
	}
	for _, c := range cases {
		for _, current := range []string{"v1.9.10", "1.10.3", "v1.10.3.1"} {
			got, err := r.selectAsset(current, c.kind, c.arch)
			if err != nil || got == nil || got.Name != c.name {
				t.Errorf("from %s for %s/%s got %v, %v", current, c.kind, c.arch, got, err)
			}
		}
	}
	for _, current := range []string{r.Tag, "v1.10.3.3", "v2.0.0"} {
		if a, err := r.selectAsset(current, "exe", "amd64"); err != nil || a != nil {
			t.Errorf("unexpected upgrade from %s: %v, %v", current, a, err)
		}
	}
}

func TestRejectUnexpectedRelease(t *testing.T) {
	const tag = "v1.2.0"
	correct := fixture(tag, "GoCode-1.2.0-universal.dmg", "pkg")
	wrongURL := correct
	wrongURL.URL = "https://example.org/" + wrongURL.Name
	for _, r := range []release{
		{Tag: tag, Draft: true, Assets: []asset{correct}},
		{Tag: tag, Prerelease: true, Assets: []asset{correct}},
		{Tag: "v1.2.0-beta"}, {Tag: "v1.2"}, {Tag: "v1.2.0/other"},
		{Tag: tag, Assets: []asset{wrongURL, fixture(tag, "GoCode-1.1.0-universal.dmg", "pkg")}},
	} {
		if a, err := r.selectAsset("v1.0.0", "dmg", "amd64"); err == nil || a != nil {
			t.Errorf("accepted %+v", r)
		}
	}
}

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func response(data string) *http.Response {
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(data))}
}

func TestDownloadFailsClosed(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "GoCode-update.exe")
	if err := os.WriteFile(path, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	a := fixture("v1.2.0", "GoCode-1.2.0-amd64-setup.exe", "good")
	for _, data := range []string{"bad!", "goo", "good!"} {
		client := &http.Client{Transport: transport(func(*http.Request) (*http.Response, error) { return response(data), nil })}
		if _, err := a.download(t.Context(), client, dir); err == nil {
			t.Errorf("accepted %q", data)
		}
		if got, err := os.ReadFile(path); err != nil || string(got) != "old" {
			t.Fatalf("replaced previous file: %q, %v", got, err)
		}
	}
	client := &http.Client{Transport: transport(func(*http.Request) (*http.Response, error) {
		t.Fatal("requested invalid asset")
		return nil, context.Canceled
	})}
	for _, invalid := range []asset{{Size: 1}, {Size: 1, Digest: "sha256:bad"}, {Size: 0, Digest: a.Digest}, {Size: maxInstallerSize + 1, Digest: a.Digest}} {
		if _, err := invalid.download(t.Context(), client, dir); err == nil {
			t.Errorf("accepted %+v", invalid)
		}
	}
}

func TestRedirectPolicy(t *testing.T) {
	for _, tc := range []struct {
		from, to string
		allowed  bool
	}{
		{latest, "https://example.org/release", false},
		{downloads + "file", "http://example.org/file", false},
		{downloads + "file", "https://release-assets.githubusercontent.com/file", true},
	} {
		client := &http.Client{Transport: transport(func(req *http.Request) (*http.Response, error) {
			if req.URL.String() == tc.to {
				return response("pkg"), nil
			}
			redirect := response("")
			redirect.StatusCode = http.StatusFound
			redirect.Header = http.Header{"Location": {tc.to}}
			return redirect, nil
		})}
		resp, err := get(t.Context(), client, tc.from)
		if resp != nil {
			resp.Body.Close()
		}
		if (err == nil) != tc.allowed {
			t.Errorf("%s to %s: %v", tc.from, tc.to, err)
		}
	}
}
