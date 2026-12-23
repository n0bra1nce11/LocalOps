package auth

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCreateAndVerifyCredential(t *testing.T) {
	path := filepath.Join(t.TempDir(), "localops", "credential.json")
	if err := Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	credential, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if !credential.Verify("correct horse battery staple") {
		t.Fatal("valid password rejected")
	}
	if credential.Verify("wrong password") {
		t.Fatal("wrong password accepted")
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("credential mode = %o", info.Mode().Perm())
	}
	dir, err := os.Stat(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if dir.Mode().Perm() != 0700 {
		t.Fatalf("directory mode = %o", dir.Mode().Perm())
	}
}

func TestCreateRejectsWeakPasswordAndOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := Create(path, "short"); err == nil {
		t.Fatal("weak password accepted")
	}
	if err := Create(path, "first passphrase long enough"); err != nil {
		t.Fatal(err)
	}
	if err := Create(path, "another passphrase long enough"); err == nil {
		t.Fatal("credential overwritten")
	}
	credential, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if !credential.Verify("first passphrase long enough") {
		t.Fatal("original password changed")
	}
}

func TestOpenRejectsWorldReadableCredential(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := os.WriteFile(path, []byte(`{}`), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(path); err == nil {
		t.Fatal("insecure mode accepted")
	}
}
