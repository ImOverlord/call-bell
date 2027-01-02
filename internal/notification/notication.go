package notification

import (
	"ImOverlord/call-bell/internal/metrics"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// requestTimeout covers a whole request to a provider, including reading the response.
const requestTimeout = 10 * time.Second

type Notification interface {
	Notify(ctx context.Context, msg string) error
}

// NewHTTPClient returns the client shared by the providers. Unlike
// http.DefaultClient, it gives up when a provider does not answer.
func NewHTTPClient() *http.Client {
	return &http.Client{Timeout: requestTimeout}
}

// countResult counts a notification as sent or failed and returns its error unchanged.
func countResult(err error) error {
	if err != nil {
		metrics.NotificationErrorCount.Inc()
		return err
	}
	metrics.NotificationSuccessCount.Inc()
	return nil
}

// redactURL drops the request URL from an error, so the credential is not logged.
func redactURL(err error) error {
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return fmt.Errorf("notification request failed: %w", urlErr.Err)
	}
	return err
}
