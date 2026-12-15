package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"lc-technitium-simple-ui/internal/config"
	"lc-technitium-simple-ui/internal/technitium"
)

const testToken = "SECRET-TOKEN"

type fixture struct {
	handler http.Handler
	logs    *bytes.Buffer
	minutes []string // values received by the upstream disable endpoint
}

func newFixture(t *testing.T, settingsBody string) *fixture {
	t.Helper()
	gin.SetMode(gin.TestMode)
	f := &fixture{logs: &bytes.Buffer{}}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/settings/get", func(w http.ResponseWriter, _ *http.Request) {
		if settingsBody == "" {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		io.WriteString(w, settingsBody)
	})
	mux.HandleFunc("/api/settings/temporaryDisableBlocking", func(w http.ResponseWriter, r *http.Request) {
		f.minutes = append(f.minutes, r.PostFormValue("minutes"))
		io.WriteString(w, `{"status":"ok","response":{}}`)
	})
	upstream := httptest.NewServer(mux)
	t.Cleanup(upstream.Close)
	f.handler = newHandler(upstream.URL, f.logs)
	return f
}

func newHandler(upstreamURL string, logs io.Writer) http.Handler {
	logger := logrus.New()
	logger.SetOutput(logs)
	r := gin.New()
	cfg := config.Config{MinDisableMinutes: 1, MaxDisableMinutes: 60, DisablePresets: []int{5}}
	RegisterRoutes(r, cfg, technitium.New(upstreamURL, testToken, time.Second), logger)
	return r
}

func send(h http.Handler, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

const okSettings = `{"status":"ok","response":{"enableBlocking":true}}`

func TestStatus(t *testing.T) {
	rec := send(newFixture(t, okSettings).handler, "GET", "/api/status", "", nil)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"blocking_enabled":true`) {
		t.Fatalf("got %d %s", rec.Code, rec.Body)
	}
}

func TestUnreachableUpstreamDoesNotLeakToken(t *testing.T) {
	upstream := httptest.NewServer(http.NotFoundHandler())
	upstream.Close()
	var logs bytes.Buffer
	rec := send(newHandler(upstream.URL, &logs), "GET", "/api/status", "", nil)

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("got %d", rec.Code)
	}
	if strings.Contains(rec.Body.String()+logs.String(), testToken) {
		t.Fatalf("token leaked: %s %s", rec.Body, &logs)
	}
	if strings.Contains(rec.Body.String(), strings.TrimPrefix(upstream.URL, "http://")) {
		t.Fatalf("upstream address exposed: %s", rec.Body)
	}
	if !strings.Contains(logs.String(), "refused") {
		t.Fatalf("cause not logged: %s", &logs)
	}
}

func TestDisableValidation(t *testing.T) {
	for _, body := range []string{``, `{}`, `{"minutes":"x"}`, `{"minutes":0}`, `{"minutes":-1}`, `{"minutes":61}`} {
		f := newFixture(t, okSettings)
		if rec := send(f.handler, "POST", "/api/blocking/disable", body, nil); rec.Code != 400 {
			t.Errorf("%q: got %d", body, rec.Code)
		}
		if len(f.minutes) != 0 {
			t.Errorf("%q: reached upstream", body)
		}
	}
}

func TestChanges(t *testing.T) {
	tests := map[string]struct{ path, body, wantMinutes string }{
		"disable": {"/api/blocking/disable", `{"minutes":5}`, "5"},
		"restore": {"/api/blocking/restore", `{}`, "0"},
	}
	for name, tt := range tests {
		for _, readable := range []bool{true, false} {
			settings := okSettings
			if !readable {
				name, settings = name+" with unreadable status", ""
			}
			t.Run(name, func(t *testing.T) {
				f := newFixture(t, settings)
				rec := send(f.handler, "POST", tt.path, tt.body, nil)
				var got struct {
					OK   bool
					Data struct{ Status *blockingStatus }
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				if rec.Code != 200 || !got.OK || (got.Data.Status != nil) != readable {
					t.Fatalf("got %d %s", rec.Code, rec.Body)
				}
				if len(f.minutes) != 1 || f.minutes[0] != tt.wantMinutes {
					t.Fatalf("upstream minutes: %v", f.minutes)
				}
			})
		}
	}
}

func TestCrossOrigin(t *testing.T) {
	tests := map[string]struct {
		headers map[string]string
		want    int
	}{
		"other site":          {map[string]string{"Origin": "https://evil.example"}, 403},
		"other site metadata": {map[string]string{"Sec-Fetch-Site": "cross-site"}, 403},
		"same origin":         {map[string]string{"Origin": "http://example.com"}, 200},
		"non-browser":         {nil, 200},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t, okSettings)
			rec := send(f.handler, "POST", "/api/blocking/disable", `{"minutes":5}`, tt.headers)
			if rec.Code != tt.want {
				t.Fatalf("got %d %s", rec.Code, rec.Body)
			}
			if tt.want == 403 && len(f.minutes) != 0 {
				t.Fatal("rejected request reached upstream")
			}
		})
	}
}
