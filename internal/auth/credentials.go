package auth

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const iterations = 600_000

type record struct {
	Version int    `json:"version"`
	Salt    string `json:"salt"`
	Hash    string `json:"hash"`
}

type Credential struct {
	salt []byte
	hash []byte
}

func Create(path, password string) error {
	if len(password) < 12 || len(password) > 1024 {
		return errors.New("password must be 12..1024 bytes")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	salt := make([]byte, 32)
	if _, err := rand.Read(salt); err != nil {
		return err
	}
	hash, err := pbkdf2.Key(sha256.New, password, salt, iterations, 32)
	if err != nil {
		return err
	}
	data, err := json.Marshal(record{Version: 1, Salt: base64.StdEncoding.EncodeToString(salt), Hash: base64.StdEncoding.EncodeToString(hash)})
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.Write(append(data, '\n')); err != nil {
		return err
	}
	return f.Sync()
}

func Open(path string) (*Credential, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm() != 0600 {
		return nil, errors.New("credential file must be regular and mode 0600")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var r record
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, err
	}
	if r.Version != 1 {
		return nil, fmt.Errorf("unsupported credential version %d", r.Version)
	}
	salt, err := base64.StdEncoding.DecodeString(r.Salt)
	if err != nil || len(salt) != 32 {
		return nil, errors.New("invalid credential salt")
	}
	hash, err := base64.StdEncoding.DecodeString(r.Hash)
	if err != nil || len(hash) != 32 {
		return nil, errors.New("invalid credential hash")
	}
	return &Credential{salt: salt, hash: hash}, nil
}

func (c *Credential) Verify(password string) bool {
	if c == nil || len(password) > 1024 {
		return false
	}
	hash, err := pbkdf2.Key(sha256.New, password, c.salt, iterations, 32)
	return err == nil && subtle.ConstantTimeCompare(hash, c.hash) == 1
}
