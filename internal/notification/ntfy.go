package notification

import (
	"ImOverlord/call-bell/internal/metrics"
	"context"
	"fmt"
	"net/http"
	"strings"
)

type Ntfy struct {
	URL    string
	Client *http.Client
}

func NewNtfyNotification(url string, client *http.Client) Notification {
	return &Ntfy{
		URL:    url,
		Client: client,
	}
}

func (ntfy *Ntfy) Notify(ctx context.Context, msg string) error {
	payload := strings.NewReader(msg)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ntfy.URL, payload)
	if err != nil {
		metrics.NotificationErrorCount.Inc()
		return redactURL(err)
	}

	req.Header.Add("Title", "Call Bell")
	req.Header.Add("Priority", "urgent")
	req.Header.Add("Tags", "warning")
	res, err := ntfy.Client.Do(req)
	if err != nil {
		metrics.NotificationErrorCount.Inc()
		return redactURL(err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		metrics.NotificationErrorCount.Inc()
		return fmt.Errorf("Ntfy Error %d: %s", res.StatusCode, res.Status)
	}

	metrics.NotificationSuccessCount.Inc()
	return nil
}
