package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"localops/internal/auth"
	"localops/internal/management"
	"localops/internal/store"
)

func TestLoginRejectsBodyBeyondLimitAfterValidJSON(t *testing.T) {
	h := authenticatedHandler(t)
	body := `{"password":"correct horse battery staple"}` + strings.Repeat(" ", 2049) + "x"
	got := request(h, http.MethodPost, "/api/v1/login", "http://127.0.0.1:9876", body, nil, "")
	if got.Code != http.StatusBadRequest || len(got.Result().Cookies()) != 0 {
		t.Fatalf("oversized login = %d, cookies = %d", got.Code, len(got.Result().Cookies()))
	}
}

func TestDockerActionRejectsBodyBeyondLimitAfterValidJSON(t *testing.T) {
	const id = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	credential, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	called := 0
	h := NewWithAuth("127.0.0.1:9876", auth.NewManager(credential), Sources{
		DockerAction: func(context.Context, management.DockerRequest) error { called++; return nil },
		Audit:        func(context.Context, store.Event) error { return nil },
	})
	login := request(h, http.MethodPost, "/api/v1/login", "http://127.0.0.1:9876", `{"password":"correct horse battery staple"}`, nil, "")
	var session struct {
		CSRF string `json:"csrf"`
	}
	if err := json.Unmarshal(login.Body.Bytes(), &session); err != nil {
		t.Fatal(err)
	}
	valid := `{"operation":"stop","id":"` + id + `","expected_name":"web","expected_image":"web:latest","expected_created":"2026-12-24T00:00:00Z","confirmation":"STOP ` + id + `"}`
	body := valid + strings.Repeat(" ", 4097) + "x"
	got := request(h, http.MethodPost, "/api/v1/docker/action", "http://127.0.0.1:9876", body, login.Result().Cookies(), session.CSRF)
	if got.Code != http.StatusBadRequest || called != 0 {
		t.Fatalf("oversized action = %d, calls = %d", got.Code, called)
	}
}
