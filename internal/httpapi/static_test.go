package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEmbeddedDashboardIsServedWithLocalCSP(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:9876/", nil)
	w := httptest.NewRecorder()
	New("127.0.0.1:9876").ServeHTTP(w, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "LocalOps") {
		t.Fatalf("dashboard status=%d body=%q", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Header().Get("Content-Security-Policy"), "default-src 'self'") {
		t.Fatal("dashboard CSP does not allow local assets")
	}
}
