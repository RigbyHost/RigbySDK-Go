package rigbysdk

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const defaultBaseURL = "https://api.rigby.host"

type SDKError struct {
	Status int
	Body   string
}

func (e *SDKError) Error() string {
	return fmt.Sprintf("rigby api error: status %d: %s", e.Status, e.Body)
}

type Client struct {
	baseURL    string
	httpClient *http.Client
	token      string
}

type Option func(*Client)

func WithBaseURL(url string) Option {
	return func(c *Client) {
		c.baseURL = strings.TrimRight(url, "/")
	}
}

func WithHTTPClient(client *http.Client) Option {
	return func(c *Client) {
		c.httpClient = client
	}
}

func WithTimeout(d time.Duration) Option {
	return func(c *Client) {
		if c.httpClient != nil {
			c.httpClient.Timeout = d
		}
	}
}

func NewClient(token string, opts ...Option) *Client {
	c := &Client{
		baseURL: defaultBaseURL,
		token:   token,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

type requestEnvelope struct {
	Json any `json:"json"`
}

type responseEnvelope struct {
	Json any `json:"json"`
}

func (c *Client) Call(path []string, data any) (any, error) {
	if len(path) == 0 {
		return nil, fmt.Errorf("path is required")
	}

	url := strings.TrimRight(c.baseURL, "/") + "/" + strings.Join(path, "/")
	payload := requestEnvelope{Json: data}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &SDKError{Status: resp.StatusCode, Body: string(respBody)}
	}

	if len(respBody) == 0 {
		return nil, nil
	}

	var env responseEnvelope
	if err := json.Unmarshal(respBody, &env); err == nil && env.Json != nil {
		return env.Json, nil
	}

	var generic any
	if err := json.Unmarshal(respBody, &generic); err != nil {
		// Return raw body if JSON decoding fails.
		return string(respBody), nil
	}

	return generic, nil
}
