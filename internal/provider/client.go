// HTTP client for the Savannaa API. Thin wrapper over net/http that
// stamps the right headers (x-api-key, x-region) on every request so
// resource code can stay short.
//
// Errors are returned as *APIError carrying the HTTP status + body so
// resource code can render useful diagnostics in `terraform plan/apply`.
package provider

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	BaseURL string
	APIKey  string
	Project string
	Region  string
	HTTP    *http.Client
}

type APIError struct {
	Status int
	Body   string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("savannaa API returned %d: %s", e.Status, e.Body)
}

// versionedPath pins every call to the versioned API surface. The unversioned
// aliases still work but answer with Deprecation / Sunset headers (sunset
// 2027-09-22), so the provider asks for /api/v1 explicitly and keeps working
// when they are withdrawn. Resources keep writing plain "/api/…" paths.
func versionedPath(path string) string {
	switch {
	case strings.HasPrefix(path, "/api/v1/"), strings.HasPrefix(path, "/auth/v1/"):
		return path
	case strings.HasPrefix(path, "/api/"):
		return "/api/v1/" + strings.TrimPrefix(path, "/api/")
	case strings.HasPrefix(path, "/auth/"):
		return "/auth/v1/" + strings.TrimPrefix(path, "/auth/")
	}
	return path
}

func NewClient(baseURL, apiKey, project, region string) *Client {
	// Defensive: customers who set SWS_API_URL=http://savannaa.com hit
	// connect-refused on port 80 (prod only exposes 443). Force https
	// for any savannaa.com / *.savannaa.com base URL.
	baseURL = strings.TrimRight(baseURL, "/")
	if strings.HasPrefix(baseURL, "http://") && strings.Contains(baseURL, "savannaa.com") {
		baseURL = "https://" + strings.TrimPrefix(baseURL, "http://")
	}
	return &Client{
		BaseURL: baseURL,
		APIKey:  apiKey,
		Project: project,
		Region:  region,
		HTTP:    &http.Client{Timeout: 600 * time.Second},
	}
}

// Do issues an authenticated request. `path` is appended to BaseURL
// (start it with /). `body` is JSON-encoded; pass nil for GET/DELETE.
// `out` is JSON-decoded from the response body; pass nil to skip.
//
// Returns *APIError for non-2xx responses so callers can surface the
// upstream message in Terraform diagnostics.
func (c *Client) Do(method, path string, body, out any) error {
	var reqBody io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request body: %w", err)
		}
		reqBody = bytes.NewReader(b)
	}

	req, err := http.NewRequest(method, c.BaseURL+versionedPath(path), reqBody)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("x-api-key", c.APIKey)
	req.Header.Set("x-region", c.Region)
	req.Header.Set("Accept", "application/json")
	if reqBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("http %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()

	rawBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return &APIError{Status: resp.StatusCode, Body: string(rawBody)}
	}
	if out != nil && len(rawBody) > 0 {
		if err := json.Unmarshal(rawBody, out); err != nil {
			return fmt.Errorf("decode response: %w (body: %s)", err, rawBody)
		}
	}
	return nil
}
