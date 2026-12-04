package bitbrowser

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Client controls profiles through a local BitBrowser installation.
type Client struct {
	baseURL string
	token   string
}

var localHTTP = &http.Client{
	Timeout:       90 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// NewClient uses settings from LoadConfig, ReadConfig, or a local test server.
func NewClient(config Config) (*Client, error) {
	u, err := url.Parse(config.BaseURL)
	if err != nil || !validLocalAddress(u) {
		return nil, errors.New("invalid BitBrowser Local API base URL")
	}
	return &Client{baseURL: strings.TrimRight(config.BaseURL, "/"), token: config.Token}, nil
}

// OpenOptions controls a fresh launch. Existing processes retain their launch arguments.
type OpenOptions struct {
	Headless bool
}

// Connection contains the current browser-level CDP endpoint and HTTP debugger URL.
type Connection struct {
	WebSocketURL string
	HTTPURL      string
}

// OpenWindow starts the given profile or returns the existing browser's connection.
func (c *Client) OpenWindow(ctx context.Context, id string, opts OpenOptions) (Connection, error) {
	if strings.TrimSpace(id) == "" {
		return Connection{}, errors.New("missing BitBrowser window ID")
	}
	request := struct {
		ID   string   `json:"id"`
		Args []string `json:"args,omitempty"`
	}{ID: id}
	if opts.Headless {
		request.Args = []string{"--headless"}
	}
	var data struct {
		WS   string `json:"ws"`
		HTTP string `json:"http"`
	}
	if err := c.post(ctx, "/browser/open", request, &data); err != nil {
		return Connection{}, err
	}
	return connection(data.WS, data.HTTP)
}

// CloseWindow closes the specified profile and preserves its stored configuration.
func (c *Client) CloseWindow(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("missing BitBrowser window ID")
	}
	return c.post(ctx, "/browser/close", map[string]string{"id": id}, nil)
}

// ErrWindowNotRunning indicates that the requested profile has no active debugging port.
var ErrWindowNotRunning = errors.New("BitBrowser window is not running")

// RunningConnection discovers CDP for an already running window without opening it.
func (c *Client) RunningConnection(ctx context.Context, id string) (Connection, error) {
	if strings.TrimSpace(id) == "" {
		return Connection{}, errors.New("missing BitBrowser window ID")
	}
	var ports map[string]json.Number
	if err := c.post(ctx, "/browser/ports", struct{}{}, &ports); err != nil {
		return Connection{}, err
	}
	rawPort, ok := ports[id]
	if !ok {
		return Connection{}, ErrWindowNotRunning
	}
	port, err := strconv.ParseUint(rawPort.String(), 10, 16)
	if err != nil || port == 0 {
		return Connection{}, errors.New("invalid BitBrowser debugging port")
	}
	base := fmt.Sprintf("http://127.0.0.1:%d", port)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/json/version", nil)
	if err != nil {
		return Connection{}, err
	}
	var version struct {
		WS string `json:"webSocketDebuggerUrl"`
	}
	if err := readJSON(req, &version); err != nil {
		return Connection{}, err
	}
	return connection(version.WS, base)
}

func connection(ws, debugger string) (Connection, error) {
	u, err := url.Parse(ws)
	if err != nil || (u.Scheme != "ws" && u.Scheme != "wss") || !localHost(u) || u.User != nil || !strings.HasPrefix(u.Path, "/devtools/browser/") {
		return Connection{}, errors.New("invalid BitBrowser CDP WebSocket endpoint")
	}
	if !strings.Contains(debugger, "://") {
		debugger = "http://" + debugger
	}
	base, err := url.Parse(debugger)
	if err != nil || !validLocalAddress(base) {
		return Connection{}, errors.New("invalid BitBrowser debugger HTTP address")
	}
	return Connection{WebSocketURL: ws, HTTPURL: strings.TrimRight(debugger, "/")}, nil
}

func (c *Client) post(ctx context.Context, path string, payload, result any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.token != "" {
		req.Header.Set("x-api-key", c.token)
	}
	var reply struct {
		Success bool            `json:"success"`
		Msg     string          `json:"msg"`
		Data    json.RawMessage `json:"data"`
	}
	if err := readJSON(req, &reply); err != nil {
		return err
	}
	if !reply.Success {
		return fmt.Errorf("BitBrowser %s failed: %s", path, reply.Msg)
	}
	if result == nil {
		return nil
	}
	return json.Unmarshal(reply.Data, result)
}

func readJSON(req *http.Request, dest any) error {
	resp, err := localHTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("BitBrowser %s returned HTTP %d", req.URL.Path, resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(dest)
}
