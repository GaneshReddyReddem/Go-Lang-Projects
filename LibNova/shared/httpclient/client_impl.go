package httpclient

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"lms/shared/middleware"
)

// httpClient is the reusable implementation of the HTTP Client interface.
type httpClient struct {
	client     *http.Client
	maxRetries int
}

// NewClient creates a shared HTTP client using the supplied configuration.
func NewClient(config Config) (Client, error) {
	// Use sensible defaults when values are not provided.
	if config.TimeoutSeconds <= 0 {
		config.TimeoutSeconds = 5
	}

	if config.MaxRetries < 0 {
		return nil, fmt.Errorf("maximum retries cannot be negative")
	}

	// Create the HTTP client with a request timeout.
	client := &http.Client{
		Timeout: time.Duration(config.TimeoutSeconds) * time.Second,
	}

	return &httpClient{
		client:     client,
		maxRetries: config.MaxRetries,
	}, nil
}

// Do sends an HTTP request and safely retries eligible requests.
func (h *httpClient) Do(
	ctx context.Context,
	method string,
	url string,
	body []byte,
	headers map[string]string,
) (*http.Response, error) {
	method = strings.ToUpper(method)

	// Validate the HTTP method and destination.
	if method == "" {
		return nil, fmt.Errorf("HTTP method is required")
	}

	if url == "" {
		return nil, fmt.Errorf("request URL is required")
	}

	// Only safe methods can be retried automatically.
	canRetry := method == http.MethodGet ||
		method == http.MethodHead ||
		method == http.MethodOptions

	// POST, PUT, PATCH and DELETE are attempted only once.
	maxAttempts := 1
	if canRetry {
		maxAttempts += h.maxRetries
	}

	var lastErr error

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		// Stop immediately if the caller cancels the request.
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		// Create a fresh request for every attempt.
		request, err := http.NewRequestWithContext(
			ctx,
			method,
			url,
			bytes.NewReader(body),
		)
		if err != nil {
			return nil, fmt.Errorf("failed to create HTTP request: %w", err)
		}

		// Copy the caller-provided headers.
		for key, value := range headers {
			request.Header.Set(key, value)
		}

		// Set the JSON content type when a body is supplied.
		if body != nil && request.Header.Get("Content-Type") == "" {
			request.Header.Set("Content-Type", "application/json")
		}

		// Identify the expected response format.
		if request.Header.Get("Accept") == "" {
			request.Header.Set("Accept", "application/json")
		}

		// Propagate the original Correlation ID unchanged.
		correlationID := middleware.CorrelationIDFromContext(ctx)
		if correlationID != "" {
			request.Header.Set("X-Correlation-ID", correlationID)
		}

		// Send the request.
		response, err := h.client.Do(request)

		if err != nil {
			lastErr = err

			// Do not retry when the operation is not safe to repeat.
			if !canRetry || attempt == maxAttempts {
				return nil, fmt.Errorf("HTTP request failed: %w", err)
			}
		} else {
			// Retry only temporary gateway and service errors.
			shouldRetry := canRetry &&
				(response.StatusCode == http.StatusBadGateway ||
					response.StatusCode == http.StatusServiceUnavailable ||
					response.StatusCode == http.StatusGatewayTimeout)

			if !shouldRetry || attempt == maxAttempts {
				return response, nil
			}

			// Close the previous response before trying again.
			_ = response.Body.Close()
			lastErr = fmt.Errorf("temporary HTTP status: %d", response.StatusCode)
		}

		// Wait briefly before the next attempt.
		delay := time.Duration(attempt) * 100 * time.Millisecond

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(delay):
		}
	}

	return nil, fmt.Errorf("HTTP request failed after retries: %w", lastErr)
}

// CloseIdleConnections closes unused connections in the HTTP connection pool.
func (h *httpClient) CloseIdleConnections() {
	h.client.CloseIdleConnections()
}

// ReadResponseBody reads and closes an HTTP response body.
func ReadResponseBody(response *http.Response) ([]byte, error) {
	if response == nil || response.Body == nil {
		return nil, fmt.Errorf("HTTP response body is empty")
	}

	defer response.Body.Close()

	return io.ReadAll(response.Body)
}
