package updates

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"gocode/internal/settings"
)

const maxInstallerSize = 512 << 20

type installer struct {
	asset
	path string
}

// verify checks both the declared length and the digest GitHub computed
// when it received the release asset.
func (a asset) verify(src io.Reader, dst io.Writer) error {
	sum := sha256.New()
	n, err := io.Copy(io.MultiWriter(dst, sum), io.LimitReader(src, a.Size+1))
	if err != nil {
		return err
	}
	if n != a.Size || "sha256:"+hex.EncodeToString(sum.Sum(nil)) != a.Digest {
		return errors.New("installer verification failed")
	}
	return nil
}

func (i installer) verifyFile() error {
	info, err := os.Lstat(i.path)
	if err != nil || !info.Mode().IsRegular() || info.Size() != i.Size {
		return errors.New("installer missing or changed")
	}
	file, err := os.Open(i.path)
	if err != nil {
		return err
	}
	defer file.Close()
	return i.verify(file, io.Discard)
}

func (a asset) download(ctx context.Context, client *http.Client, dir string) (installer, error) {
	digest, err := hex.DecodeString(strings.TrimPrefix(a.Digest, "sha256:"))
	if !strings.HasPrefix(a.Digest, "sha256:") || err != nil || len(digest) != sha256.Size || a.Size <= 0 || a.Size > maxInstallerSize {
		return installer{}, errors.New("missing or invalid installer metadata")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return installer{}, err
	}
	// Keep only one installer per package type. A failed download leaves
	// the previous file intact, and restarts reuse a verified download.
	i := installer{asset: a, path: filepath.Join(dir, "GoCode-update"+filepath.Ext(a.Name))}
	if i.verifyFile() == nil {
		return i, nil
	}
	resp, err := get(ctx, client, a.URL)
	if err != nil {
		return installer{}, err
	}
	defer resp.Body.Close()
	err = settings.WriteFileAtomicFunc(i.path, func(dst io.Writer) error {
		return a.verify(resp.Body, dst)
	})
	return i, err
}
