package notification

import (
	"context"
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

// Notify sends the message to the ntfy topic and counts the result.
// The error does not include the notification URL.
func (ntfy *Ntfy) Notify(ctx context.Context, msg string) error {
	return countResult(ntfy.send(ctx, msg))
}

// send posts the message to the ntfy topic.
func (ntfy *Ntfy) send(ctx context.Context, msg string) error {
	payload := strings.NewReader(msg)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ntfy.URL, payload)
	if err != nil {
		return redactURL(err)
	}

	req.Header.Add("Title", "Call Bell")
	req.Header.Add("Priority", "urgent")
	req.Header.Add("Tags", "warning")
	return post(ntfy.Client, req, "Ntfy")
}
