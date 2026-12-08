package tools

import "testing"

func TestCanonicalWindowsPath(t *testing.T) {
	for path, want := range map[string]string{
		`C:\Users\me\x`:                `C:\Users\me\x`,
		`\\?\C:\Users\me\.ssh\id_rsa`:  `C:\Users\me\.ssh\id_rsa`,
		`\\.\C:\Users\me\x`:            `C:\Users\me\x`,
		`\\server\share\x`:             `\\server\share\x`,
		`\\?\UNC\server\share\x`:       "",
		`\\.\PhysicalDrive0`:           "",
		`\\localhost\C$\Users\me\.ssh`: "",
		`\\127.0.0.1\c$\x`:             "",
		`\\myhost\C$\Users`:            "",
	} {
		got, err := canonicalWindowsPath(path)
		if want == "" {
			if err == nil {
				t.Errorf("%s: got %s, want refused", path, got)
			}
			continue
		}
		if err != nil || got != want {
			t.Errorf("%s: got %q, %v; want %q", path, got, err, want)
		}
	}
}
