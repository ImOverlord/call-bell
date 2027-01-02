package notification

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
)

type Slack struct {
	URL    string
	Client *http.Client
}

// slackPayload is the body of a Slack or Mattermost incoming webhook request.
type slackPayload struct {
	Text string `json:"text"`
}

func NewSlackNotification(url string, client *http.Client) Notification {
	return &Slack{
		URL:    url,
		Client: client,
	}
}

// Notify sends the message to the Slack or Mattermost webhook and counts the result.
// The error does not include the notification URL.
func (slack *Slack) Notify(ctx context.Context, msg string) error {
	return countResult(slack.send(ctx, msg))
}

// send posts the message to the Slack or Mattermost webhook.
func (slack *Slack) send(ctx context.Context, msg string) error {
	payload, err := json.Marshal(slackPayload{Text: "@channel " + msg})
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, slack.URL, bytes.NewReader(payload))
	if err != nil {
		return redactURL(err)
	}

	req.Header.Add("Content-Type", "application/json")
	return post(slack.Client, req, "Slack")
}
