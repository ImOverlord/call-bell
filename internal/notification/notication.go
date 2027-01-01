package notification

import (
	"context"
	"net/http"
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
