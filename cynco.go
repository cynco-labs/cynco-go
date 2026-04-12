// Package cynco provides the official Go SDK for the Cynco API.
package cynco

import (
	"net/http"
	"os"
	"time"
)

const defaultBaseURL = "https://api.cynco.io"

// Client is the Cynco API client.
type Client struct {
	apiKey  string
	baseURL string
	http    *http.Client
}

// Option configures the Cynco client.
type Option func(*Client)

// WithBaseURL sets a custom API base URL.
func WithBaseURL(url string) Option {
	return func(c *Client) {
		c.baseURL = url
	}
}

// WithTimeout sets the HTTP client timeout.
func WithTimeout(d time.Duration) Option {
	return func(c *Client) {
		c.http.Timeout = d
	}
}

// New creates a new Cynco API client.
// If apiKey is empty, it reads from the CYNCO_API_KEY environment variable.
func New(apiKey string, opts ...Option) *Client {
	if apiKey == "" {
		apiKey = os.Getenv("CYNCO_API_KEY")
	}

	c := &Client{
		apiKey:  apiKey,
		baseURL: defaultBaseURL,
		http: &http.Client{
			Timeout: 30 * time.Second,
		},
	}

	for _, opt := range opts {
		opt(c)
	}

	return c
}
