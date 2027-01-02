package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"ImOverlord/call-bell/internal/button"
	"ImOverlord/call-bell/internal/config"
	"ImOverlord/call-bell/internal/notification"
	"ImOverlord/call-bell/internal/responses"

	"github.com/labstack/echo/v5"
)

// countingNotification counts the notifications instead of sending them.
type countingNotification struct {
	calls atomic.Int32
}

func (n *countingNotification) Notify(context.Context, string) error {
	n.calls.Add(1)
	return nil
}

func newTestServer(t *testing.T, service notification.Notification) *echo.Echo {
	t.Helper()
	confs := []config.Buttons{{Type: "hungry"}}
	defaultResponses, err := responses.Load(responsesPath)
	if err != nil {
		t.Fatal(err)
	}
	buttons, err := button.NewMap(confs, defaultResponses)
	if err != nil {
		t.Fatal(err)
	}
	return newServer(confs, buttons, service)
}

func TestNotifyRejectsCrossSite(t *testing.T) {
	t.Parallel()
	const host = "bell.example.com"
	tests := map[string]struct {
		headers map[string]string
		allowed bool
	}{
		"same origin": {
			map[string]string{"Sec-Fetch-Site": "same-origin", "Origin": "https://" + host}, true,
		},
		"same origin behind a proxy that rewrites Host": {
			map[string]string{"Sec-Fetch-Site": "same-origin", "Origin": "https://public.example.com"}, true,
		},
		"same origin over plain HTTP": {
			map[string]string{"Origin": "http://" + host}, true,
		},
		"htmx over plain HTTP behind a proxy that rewrites Host": {
			map[string]string{"Origin": "http://public.example.com", "HX-Request": "true"}, true,
		},
		"script without browser headers": {nil, true},
		"cross-site": {
			map[string]string{"Sec-Fetch-Site": "cross-site", "Origin": "https://evil.example"}, false,
		},
		"cross-site with the htmx header": {
			map[string]string{
				"Sec-Fetch-Site": "cross-site", "Origin": "https://evil.example", "HX-Request": "true",
			}, false,
		},
		"another subdomain": {
			map[string]string{"Sec-Fetch-Site": "same-site", "Origin": "https://other.example.com"}, false,
		},
		"cross-site over plain HTTP": {
			map[string]string{"Origin": "http://evil.example"}, false,
		},
		"opaque origin": {
			map[string]string{"Origin": "null"}, false,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			service := &countingNotification{}
			e := newTestServer(t, service)
			req := httptest.NewRequest(http.MethodPost, "/notify?type=hungry", nil)
			req.Host = host
			for key, value := range tt.headers {
				req.Header.Set(key, value)
			}
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			want := http.StatusForbidden
			if tt.allowed {
				want = http.StatusOK
			}
			if rec.Code != want {
				t.Errorf("status = %d, want %d", rec.Code, want)
			}
			if notified := service.calls.Load() > 0; notified != tt.allowed {
				t.Errorf("notified = %t, want %t", notified, tt.allowed)
			}
		})
	}
}

func TestNotifyDoesNotGrantPreflight(t *testing.T) {
	t.Parallel()
	e := newTestServer(t, &countingNotification{})
	req := httptest.NewRequest(http.MethodOptions, "/notify", nil)
	req.Header.Set("Origin", "http://evil.example")
	req.Header.Set("Access-Control-Request-Method", http.MethodPost)
	req.Header.Set("Access-Control-Request-Headers", "hx-request")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("Access-Control-Allow-Origin = %q, want none", got)
	}
}
