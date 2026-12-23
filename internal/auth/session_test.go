package auth

import (
	"path/filepath"
	"testing"
	"time"
)

func TestSessionRequiresCorrectPasswordAndCSRF(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	credential, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	m := NewManager(credential)
	if _, _, ok := m.Login("wrong"); ok {
		t.Fatal("wrong password accepted")
	}
	token, csrf, ok := m.Login("correct horse battery staple")
	if !ok || token == "" || csrf == "" {
		t.Fatal("valid login failed")
	}
	if _, ok := m.Session("wrong-token"); ok {
		t.Fatal("unknown session accepted")
	}
	if got, ok := m.Session(token); !ok || got != csrf {
		t.Fatal("valid session rejected")
	}
	if m.Logout(token, "wrong-csrf") {
		t.Fatal("bad CSRF accepted")
	}
	if !m.Logout(token, csrf) {
		t.Fatal("valid logout rejected")
	}
	if _, ok := m.Session(token); ok {
		t.Fatal("revoked session accepted")
	}
}

func TestLoginRateLimitBlocksRepeatedGuesses(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	credential, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	m := NewManager(credential)
	now := time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)
	m.now = func() time.Time { return now }
	for i := 0; i < 5; i++ {
		if _, _, ok := m.Login("wrong"); ok {
			t.Fatal("wrong password accepted")
		}
	}
	if _, _, ok := m.Login("correct horse battery staple"); ok {
		t.Fatal("rate limit bypassed")
	}
	now = now.Add(time.Minute)
	if _, _, ok := m.Login("correct horse battery staple"); !ok {
		t.Fatal("rate limit did not expire")
	}
}
