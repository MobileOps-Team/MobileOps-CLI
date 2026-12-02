package client

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type received struct {
	mu     sync.Mutex
	bodies []string
}

func (r *received) add(body string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.bodies = append(r.bodies, body)
	return len(r.bodies)
}

func (r *received) all() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.bodies...)
}

// testServer answers after slowFor requests have each waited longer than the
// client's timeout, with status for every request.
func testServer(t *testing.T, slowFor, status int) (*Client, *received) {
	t.Helper()
	got := &received{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if got.add(string(body)) <= slowFor {
			time.Sleep(400 * time.Millisecond)
		}
		w.WriteHeader(status)
		io.WriteString(w, `{"_id":"abc"}`)
	}))
	t.Cleanup(srv.Close)
	c := NewWithKeys(srv.URL, "access", "secret")
	c.httpClient.Timeout = 150 * time.Millisecond
	return c, got
}

func TestWriteThatTimesOutAfterSendingIsNotRetried(t *testing.T) {
	c, got := testServer(t, 1, http.StatusOK)

	_, err := c.Post("work-requests", map[string]interface{}{"work_request": map[string]interface{}{"description": "Bilge pump"}})

	var unconfirmed *UnconfirmedWriteError
	if !errors.As(err, &unconfirmed) || !strings.Contains(err.Error(), "POST /api/work-requests was sent but not confirmed (it timed out)") {
		t.Fatalf("want an unconfirmed write, got %v", err)
	}
	time.Sleep(400 * time.Millisecond)
	if n := len(got.all()); n != 1 {
		t.Errorf("server got the write %d times, want 1", n)
	}
}

type failFirstAttempt struct{ attempts atomic.Int32 }

func (f *failFirstAttempt) RoundTrip(r *http.Request) (*http.Response, error) {
	if f.attempts.Add(1) == 1 {
		io.ReadAll(r.Body)
		return nil, errors.New("dial tcp: connection refused")
	}
	return http.DefaultTransport.RoundTrip(r)
}

func TestWriteThatWasNeverSentIsRetriedWithItsBody(t *testing.T) {
	c, got := testServer(t, 0, http.StatusOK)
	c.httpClient.Transport = &failFirstAttempt{}

	if _, err := c.Post("shifts", map[string]interface{}{"shift": map[string]interface{}{"user_id": "u1"}}); err != nil {
		t.Fatal(err)
	}
	if bodies := got.all(); len(bodies) != 1 || bodies[0] != `{"shift":{"user_id":"u1"}}` {
		t.Errorf("server got %q, want the full body once", bodies)
	}
}

func TestReadsRetryAfterATimeout(t *testing.T) {
	for name, read := range map[string]func(*Client) error{
		"GET": func(c *Client) error { _, err := c.Get("work-requests", nil); return err },
		"Query": func(c *Client) error {
			_, err := c.Query("events/search", nil, map[string]interface{}{"job_ids": []string{"j1"}})
			return err
		},
	} {
		c, got := testServer(t, 1, http.StatusOK)
		if err := read(c); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		time.Sleep(400 * time.Millisecond)
		if n := len(got.all()); n != 2 {
			t.Errorf("%s: server got %d requests, want 2", name, n)
		}
	}
}

func TestServerErrorOnAWriteIsUnconfirmed(t *testing.T) {
	c, _ := testServer(t, 0, http.StatusInternalServerError)

	var unconfirmed *UnconfirmedWriteError
	if _, err := c.Delete("shifts/abc"); !errors.As(err, &unconfirmed) || !strings.Contains(err.Error(), "(the server answered HTTP 500)") {
		t.Errorf("delete: want an unconfirmed write, got %v", err)
	}
	var apiErr *ApiError
	if _, err := c.Get("shifts/abc", nil); errors.As(err, &unconfirmed) || !errors.As(err, &apiErr) {
		t.Errorf("get: want a plain API error, got %v", err)
	}
}
