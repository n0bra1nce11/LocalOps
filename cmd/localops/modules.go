package main

import (
	"strings"

	"localops/internal/config"
	"localops/internal/httpapi"
)

func moduleDisabled(cfg config.Config, name string) bool {
	for _, module := range strings.Split(cfg.DisabledModules, ",") {
		if module == name {
			return true
		}
	}
	return false
}

// Removing the source leaves the route unregistered in the HTTP handler.
func applyDisabledModules(cfg config.Config, sources *httpapi.Sources) {
	if moduleDisabled(cfg, "Ports") {
		sources.Ports = nil
		sources.PortBaselineRead = nil
		sources.PortBaselineSave = nil
	}
	if moduleDisabled(cfg, "Processes") {
		sources.Processes = nil
		sources.TerminateProcess = nil
	}
	if moduleDisabled(cfg, "Docker") {
		sources.Docker = nil
		sources.DockerStats = nil
		sources.DockerDetails = nil
		sources.DockerLogs = nil
		sources.DockerStorage = nil
		sources.DockerAction = nil
	}
	if moduleDisabled(cfg, "Services") {
		sources.Services = nil
		sources.ServiceLogs = nil
		sources.ServiceAction = nil
	}
	if moduleDisabled(cfg, "Storage") {
		sources.Storage = nil
		sources.Partitions = nil
		sources.HomeScan = nil
	}
	if moduleDisabled(cfg, "Network") {
		sources.Network = nil
		sources.NetworkHistory = nil
	}
}
