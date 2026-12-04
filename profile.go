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
