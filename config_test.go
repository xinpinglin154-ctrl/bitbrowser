package bitbrowser

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows APPDATA discovery")
	}
	root := t.TempDir()
	t.Setenv("APPDATA", root)
	dir := filepath.Join(root, "BitBrowser")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, data, url, token string
	}{
		{"older config", `{"localServerAddress":"http://127.0.0.1:54345"}`, "http://127.0.0.1:54345", ""},
		{"enabled", `{"localServerAddress":"http://127.0.0.1:55000/","enableAuth":true,"authToken":"test-key"}`, "http://127.0.0.1:55000", "test-key"},
		{"reset", `{"localServerAddress":"http://127.0.0.1:55000","enableAuth":true,"authToken":"new-key"}`, "http://127.0.0.1:55000", "new-key"},
		{"disabled with old token", `{"localServerAddress":"http://127.0.0.1:55000","enableAuth":false,"authToken":"new-key"}`, "http://127.0.0.1:55000", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(tc.data), 0600); err != nil {
				t.Fatal(err)
			}
			got, err := LoadConfig()
			if err != nil || got.BaseURL != tc.url || got.Token != tc.token {
				t.Fatalf("unexpected URL, token or read error: %v", err)
			}
		})
	}
}

func TestInvalidConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if _, err := ReadConfig(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected missing file error, got %v", err)
	}
	for _, data := range []string{
		`{`, `{}`, `{"localServerAddress":"bad address"}`,
		`{"localServerAddress":"http://127.0.0.1:99999"}`,
		`{"localServerAddress":"https://example.com"}`,
		`{"localServerAddress":"http://127.0.0.1:54345","enableAuth":true}`,
	} {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := ReadConfig(path); err == nil {
			t.Errorf("accepted invalid test input %s", data)
		}
	}
}
