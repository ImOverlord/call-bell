package main

import (
	"bytes"
	"html"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"ImOverlord/call-bell/internal/button"
	"ImOverlord/call-bell/internal/config"

	"github.com/labstack/echo/v5"
)

// postNotify returns the status and the type of the button that was called, if any.
func postNotify(t *testing.T, target string, confs ...config.Buttons) (int, string) {
	t.Helper()
	buttons, err := button.NewMap(confs, nil)
	if err != nil {
		t.Fatal(err)
	}
	called := ""
	e := echo.New()
	e.POST("/notify", withButton(buttons, func(c *echo.Context, btn *button.Button) error {
		called = btn.Type
		return c.NoContent(http.StatusOK)
	}))
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, target, nil))
	return rec.Code, called
}

func TestNotifyType(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		target string
		status int
		called string
	}{
		"known":   {"/notify?type=hungry", http.StatusOK, "hungry"},
		"missing": {"/notify", http.StatusBadRequest, ""},
		"empty":   {"/notify?type=", http.StatusBadRequest, ""},
		"unknown": {"/notify?type=hungri", http.StatusNotFound, ""},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			status, called := postNotify(t, tt.target, config.Buttons{Type: "hungry"})
			if status != tt.status {
				t.Errorf("status = %d, want %d", status, tt.status)
			}
			if called != tt.called {
				t.Errorf("called button %q, want %q", called, tt.called)
			}
		})
	}
}

// The URL in the page must lead back to its own button, whatever its type contains.
func TestPageButtonMatchesItsType(t *testing.T) {
	t.Parallel()
	hxPost := regexp.MustCompile(`hx-post="([^"]*)"`)
	hxIndicator := regexp.MustCompile(`hx-indicator="([^"]*)"`)
	for _, buttonType := range []string{"hungry", "food & drink", "a+b", "50%", "caf\u00e9#1"} {
		t.Run(buttonType, func(t *testing.T) {
			t.Parallel()
			conf := config.Buttons{Type: buttonType}
			var page bytes.Buffer
			if err := newTemplates().Render(nil, &page, "index", State{Buttons: []config.Buttons{conf}}); err != nil {
				t.Fatal(err)
			}
			match := hxPost.FindStringSubmatch(page.String())
			if match == nil {
				t.Fatalf("no hx-post in %q", page.String())
			}
			// htmx drops the call if this is not a valid CSS selector.
			indicator := hxIndicator.FindStringSubmatch(page.String())
			if indicator == nil || strings.Contains(html.UnescapeString(indicator[1]), buttonType) {
				t.Errorf("hx-indicator is missing or depends on the type: %q", indicator)
			}
			target := html.UnescapeString(match[1])
			if status, called := postNotify(t, target, conf); status != http.StatusOK || called != buttonType {
				t.Errorf("POST %s: status %d, called button %q", target, status, called)
			}
		})
	}
}
