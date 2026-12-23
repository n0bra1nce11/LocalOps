package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthReturnsMinimalJSON(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:9876/api/v1/health", nil)
	w := httptest.NewRecorder()
	New("127.0.0.1:9876").ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
	if got := w.Body.String(); got != "{\"status\":\"ok\"}\n" {
		t.Fatalf("body = %q", got)
	}
	if w.Header().Get("Content-Type") != "application/json" {
		t.Fatal("missing JSON content type")
	}
}

func TestRejectsHostAndOriginConfusion(t *testing.T) {
	cases := []struct{ host, origin string }{
		{"evil.test", ""},
		{"127.0.0.1:9876.evil.test", ""},
		{"127.0.0.1:9876", "http://evil.test"},
		{"127.0.0.1:9876", "http://127.0.0.1:9876.evil.test"},
		{"127.0.0.1:9876", "https://127.0.0.1:9876"},
	}
	for _, tc := range cases {
		r := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:9876/api/v1/health", nil)
		r.Host = tc.host
		if tc.origin != "" {
			r.Header.Set("Origin", tc.origin)
		}
		w := httptest.NewRecorder()
		New("127.0.0.1:9876").ServeHTTP(w, r)
		if w.Code != http.StatusForbidden {
			t.Errorf("host=%q origin=%q: %d", tc.host, tc.origin, w.Code)
		}
	}
}

func TestHealthRejectsWriteMethods(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:9876/api/v1/health", nil)
	w := httptest.NewRecorder()
	New("127.0.0.1:9876").ServeHTTP(w, r)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d", w.Code)
	}
}

func TestUnknownSensitiveRouteIsNotExposed(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:9876/api/v1/system", nil)
	w := httptest.NewRecorder()
	New("127.0.0.1:9876").ServeHTTP(w, r)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d", w.Code)
	}
}
