package httpclient

import (
	"context"
	"net/http"
)

// Client defines the common HTTP operations used for communication
// between microservices.
type Client interface {
	Do(ctx context.Context, method string, url string, body []byte, headers map[string]string) (*http.Response, error)
	CloseIdleConnections()
}

// Config contains the settings required to create the shared HTTP client.
type Config struct {
	TimeoutSeconds int
	MaxRetries     int
}
