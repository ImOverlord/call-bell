package notification_test

import (
	"ImOverlord/call-bell/internal/notification"
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSlackNotifyPayload(t *testing.T) {
	messages := map[string]string{
		"plain":     "Food has been requested",
		"quotes":    `say "hi"`,
		"backslash": `C:\temp\new`,
		"newline":   "first line\nsecond line",
		"emoji":     "Hungry 😮😋",
	}
	for name, msg := range messages {
		t.Run(name, func(t *testing.T) {
			var body []byte
			var contentType string
			server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				body, _ = io.ReadAll(r.Body)
				contentType = r.Header.Get("Content-Type")
			}))
			defer server.Close()

			if err := notification.NewSlackNotification(server.URL, server.Client()).
				Notify(t.Context(), msg); err != nil {
				t.Fatalf("Notify: %v", err)
			}

			var got map[string]any
			if err := json.Unmarshal(body, &got); err != nil {
				t.Fatalf("invalid JSON %q: %v", body, err)
			}
			if want := map[string]any{"text": "@channel " + msg}; !maps.Equal(got, want) {
				t.Errorf("payload = %v, want %v", got, want)
			}
			if contentType != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", contentType)
			}
		})
	}
}
