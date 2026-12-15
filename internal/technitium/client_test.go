package technitium

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const testToken = "SECRET-TOKEN"

func newClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return New(srv.URL, testToken, 100*time.Millisecond)
}

func TestGetSettings(t *testing.T) {
	client := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery != "" {
			t.Errorf("query must be empty, got %q", r.URL.RawQuery)
		}
		if r.Method != http.MethodPost || r.URL.Path != "/api/settings/get" || r.PostFormValue("token") != testToken {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		io.WriteString(w, `{"status":"ok","server":"dns1","response":{"enableBlocking":false,
			"temporaryDisableBlockingTill":"2021-10-10T01:14:27.1106773Z","blockingType":"NxDomain","blockListUrls":["a","b"]}}`)
	})

	got, err := client.GetSettings(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got.EnableBlocking || got.TemporaryDisableBlockingTill == nil || got.BlockingType != "NxDomain" ||
		got.BlockListCount != 2 || got.Server != "dns1" {
		t.Fatalf("unexpected settings: %+v", got)
	}
}

func TestTemporaryDisableBlocking(t *testing.T) {
	client := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.PostFormValue("token") != testToken || r.PostFormValue("minutes") != "5" {
			t.Errorf("unexpected form: %v", r.PostForm)
		}
		io.WriteString(w, `{"status":"ok","response":{"temporaryDisableBlockingTill":"2021-10-10T01:14:27Z"}}`)
	})
	till, err := client.TemporaryDisableBlocking(context.Background(), 5)
	if err != nil || till == nil {
		t.Fatalf("got %v, %v", till, err)
	}
}

func TestUpstreamErrors(t *testing.T) {
	tests := map[string]struct {
		handler http.HandlerFunc
		code    string
	}{
		"invalid token": {func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, `{"status":"invalid-token"}`) }, "UPSTREAM_INVALID_TOKEN"},
		"api error":     {func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, `{"status":"error"}`) }, "UPSTREAM_ERROR"},
		"http error":    {func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(500) }, "UPSTREAM_ERROR"},
		"slow headers":  {func(http.ResponseWriter, *http.Request) { time.Sleep(300 * time.Millisecond) }, "UPSTREAM_TIMEOUT"},
		"slow body": {func(w http.ResponseWriter, _ *http.Request) {
			io.WriteString(w, `{"status":`)
			w.(http.Flusher).Flush()
			time.Sleep(300 * time.Millisecond)
		}, "UPSTREAM_TIMEOUT"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := newClient(t, tt.handler).GetSettings(context.Background())
			var upErr *UpstreamError
			if !errors.As(err, &upErr) || upErr.Code != tt.code {
				t.Fatalf("got %v, want code %s", err, tt.code)
			}
		})
	}
}

func TestConnectionErrorOmitsTokenAndURL(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	_, err := New(srv.URL, testToken, time.Second).GetSettings(context.Background())
	if err == nil {
		t.Fatal("expected an error")
	}
	if strings.Contains(err.Error(), testToken) || strings.Contains(err.Error(), "/api/settings") {
		t.Fatalf("error exposes request details: %v", err)
	}
}
