package notification

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
)

// Chatto posts to a Chatto incoming webhook. The URL holds the webhook
// credential and the destination room as the room_id query parameter.
type Chatto struct {
	URL    string
	Client *http.Client
}

func NewChattoNotification(url string, client *http.Client) Notification {
	return &Chatto{
		URL:    url,
		Client: client,
	}
}

// Notify sends the message to the Chatto webhook and counts the result.
// The error does not include the notification URL.
func (chatto *Chatto) Notify(ctx context.Context, msg string) error {
	return countResult(chatto.send(ctx, msg))
}

// send posts the message to the Chatto webhook.
func (chatto *Chatto) send(ctx context.Context, msg string) error {
	// @all is Chatto's equivalent of @channel: it mentions every room member.
	payload, err := json.Marshal(map[string]string{"text": "@all " + msg})
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, chatto.URL, bytes.NewReader(payload))
	if err != nil {
		return redactURL(err)
	}

	req.Header.Add("Content-Type", "application/json")
	return post(chatto.Client, req, "Chatto")
}
