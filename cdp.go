package bitbrowser

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

// DialCDP opens a dedicated WebSocket to the browser. The caller owns the socket.
func (c Connection) DialCDP(ctx context.Context) (*websocket.Conn, error) {
	if _, err := connection(c.WebSocketURL, c.HTTPURL); err != nil {
		return nil, err
	}
	conn, _, err := websocket.Dial(ctx, c.WebSocketURL, &websocket.DialOptions{HTTPClient: localHTTP})
	return conn, err
}

// IsHeadless reads the browser's actual launch arguments via CDP. It returns an
// error when the browser does not expose Browser.getBrowserCommandLine.
func (c Connection) IsHeadless(ctx context.Context) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	conn, err := c.DialCDP(ctx)
	if err != nil {
		return false, err
	}
	defer conn.CloseNow()
	if err := wsjson.Write(ctx, conn, map[string]any{"id": 1, "method": "Browser.getBrowserCommandLine"}); err != nil {
		return false, err
	}
	for {
		var reply struct {
			ID     int
			Error  *struct{}
			Result struct{ Arguments []string }
		}
		if err := wsjson.Read(ctx, conn, &reply); err != nil {
			return false, err
		}
		if reply.ID != 1 {
			continue
		}
		if reply.Error != nil || reply.Result.Arguments == nil {
			return false, errors.New("browser did not expose its launch arguments; headless mode is unknown")
		}
		for _, arg := range reply.Result.Arguments {
			if arg == "--" {
				break
			}
			if arg == "--headless" || strings.HasPrefix(arg, "--headless=") {
				return true, nil
			}
		}
		return false, nil
	}
}
