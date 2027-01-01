package notification_test

import (
	"ImOverlord/call-bell/internal/notification"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNotifyDoesNotLeakCredential(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	server.Close()

	providers := map[string]func(string, *http.Client) notification.Notification{
		"slack": notification.NewSlackNotification,
		"ntfy":  notification.NewNtfyNotification,
	}
	urls := map[string]string{
		"refused connection": server.URL + "/s3cret",
		"invalid URL":        "http://127.0.0.1:port/s3cret",
	}
	for provider, newNotification := range providers {
		for name, url := range urls {
			t.Run(provider+" "+name, func(t *testing.T) {
				err := newNotification(url, http.DefaultClient).Notify(t.Context(), "hello")
				if err == nil {
					t.Fatal("expected an error")
				}
				if strings.Contains(err.Error(), "s3cret") {
					t.Errorf("error leaks the credential: %v", err)
				}
			})
		}
	}
}
