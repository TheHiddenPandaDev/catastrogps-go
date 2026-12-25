package catastrogps

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	Version           = "2.6.1"
	DefaultBaseURL    = "https://api.parcelgps.com"
	DefaultTimeout    = 30 * time.Second
	DefaultMaxRetries = 2
	apiKeyEnv         = "CATASTROGPS_API_KEY"
	backoffBase       = 500 * time.Millisecond
	maxRetryAfter     = 60 * time.Second
)

type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
	timeout    time.Duration
	maxRetries int

	mu        sync.Mutex
	lastQuota *Quota
	sleep     func(ctx context.Context, d time.Duration) error
}

type Option func(*Client)

func WithBaseURL(baseURL string) Option {
	return func(c *Client) { c.baseURL = strings.TrimRight(baseURL, "/") }
}

func WithTimeout(d time.Duration) Option {
	return func(c *Client) { c.timeout = d }
}

func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) { c.httpClient = hc }
}

func WithMaxRetries(n int) Option {
	return func(c *Client) {
		if n < 0 {
			n = 0
		}
		c.maxRetries = n
	}
}

var ErrMissingAPIKey = errors.New("catastrogps: an API key is required: pass it to New or set CATASTROGPS_API_KEY. Get a free key at https://www.catastrogps.es/developers")

func New(apiKey string, opts ...Option) (*Client, error) {
	key := strings.TrimSpace(apiKey)
	if key == "" {
		key = strings.TrimSpace(os.Getenv(apiKeyEnv))
	}
	if key == "" {
		return nil, ErrMissingAPIKey
	}
	c := &Client{
		apiKey:     key,
		baseURL:    DefaultBaseURL,
		timeout:    DefaultTimeout,
		maxRetries: DefaultMaxRetries,
		sleep:      sleepContext,
	}
	for _, opt := range opts {
		opt(c)
	}
	if c.httpClient == nil {
		c.httpClient = &http.Client{Timeout: c.timeout}
	}
	return c, nil
}

func NewPublic(opts ...Option) *Client {
	c := &Client{
		baseURL:    DefaultBaseURL,
		timeout:    DefaultTimeout,
		maxRetries: DefaultMaxRetries,
		sleep:      sleepContext,
	}
	for _, opt := range opts {
		opt(c)
	}
	if c.httpClient == nil {
		c.httpClient = &http.Client{Timeout: c.timeout}
	}
	return c
}

func (c *Client) LastQuota() *Quota {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.lastQuota == nil {
		return nil
	}
	copied := *c.lastQuota
	return &copied
}

type request struct {
	method      string
	path        string
	query       url.Values
	body        any
	binary      []byte
	contentType string
	headers     map[string]string
	ifNoneMatch string
	raw         bool
}

type response struct {
	status      int
	body        []byte
	etag        string
	notModified bool
	quota       *Quota
}

type envelope struct {
	Data json.RawMessage `json:"data"`
}

func (c *Client) getJSON(ctx context.Context, path string, query url.Values, out any) error {
	resp, err := c.do(ctx, request{method: http.MethodGet, path: path, query: query})
	if err != nil {
		return err
	}
	return decodeData(resp.body, out)
}

func (c *Client) postJSON(ctx context.Context, path string, body, out any) error {
	resp, err := c.do(ctx, request{method: http.MethodPost, path: path, body: body})
	if err != nil {
		return err
	}
	return decodeData(resp.body, out)
}

func decodeData(body []byte, out any) error {
	var env envelope
	if err := json.Unmarshal(body, &env); err != nil {
		return &APIError{Message: fmt.Sprintf("invalid JSON response: %v", err), kind: ErrServer}
	}
	payload := env.Data
	if len(payload) == 0 || string(payload) == "null" {
		payload = body
	}
	if err := json.Unmarshal(payload, out); err != nil {
		return &APIError{Message: fmt.Sprintf("unexpected response shape: %v", err), kind: ErrServer}
	}
	return nil
}

