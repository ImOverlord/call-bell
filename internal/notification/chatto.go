package notification

import (
	"ImOverlord/call-bell/internal/metrics"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// maxReasonBytes limits how much of an error response is kept.
const maxReasonBytes = 200

// Chatto posts to a Chatto incoming webhook. The URL holds the webhook
// credential and the destination room as the room_id query parameter.
type Chatto struct {
	URL string
}

func NewChattoNotification(url string) Notification {
	return &Chatto{
		URL: url,
	}
}

func (chatto *Chatto) Notify(msg string) error {
	if err := chatto.send(msg); err != nil {
		metrics.NotificationErrorCount.Inc()
		return err
	}

	metrics.NotificationSuccessCount.Inc()
	return nil
}

func (chatto *Chatto) send(msg string) error {
	// @all is Chatto's equivalent of @channel: it mentions every room member.
	payload, err := json.Marshal(map[string]string{"text": "@all " + msg})
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, chatto.URL, bytes.NewReader(payload))
	if err != nil {
		return redactURL(err)
	}

	req.Header.Add("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return redactURL(err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		// The body names the cause, such as channel_not_found.
		reason, _ := io.ReadAll(io.LimitReader(res.Body, maxReasonBytes))
		return fmt.Errorf("Chatto Error: %s: %s", res.Status, strings.TrimSpace(string(reason)))
	}
	return nil
}

// redactURL drops the request URL from an error, so the credential is not logged.
func redactURL(err error) error {
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return fmt.Errorf("Chatto request failed: %w", urlErr.Err)
	}
	return err
}
