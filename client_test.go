package bitbrowser

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

func TestWindowLifecycle(t *testing.T) {
	for _, mode := range []struct {
		name     string
		headless bool
		readArgs bool
	}{
		{"visible", false, true}, {"headless", true, true}, {"unknown", false, false},
	} {
		t.Run(mode.name, func(t *testing.T) {
			debugger := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("x-api-key") != "" {
					t.Error("API key forwarded to CDP")
				}
				switch r.URL.Path {
				case "/json/version":
					if r.Method != "GET" {
						t.Errorf("unexpected method %s", r.Method)
					}
					fmt.Fprintf(w, `{"webSocketDebuggerUrl":"ws://%s/devtools/browser/test"}`, r.Host)
				case "/devtools/browser/test":
					socket, err := websocket.Accept(w, r, nil)
					if err != nil {
						t.Error(err)
						return
					}
					defer socket.CloseNow()
					var command struct {
						ID     int
						Method string
					}
					if err := wsjson.Read(r.Context(), socket, &command); err != nil {
						t.Error(err)
						return
					}
					if command.ID != 1 || command.Method != "Browser.getBrowserCommandLine" {
						t.Error("incorrect CDP command")
					}
					reply := map[string]any{"id": command.ID}
					if mode.readArgs {
						args := []string{"chrome"}
						if mode.headless {
							args = append(args, "--headless=new")
						}
						reply["result"] = map[string]any{"arguments": args}
					} else {
						reply["error"] = map[string]any{"code": -32000}
					}
					if err := wsjson.Write(r.Context(), socket, reply); err != nil {
						t.Error(err)
					}
				default:
					http.NotFound(w, r)
				}
			}))
			defer debugger.Close()
			addr, _ := url.Parse(debugger.URL)
			api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "POST" || r.Header.Get("x-api-key") != "test-key" {
					t.Error("bad Local API request")
				}
				var payload struct {
					ID   string
					Args []string
				}
				if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
					t.Error(err)
					return
				}
				if r.URL.Path != "/browser/ports" && payload.ID != "test-profile" {
					t.Error("wrong window")
				}
				switch r.URL.Path {
				case "/browser/open":
					if mode.headless && strings.Join(payload.Args, " ") != "--headless" || !mode.headless && len(payload.Args) != 0 {
						t.Error("unexpected launch args")
					}
					fmt.Fprintf(w, `{"success":true,"data":{"ws":"ws://%s/devtools/browser/test","http":"%s"}}`, addr.Host, addr.Host)
				case "/browser/ports":
					fmt.Fprintf(w, `{"success":true,"data":{"test-profile":%q}}`, addr.Port())
				case "/browser/close":
					fmt.Fprint(w, `{"success":true}`)
				default:
					http.NotFound(w, r)
				}
			}))
			defer api.Close()
			client, err := NewClient(Config{BaseURL: api.URL, Token: "test-key"})
			if err != nil {
				t.Fatal(err)
			}
			ctx := context.Background()
			opened, err := client.OpenWindow(ctx, "test-profile", OpenOptions{Headless: mode.headless})
			if err != nil {
				t.Fatal(err)
			}
			running, err := client.RunningConnection(ctx, "test-profile")
			if err != nil || running != opened || running.HTTPURL != debugger.URL {
				t.Fatalf("CDP discovery mismatch: %v", err)
			}
			headless, err := running.IsHeadless(ctx)
			if mode.readArgs != (err == nil) || headless != mode.headless {
				t.Fatalf("IsHeadless = %v, %v", headless, err)
			}
			if _, err := client.RunningConnection(ctx, "closed"); !errors.Is(err, ErrWindowNotRunning) {
				t.Fatalf("missing profile: %v", err)
			}
			if err := client.CloseWindow(ctx, "test-profile"); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestOpenFailure(t *testing.T) {
	for _, body := range []string{`{"success":false,"msg":"profile unavailable"}`, `{"success":true,"data":{}}`} {
		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("x-api-key") != "" {
				t.Error("unexpected API key")
			}
			fmt.Fprint(w, body)
		}))
		client, err := NewClient(Config{BaseURL: api.URL})
		if err != nil {
			t.Fatal(err)
		}
		_, err = client.OpenWindow(context.Background(), "test", OpenOptions{})
		api.Close()
		if err == nil {
			t.Error("expected failure")
		}
	}
}
