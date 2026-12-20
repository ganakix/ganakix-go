package ganakix

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

// The client against a mock transport: no network, no key.

const key = "test-key-not-real"

type seen struct {
	method, url, auth, requestID, body string
}

type mock struct {
	status int
	reply  any
	calls  []seen
}

func (m *mock) RoundTrip(r *http.Request) (*http.Response, error) {
	var b []byte
	if r.Body != nil {
		b, _ = io.ReadAll(r.Body)
	}
	m.calls = append(m.calls, seen{r.Method, r.URL.String(), r.Header.Get("Authorization"), r.Header.Get("X-Request-Id"), string(b)})
	out, _ := json.Marshal(m.reply)
	h := http.Header{}
	h.Set("X-Request-Id", "req-1")
	return &http.Response{StatusCode: m.status, Header: h, Body: io.NopCloser(strings.NewReader(string(out)))}, nil
}

func client(t *testing.T, m *mock, base string) *Client {
	t.Helper()
	opts := []Option{WithHTTPClient(&http.Client{Transport: m})}
	if base != "" {
		opts = append(opts, WithBaseURL(base))
	}
	c, err := New(key, opts...)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestPostsJSONWithTheKey(t *testing.T) {
	m := &mock{status: 200, reply: map[string]any{"success": true, "data": map[string]any{"tithi": "made-up"}}}
	c := client(t, m, "https://mock.invalid/v1/")
	env, err := c.Panchanga(context.Background(), map[string]any{"datetime_utc": "2000-01-01T00:00:00Z"}, WithRequestID("abc"))
	if err != nil {
		t.Fatal(err)
	}
	if env["success"] != true {
		t.Fatalf("envelope %v", env)
	}
	s := m.calls[0]
	if s.method != "POST" || s.url != "https://mock.invalid/v1/panchanga" || s.auth != "Bearer "+key || s.requestID != "abc" {
		t.Fatalf("call %+v", s)
	}
	if s.body != `{"datetime_utc":"2000-01-01T00:00:00Z"}` {
		t.Fatalf("body %s", s.body)
	}
}

func TestPathAndQuery(t *testing.T) {
	m := &mock{status: 200, reply: map[string]any{"success": true}}
	c := client(t, m, "https://mock.invalid/v1")
	if _, err := c.TarotCardsCardID(context.Background(), "major 00/fool", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := c.LocationSearch(context.Background(), "made-up town", Query{"limit": 3}); err != nil {
		t.Fatal(err)
	}
	if got := m.calls[0].url; got != "https://mock.invalid/v1/tarot/cards/major%2000%2Ffool" {
		t.Fatalf("path %s", got)
	}
	if m.calls[0].body != "" {
		t.Fatal("GET sent a body")
	}
	if got := m.calls[1].url; got != "https://mock.invalid/v1/location/search?limit=3&q=made-up%20town" {
		t.Fatalf("query %s", got)
	}
}

func TestErrorCarriesTheCode(t *testing.T) {
	m := &mock{status: 422, reply: map[string]any{"error": map[string]any{"code": "INVALID_DATE", "message": "bad date"}}}
	c := client(t, m, "")
	_, err := c.BirthChart(context.Background(), map[string]any{})
	var e *Error
	if !errors.As(err, &e) || e.Status != 422 || e.Code != "INVALID_DATE" || e.RequestID != "req-1" {
		t.Fatalf("error %v", err)
	}
	if strings.Contains(err.Error(), key) || strings.Contains(c.String(), key) {
		t.Fatal("key shown")
	}
	if !strings.HasPrefix(m.calls[0].url, "https://api.ganakix.com/v1/birth-chart") {
		t.Fatalf("base %s", m.calls[0].url)
	}
	if _, err := New(""); err == nil {
		t.Fatal("empty key accepted")
	}
}
