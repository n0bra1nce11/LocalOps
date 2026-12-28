package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"

	"localops/internal/auth"
	"localops/internal/observability"
	"localops/internal/store"
)

func TestAlertRoutesRequireSessionOriginCSRFAndStrictBody(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	cred, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	writes := 0
	h := NewWithAuth("127.0.0.1:9876", auth.NewManager(cred), Sources{AlertRead: func(context.Context) (observability.AlertView, error) {
		return observability.AlertView{Active: []observability.Alert{}}, nil
	}, AlertRulesSave: func(_ context.Context, _ observability.AlertRules) (observability.AlertView, error) {
		writes++
		return observability.AlertView{}, nil
	}, Audit: func(context.Context, store.Event) error { return nil }})
	if got := request(h, "GET", "/api/v1/alerts", "", "", nil, "").Code; got != 401 {
		t.Fatalf("unauth GET %d", got)
	}
	login := request(h, "POST", "/api/v1/login", "http://127.0.0.1:9876", `{"password":"correct horse battery staple"}`, nil, "")
	var session struct {
		CSRF string `json:"csrf"`
	}
	_ = json.Unmarshal(login.Body.Bytes(), &session)
	cookies := login.Result().Cookies()
	if got := request(h, "GET", "/api/v1/alerts", "", "", cookies, "").Code; got != 200 {
		t.Fatalf("GET %d", got)
	}
	body := `{"disk_high":true,"service_failed":false,"container_unhealthy":false,"desktop":false}`
	for _, tc := range []struct {
		origin, csrf, body string
		want               int
	}{{"", session.CSRF, body, 403}, {"http://127.0.0.1:9876", "", body, 403}, {"http://127.0.0.1:9876", session.CSRF, `{"disk_high":true,"extra":1}`, 400}} {
		if got := request(h, "PUT", "/api/v1/alerts/rules", tc.origin, tc.body, cookies, tc.csrf).Code; got != tc.want {
			t.Fatalf("write %d want %d", got, tc.want)
		}
	}
	if writes != 0 {
		t.Fatal("invalid request wrote rules")
	}
	if got := request(h, "PUT", "/api/v1/alerts/rules", "http://127.0.0.1:9876", body, cookies, session.CSRF).Code; got != 200 || writes != 1 {
		t.Fatalf("valid write %d count %d", got, writes)
	}
}

func TestAlertAcknowledgeFailsClosedWhenAuditUnavailable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	cred, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	h := NewWithAuth("127.0.0.1:9876", auth.NewManager(cred), Sources{AlertRead: func(context.Context) (observability.AlertView, error) { return observability.AlertView{}, nil }, AlertAcknowledge: func(context.Context, string, string) (observability.AlertView, error) {
		calls++
		return observability.AlertView{}, nil
	}, Audit: func(context.Context, store.Event) error { return errors.New("db") }})
	login := request(h, "POST", "/api/v1/login", "http://127.0.0.1:9876", `{"password":"correct horse battery staple"}`, nil, "")
	var session struct {
		CSRF string `json:"csrf"`
	}
	_ = json.Unmarshal(login.Body.Bytes(), &session)
	if got := request(h, "POST", "/api/v1/alerts/acknowledge", "http://127.0.0.1:9876", `{"rule":"disk_high","target":"/"}`, login.Result().Cookies(), session.CSRF).Code; got != 503 || calls != 0 {
		t.Fatalf("audit failure %d calls %d", got, calls)
	}
}
