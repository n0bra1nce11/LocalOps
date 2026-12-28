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
	"localops/internal/docker"
	"localops/internal/history"
	"localops/internal/httpapi"
	"localops/internal/management"
	"localops/internal/network"
	"localops/internal/observability"
	"localops/internal/ports"
	"localops/internal/processes"
	"localops/internal/services"
	"localops/internal/storage"
	"localops/internal/store"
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
	if os.Geteuid() == 0 || os.Getuid() != os.Geteuid() {
		log.Error("LocalOps must run as an unprivileged, non-setuid user")
		os.Exit(1)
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
	dataStore, err := store.Open(filepath.Join(cfg.StateDir, "history.db"))
	if err != nil {
		log.Error("state database unavailable", "error", err)
		_ = listener.Close()
		os.Exit(1)
	}
	defer dataStore.Close()
	if err := dataStore.RecordEvent(context.Background(), store.Event{At: time.Now().UTC(), Type: "startup", Module: "app", Outcome: "ok"}); err != nil {
		log.Error("startup audit failed", "error", err)
		_ = listener.Close()
		os.Exit(1)
	}
	ticks, err := processes.ClockTicks()
	if err != nil {
		log.Warn("process clock ticks unavailable", "error", err)
	}
	processCollector := processes.New("/proc", ticks)
	networkCollector := network.New("/proc/net/dev", network.RealInterfaces)
	systemCollector := system.New("/proc", "/etc")
	serviceCollector := services.New()
	serviceLogsReader := services.NewJournalReader()
	dockerCollector := docker.New()
	dockerStatsCollector := docker.NewStatsCollector()
	dockerDetailsReader := docker.NewDetailsReader()
	dockerLogsReader := docker.NewLogsReader()
	dockerDiskUsage := docker.NewDiskUsageCollector()
	var processTerminator httpapi.ProcessTerminator
	if len(cfg.ProcessTerminationAllowlist) > 0 {
		allowed := make(map[string]bool, len(cfg.ProcessTerminationAllowlist))
		for _, name := range cfg.ProcessTerminationAllowlist {
			allowed[name] = true
		}
		adapter := management.NewProcessAdapter()
		policy := management.ProcessPolicy{CurrentUID: os.Getuid(), SelfPID: os.Getpid(), AllowedNames: allowed, Lookup: adapter.Read, Terminate: adapter.Terminate}
		processTerminator = policy.Execute
	}
	var dockerAction httpapi.DockerAction
	if len(cfg.DockerLifecycleAllowlist) > 0 {
		allowed := make(map[string]bool, len(cfg.DockerLifecycleAllowlist))
		for _, id := range cfg.DockerLifecycleAllowlist {
			allowed[id] = true
		}
		adapter := management.NewDockerActionAdapter()
		policy := management.DockerPolicy{CurrentUID: os.Getuid(), AllowedIDs: allowed, Inspect: adapter.Inspect, Action: adapter.Action}
		dockerAction = policy.Execute
	}
	var serviceAction httpapi.ServiceAction
	if len(cfg.ServiceLifecycleAllowlist) > 0 {
		allowed := make(map[string]bool, len(cfg.ServiceLifecycleAllowlist))
		for _, target := range cfg.ServiceLifecycleAllowlist {
			allowed[target] = true
		}
		adapter := management.NewServiceActionAdapter()
		policy := management.ServicePolicy{CurrentUID: os.Getuid(), Allowed: allowed, Inspect: adapter.Inspect, Action: adapter.Action}
		serviceAction = policy.Execute
	}
	settingsRead := func(context.Context) (config.SettingsView, error) { return config.View(cfg) }
	settingsWrite := func(ctx context.Context, p config.Preferences) (config.SettingsView, error) {
		return writeSettings(ctx, cfg, dataStore, p)
	}
	homeDir, homeErr := os.UserHomeDir()
	homeScan := func(ctx context.Context) (storage.ScanResult, error) {
		if homeErr != nil {
			return storage.ScanResult{}, homeErr
		}
		return storage.ScanHome(ctx, homeDir, storage.ScanLimits{MaxEntries: 10000, MaxDepth: 4})
	}
	availability := history.NewAvailability(dataStore.RecordEvent)
	observe := func(module string, available bool) {
		auditCtx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if err := availability.Observe(auditCtx, module, available); err != nil {
			log.Warn("availability audit failed", "module", module, "error", err)
		}
	}
	serviceRead := func(ctx context.Context) services.Snapshot {
		snapshot := serviceCollector.List(ctx)
		observe("services", snapshot.System.Status == "available" && snapshot.User.Status == "available")
		return snapshot
	}
	dockerRead := func(ctx context.Context) docker.Snapshot {
		snapshot := dockerCollector.List(ctx)
		observe("docker", snapshot.Status == "available" && snapshot.NetworksStatus == "available" && snapshot.VolumesStatus == "available")
		return snapshot
	}
	portRead := func(ctx context.Context) ([]ports.Socket, error) {
		items, err := ports.Collect(ctx, "/proc")
		observe("ports", err == nil)
		return items, err
	}
	portDetector := &observability.PortDetector{}
	if baseline, configured, err := dataStore.LoadPortBaseline(context.Background()); err != nil {
		log.Warn("port baseline unavailable", "error", err)
	} else if configured {
		portDetector.SetBaseline(baseline)
	}
	portController := &observability.PortController{
		Detector: portDetector,
		Collect:  portRead,
		Save: func(ctx context.Context, bindings []observability.PortBinding) error {
			return dataStore.SavePortBaseline(ctx, time.Now().UTC(), bindings)
		},
		Record: func(ctx context.Context, binding observability.PortBinding) error {
			return dataStore.RecordEvent(ctx, store.Event{At: time.Now().UTC(), Type: "port_new", Module: "ports", Outcome: "observed", Target: binding.Key()})
		},
	}
	processRead := func(ctx context.Context) ([]processes.Process, error) {
		items, err := processCollector.List(ctx)
		observe("processes", err == nil)
		return items, err
	}
	networkRead := func(ctx context.Context) ([]network.Interface, error) {
		items, err := networkCollector.List(ctx)
		observe("network", err == nil)
		return items, err
	}
	storageRead := func(ctx context.Context) ([]storage.Mount, error) {
		items, err := storage.CollectWithIO(ctx, "/proc/self/mountinfo", "/proc/diskstats", storage.RealUsage)
		observe("storage", err == nil)
		return items, err
	}
	alertRules, err := dataStore.LoadAlertRules(context.Background())
	if err != nil {
		log.Warn("alert rules unavailable; defaults disabled", "error", err)
	}
	alertEngine := observability.NewAlertEngine()
	if activeAlerts, loadErr := dataStore.ActiveAlerts(context.Background()); loadErr == nil {
		alertEngine.Restore(activeAlerts)
	} else {
		log.Warn("alert state unavailable", "error", loadErr)
	}
	alertController := &observability.AlertController{Rules: alertRules, SaveRules: dataStore.SaveAlertRules, SaveAck: dataStore.AcknowledgeAlert}
	alertController.Monitor = &observability.AlertMonitor{Engine: alertEngine, Save: dataStore.SaveAlertTransition,
		Enabled: func() bool { return alertController.Rules.Desktop },
		Permit: func(ctx context.Context, at time.Time, alert observability.Alert) (bool, error) {
			allowed, err := dataStore.PermitAlertNotice(ctx, at, alert.Rule, alert.Target, 10*time.Minute)
			if err != nil {
				alertController.DesktopStatus = "unavailable"
				log.Warn("notification cooldown unavailable", "error", err)
			} else if !allowed {
				alertController.DesktopStatus = "cooldown"
			}
			return allowed, err
		},
		Notify: func(ctx context.Context, alert observability.Alert) error {
			err := (observability.DesktopNotifier{}).Notify(ctx, alert)
			if err != nil {
				alertController.DesktopStatus = "unavailable"
				log.Warn("desktop notification unavailable", "error", err)
			} else {
				alertController.DesktopStatus = "available"
			}
			return err
		},
	}
	changeMonitor := &observability.ChangeMonitor{Observer: &observability.ChangeObserver{}, Record: dataStore.RecordChanges}
	streamShutdown := make(chan struct{})
	sources := httpapi.Sources{System: systemCollector, SystemStreamInterval: cfg.CollectionInterval, StreamShutdown: streamShutdown, Services: serviceRead, ServiceLogs: serviceLogsReader.Read, Docker: dockerRead, DockerStats: dockerStatsCollector.Read, DockerDetails: dockerDetailsReader.Read, DockerLogs: dockerLogsReader.Read, DockerStorage: dockerDiskUsage.Read, Audit: dataStore.RecordEvent, SettingsRead: settingsRead, SettingsWrite: settingsWrite, TerminateProcess: processTerminator, DockerAction: dockerAction, ServiceAction: serviceAction, Ports: portRead, PortBaselineRead: func(context.Context) (observability.PortBaselineView, error) { return portController.View(), nil }, PortBaselineSave: portController.SaveBaseline, AlertRead: func(context.Context) (observability.AlertView, error) { return alertController.View(), nil }, AlertRulesSave: alertController.SetRules, AlertAcknowledge: alertController.Acknowledge, Processes: processRead, Network: networkRead, NetworkHistory: dataStore.NetworkHistory, Storage: storageRead, Partitions: func(ctx context.Context) ([]storage.Partition, error) {
		return storage.CollectPartitions(ctx, "/sys/class/block")
	}, HomeScan: homeScan, History: dataStore.History, Activity: dataStore.Events, Timeline: dataStore.Timeline}
	applyDisabledModules(cfg, &sources)
	server := newHTTPServer(cfg.Listen, auth.NewManager(credential), sources)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() { <-ctx.Done(); close(streamShutdown) }()
	if !moduleDisabled(cfg, "Ports") {
		go func() {
			ticker := time.NewTicker(15 * time.Second)
			defer ticker.Stop()
			failed := false
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					if !portController.View().Configured {
						continue
					}
					sampleCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
					err := portController.Tick(sampleCtx)
					cancel()
					if err != nil && !failed {
						log.Warn("port baseline observation failed", "error", err)
					}
					failed = err != nil
				}
			}
		}()
	}
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				rules := alertController.View().Rules
				sampleCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
				var mounts []storage.Mount
				storageAvailable := false
				var serviceSnapshot services.Snapshot
				var dockerSnapshot docker.Snapshot
				if rules.DiskHigh && !moduleDisabled(cfg, "Storage") {
					if result, err := storageRead(sampleCtx); err == nil {
						mounts = result
						storageAvailable = true
					}
				}
				if !moduleDisabled(cfg, "Services") {
					serviceSnapshot = serviceRead(sampleCtx)
				}
				if !moduleDisabled(cfg, "Docker") {
					dockerSnapshot = dockerRead(sampleCtx)
				}
				if rules.DiskHigh || rules.ServiceFailed || rules.ContainerUnhealthy {
					if err := alertController.Tick(sampleCtx, observability.CompleteConditions(alertController.View().Active, observability.Conditions(rules, mounts, serviceSnapshot, dockerSnapshot), storageAvailable, serviceSnapshot, dockerSnapshot)); err != nil {
						log.Warn("alert observation failed", "error", err)
					}
				}
				started := make(map[string]time.Time)
				if dockerSnapshot.Status == "available" {
					for i, container := range dockerSnapshot.Containers {
						if i >= 64 {
							break
						}
						if details, err := dockerDetailsReader.Read(sampleCtx, container.ID); err == nil && details.StartedAt != nil {
							started[container.ID] = *details.StartedAt
						}
					}
				}
				if err := changeMonitor.Tick(sampleCtx, serviceSnapshot, dockerSnapshot, started); err != nil {
					log.Warn("change observation failed", "error", err)
				}
				cancel()
			}
		}
	}()
	collected := make(chan struct{})
	go func() {
		defer close(collected)
		collectTicker := time.NewTicker(cfg.CollectionInterval)
		networkTicker := time.NewTicker(time.Minute)
		pruneTicker := time.NewTicker(time.Hour)
		defer collectTicker.Stop()
		defer networkTicker.Stop()
		defer pruneTicker.Stop()
		collectionFailed := false
		networkFailed := false
		collect := func() {
			sampleCtx, cancel := context.WithTimeout(ctx, cfg.CollectionInterval)
			defer cancel()
			err := history.Record(sampleCtx, systemCollector, dataStore)
			observe("system", err == nil)
			if err != nil {
				if !collectionFailed {
					log.Error("metric collection failed", "error", err)
				}
				collectionFailed = true
			} else {
				collectionFailed = false
			}
		}
		collectNetwork := func() {
			sampleCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			err := history.RecordNetwork(sampleCtx, time.Now().UTC().Truncate(time.Minute), networkCollector, dataStore)
			cancel()
			observe("network", err == nil)
			if err != nil {
				if !networkFailed {
					log.Error("network history collection failed", "error", err)
				}
				networkFailed = true
			} else {
				networkFailed = false
			}
		}
		prune := func() {
			if err := dataStore.Prune(ctx, time.Now().Add(-cfg.HistoryRetention)); err != nil {
				log.Error("history retention failed", "error", err)
			}
		}
		prune()
		collect()
		if !moduleDisabled(cfg, "Network") {
			collectNetwork()
		}
		for {
			select {
			case <-ctx.Done():
				return
			case <-collectTicker.C:
				collect()
			case <-networkTicker.C:
				if !moduleDisabled(cfg, "Network") {
					collectNetwork()
				}
			case <-pruneTicker.C:
				prune()
			}
		}
	}()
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
		stop()
		<-collected
		os.Exit(1)
	}
	<-collected
	if err := dataStore.RecordEvent(context.Background(), store.Event{At: time.Now().UTC(), Type: "shutdown", Module: "app", Outcome: "ok"}); err != nil {
		log.Error("shutdown audit failed", "error", err)
	}
	log.Info("stopped")
}

