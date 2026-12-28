package httpapi

import (
	"context"
	"encoding/json"
	"localops/internal/auth"
	"localops/internal/store"
	"path/filepath"
	"testing"
	"time"
)

func TestTimelineRequiresAuthenticationAndBounds(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	cred, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	h := NewWithAuth("127.0.0.1:9876", auth.NewManager(cred), Sources{Timeline: func(_ context.Context, _ time.Time, limit int) ([]store.Event, error) {
		calls++
		if limit != 100 {
			t.Fatalf("limit %d", limit)
		}
		return []store.Event{}, nil
	}})
	if got := request(h, "GET", "/api/v1/timeline", "", "", nil, "").Code; got != 401 {
		t.Fatalf("unauth %d", got)
	}
	login := request(h, "POST", "/api/v1/login", "http://127.0.0.1:9876", `{"password":"correct horse battery staple"}`, nil, "")
	var session struct {
		CSRF string `json:"csrf"`
	}
	_ = json.Unmarshal(login.Body.Bytes(), &session)
	cookies := login.Result().Cookies()
	if got := request(h, "GET", "/api/v1/timeline?limit=1001", "", "", cookies, "").Code; got != 400 {
		t.Fatalf("unbounded %d", got)
	}
	if got := request(h, "GET", "/api/v1/timeline", "", "", cookies, "").Code; got != 200 || calls != 1 {
		t.Fatalf("read %d calls %d", got, calls)
	}
}

func TestTimelineRejectsMalformedQuery(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	cred, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	h := NewWithAuth("127.0.0.1:9876", auth.NewManager(cred), Sources{Timeline: func(context.Context, time.Time, int) ([]store.Event, error) { t.Fatal("read called"); return nil, nil }})
	login := request(h, "POST", "/api/v1/login", "http://127.0.0.1:9876", `{"password":"correct horse battery staple"}`, nil, "")
	if got := request(h, "GET", "/api/v1/timeline?hours=%zz", "", "", login.Result().Cookies(), "").Code; got != 400 {
		t.Fatalf("malformed query %d", got)
	}
}
