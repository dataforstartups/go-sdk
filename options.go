package dataforstartups

import (
	"context"
	"net/http"
	"strings"
	"time"
)

// Option configures a Client created with NewClient or NewClientFromEnv.
type Option func(*Client)

// WithBaseURL overrides the default API base URL (https://api.dataforstartups.io).
func WithBaseURL(baseURL string) Option {
	return func(c *Client) {
		trimmed := strings.TrimRight(strings.TrimSpace(baseURL), "/")
		if trimmed != "" {
			c.baseURL = trimmed
		}
	}
}

// WithHTTPClient sets a custom *http.Client for outbound API requests.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) {
		if httpClient != nil {
			c.httpClient = httpClient
		}
	}
}

// WithMaxRetries sets the maximum number of retry attempts for safe reads
// (GET endpoints and POST /v1/datasets/{dataset}/query). Negative values are clamped to 0.
func WithMaxRetries(maxRetries int) Option {
	return func(c *Client) {
		if maxRetries < 0 {
			maxRetries = 0
		}
		c.maxRetries = maxRetries
	}
}

// WithMaxRetryDelay sets the maximum delay tolerated before retrying a rate-limited
// or transient error. If a server sends a Retry-After header exceeding this duration,
// the client fails fast with the rate-limit error instead of sleeping early.
func WithMaxRetryDelay(delay time.Duration) Option {
	return func(c *Client) {
		if delay < 0 {
			delay = 0
		}
		c.maxRetryDelay = delay
	}
}

// WithSleep overrides the sleep function used between retry attempts (primarily for testing).
func WithSleep(sleep func(context.Context, time.Duration) error) Option {
	return func(c *Client) {
		if sleep != nil {
			c.sleep = sleep
		}
	}
}

// WithToken sets the Bearer token used in the Authorization header.
func WithToken(token string) Option {
	return func(c *Client) {
		c.token = strings.TrimSpace(token)
	}
}

// WithAPIKey is an alias for WithToken.
func WithAPIKey(apiKey string) Option {
	return WithToken(apiKey)
}

// WithUserAgent overrides the default User-Agent header sent on requests.
func WithUserAgent(userAgent string) Option {
	return func(c *Client) {
		trimmed := strings.TrimSpace(userAgent)
		if trimmed != "" {
			c.userAgent = trimmed
		}
	}
}
