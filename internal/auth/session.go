package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"sync"
	"time"
)

const sessionLifetime = 8 * time.Hour

type session struct {
	csrf    string
	expires time.Time
}

type Manager struct {
	credential  *Credential
	mu          sync.Mutex
	sessions    map[string]session
	now         func() time.Time
	failed      int
	lockedUntil time.Time
}

func NewManager(credential *Credential) *Manager {
	return &Manager{credential: credential, sessions: make(map[string]session), now: time.Now}
}

func (m *Manager) Login(password string) (token, csrf string, ok bool) {
	if m == nil {
		return "", "", false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.now()
	if now.Before(m.lockedUntil) {
		return "", "", false
	}
	if !m.credential.Verify(password) {
		m.failed++
		if m.failed >= 5 {
			m.failed = 0
			m.lockedUntil = now.Add(time.Minute)
		}
		return "", "", false
	}
	m.failed = 0
	var random [64]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", "", false
	}
	token = base64.RawURLEncoding.EncodeToString(random[:32])
	csrf = base64.RawURLEncoding.EncodeToString(random[32:])
	for k, s := range m.sessions {
		if !now.Before(s.expires) {
			delete(m.sessions, k)
		}
	}
	if len(m.sessions) >= 16 {
		return "", "", false
	}
	m.sessions[token] = session{csrf: csrf, expires: now.Add(sessionLifetime)}
	return token, csrf, true
}

func (m *Manager) Session(token string) (string, bool) {
	if m == nil || token == "" {
		return "", false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sessions[token]
	if !ok {
		return "", false
	}
	if !m.now().Before(s.expires) {
		delete(m.sessions, token)
		return "", false
	}
	return s.csrf, true
}

func (m *Manager) Logout(token, csrf string) bool {
	current, ok := m.Session(token)
	if !ok || subtle.ConstantTimeCompare([]byte(current), []byte(csrf)) != 1 {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.sessions, token)
	return true
}
