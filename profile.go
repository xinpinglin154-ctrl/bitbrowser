package bitbrowser

import (
	"context"
	"encoding/json"
	"errors"
)

// ProfileRoute is the non-secret subset of a window's local configuration.
type ProfileRoute struct {
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	GroupID   string      `json:"groupId"`
	ProxyType string      `json:"proxyType"`
	Host      string      `json:"host"`
	Port      json.Number `json:"port"`
}

// Direct profiles may return an empty string instead of a numeric proxy port.
// Retain strict numeric decoding for active proxies and other malformed values.
func (r *ProfileRoute) UnmarshalJSON(data []byte) error {
	type plain ProfileRoute
	var wire struct {
		plain
		Port json.RawMessage `json:"port"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	if wire.ProxyType == "noproxy" && string(wire.Port) == `""` {
		wire.plain.Port = ""
	} else if len(wire.Port) > 0 {
		if err := json.Unmarshal(wire.Port, &wire.plain.Port); err != nil {
			return errors.New("invalid BitBrowser profile port")
		}
	}
	*r = ProfileRoute(wire.plain)
	return nil
}

func (c *Client) ProfileRoute(ctx context.Context, id string) (ProfileRoute, error) {
	var route ProfileRoute
	if id == "" {
		return route, errors.New("missing window ID")
	}
	if err := c.post(ctx, "/browser/detail", map[string]string{"id": id}, &route); err != nil {
		return ProfileRoute{}, errors.New("BitBrowser profile lookup failed")
	}
	if route.ID != id {
		return ProfileRoute{}, errors.New("BitBrowser returned another profile")
	}
	return route, nil
}
