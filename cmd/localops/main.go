package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"localops/internal/auth"
	"localops/internal/config"
	"localops/internal/httpapi"
	"localops/internal/network"
	"localops/internal/ports"
	"localops/internal/processes"
	"localops/internal/storage"
	"localops/internal/system"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	args := os.Args[1:]
	initMode := len(args) > 0 && args[0] == "init"
	if initMode {
		args = args[1:]
	}
	cfg, err := config.Parse(args)
	if err != nil {
		log.Error("invalid configuration", "error", err)
		os.Exit(2)
	}
	credentialPath := filepath.Join(cfg.StateDir, "credential.json")
	if initMode {
		info, err := os.Stdin.Stat()
		if err != nil || info.Mode()&os.ModeCharDevice != 0 {
			log.Error("pipe a passphrase into init via stdin")
			os.Exit(2)
		}
		if err := runInit(credentialPath, os.Stdin); err != nil {
			log.Error("initialization failed", "error", err)
			os.Exit(1)
		}
		log.Info("credential initialized", "state_dir", cfg.StateDir)
		return
	}
	credential, err := auth.Open(credentialPath)
	if err != nil {
		log.Error("credential unavailable; run init first", "error", err)
		os.Exit(1)
	}
	listener, err := net.Listen("tcp", cfg.Listen)
	if err != nil {
		log.Error("listen failed", "error", err)
		os.Exit(1)
	}
	ticks, err := processes.ClockTicks()
	if err != nil {
		log.Warn("process clock ticks unavailable", "error", err)
	}
	processCollector := processes.New("/proc", ticks)
	networkCollector := network.New("/proc/net/dev", network.RealInterfaces)
	server := &http.Server{Handler: httpapi.NewWithAuth(cfg.Listen, auth.NewManager(credential), httpapi.Sources{System: system.New("/proc", "/etc"), Ports: func(ctx context.Context) ([]ports.Socket, error) { return ports.Collect(ctx, "/proc") }, Processes: processCollector.List, Network: networkCollector.List, Storage: func(ctx context.Context) ([]storage.Mount, error) {
		return storage.Collect(ctx, "/proc/self/mountinfo", storage.RealUsage)
	}}), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Error("shutdown failed", "error", err)
		}
	}()
	log.Info("started", "address", cfg.Listen)
	if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Error("server failed", "error", err)
		os.Exit(1)
	}
	log.Info("stopped")
}

func runInit(path string, input io.Reader) error {
	data, err := io.ReadAll(io.LimitReader(input, 1026))
	if err != nil {
		return err
	}
	if len(data) > 1025 {
		return errors.New("password input too long")
	}
	password := strings.TrimSuffix(string(data), "\n")
	password = strings.TrimSuffix(password, "\r")
	if strings.ContainsAny(password, "\r\n") {
		return errors.New("password must be one line")
	}
	return auth.Create(path, password)
}
