package notification_test

import (
	"ImOverlord/call-bell/internal/metrics"
	"ImOverlord/call-bell/internal/notification"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestNewHTTPClientTimeout(t *testing.T) {
	if got := notification.NewHTTPClient().Timeout; got != 10*time.Second {
		t.Errorf("Timeout = %s, want 10s", got)
	}
}

func TestNotifyTimeout(t *testing.T) {
	providers := map[string]func(string, *http.Client) notification.Notification{
		"slack":  notification.NewSlackNotification,
		"ntfy":   notification.NewNtfyNotification,
		"chatto": notification.NewChattoNotification,
	}
	for name, newNotification := range providers {
		t.Run(name, func(t *testing.T) {
			release := make(chan struct{})
			server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
				<-release
			}))
			defer server.Close()
			// Runs before server.Close, which waits for the handler to return.
			defer close(release)

			client := &http.Client{Timeout: 50 * time.Millisecond}
			before := testutil.ToFloat64(metrics.NotificationErrorCount)

			err := newNotification(server.URL+"/s3cret", client).Notify(t.Context(), "hello")

			var netErr net.Error
			if !errors.As(err, &netErr) || !netErr.Timeout() {
				t.Fatalf("expected a timeout error, got %v", err)
			}
			if strings.Contains(err.Error(), "s3cret") {
				t.Errorf("error leaks the credential: %v", err)
			}
			if got := testutil.ToFloat64(metrics.NotificationErrorCount) - before; got != 1 {
				t.Errorf("notification_error_total increased by %v, want 1", got)
			}
		})
	}
}