func (c *Client) do(ctx context.Context, req request) (*response, error) {
	for attempt := 0; ; attempt++ {
		resp, err := c.once(ctx, req)
		if err == nil {
			return resp, nil
		}
		if !c.shouldRetry(err, attempt) {
			return nil, err
		}
		if sleepErr := c.sleep(ctx, retryDelay(err, attempt)); sleepErr != nil {
			return nil, &APIError{Message: sleepErr.Error(), kind: ErrTimeout, cause: sleepErr}
		}
	}
}

func (c *Client) once(ctx context.Context, req request) (*response, error) {
	target := c.baseURL + req.path
	if len(req.query) > 0 {
		target += "?" + req.query.Encode()
	}
	var body io.Reader
	if req.body != nil {
		encoded, err := json.Marshal(req.body)
		if err != nil {
			return nil, fmt.Errorf("catastrogps: encoding request body: %w", err)
		}
		body = bytes.NewReader(encoded)
	}
	if req.binary != nil {
		body = bytes.NewReader(req.binary)
	}
	httpReq, err := http.NewRequestWithContext(ctx, req.method, target, body)
	if err != nil {
		return nil, fmt.Errorf("catastrogps: building request: %w", err)
	}
	if c.apiKey != "" {
		httpReq.Header.Set("X-API-Key", c.apiKey)
	}
	httpReq.Header.Set("User-Agent", "catastrogps-go/"+Version)
	if req.raw {
		httpReq.Header.Set("Accept", "*/*")
	} else {
		httpReq.Header.Set("Accept", "application/json")
	}
	if req.body != nil {
		httpReq.Header.Set("Content-Type", "application/json")
	}
	if req.binary != nil {
		httpReq.Header.Set("Content-Type", req.contentType)
	}
	if req.ifNoneMatch != "" {
		httpReq.Header.Set("If-None-Match", req.ifNoneMatch)
	}
	for name, value := range req.headers {
		httpReq.Header.Set(name, value)
	}

	httpResp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, transportError(ctx, err)
	}
	defer httpResp.Body.Close()
	payload, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, transportError(ctx, err)
	}

	quota := readQuota(httpResp.Header)
	if quota != nil {
		c.mu.Lock()
		c.lastQuota = quota
		c.mu.Unlock()
	}
	etag := httpResp.Header.Get("ETag")

	if httpResp.StatusCode == http.StatusNotModified {
		if etag == "" {
			etag = req.ifNoneMatch
		}
		return &response{status: httpResp.StatusCode, etag: etag, notModified: true, quota: quota}, nil
	}
	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return nil, errorFromResponse(httpResp.StatusCode, payload, parseRetryAfter(httpResp.Header.Get("Retry-After")), quota)
	}
	return &response{status: httpResp.StatusCode, body: payload, etag: etag, quota: quota}, nil
}

func transportError(ctx context.Context, err error) error {
	var netErr interface{ Timeout() bool }
	if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &netErr) && netErr.Timeout()) {
		return &APIError{Message: "request timed out: " + err.Error(), kind: ErrTimeout, cause: err}
	}
	if ctx.Err() != nil {
		return &APIError{Message: "request cancelled: " + ctx.Err().Error(), kind: ErrNetwork, cause: ctx.Err()}
	}
	return &APIError{Message: "network error: " + err.Error(), kind: ErrNetwork, cause: err}
}

func (c *Client) shouldRetry(err error, attempt int) bool {
	if attempt >= c.maxRetries {
		return false
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		return false
	}
	if apiErr.cause != nil && (errors.Is(apiErr.cause, context.Canceled)) {
		return false
	}
	switch apiErr.kind {
	case ErrTimeout, ErrNetwork, ErrRateLimited, ErrServiceUnavailable:
		return true
	case ErrServer:
		return apiErr.StatusCode == http.StatusBadGateway || apiErr.StatusCode == http.StatusGatewayTimeout
	}
	return false
}

func retryDelay(err error, attempt int) time.Duration {
	var apiErr *APIError
	if errors.As(err, &apiErr) && apiErr.RetryAfter > 0 {
		if apiErr.RetryAfter > maxRetryAfter {
			return maxRetryAfter
		}
		return apiErr.RetryAfter
	}
	return backoffBase << attempt
}

func parseRetryAfter(value string) time.Duration {
	seconds, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil || seconds <= 0 {
		return 0
	}
	return time.Duration(seconds * float64(time.Second))
}

func sleepContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
