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

func renderPage(t *testing.T, confs ...config.Buttons) string {
	t.Helper()
	var page bytes.Buffer
	if err := newTemplates().Render(nil, &page, "index", State{Buttons: confs}); err != nil {
		t.Fatal(err)
	}
	return page.String()
}

// The URL in the page must lead back to its own button, whatever its type contains.
func TestPageButtonMatchesItsType(t *testing.T) {
	t.Parallel()
	hxPost := regexp.MustCompile(`hx-post="([^"]*)"`)
	hxIndicator := regexp.MustCompile(`hx-indicator="([^"]*)"`)
	for _, buttonType := range []string{"hungry", "a&b c", "food & drink", "a+b", "50%", "caf\u00e9#1"} {
		t.Run(buttonType, func(t *testing.T) {
			t.Parallel()
			conf := config.Buttons{Type: buttonType}
			page := renderPage(t, conf)
			match := hxPost.FindStringSubmatch(page)
			if match == nil {
				t.Fatalf("no hx-post in %q", page)
			}
			// htmx drops the call if this is not a valid CSS selector.
			indicator := hxIndicator.FindStringSubmatch(page)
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

func TestPageElementIDsDoNotContainType(t *testing.T) {
	t.Parallel()
	const buttonType = "a&b caf\u00e9"
	page := renderPage(t, config.Buttons{Type: buttonType})
	elementIDs := regexp.MustCompile(`\sid="([^"]*)"`).FindAllStringSubmatch(page, -1)
	if len(elementIDs) == 0 {
		t.Fatalf("no element id in %q", page)
	}
	for _, id := range elementIDs {
		if strings.Contains(html.UnescapeString(id[1]), buttonType) {
			t.Errorf("element id %q contains the button type", id[1])
		}
	}
}
