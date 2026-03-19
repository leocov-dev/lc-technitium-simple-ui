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

type UpstreamError struct {
	Code    string
	Message string
}

func (e *UpstreamError) Error() string {
	if e.Message == "" {
		return e.Code
	}
	return e.Code + ": " + e.Message
}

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
	endpoint := c.baseURL + "/api/settings/get?token=" + url.QueryEscape(c.token)
	body, err := c.do(ctx, http.MethodGet, endpoint, "", nil)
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
	form.Set("token", c.token)
	form.Set("minutes", strconv.Itoa(minutes))

	endpoint := c.baseURL + "/api/settings/temporaryDisableBlocking"
	body, err := c.do(ctx, http.MethodPost, endpoint, "application/x-www-form-urlencoded", strings.NewReader(form.Encode()))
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

func (c *Client) do(ctx context.Context, method, endpoint, contentType string, body io.Reader) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		if isTimeoutErr(err) {
			return nil, &UpstreamError{Code: "UPSTREAM_TIMEOUT", Message: "timeout calling Technitium API"}
		}
		return nil, &UpstreamError{Code: "UPSTREAM_ERROR", Message: err.Error()}
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, &UpstreamError{Code: "UPSTREAM_ERROR", Message: fmt.Sprintf("Technitium returned HTTP %d", resp.StatusCode)}
	}

	return data, nil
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
