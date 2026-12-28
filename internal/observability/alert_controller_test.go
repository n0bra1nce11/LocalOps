package observability

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestAlertControllerDoesNotEnableRuleIfSaveFails(t *testing.T) {
	c := &AlertController{Monitor: &AlertMonitor{Engine: NewAlertEngine()}, SaveRules: func(context.Context, AlertRules) error { return errors.New("db") }}
	if _, err := c.SetRules(context.Background(), AlertRules{DiskHigh: true}); err == nil {
		t.Fatal("save succeeded")
	}
	if c.View().Rules.DiskHigh {
		t.Fatal("rule enabled without persistence")
	}
}

func TestDisablingRuleClearsActiveEpisode(t *testing.T) {
	engine := NewAlertEngine()
	bad := []Condition{{Rule: "service_failed", Target: "user/demo.service", Available: true, Firing: true}}
	engine.Observe(bad)
	engine.Observe(bad)
	c := &AlertController{Rules: AlertRules{ServiceFailed: true}, Monitor: &AlertMonitor{Engine: engine}, SaveRules: func(context.Context, AlertRules) error { return nil }}
	if _, err := c.SetRules(context.Background(), AlertRules{}); err != nil {
		t.Fatal(err)
	}
	if len(c.View().Active) != 0 {
		t.Fatal("disabled alert still active")
	}
}

func TestDisabledRuleIgnoresInflightSample(t *testing.T) {
	c := &AlertController{Monitor: &AlertMonitor{Engine: NewAlertEngine(), Save: func(context.Context, time.Time, Alert) error { return nil }}}
	bad := []Condition{{Rule: "service_failed", Target: "user/demo.service", Available: true, Firing: true}}
	if err := c.Tick(context.Background(), bad); err != nil {
		t.Fatal(err)
	}
	if err := c.Tick(context.Background(), bad); err != nil {
		t.Fatal(err)
	}
	if len(c.View().Active) != 0 {
		t.Fatal("disabled rule fired")
	}
}

func TestAlertViewReportsDesktopDeliveryStatus(t *testing.T){
 c:=&AlertController{Rules:AlertRules{Desktop:true},DesktopStatus:"unavailable"}
 if c.View().DesktopStatus!="unavailable"{t.Fatal("delivery status hidden")}
 c.Rules.Desktop=false
 if c.View().DesktopStatus!="off"{t.Fatal("disabled delivery status")}
}
