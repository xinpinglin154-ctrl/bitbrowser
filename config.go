// Package bitbrowser discovers the local BitBrowser API and controls browser windows.
package bitbrowser

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Config holds the Local API base URL and the token for the x-api-key header.
// Token is empty when authentication is disabled.
type Config struct {
	BaseURL string
	Token   string `json:"-"`
}

// LoadConfig reads the current user's BitBrowser configuration.
// On Windows the file is %APPDATA%\BitBrowser\config.json.
func LoadConfig() (Config, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return Config{}, fmt.Errorf("locate BitBrowser config: %w", err)
	}
	return ReadConfig(filepath.Join(dir, "BitBrowser", "config.json"))
}

// ReadConfig loads a specific BitBrowser config.json, for example from a test environment.
func ReadConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	var file struct {
		Address    string `json:"localServerAddress"`
		EnableAuth bool   `json:"enableAuth"`
		AuthToken  string `json:"authToken"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return Config{}, fmt.Errorf("invalid BitBrowser config in %s: %w", path, err)
	}
	address, err := url.Parse(file.Address)
	if err != nil || !validLocalAddress(address) {
		return Config{}, errors.New("invalid BitBrowser localServerAddress: expected a loopback HTTP(S) base URL")
	}
	config := Config{BaseURL: strings.TrimRight(file.Address, "/")}
	if file.EnableAuth {
		if strings.TrimSpace(file.AuthToken) == "" {
			return Config{}, errors.New("BitBrowser authentication is enabled but authToken is empty")
		}
		config.Token = file.AuthToken
	}
	return config, nil
}

func validLocalAddress(u *url.URL) bool {
	if (u.Scheme != "http" && u.Scheme != "https") || u.User != nil ||
		(u.Path != "" && u.EscapedPath() != "/") || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return false
	}
	if port := u.Port(); port != "" {
		n, err := strconv.ParseUint(port, 10, 16)
		if err != nil || n == 0 {
			return false
		}
	}
	return localHost(u)
}

func localHost(u *url.URL) bool {
	return strings.EqualFold(u.Hostname(), "localhost") || net.ParseIP(u.Hostname()).IsLoopback()
}
