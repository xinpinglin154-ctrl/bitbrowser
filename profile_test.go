package bitbrowser

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProfileRouteDirectPort(t *testing.T) {
	for _, tc := range []struct {
		name, mode, field, want string
		ok                      bool
	}{
		{"missing", "noproxy", "", "", true},
		{"null", "noproxy", `,"port":null`, "", true},
		{"empty", "noproxy", `,"port":""`, "", true},
		{"zero", "noproxy", `,"port":0`, "0", true},
		{"quoted zero", "noproxy", `,"port":"0"`, "0", true},
		{"disabled port", "noproxy", `,"port":"22"`, "22", true},
		{"ssh", "ssh", `,"port":22`, "22", true},
		{"quoted ssh", "ssh", `,"port":"22"`, "22", true},
		{"empty ssh", "ssh", `,"port":""`, "", false},
		{"invalid direct", "noproxy", `,"port":"invalid"`, "", false},
		{"wrong value", "noproxy", `,"port":{}`, "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/browser/detail" || r.Method != "POST" {
					t.Error("wrong route lookup")
				}
				fmt.Fprintf(w, `{"success":true,"data":{"id":"w","name":"Test Shop","groupId":"g","proxyType":%q%s}}`, tc.mode, tc.field)
			}))
			defer srv.Close()
			client, err := NewClient(Config{BaseURL: srv.URL})
			if err != nil {
				t.Fatal(err)
			}
			route, err := client.ProfileRoute(context.Background(), "w")
			if (err == nil) != tc.ok {
				t.Fatal(route, err)
			}
			if tc.ok && (string(route.Port) != tc.want || route.ID != "w" || route.Name != "Test Shop" || route.GroupID != "g" || route.ProxyType != tc.mode) {
				t.Fatal(route)
			}
		})
	}
}

func TestProfileRouteRejectsAnotherWindow(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"success":true,"data":{"id":"other","proxyType":"noproxy","port":""}}`)
	}))
	defer srv.Close()
	c, err := NewClient(Config{BaseURL: srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = c.ProfileRoute(context.Background(), "w"); err == nil {
		t.Fatal("accepted another window")
	}
}
