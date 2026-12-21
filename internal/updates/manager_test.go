package updates

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"
	"testing/synctest"
	"time"
)

func TestUpdateLifecycle(t *testing.T) {
	dir := t.TempDir()
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		const tag = "v1.2.3"
		a := fixture(tag, "GoCode-1.2.3-universal.dmg", "installer")
		payload, err := json.Marshal(release{Tag: tag, Assets: []asset{a}})
		if err != nil {
			t.Fatal(err)
		}
		var checks, downloads int
		client := &http.Client{Transport: transport(func(req *http.Request) (*http.Response, error) {
			switch req.URL.String() {
			case latest:
				checks++
				return response(string(payload)), nil
			case a.URL:
				downloads++
				return response("installer"), nil
			}
			return nil, fmt.Errorf("unexpected URL %v", req.URL)
		})}
		queue := make(chan func(), 8)
		post := func(fn func()) { queue <- fn }
		if newManager(ctx, client, dir, post, "", "dmg") != nil || newManager(ctx, client, dir, post, "v1.0.0", "") != nil {
			t.Fatal("enabled updater for development or unsupported build")
		}
		m := newManager(ctx, client, dir, post, "v1.0.0", "dmg")
		drain := func() {
			t.Helper()
			for {
				synctest.Wait()
				select {
				case fn := <-queue:
					fn()
				default:
					if m.Busy {
						t.Fatal("manager stuck", m.Status)
					}
					return
				}
			}
		}
		m.SetAutomatic(true)
		m.Check() // A second request while busy must be coalesced.
		drain()
		if m.Version != tag || checks != 1 || downloads != 1 {
			t.Fatalf("startup: %d checks, %d downloads, %+v", checks, downloads, m)
		}
		time.Sleep(6 * time.Hour)
		drain()
		if checks != 2 || downloads != 1 {
			t.Fatalf("scheduled check did not reuse file: %d checks, %d downloads", checks, downloads)
		}
		m.SetAutomatic(false)
		time.Sleep(6 * time.Hour)
		drain()
		if checks != 2 {
			t.Fatal("unexpected check after opt-out")
		}

		path := m.ready.path
		if err := os.WriteFile(path, []byte("tampered!"), 0600); err != nil {
			t.Fatal(err)
		}
		m.Prepare(func(string) { t.Fatal("launched tampered update") })
		drain()
		if m.Version != "" || m.Status == "" {
			t.Fatal("tampered installer still ready")
		}
		m.Check()
		drain()
		var launched string
		m.Prepare(func(p string) { launched = p })
		drain()
		if launched != path || downloads != 2 || checks != 3 {
			t.Fatalf("manual retry launched %q after %d checks, %d downloads", launched, checks, downloads)
		}
	})
}
