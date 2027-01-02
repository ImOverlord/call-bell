package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"ImOverlord/call-bell/internal/button"
	"ImOverlord/call-bell/internal/config"

	"github.com/labstack/echo/v5"
)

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
			buttons, err := button.NewMap([]config.Buttons{{Type: "hungry"}}, nil)
			if err != nil {
				t.Fatal(err)
			}
			notified := false
			e := echo.New()
			e.POST("/notify", withButton(buttons, func(c *echo.Context, _ *button.Button) error {
				notified = true
				return c.NoContent(http.StatusOK)
			}), rejectCrossSite())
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
			if notified != tt.allowed {
				t.Errorf("notified = %t, want %t", notified, tt.allowed)
			}
		})
	}
}

// A granted preflight would let other sites send the HX-Request header.
func TestNotifyDoesNotGrantPreflight(t *testing.T) {
	t.Parallel()
	e := echo.New()
	e.POST("/notify", func(c *echo.Context) error { return c.NoContent(http.StatusOK) }, rejectCrossSite())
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
