package observability

import (
	"context"
	"errors"
	"sync"
)

type AlertView struct {
	Rules         AlertRules `json:"rules"`
	Active        []Alert    `json:"active"`
	DesktopStatus string     `json:"desktop_status"`
}
type AlertController struct {
	mu            sync.Mutex
	Rules         AlertRules
	DesktopStatus string
	Monitor       *AlertMonitor
	SaveRules     func(context.Context, AlertRules) error
	SaveAck       func(context.Context, string, string) error
}

func (c *AlertController) View() AlertView { c.mu.Lock(); defer c.mu.Unlock(); return c.view() }
func (c *AlertController) view() AlertView {
	active := []Alert{}
	if c.Monitor != nil && c.Monitor.Engine != nil {
		active = c.Monitor.Engine.Active()
	}
	status := "off"
	if c.Rules.Desktop {
		status = c.DesktopStatus
		if status == "" {
			status = "awaiting event"
		}
	}
	return AlertView{Rules: c.Rules, Active: active, DesktopStatus: status}
}
func (c *AlertController) SetRules(ctx context.Context, r AlertRules) (AlertView, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.SaveRules == nil {
		return AlertView{}, errors.New("alert rules unavailable")
	}
	if err := c.SaveRules(ctx, r); err != nil {
		return AlertView{}, err
	}
	previousDesktop := c.Rules.Desktop
	c.Rules = r
	if !r.Desktop {
		c.DesktopStatus = "off"
	} else if !previousDesktop {
		c.DesktopStatus = "awaiting event"
	}
	if c.Monitor != nil && c.Monitor.Engine != nil {
		c.Monitor.Engine.RemoveDisabled(r)
	}
	return c.view(), nil
}
func (c *AlertController) Acknowledge(ctx context.Context, rule, target string) (AlertView, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.SaveAck == nil || c.Monitor == nil || c.Monitor.Engine == nil {
		return AlertView{}, errors.New("alert acknowledgement unavailable")
	}
	found := false
	for _, a := range c.Monitor.Engine.Active() {
		if a.Rule == rule && a.Target == target {
			found = true
			break
		}
	}
	if !found {
		return AlertView{}, errors.New("alert not active")
	}
	if err := c.SaveAck(ctx, rule, target); err != nil {
		return AlertView{}, err
	}
	c.Monitor.Engine.Acknowledge(rule, target)
	return c.view(), nil
}
func (c *AlertController) Tick(ctx context.Context, conditions []Condition) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.Monitor == nil {
		return errors.New("alert monitor unavailable")
	}
	filtered := make([]Condition, 0, len(conditions))
	for _, condition := range conditions {
		if (condition.Rule == "disk_high" && c.Rules.DiskHigh) ||
			(condition.Rule == "service_failed" && c.Rules.ServiceFailed) ||
			(condition.Rule == "container_unhealthy" && c.Rules.ContainerUnhealthy) {
			filtered = append(filtered, condition)
		}
	}
	return c.Monitor.Tick(ctx, filtered)
}
