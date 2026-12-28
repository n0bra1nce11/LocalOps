package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"localops/internal/auth"
	"localops/internal/observability"
	"localops/internal/store"
)

func TestPortBaselineRoutesRequireAuthenticationConfirmationAndCSRF(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	cred, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	saves := 0
	var events []store.Event
	h := NewWithAuth("127.0.0.1:9876", auth.NewManager(cred), Sources{
		PortBaselineRead: func(context.Context) (observability.PortBaselineView, error) {
			return observability.PortBaselineView{Configured: saves > 0, Bindings: []observability.PortBinding{}, New: []observability.PortBinding{}}, nil
		},
		PortBaselineSave: func(context.Context) (observability.PortBaselineView, error) {
			saves++
			return observability.PortBaselineView{Configured: true, Bindings: []observability.PortBinding{}, New: []observability.PortBinding{}}, nil
		},
		Audit: func(_ context.Context, event store.Event) error { events = append(events, event); return nil },
	})
	if got := request(h, "GET", "/api/v1/ports/baseline", "", "", nil, "").Code; got != http.StatusUnauthorized {
		t.Fatalf("unauthenticated GET = %d", got)
	}
	login := request(h, "POST", "/api/v1/login", "http://127.0.0.1:9876", `{"password":"correct horse battery staple"}`, nil, "")
	var session struct {
		CSRF string `json:"csrf"`
	}
	if err := json.Unmarshal(login.Body.Bytes(), &session); err != nil {
		t.Fatal(err)
	}
	cookies := login.Result().Cookies()
	if got := request(h, "GET", "/api/v1/ports/baseline", "", "", cookies, "").Code; got != http.StatusOK {
		t.Fatalf("authenticated GET = %d", got)
	}
	if got := request(h, "GET", "/api/v1/ports/baseline?unexpected=1", "", "", cookies, "").Code; got != http.StatusBadRequest {
		t.Fatalf("unexpected query = %d", got)
	}
	valid := `{"confirmation":"SAVE PORT BASELINE"}`
	for _, tc := range []struct {
		name, origin, csrf, body string
		want                     int
	}{
		{"no origin", "", session.CSRF, valid, http.StatusForbidden},
		{"no CSRF", "http://127.0.0.1:9876", "", valid, http.StatusForbidden},
		{"bad confirmation", "http://127.0.0.1:9876", session.CSRF, `{"confirmation":"SAVE"}`, http.StatusBadRequest},
		{"unknown field", "http://127.0.0.1:9876", session.CSRF, `{"confirmation":"SAVE PORT BASELINE","command":"rm"}`, http.StatusBadRequest},
		{"trailing body", "http://127.0.0.1:9876", session.CSRF, valid + valid, http.StatusBadRequest},
		{"large body", "http://127.0.0.1:9876", session.CSRF, valid + strings.Repeat(" ", 4096), http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := request(h, "POST", "/api/v1/ports/baseline", tc.origin, tc.body, cookies, tc.csrf).Code; got != tc.want {
				t.Fatalf("status = %d, want %d", got, tc.want)
			}
		})
	}
	if saves != 0 {
		t.Fatalf("invalid requests saved baseline %d times", saves)
	}
	w := request(h, "POST", "/api/v1/ports/baseline", "http://127.0.0.1:9876", valid, cookies, session.CSRF)
	if w.Code != http.StatusOK || saves != 1 || !strings.Contains(w.Body.String(), `"configured":true`) {
		t.Fatalf("valid save = %d, saves=%d body=%s", w.Code, saves, w.Body.String())
	}
	if len(events) < 2 || events[len(events)-2].Type != "config_change" || events[len(events)-1].Outcome != "saved" {
		t.Fatalf("save audit = %+v", events)
	}
}

func TestPortBaselineSaveFailsClosedWhenCollectionFails(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	cred, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	h := NewWithAuth("127.0.0.1:9876", auth.NewManager(cred), Sources{
		PortBaselineRead: func(context.Context) (observability.PortBaselineView, error) {
			return observability.PortBaselineView{}, nil
		},
		PortBaselineSave: func(context.Context) (observability.PortBaselineView, error) {
			return observability.PortBaselineView{}, errors.New("procfs unavailable")
		},
		Audit: func(context.Context, store.Event) error { return nil },
	})
	login := request(h, "POST", "/api/v1/login", "http://127.0.0.1:9876", `{"password":"correct horse battery staple"}`, nil, "")
	var session struct {
		CSRF string `json:"csrf"`
	}
	_ = json.Unmarshal(login.Body.Bytes(), &session)
	if got := request(h, "POST", "/api/v1/ports/baseline", "http://127.0.0.1:9876", `{"confirmation":"SAVE PORT BASELINE"}`, login.Result().Cookies(), session.CSRF).Code; got != http.StatusServiceUnavailable {
		t.Fatalf("failed collection = %d", got)
	}
}
