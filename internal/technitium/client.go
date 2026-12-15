package technitium

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type Client struct {
	baseURL    string
	token      string
	httpClient *http.Client
}

type Settings struct {
	EnableBlocking               bool
	TemporaryDisableBlockingTill *time.Time
	BlockingType                 string
	BlockListCount               int
	Server                       string
}

type apiEnvelope struct {
	Status            string          `json:"status"`
	ErrorMessage      string          `json:"errorMessage"`
	InnerErrorMessage string          `json:"innerErrorMessage"`
	Server            string          `json:"server"`
	Response          json.RawMessage `json:"response"`
}

type getSettingsResponse struct {
	EnableBlocking               bool       `json:"enableBlocking"`
	TemporaryDisableBlockingTill *time.Time `json:"temporaryDisableBlockingTill"`
	BlockingType                 string     `json:"blockingType"`
	BlockListURLs                []string   `json:"blockListUrls"`
}

type temporaryDisableResponse struct {
	TemporaryDisableBlockingTill *time.Time `json:"temporaryDisableBlockingTill"`
}

// UpstreamError carries a Message that is safe to show to users. Err holds the
// underlying cause, if any, and is intended for server-side logs only.
type UpstreamError struct {
	Code    string
	Message string
	Err     error
}

func (e *UpstreamError) Error() string {
	msg := e.Code
	if e.Message != "" {
		msg += ": " + e.Message
	}
	if e.Err != nil {
		msg += ": " + e.Err.Error()
	}
	return msg
}

func (e *UpstreamError) Unwrap() error { return e.Err }

func New(baseURL, token string, timeout time.Duration) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *Client) GetSettings(ctx context.Context) (Settings, error) {
	body, err := c.post(ctx, "/api/settings/get", url.Values{})
	if err != nil {
		return Settings{}, err
	}

	var env apiEnvelope
	if err := json.Unmarshal(body, &env); err != nil {
		return Settings{}, fmt.Errorf("decode envelope: %w", err)
	}
	if err := asUpstreamError(env); err != nil {
		return Settings{}, err
	}

	var payload getSettingsResponse
	if err := json.Unmarshal(env.Response, &payload); err != nil {
		return Settings{}, fmt.Errorf("decode get settings payload: %w", err)
	}

	return Settings{
		EnableBlocking:               payload.EnableBlocking,
		TemporaryDisableBlockingTill: payload.TemporaryDisableBlockingTill,
		BlockingType:                 payload.BlockingType,
		BlockListCount:               len(payload.BlockListURLs),
		Server:                       env.Server,
	}, nil
}

func (c *Client) TemporaryDisableBlocking(ctx context.Context, minutes int) (*time.Time, error) {
	form := url.Values{}
	form.Set("minutes", strconv.Itoa(minutes))

	body, err := c.post(ctx, "/api/settings/temporaryDisableBlocking", form)
	if err != nil {
		return nil, err
	}

	var env apiEnvelope
	if err := json.Unmarshal(body, &env); err != nil {
		return nil, fmt.Errorf("decode envelope: %w", err)
	}
	if err := asUpstreamError(env); err != nil {
		return nil, err
	}

	var payload temporaryDisableResponse
	if len(env.Response) > 0 {
		if err := json.Unmarshal(env.Response, &payload); err != nil {
			return nil, fmt.Errorf("decode temporary disable payload: %w", err)
		}
	}

	return payload.TemporaryDisableBlockingTill, nil
}

func asUpstreamError(env apiEnvelope) error {
	switch env.Status {
	case "ok":
		return nil
	case "invalid-token":
		return &UpstreamError{Code: "UPSTREAM_INVALID_TOKEN", Message: "invalid Technitium token"}
	case "error":
		msg := strings.TrimSpace(env.ErrorMessage)
		if msg == "" {
			msg = strings.TrimSpace(env.InnerErrorMessage)
		}
		if msg == "" {
			msg = "Technitium API returned error"
		}
		return &UpstreamError{Code: "UPSTREAM_ERROR", Message: msg}
	default:
		return &UpstreamError{Code: "UPSTREAM_ERROR", Message: "unexpected Technitium status: " + env.Status}
	}
}

// post sends the token in the form body, never the URL, because URLs end up in
// error messages and access logs.
func (c *Client) post(ctx context.Context, path string, form url.Values) ([]byte, error) {
	form.Set("token", c.token)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, transportError(err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, transportError(err)
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, &UpstreamError{Code: "UPSTREAM_ERROR", Message: fmt.Sprintf("Technitium returned HTTP %d", resp.StatusCode)}
	}

	return data, nil
}

func transportError(err error) error {
	code, msg := "UPSTREAM_ERROR", "could not reach Technitium"
	if isTimeoutErr(err) {
		code, msg = "UPSTREAM_TIMEOUT", "timeout calling Technitium API"
	}
	// Drop the request URL from the cause; it adds nothing and may be sensitive.
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		err = urlErr.Err
	}
	return &UpstreamError{Code: code, Message: msg, Err: err}
}

func isTimeoutErr(err error) bool {
	if err == nil {
		return false
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}
	return errors.Is(err, context.DeadlineExceeded)
}
