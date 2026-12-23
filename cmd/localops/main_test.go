package main

import (
	"bytes"
	"path/filepath"
	"testing"

	"localops/internal/auth"
)

func TestInitCreatesCredentialFromStdinOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), "localops", "credential.json")
	if err := runInit(path, bytes.NewBufferString("correct horse battery staple\n")); err != nil {
		t.Fatal(err)
	}
	if err := runInit(path, bytes.NewBufferString("another long passphrase\n")); err == nil {
		t.Fatal("overwrote credential")
	}
	cred, err := auth.Open(path)
	if err != nil || !cred.Verify("correct horse battery staple") {
		t.Fatal("original credential unusable")
	}
}

func TestInitRejectsEmptyInput(t *testing.T) {
	if err := runInit(filepath.Join(t.TempDir(), "credential.json"), bytes.NewBuffer(nil)); err == nil {
		t.Fatal("empty input accepted")
	}
}
