package notification

import (
	"ImOverlord/call-bell/internal/metrics"
	"context"
	"fmt"
	"net/http"
	"strings"
)

type Slack struct {
	URL    string
	Client *http.Client
}

func NewSlackNotification(url string, client *http.Client) Notification {
	return &Slack{
		URL:    url,
		Client: client,
	}
}

func (slack *Slack) Notify(ctx context.Context, msg string) error {
	text := fmt.Sprintf("{\n  \"text\": \"@channel %s\",\n  \"success\": \"true\"\n}", msg)
	payload := strings.NewReader(text)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, slack.URL, payload)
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
