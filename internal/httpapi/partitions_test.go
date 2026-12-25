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
	"localops/internal/storage"
	"localops/internal/store"
)

func TestPartitionsRouteRequiresSessionAndRejectsQuery(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	cred, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	zero := uint64(0)
	calls := 0
	h := NewWithAuth("127.0.0.1:9876", auth.NewManager(cred), Sources{Partitions: func(context.Context) ([]storage.Partition, error) {
		calls++
		return []storage.Partition{{Name: "sda1", Device: "/dev/sda1", Number: 1, SizeBytes: &zero}, {Name: "sdb1", Device: "/dev/sdb1", Number: 1}}, nil
	}})
	url := "/api/v1/storage/partitions"
	if got := request(h, http.MethodGet, url, "", "", nil, "").Code; got != http.StatusUnauthorized {
		t.Fatalf("unauthenticated = %d", got)
	}
	login := request(h, http.MethodPost, "/api/v1/login", "http://127.0.0.1:9876", `{"password":"correct horse battery staple"}`, nil, "")
	cookies := login.Result().Cookies()
	if got := request(h, http.MethodGet, url+"?path=/etc", "", "", cookies, "").Code; got != http.StatusBadRequest {
		t.Fatalf("unexpected query = %d", got)
	}
	if got := request(h, http.MethodPost, url, "http://127.0.0.1:9876", "", cookies, "").Code; got != http.StatusMethodNotAllowed {
		t.Fatalf("POST = %d", got)
	}
	w := request(h, http.MethodGet, url, "", "", cookies, "")
	if w.Code != http.StatusOK || calls != 1 {
		t.Fatalf("partitions = %d %s, calls=%d", w.Code, w.Body.String(), calls)
	}
	var items []storage.Partition
	if err := json.Unmarshal(w.Body.Bytes(), &items); err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].SizeBytes == nil || *items[0].SizeBytes != 0 || items[1].SizeBytes != nil {
		t.Fatalf("partitions = %+v", items)
	}
}

func TestPartitionsFailureIsGenericAndAudited(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	cred, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	var events []store.Event
	h := NewWithAuth("127.0.0.1:9876", auth.NewManager(cred), Sources{
		Partitions: func(context.Context) ([]storage.Partition, error) { return nil, errors.New("secret sysfs path") },
		Audit:      func(_ context.Context, event store.Event) error { events = append(events, event); return nil },
	})
	login := request(h, http.MethodPost, "/api/v1/login", "http://127.0.0.1:9876", `{"password":"correct horse battery staple"}`, nil, "")
	w := request(h, http.MethodGet, "/api/v1/storage/partitions", "", "", login.Result().Cookies(), "")
	if w.Code != http.StatusServiceUnavailable || strings.Contains(w.Body.String(), "secret") {
		t.Fatalf("failure = %d %s", w.Code, w.Body.String())
	}
	if len(events) != 1 || events[0].Type != "read_error" || events[0].Module != "storage" || events[0].Target != "" {
		t.Fatalf("audit = %+v", events)
	}
}
