package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// Load reads settings from path. A missing file yields the defaults.
func Load(path string) (Settings, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Default(), nil
	}
	if err != nil {
		return Default(), fmt.Errorf("read settings: %w", err)
	}
	loaded := Default()
	if err := json.Unmarshal(data, &loaded); err != nil {
		// The defaults are saved over the file at the next change: keep
		// the broken one, so hand edits with a typo aren't lost.
		backup := path + ".broken"
		if copyErr := os.WriteFile(backup, data, 0o600); copyErr != nil {
			return Default(), fmt.Errorf("parse settings %s: %w (and couldn't keep a copy: %v)", path, err, copyErr)
		}
		return Default(), fmt.Errorf("parse settings %s: %w; the file was kept as %s", path, err, backup)
	}
	loaded.migrate()
	loaded.fillDefaults()
	return loaded, nil
}

// Save writes settings to path atomically, so a crash mid-write never
// leaves a truncated file.
func Save(path string, s Settings) error {
	data, err := Encode(s)
	if err != nil {
		return err
	}
	return WriteFileAtomic(path, data)
}

// Encode returns settings as written to the settings file.
func Encode(s Settings) ([]byte, error) {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode settings: %w", err)
	}
	return data, nil
}
