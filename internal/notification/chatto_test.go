package notification_test

import (
	"ImOverlord/call-bell/internal/notification"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestChattoNotify(t *testing.T) {
	var body, roomID, contentType string
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		body = string(raw)
		roomID = r.URL.Query().Get("room_id")
		contentType = r.Header.Get("Content-Type")
	}))
	defer server.Close()

	err := notification.NewChattoNotification(server.URL+"?room_id=R1", server.Client()).
		Notify(t.Context(), `say "food"`)
	if err != nil {
		t.Fatalf("Notify: %v", err)
	}
	if want := `{"text":"@all say \"food\""}`; body != want {
		t.Errorf("body = %s, want %s", body, want)
	}
	if roomID != "R1" || contentType != "application/json" {
		t.Errorf("room_id = %q, Content-Type = %q", roomID, contentType)
	}
}

func TestChattoNotifyErrorStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "invalid_token", http.StatusUnauthorized)
	}))
	defer server.Close()

	if err := notification.NewChattoNotification(server.URL, server.Client()).
		Notify(t.Context(), "hello"); err == nil ||
		!strings.Contains(err.Error(), "invalid_token") {
		t.Fatalf("expected an error with the reason, got %v", err)
	}
}

func TestChattoNotifyDoesNotLeakCredential(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	server.Close()

	err := notification.NewChattoNotification(server.URL+"/webhooks/incoming/s3cret", http.DefaultClient).
		Notify(t.Context(), "hello")
	if err == nil {
		t.Fatal("expected an error")
	}
	if strings.Contains(err.Error(), "s3cret") {
		t.Errorf("error leaks the credential: %v", err)
	}
}
