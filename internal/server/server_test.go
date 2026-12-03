package server

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
)

func newTestServer() (*Server, http.Handler) {
	reg := prometheus.NewRegistry()
	s := New(slog.New(slog.NewTextHandler(io.Discard, nil)), NewMetrics(reg))
	return s, s.Routes(reg)
}

func get(h http.Handler, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestHealthz(t *testing.T) {
	_, h := newTestServer()
	if rec := get(h, "/healthz"); rec.Code != http.StatusOK {
		t.Fatalf("got %d, want 200", rec.Code)
	}
}

func TestReadyz(t *testing.T) {
	s, h := newTestServer()
	if rec := get(h, "/readyz"); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("before ready: got %d, want 503", rec.Code)
	}
	s.SetReady(true)
	if rec := get(h, "/readyz"); rec.Code != http.StatusOK {
		t.Fatalf("after ready: got %d, want 200", rec.Code)
	}
}

func TestWorkErrorsAreCounted(t *testing.T) {
	s, h := newTestServer()
	s.FailRate = 1 // always fail
	if rec := get(h, "/api/work"); rec.Code != http.StatusInternalServerError {
		t.Fatalf("got %d, want 500", rec.Code)
	}
	body := get(h, "/metrics").Body.String()
	want := `http_requests_total{method="GET",path="/api/work",status="500"} 1`
	if !strings.Contains(body, want) {
		t.Fatalf("metrics missing %q\n%s", want, body)
	}
}
