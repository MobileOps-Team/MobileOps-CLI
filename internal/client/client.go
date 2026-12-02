package client

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"strings"
	"sync/atomic"
	"time"

	"github.com/MobileOps-Team/mobileops-cli/internal/config"
	"github.com/MobileOps-Team/mobileops-cli/internal/version"
)

const (
	maxRetries    = 2
	retryInterval = 500 * time.Millisecond
	backoffFactor = 2
)

// Error types matching the Ruby CLI.

type AuthError struct {
	Message string
}

func (e *AuthError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return "Authentication failed. Run `mobileops auth login` to configure credentials."
}

type NotFoundError struct {
	Message string
}

func (e *NotFoundError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return "Resource not found."
}

type PermissionError struct {
	Message string
}

func (e *PermissionError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return "API key does not have permission for this operation."
}

type ApiError struct {
	Message string
	Status  int
}

func (e *ApiError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return "API request failed."
}

// UnconfirmedWriteError is a write that reached the server but got no
// success back (a timeout or a 5xx), so it may have gone through.
type UnconfirmedWriteError struct {
	Method string
	Path   string
	Cause  error
}

func (e *UnconfirmedWriteError) Error() string {
	reason := "the connection failed"
	var netErr net.Error
	var apiErr *ApiError
	switch {
	case errors.As(e.Cause, &netErr) && netErr.Timeout():
		reason = "it timed out"
	case errors.As(e.Cause, &apiErr):
		reason = fmt.Sprintf("the server answered HTTP %d", apiErr.Status)
	}
	return fmt.Sprintf("%s %s was sent but not confirmed (%s), so it may have gone through", e.Method, e.Path, reason)
}

func (e *UnconfirmedWriteError) Unwrap() error { return e.Cause }

// DryRun makes every write return a *DryRunRequest instead of sending it.
var DryRun bool

// DryRunRequest is the write that DryRun stopped before it was sent.
type DryRunRequest struct {
	Method string
	Path   string
	Query  map[string]string
	Body   map[string]interface{}
}

func (r *DryRunRequest) Error() string {
	return fmt.Sprintf("dry run: %s %s was not sent", r.Method, r.Path)
}

// Client is the MobileOps API client.
type Client struct {
	host       string
	accessKey  string
	secretKey  string
	httpClient *http.Client
}

// New creates a new Client. It can accept explicit credentials or load from config.
func New(host, accessKey, secretKey, environment string) (*Client, error) {
	env := environment
	if env == "" {
		env = config.CurrentEnvironment()
	}

	h := host
	ak := accessKey
	sk := secretKey

	if ak == "" || sk == "" {
		creds, err := config.Load(env)
		if err == nil && creds != nil {
			if h == "" {
				h = creds.Host
			}
			if ak == "" {
				ak = creds.AccessKey
			}
			if sk == "" {
				sk = creds.SecretKey
			}
		}
	}

	if h == "" {
		h = config.HostFor(env)
	}

	if ak == "" || sk == "" {
		return nil, &AuthError{}
	}

	return &Client{
		host:       h,
		accessKey:  ak,
		secretKey:  sk,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}, nil
}

