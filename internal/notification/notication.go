package notification

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// requestTimeout covers a whole request to a provider, including reading the response.
// It must stay shorter than the time a shutdown waits for the current calls.
const requestTimeout = 8 * time.Second

type Notification interface {
	Notify(ctx context.Context, msg string) error
}

// NewHTTPClient returns the client shared by the providers. Unlike
// http.DefaultClient, it gives up when a provider does not answer.
func NewHTTPClient() *http.Client {
	return &http.Client{Timeout: requestTimeout}
}

// redactURL drops the request URL from an error, so the credential is not logged.
func redactURL(err error) error {
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return fmt.Errorf("notification request failed: %w", urlErr.Err)
	}
	return err
}
