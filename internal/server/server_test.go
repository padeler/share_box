package server

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestHandler(t *testing.T) (http.Handler, *bytes.Buffer) {
	t.Helper()
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	return Handler(logger), &logs
}

func do(h http.Handler, method, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, target, nil))
	return rec
}

func TestHealthz(t *testing.T) {
	h, _ := newTestHandler(t)
	rec := do(h, http.MethodGet, "/healthz")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if body, _ := io.ReadAll(rec.Body); string(body) != "ok\n" {
		t.Fatalf("body = %q", body)
	}
}

func TestUnknownPathIs404(t *testing.T) {
	h, _ := newTestHandler(t)
	for _, p := range []string{"/", "/admin", "/healthz/x", "/etc/passwd"} {
		if rec := do(h, http.MethodGet, p); rec.Code != http.StatusNotFound {
			t.Errorf("%s: status = %d, want 404", p, rec.Code)
		}
	}
}

func TestOnlyGetAndHeadAllowed(t *testing.T) {
	h, _ := newTestHandler(t)
	if rec := do(h, http.MethodHead, "/healthz"); rec.Code != http.StatusOK {
		t.Errorf("HEAD: status = %d, want 200", rec.Code)
	}
	for _, m := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch, http.MethodOptions, "PROPFIND"} {
		rec := do(h, m, "/healthz")
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s: status = %d, want 405", m, rec.Code)
		}
		if got := rec.Header().Get("Allow"); got != "GET, HEAD" {
			t.Errorf("%s: Allow = %q", m, got)
		}
	}
}

func TestSecurityHeadersOnEveryResponse(t *testing.T) {
	h, _ := newTestHandler(t)
	want := map[string]string{
		"Content-Security-Policy":      contentSecurityPolicy,
		"Referrer-Policy":              "no-referrer",
		"X-Content-Type-Options":       "nosniff",
		"X-Frame-Options":              "DENY",
		"Cross-Origin-Opener-Policy":   "same-origin",
		"Cross-Origin-Resource-Policy": "same-origin",
		"Cache-Control":                "private, no-store",
	}
	cases := []struct{ method, path string }{
		{http.MethodGet, "/healthz"},
		{http.MethodGet, "/missing"},
		{http.MethodPost, "/healthz"},
	}
	for _, c := range cases {
		rec := do(h, c.method, c.path)
		for k, v := range want {
			if got := rec.Header().Get(k); got != v {
				t.Errorf("%s %s: %s = %q, want %q", c.method, c.path, k, got, v)
			}
		}
		if !strings.Contains(rec.Header().Get("X-Robots-Tag"), "noindex") {
			t.Errorf("%s %s: missing noindex", c.method, c.path)
		}
	}
}

func TestAccessLogOmitsRawPath(t *testing.T) {
	h, logs := newTestHandler(t)
	const secret = "s3cr3t-token-value"
	do(h, http.MethodGet, "/s/"+secret+"/")
	if strings.Contains(logs.String(), secret) {
		t.Fatalf("access log leaked raw path: %s", logs.String())
	}
	if !strings.Contains(logs.String(), `"status":404`) {
		t.Fatalf("access log missing status: %s", logs.String())
	}
}

func TestAccessLogRecordsPattern(t *testing.T) {
	h, logs := newTestHandler(t)
	do(h, http.MethodGet, "/healthz")
	if !strings.Contains(logs.String(), `"pattern":"GET /healthz"`) {
		t.Fatalf("access log missing pattern: %s", logs.String())
	}
}

func TestPanicReturnsGeneric500(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	h := recoverPanics(logger)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("internal detail")
	}))
	rec := do(h, http.MethodGet, "/")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "internal detail") {
		t.Fatal("panic detail leaked to client")
	}
	if !strings.Contains(logs.String(), "internal detail") {
		t.Fatal("panic not logged")
	}
}