// NewWithKeys creates a client with explicit keys (used during login validation).
func NewWithKeys(host, accessKey, secretKey string) *Client {
	return &Client{
		host:       host,
		accessKey:  accessKey,
		secretKey:  secretKey,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// Get performs a GET request to the API.
func (c *Client) Get(path string, params map[string]string) (map[string]interface{}, error) {
	apiPath := c.apiPath(path)
	u, err := url.Parse(c.host + apiPath)
	if err != nil {
		return nil, err
	}

	if len(params) > 0 {
		q := u.Query()
		for k, v := range params {
			q.Set(k, v)
		}
		u.RawQuery = q.Encode()
	}

	req, err := http.NewRequest("GET", u.String(), nil)
	if err != nil {
		return nil, err
	}
	c.setHeaders(req)

	return c.doWithRetry(req, true)
}

// Post performs a POST request to the API.
func (c *Client) Post(path string, body map[string]interface{}) (map[string]interface{}, error) {
	return c.mutate("POST", path, nil, body)
}

// Query performs a POST that only reads (search, availability, export), so
// DryRun still sends it.
func (c *Client) Query(path string, params map[string]string, body map[string]interface{}) (map[string]interface{}, error) {
	return c.send("POST", path, params, body, true)
}

// Put performs a PUT request to the API.
func (c *Client) Put(path string, body map[string]interface{}) (map[string]interface{}, error) {
	return c.mutate("PUT", path, nil, body)
}

// PutWithParams performs a PUT request that also carries query parameters
// (used by endpoints that scope the record by a parent ID in the query string).
func (c *Client) PutWithParams(path string, params map[string]string, body map[string]interface{}) (map[string]interface{}, error) {
	return c.mutate("PUT", path, params, body)
}

// Delete performs a DELETE request to the API.
func (c *Client) Delete(path string) (map[string]interface{}, error) {
	apiPath := c.apiPath(path)
	if DryRun {
		return nil, &DryRunRequest{Method: "DELETE", Path: apiPath}
	}
	u, err := url.Parse(c.host + apiPath)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("DELETE", u.String(), nil)
	if err != nil {
		return nil, err
	}
	c.setHeaders(req)

	return c.doWithRetry(req, false)
}

// DeleteWithBody performs a DELETE request that carries a JSON body.
func (c *Client) DeleteWithBody(path string, body map[string]interface{}) (map[string]interface{}, error) {
	return c.mutate("DELETE", path, nil, body)
}

func (c *Client) mutate(method, path string, params map[string]string, body map[string]interface{}) (map[string]interface{}, error) {
	if DryRun {
		return nil, &DryRunRequest{Method: method, Path: c.apiPath(path), Query: params, Body: body}
	}
	return c.send(method, path, params, body, false)
}

func (c *Client) send(method, path string, params map[string]string, body map[string]interface{}, read bool) (map[string]interface{}, error) {
	apiPath := c.apiPath(path)
	u, err := url.Parse(c.host + apiPath)
	if err != nil {
		return nil, err
	}

	if len(params) > 0 {
		q := u.Query()
		for k, v := range params {
			q.Set(k, v)
		}
		u.RawQuery = q.Encode()
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest(method, u.String(), bytes.NewReader(jsonBody))
	if err != nil {
		return nil, err
	}
	c.setHeaders(req)

	return c.doWithRetry(req, read)
}

func (c *Client) apiPath(path string) string {
	path = strings.TrimPrefix(path, "/")
	return "/api/" + path
}

func (c *Client) setHeaders(req *http.Request) {
	req.Header.Set("X-Api-Access-Key", c.accessKey)
	req.Header.Set("X-Api-Secret-Key", c.secretKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "mobileops-cli/"+version.Version)
}

// doWithRetry sends req, retrying network failures. A write is retried only
// when it never reached the server, so a retry cannot apply it twice; once it
// was sent, a timeout or a 5xx is an *UnconfirmedWriteError. Reads always retry.
func (c *Client) doWithRetry(req *http.Request, read bool) (map[string]interface{}, error) {
	var lastErr error
	interval := retryInterval

	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			time.Sleep(interval)
			interval *= backoffFactor
		}

		var sent atomic.Bool
		trace := &httptrace.ClientTrace{WroteRequest: func(info httptrace.WroteRequestInfo) {
			if info.Err == nil {
				sent.Store(true)
			}
		}}
		attemptReq := req.Clone(httptrace.WithClientTrace(req.Context(), trace))
		if req.GetBody != nil {
			body, err := req.GetBody()
			if err != nil {
				return nil, err
			}
			attemptReq.Body = body
		}

		resp, err := c.httpClient.Do(attemptReq)
		if err != nil {
			if sent.Load() && !read {
				return nil, &UnconfirmedWriteError{Method: req.Method, Path: req.URL.Path, Cause: err}
			}
			lastErr = err
			continue
		}
		defer resp.Body.Close()

		result, err := c.handleResponse(resp)
		var apiErr *ApiError
		if !read && errors.As(err, &apiErr) && apiErr.Status >= 500 {
			return nil, &UnconfirmedWriteError{Method: req.Method, Path: req.URL.Path, Cause: err}
		}
		return result, err
	}

	return nil, fmt.Errorf("request failed after %d retries: %w", maxRetries, lastErr)
}

func (c *Client) handleResponse(resp *http.Response) (map[string]interface{}, error) {
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if len(body) > 0 {
		if err := json.Unmarshal(body, &result); err != nil {
			// If body isn't JSON, wrap in a map
			result = map[string]interface{}{"raw": string(body)}
		}
	}

	switch {
	case resp.StatusCode >= 200 && resp.StatusCode < 300:
		// A bare JSON "null" (e.g. a by_code lookup with no match) is a miss.
		if result == nil && strings.TrimSpace(string(body)) == "null" {
			return nil, &NotFoundError{}
		}
		// Check for API-level errors returned as 200
		if errField, ok := result["error"]; ok {
			errStr, _ := errField.(string)
			errMsg := extractErrorMessage(result)
			switch errStr {
			case "api_connection_error":
				return nil, &AuthError{Message: errMsg}
			case "api_key_write_error", "api_key_delete_error":
				return nil, &PermissionError{Message: errMsg}
			case "resource_not_found":
				return nil, &NotFoundError{Message: errMsg}
			default:
				return nil, &ApiError{Message: errMsg, Status: resp.StatusCode}
			}
		}
		return result, nil

	case resp.StatusCode == 401:
		return nil, &AuthError{}

	case resp.StatusCode == 403:
		return nil, &PermissionError{}

	case resp.StatusCode == 404:
		msg := extractErrorMessage(result)
		if msg == "" {
			msg = "Resource not found."
		}
		return nil, &NotFoundError{Message: msg}

	default:
		msg := extractErrorMessage(result)
		if msg == "" {
			msg = fmt.Sprintf("API request failed (HTTP %d).", resp.StatusCode)
		}
		return nil, &ApiError{Message: msg, Status: resp.StatusCode}
	}
}

func extractErrorMessage(body map[string]interface{}) string {
	if body == nil {
		return ""
	}
	if msg, ok := body["error_message"].(string); ok {
		return msg
	}
	if msg, ok := body["error"].(string); ok {
		return msg
	}
	if errs, ok := body["errors"]; ok {
		return fmt.Sprintf("%v", errs)
	}
	return ""
}