func newHTTPServer(listen string, manager *auth.Manager, sources httpapi.Sources) *http.Server {
	return &http.Server{
		Handler:           httpapi.NewWithAuth(listen, manager, sources),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		MaxHeaderBytes:    16 << 10,
		IdleTimeout:       30 * time.Second,
	}
}

func writeSettings(ctx context.Context, cfg config.Config, dataStore *store.Store, p config.Preferences) (config.SettingsView, error) {
	return writeSettingsWithSave(ctx, cfg, dataStore, p, config.Save)
}

type configEventWriter interface {
	RecordEvent(context.Context, store.Event) error
}

func writeSettingsWithSave(ctx context.Context, cfg config.Config, writer configEventWriter, p config.Preferences, save func(string, config.Preferences) error) (config.SettingsView, error) {
	if err := writer.RecordEvent(ctx, store.Event{At: time.Now().UTC(), Type: "config_change", Module: "settings", Outcome: "requested"}); err != nil {
		return config.SettingsView{}, err
	}
	if err := save(cfg.ConfigPath, p); err != nil {
		_ = recordConfigOutcome(writer, "failed")
		return config.SettingsView{}, err
	}
	if err := recordConfigOutcome(writer, "saved"); err != nil {
		return config.SettingsView{}, err
	}
	return config.View(cfg)
}

func recordConfigOutcome(writer configEventWriter, outcome string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return writer.RecordEvent(ctx, store.Event{At: time.Now().UTC(), Type: "config_change", Module: "settings", Outcome: outcome})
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
