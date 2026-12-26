package main

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"localops/internal/auth"
	"localops/internal/httpapi"
)

func TestServerBoundsRequestBodyReads(t *testing.T) {
	credentialPath := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(credentialPath, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	credential, err := auth.Open(credentialPath)
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := newHTTPServer(listener.Addr().String(), auth.NewManager(credential), httpapi.Sources{})
	if server.ReadTimeout <= 0 || server.ReadTimeout > 30*time.Second {
		t.Fatalf("request read timeout is not bounded: %s", server.ReadTimeout)
	}
	if server.WriteTimeout != 0 {
		t.Fatal("streaming responses need an unbounded server write timeout")
	}
	server.ReadTimeout = 100 * time.Millisecond
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = server.Shutdown(ctx)
		<-done
	})
	conn, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	_, err = fmt.Fprintf(conn, "POST /api/v1/login HTTP/1.1\r\nHost: %s\r\nOrigin: http://%s\r\nContent-Type: application/json\r\nContent-Length: 100\r\n\r\n{", listener.Addr(), listener.Addr())
	if err != nil {
		t.Fatal(err)
	}
	status, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		t.Fatalf("incomplete request body held server open: %v", err)
	}
	if !strings.Contains(status, "400") {
		t.Fatalf("unexpected response to incomplete body: %q", status)
	}
}

func TestServerRejectsOversizedRequestHeaders(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := newHTTPServer(listener.Addr().String(), nil, httpapi.Sources{})
	if server.MaxHeaderBytes <= 0 || server.MaxHeaderBytes > 32<<10 {
		t.Fatalf("request header cap is not bounded: %d", server.MaxHeaderBytes)
	}
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = server.Shutdown(ctx)
		<-done
	})
	conn, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	_, err = fmt.Fprintf(conn, "GET /api/v1/health HTTP/1.1\r\nHost: %s\r\nX-Fill: %s\r\n\r\n", listener.Addr(), strings.Repeat("a", 64<<10))
	if err != nil {
		t.Fatal(err)
	}
	status, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(status, "431") {
		t.Fatalf("oversized request header accepted: %q", status)
	}
}
