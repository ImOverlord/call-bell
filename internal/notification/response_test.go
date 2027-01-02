package notification_test

import (
	"ImOverlord/call-bell/internal/metrics"
	"ImOverlord/call-bell/internal/notification"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/prometheus/client_golang/prometheus/testutil"
)

// notifyError returns the error text of a notification to a server that answers
// 403 with the body. The suffix is added to the server's URL.
func notifyError(
	t *testing.T,
	newNotification func(string, *http.Client) notification.Notification,
	suffix, body string,
) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()

	err := newNotification(server.URL+suffix, server.Client()).Notify(t.Context(), "hello")
	if err == nil {
		t.Fatal("expected an error")
	}
	return err.Error()
}

func TestNotifyErrorStatus(t *testing.T) {
	providers := map[string]func(string, *http.Client) notification.Notification{
		"Slack":  notification.NewSlackNotification,
		"Ntfy":   notification.NewNtfyNotification,
		"Chatto": notification.NewChattoNotification,
	}
	for name, newNotification := range providers {
		t.Run(name, func(t *testing.T) {
			failed := testutil.ToFloat64(metrics.NotificationErrorCount)
			sent := testutil.ToFloat64(metrics.NotificationSuccessCount)

			got := notifyError(t, newNotification, "/s3cret", "no access to s3cret\n")
			if want := name + " Error: 403 Forbidden: no access to ***"; got != want {
				t.Errorf("error = %q, want %q", got, want)
			}
			if got = notifyError(t, newNotification, "/s3cret", ""); got != name+" Error: 403 Forbidden" {
				t.Errorf("error without a body = %q", got)
			}

			if diff := testutil.ToFloat64(metrics.NotificationErrorCount) - failed; diff != 2 {
				t.Errorf("error count increased by %v, want 2", diff)
			}
			if diff := testutil.ToFloat64(metrics.NotificationSuccessCount) - sent; diff != 0 {
				t.Errorf("success count increased by %v, want 0", diff)
			}
		})
	}
}

func TestNotifySuccessCount(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer server.Close()
	failed := testutil.ToFloat64(metrics.NotificationErrorCount)
	sent := testutil.ToFloat64(metrics.NotificationSuccessCount)

	if err := notification.NewNtfyNotification(server.URL, server.Client()).
		Notify(t.Context(), "hello"); err != nil {
		t.Fatalf("Notify: %v", err)
	}
	if diff := testutil.ToFloat64(metrics.NotificationSuccessCount) - sent; diff != 1 {
		t.Errorf("success count increased by %v, want 1", diff)
	}
	if diff := testutil.ToFloat64(metrics.NotificationErrorCount) - failed; diff != 0 {
		t.Errorf("error count increased by %v, want 0", diff)
	}
}

func TestNotifyErrorRedactsBody(t *testing.T) {
	tests := map[string]struct {
		suffix, body, want string
	}{
		"path":            {"/T1/s3cret", "bad /T1/s3cret", "bad /T1/***"},
		"escaped slashes": {"/T1/s3cret", `bad \/T1\/s3cret`, `bad \/T1\/***`},
		"other case":      {"/s3cret", "bad S3CRET", "bad ***"},
		"query value":     {"/?auth=s3cret", "bad auth s3cret", "bad auth ***"},
		"bare query":      {"/?s3cret", "bad s3cret", "bad ***"},
		"decoded":         {"/s3%20cret", "bad s3 cret", "bad ***"},
		"URL escaped":     {"/s3%2fcret", "bad s3%2Fcret", "bad ***"},
		"HTML escaped":    {"/s3&cret", "bad s3&amp;cret", "bad ***"},
		"JSON escaped":    {"/s3&cret", `bad s3\u0026cret`, "bad ***"},
		"overlapping":     {"/s3cr/s3cret", "bad s3cret", "bad ***"},
		"short parts": {
			"/a?priority=5", "unauthorized: bad token, code 45015", "unauthorized: bad token, code 45015",
		},
		"shortest hidden part": {"/abc/abcd", "bad abc abcd", "bad abc ***"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := notifyError(t, notification.NewSlackNotification, tt.suffix, tt.body)
			if want := "Slack Error: 403 Forbidden: " + tt.want; got != want {
				t.Errorf("error = %q, want %q", got, want)
			}
		})
	}
}

func TestNotifyErrorRedactsLogin(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, password, _ := r.BasicAuth()
		http.Error(w, password+" "+r.Header.Get("Authorization"), http.StatusUnauthorized)
	}))
	defer server.Close()

	logins := map[string]string{
		"long password":                      "bell:s3cret",
		"one-character password":             "bell:7",
		"one-character password, short user": "me:7",
	}
	for name, login := range logins {
		t.Run(name, func(t *testing.T) {
			url := strings.Replace(server.URL, "http://", "http://"+login+"@", 1)
			err := notification.NewNtfyNotification(url, server.Client()).Notify(t.Context(), "hello")
			if want := "Ntfy Error: 401 Unauthorized: *** Basic ***"; err == nil || err.Error() != want {
				t.Errorf("error = %v, want %q", err, want)
			}
		})
	}
}

func TestNotifyErrorIgnoresStatusText(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		conn, _, err := http.NewResponseController(w).Hijack()
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.Close()
		_, _ = conn.Write([]byte("HTTP/1.1 404 no s3cret\r\nContent-Length: 0\r\nConnection: close\r\n\r\n"))
	}))
	defer server.Close()

	err := notification.NewSlackNotification(server.URL+"/s3cret", server.Client()).Notify(t.Context(), "hello")
	if want := "Slack Error: 404 Not Found"; err == nil || err.Error() != want {
		t.Errorf("error = %v, want %q", err, want)
	}
}

func TestNotifyErrorLimitsBody(t *testing.T) {
	const secret = "s3cret-0123456789"
	bodies := map[string]string{
		"long":                                             strings.Repeat("x", 10000),
		"multi-byte characters":                            "x" + strings.Repeat("\u00e9", 5000),
		"credential crossing the logged length":            strings.Repeat("x", 195) + secret,
		"only credentials, cut by the read limit":          strings.Repeat(secret, 1000),
		"padding, then a credential cut by the read limit": strings.Repeat(" ", 4090) + secret,
	}
	for name, body := range bodies {
		t.Run(name, func(t *testing.T) {
			got := notifyError(t, notification.NewSlackNotification, "/"+secret, body)
			reason := strings.TrimPrefix(got, "Slack Error: 403 Forbidden")
			if len(reason) > len(": ")+200 {
				t.Errorf("reason is %d bytes long", len(reason))
			}
			if !utf8.ValidString(reason) {
				t.Errorf("reason is not valid UTF-8: %q", reason)
			}
			if strings.Contains(reason, "s3") {
				t.Errorf("reason leaks a part of the credential: %q", reason)
			}
		})
	}
}
