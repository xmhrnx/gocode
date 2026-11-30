package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"gocode/internal/llm"
)

// DownloadFile saves a URL to a file in the project, reporting progress.
type DownloadFile struct {
	// Client sends the request; nil uses http.DefaultClient. It should
	// have no overall timeout: large files take long.
	Client *http.Client
}

type downloadArgs struct {
	URL  string `json:"url"`
	Path string `json:"path"`
}

// Spec describes download_file to the model.
func (DownloadFile) Spec() llm.ToolSpec {
	return llm.ToolSpec{
		Name: "download_file",
		Description: "Download a URL (HTTP GET, following redirects) to a file in the project, of any size and type: models, datasets, archives, binaries. " +
			"The user sees a progress bar while it downloads. Prefer this over curl or wget for downloading files. " +
			"The file is written only once the download is complete, replacing one at the same path.",
		Parameters: json.RawMessage(`{
  "type": "object",
  "properties": {
    "url": {"type": "string", "description": "The http or https URL to download."},
    "path": {"type": "string", "description": "Where to save it, relative to the project root, including the file name."}
  },
  "required": ["url", "path"],
  "additionalProperties": false
}`),
	}
}

// Access reports that download_file reaches the internet.
func (DownloadFile) Access() Access { return AccessNetwork }

// Summary names the file being downloaded.
func (DownloadFile) Summary(raw json.RawMessage) string {
	var args downloadArgs
	summaryArgs(raw, &args)
	return "Download " + shorten(args.Path, 80)
}

// Preview shows where the file comes from and where it goes, for the
// permission prompt.
func (DownloadFile) Preview(env Env, raw json.RawMessage) (string, error) {
	var args downloadArgs
	if err := decodeArgs(raw, &args); err != nil {
		return "", err
	}
	return args.URL + "\n→ " + args.Path, nil
}

// Run downloads the file.
func (t DownloadFile) Run(ctx context.Context, env Env, raw json.RawMessage) Result {
	var args downloadArgs
	if err := decodeArgs(raw, &args); err != nil {
		return Errorf("%v", err)
	}
	if u, err := url.Parse(args.URL); err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return Errorf("url must be an http or https URL")
	}
	abs, err := resolvePath(env, args.Path)
	if err != nil {
		return Errorf("%v", err)
	}
	size, err := t.download(ctx, env, args.URL, abs)
	if err != nil {
		return Errorf("download failed: %v", err)
	}
	return Result{Output: fmt.Sprintf("Downloaded %s to %s.", byteCount(size), displayPath(env, abs))}
}

// download writes the body to a temporary file beside abs, then moves it
// into place.
func (t DownloadFile) download(ctx context.Context, env Env, target, abs string) (int64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("User-Agent", fetchUserAgent)
	client := t.Client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("the server answered %s", resp.Status)
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return 0, err
	}
	tmp, err := os.CreateTemp(filepath.Dir(abs), "."+filepath.Base(abs)+".part-*")
	if err != nil {
		return 0, err
	}
	defer os.Remove(tmp.Name()) // a no-op once renamed
	counter := &progressCounter{env: env, total: resp.ContentLength}
	n, err := io.Copy(tmp, io.TeeReader(resp.Body, counter))
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return n, err
	}
	counter.report(true)
	return n, os.Rename(tmp.Name(), abs)
}

// progressCounter reports the bytes read so far.
type progressCounter struct {
	env   Env
	total int64
	done  int64
	last  time.Time
}

func (c *progressCounter) Write(p []byte) (int, error) {
	c.done += int64(len(p))
	c.report(false)
	return len(p), nil
}

func (c *progressCounter) report(final bool) {
	if !final && time.Since(c.last) < progressEvery {
		return
	}
	c.last = time.Now()
	p := Progress{Fraction: -1, Detail: byteCount(c.done)}
	if c.total > 0 {
		p.Fraction = min(1, float64(c.done)/float64(c.total))
		p.Detail = byteCount(c.done) + " of " + byteCount(c.total)
	}
	c.env.Report(p)
}

// byteCount shows a size in B, KB, MB or GB.
func byteCount(n int64) string {
	switch {
	case n < 1<<10:
		return fmt.Sprintf("%d B", n)
	case n < 1<<20:
		return fmt.Sprintf("%.1f KB", float64(n)/(1<<10))
	case n < 1<<30:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	}
	return fmt.Sprintf("%.2f GB", float64(n)/(1<<30))
}
