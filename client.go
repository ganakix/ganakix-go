// Package ganakix is a thin client for the Ganakix astrology API: one method
// per route, the standard library only.
//
// The HTTP call behind every method puts the key in the Authorization header,
// sends and reads JSON, and returns an *Error for any reply that is not a
// success. No retry, no cache. Pass your own *http.Client to change the
// transport (a test, a proxy, timeouts).
package ganakix

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
)

// DefaultBaseURL is the API's address.
const DefaultBaseURL = "https://api.ganakix.com/v1"

// Version is this client's version.
const Version = "0.1.0"

// Envelope is the API's success reply as sent: success, version,
// request_id, timestamp and data.
type Envelope = map[string]any

// Query holds a GET route's optional query parameters. Unset ones are left out.
type Query = map[string]any

// Client calls the API. Create one with New and share it.
type Client struct {
	apiKey  string
	baseURL string
	http    *http.Client
}

// Option configures a Client.
type Option func(*Client)

// WithBaseURL replaces DefaultBaseURL.
func WithBaseURL(u string) Option { return func(c *Client) { c.baseURL = u } }

// WithHTTPClient replaces http.DefaultClient.
func WithHTTPClient(h *http.Client) Option { return func(c *Client) { c.http = h } }

// New returns a client for the key. The key is never logged or printed.
func New(apiKey string, opts ...Option) (*Client, error) {
	if apiKey == "" {
		return nil, errors.New("ganakix: apiKey is required")
	}
	c := &Client{apiKey: apiKey, baseURL: DefaultBaseURL, http: http.DefaultClient}
	for _, o := range opts {
		o(c)
	}
	return c, nil
}

// String never shows the key.
func (c *Client) String() string { return fmt.Sprintf("ganakix.Client(%s)", c.baseURL) }

// CallOption sets something on one call.
type CallOption func(*callOptions)

type callOptions struct{ requestID string }

// WithRequestID sends x-request-id, to find the call in support.
func WithRequestID(id string) CallOption { return func(o *callOptions) { o.requestID = id } }

// Error is a reply that is not a success: the HTTP status, and the API's
// error code and message when it sent them.
type Error struct {
	Status    int
	Code      string
	Message   string
	RequestID string
	Body      any
}

func (e *Error) Error() string {
	s := fmt.Sprintf("ganakix: %d", e.Status)
	if e.Code != "" {
		s += " " + e.Code
	}
	if e.Message != "" {
		s += ": " + e.Message
	}
	return s
}

var pathParam = regexp.MustCompile(`\{(\w+)\}`)

// BuildURL fills the path parameters and appends the set query values, in name order.
func BuildURL(baseURL, path string, pathParams map[string]string, query Query) (string, error) {
	var missing string
	filled := pathParam.ReplaceAllStringFunc(path, func(m string) string {
		name := m[1 : len(m)-1]
		v := pathParams[name]
		if v == "" {
			missing = name
		}
		return url.PathEscape(v)
	})
	if missing != "" {
		return "", fmt.Errorf("ganakix: missing path parameter %s", missing)
	}
	keys := make([]string, 0, len(query))
	for k, v := range query {
		if v != nil {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, url.QueryEscape(k)+"="+strings.ReplaceAll(url.QueryEscape(fmt.Sprint(query[k])), "+", "%20"))
	}
	u := strings.TrimRight(baseURL, "/") + filled
	if len(parts) > 0 {
		u += "?" + strings.Join(parts, "&")
	}
	return u, nil
}

func (c *Client) call(ctx context.Context, method, path string, pathParams map[string]string, query Query, body any, opts []CallOption) (Envelope, error) {
	var o callOptions
	for _, f := range opts {
		f(&o)
	}
	u, err := BuildURL(c.baseURL, path, pathParams, query)
	if err != nil {
		return nil, err
	}
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "ganakix-go/"+Version)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if o.requestID != "" {
		req.Header.Set("X-Request-Id", o.requestID)
	}
	res, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	var parsed any
	if len(raw) > 0 && json.Unmarshal(raw, &parsed) != nil {
		parsed = string(raw)
	}
	if res.StatusCode < 200 || res.StatusCode > 299 {
		e := &Error{Status: res.StatusCode, RequestID: res.Header.Get("X-Request-Id"), Body: parsed}
		if m, ok := parsed.(map[string]any); ok {
			if inner, ok := m["error"].(map[string]any); ok {
				e.Code, _ = inner["code"].(string)
				e.Message, _ = inner["message"].(string)
			}
		}
		return nil, e
	}
	env, _ := parsed.(map[string]any)
	return env, nil
}
