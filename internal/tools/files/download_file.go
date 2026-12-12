package filetools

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

	"gocode/internal/tools"
)

// DownloadFile saves a URL to a file in the project, reporting progress.
type DownloadFile struct {
	// Client sends the request; nil uses http.DefaultClient. It should
	// have no overall timeout: large files take long.
	Client *http.Client
	// Via, when set, may hand the download to a download manager; it
	// reports false when it can't, and the tool downloads itself.
	Via Downloader
}

// Downloader is a download manager the tool can hand a download to.
type Downloader interface {
	// Download saves url to the file at path, reporting the bytes done
	// and the total (0 when unknown). handled is false when the manager
	// can't take it, and nothing was done.
	Download(ctx context.Context, url, path string, report func(done, total int64)) (handled bool, err error)
	// Name names the manager for the result, e.g. "GoDownload".
	Name() string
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

// tools.Access reports that download_file reaches the internet.
func (DownloadFile) Access() tools.Access { return tools.AccessNetwork }

// Summary names the file being downloaded.
func (DownloadFile) Summary(raw json.RawMessage) string {
	var args downloadArgs
	tools.SummaryArgs(raw, &args)
	return "Download " + tools.Shorten(args.Path, 80)
}

// Preview shows where the file comes from and where it goes, for the
// permission prompt.
func (DownloadFile) Preview(env tools.Env, raw json.RawMessage) (string, error) {
	var args downloadArgs
	if err := tools.DecodeArgs(raw, &args); err != nil {
		return "", err
	}
	return args.URL + "\n→ " + args.Path, nil
}

// Run downloads the file.
func (t DownloadFile) Run(ctx context.Context, env tools.Env, raw json.RawMessage) tools.Result {
	var args downloadArgs
	if err := tools.DecodeArgs(raw, &args); err != nil {
		return tools.Errorf("%v", err)
	}
	if u, err := url.Parse(args.URL); err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return tools.Errorf("url must be an http or https URL")
	}
	abs, err := tools.ResolveWritePath(env, args.Path)
	if err != nil {
		return tools.Errorf("%v", err)
	}
	if t.Via != nil {
		staging, err := os.MkdirTemp("", "gocode-download-")
		if err != nil {
			return tools.Errorf("prepare download staging: %v", err)
		}
		defer os.RemoveAll(staging)
		staged := filepath.Join(staging, filepath.Base(abs))
		dest, err := openDestination(env, abs)
		if err != nil {
			return tools.Errorf("%v", err)
		}
		defer dest.root.Close()
		before, err := dest.destinationStat()
		if err != nil {
			return tools.Errorf("%v", err)
		}
		counter := &progressCounter{env: env}
		handled, err := t.Via.Download(ctx, args.URL, staged, func(done, total int64) {
			counter.done, counter.total = done, total
			counter.report(false)
		})
		if handled {
			if err != nil {
				return tools.Errorf("%s couldn't download it: %v", t.Via.Name(), err)
			}
			file, err := os.Open(staged)
			if err != nil {
				return tools.Errorf("open staged download: %v", err)
			}
			defer file.Close()
			size, err := dest.saveDownload(ctx, before, file)
			if err != nil {
				return tools.Errorf("save staged download: %v", err)
			}
			counter.report(true)
			return tools.Result{Output: fmt.Sprintf("Downloaded %s to %s with %s.", byteCount(size), tools.DisplayPath(env, abs), t.Via.Name())}
		}
	}
	size, err := t.download(ctx, env, args.URL, abs)
	if err != nil {
		return tools.Errorf("download failed: %v", err)
	}
	return tools.Result{Output: fmt.Sprintf("Downloaded %s to %s.", byteCount(size), tools.DisplayPath(env, abs))}
}

// download writes the body to a temporary file beside abs, then moves it
// into place.
func (t DownloadFile) download(ctx context.Context, env tools.Env, target, abs string) (int64, error) {
	dest, err := openDestination(env, abs)
	if err != nil {
		return 0, err
	}
	defer dest.root.Close()
	before, err := dest.destinationStat()
	if err != nil {
		return 0, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("User-Agent", tools.FetchUserAgent)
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
	counter := &progressCounter{env: env, total: resp.ContentLength}
	n, err := dest.saveDownload(ctx, before, io.TeeReader(resp.Body, counter))
	if err == nil {
		counter.report(true)
	}
	return n, err
}

func (dest fileDestination) destinationStat() (os.FileInfo, error) {
	info, err := dest.root.Lstat(dest.rel)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err == nil && !info.Mode().IsRegular() {
		return nil, fmt.Errorf("download target is not a regular file")
	}
	return info, err
}

func (dest fileDestination) saveDownload(ctx context.Context, before os.FileInfo, src io.Reader) (int64, error) {
	tmp, name, err := dest.stage(0o600)
	if err != nil {
		return 0, err
	}
	defer dest.root.Remove(name)
	count, err := io.Copy(tmp, src)
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = ctx.Err()
	}
	if err != nil {
		return count, err
	}
	after, err := dest.destinationStat()
	if err != nil {
		return count, err
	}
	if (before == nil) != (after == nil) || (before != nil && after != nil &&
		(!os.SameFile(before, after) || before.Size() != after.Size() || !before.ModTime().Equal(after.ModTime()))) {
		return count, fmt.Errorf("the destination changed during the download")
	}
	return count, dest.root.Rename(name, dest.rel)
}

// progressCounter reports the bytes read so far.
type progressCounter struct {
	env   tools.Env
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
	if !final && time.Since(c.last) < tools.ProgressEvery {
		return
	}
	c.last = time.Now()
	p := tools.Progress{Fraction: -1, Detail: byteCount(c.done)}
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
