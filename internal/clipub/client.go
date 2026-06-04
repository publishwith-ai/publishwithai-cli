// Package clipub is a thin HTTP client over the publishwith.ai /api/v1/* REST
// surface. It mirrors the single MCP tool: the generic /call endpoint forwards
// an action plus arguments and returns the handler's raw JSON, so the CLI stays
// at full feature parity with MCP with zero schema drift.
package clipub

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// DefaultBaseURL is the production endpoint.
const DefaultBaseURL = "https://publishwith.ai"

// Client talks to the publishwith.ai REST API with a Bearer API key.
type Client struct {
	BaseURL string
	APIKey  string
	HTTP    *http.Client
}

// NewClient builds a Client. A nil httpClient uses http.DefaultClient. The
// base URL has any trailing slash trimmed so path joins stay clean.
func NewClient(baseURL, apiKey string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return &Client{BaseURL: strings.TrimRight(baseURL, "/"), APIKey: apiKey, HTTP: httpClient}
}

// FromEnv builds a Client from the environment. The API key is read from
// PUBLISHWITHAI_API_KEY (required, never a flag, so it never lands in shell
// history). The base URL defaults to DefaultBaseURL and can be overridden with
// PUBLISHWITHAI_BASE_URL (for local testing).
func FromEnv() (*Client, error) {
	key := os.Getenv("PUBLISHWITHAI_API_KEY")
	if key == "" {
		return nil, fmt.Errorf("PUBLISHWITHAI_API_KEY is not set")
	}
	base := os.Getenv("PUBLISHWITHAI_BASE_URL")
	if base == "" {
		base = DefaultBaseURL
	}
	return NewClient(base, key, nil), nil
}

// APIError is a structured error returned by the API (a ToolError envelope).
type APIError struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	Message string `json:"message"`
	Hint    string `json:"hint"`
}

func (e *APIError) Error() string {
	if e.Hint != "" {
		return fmt.Sprintf("%s: %s (%s)", e.Code, e.Message, e.Hint)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// PublishReq is the body for POST /api/v1/publish (an upsert).
type PublishReq struct {
	Name        string         `json:"name"`
	Mode        string         `json:"mode,omitempty"`
	Description string         `json:"description,omitempty"`
	Files       map[string]any `json:"files,omitempty"`
	Manifest    string         `json:"manifest,omitempty"`
	Templates   map[string]any `json:"templates,omitempty"`
}

// Call invokes any action via the generic dispatcher and returns the raw JSON
// result. The action is merged into the argument map under "action".
func (c *Client) Call(action string, args map[string]any) (json.RawMessage, error) {
	body := make(map[string]any, len(args)+1)
	for k, v := range args {
		body[k] = v
	}
	body["action"] = action
	return c.do(http.MethodPost, "/api/v1/call", body)
}

// Publish upserts an artifact and returns the raw publishResponse JSON.
func (c *Client) Publish(req PublishReq) (json.RawMessage, error) {
	return c.do(http.MethodPost, "/api/v1/publish", req)
}

// ListArtifacts returns the raw JSON array of the caller's artifacts.
func (c *Client) ListArtifacts(query string) (json.RawMessage, error) {
	p := "/api/v1/artifacts"
	if query != "" {
		p += "?query=" + url.QueryEscape(query)
	}
	return c.do(http.MethodGet, p, nil)
}

// Search returns the raw JSON search results.
func (c *Client) Search(q string, limit int) (json.RawMessage, error) {
	v := url.Values{}
	v.Set("q", q)
	if limit > 0 {
		v.Set("limit", strconv.Itoa(limit))
	}
	return c.do(http.MethodGet, "/api/v1/search?"+v.Encode(), nil)
}

// Share creates a share link for the given slug and returns the raw JSON.
func (c *Client) Share(slug string, body map[string]any) (json.RawMessage, error) {
	return c.do(http.MethodPost, "/api/v1/artifacts/"+url.PathEscape(slug)+"/share", body)
}

func (c *Client) do(method, path string, body any) (json.RawMessage, error) {
	var buf io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		buf = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, c.BaseURL+path, buf)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)

	if resp.StatusCode >= 400 {
		var te APIError
		if json.Unmarshal(raw, &te) == nil && te.Code != "" {
			te.Status = resp.StatusCode
			return nil, &te
		}
		return nil, fmt.Errorf("http %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	return raw, nil
}
