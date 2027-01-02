package notification

import (
	"ImOverlord/call-bell/internal/metrics"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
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

func (slack *Slack) Notify(ctx context.Context, msg string) error {
	payload, err := json.Marshal(slackPayload{Text: "@channel " + msg})
	if err != nil {
		metrics.NotificationErrorCount.Inc()
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, slack.URL, bytes.NewReader(payload))
	if err != nil {
		metrics.NotificationErrorCount.Inc()
		return redactURL(err)
	}

	req.Header.Add("Content-Type", "application/json")
	res, err := slack.Client.Do(req)
	if err != nil {
		metrics.NotificationErrorCount.Inc()
		return redactURL(err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		metrics.NotificationErrorCount.Inc()
		return fmt.Errorf("Slack Error %d: %s", res.StatusCode, res.Status)
	}

	metrics.NotificationSuccessCount.Inc()
	return nil
}
