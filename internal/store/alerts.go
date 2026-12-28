package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"localops/internal/observability"
)

func validAlertTarget(rule, target string) bool {
	if !map[string]bool{"disk_high": true, "service_failed": true, "container_unhealthy": true, "port_new": true}[rule] {
		return false
	}
	return target != "" && len(target) <= 256 && !strings.ContainsAny(target, "\r\n\x00")
}
func (s *Store) LoadAlertRules(ctx context.Context) (observability.AlertRules, error) {
	var vals [4]int
	err := s.db.QueryRowContext(ctx, `SELECT disk_high,service_failed,container_unhealthy,desktop FROM alert_rules WHERE id=1`).Scan(&vals[0], &vals[1], &vals[2], &vals[3])
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return observability.AlertRules{}, nil
		}
		return observability.AlertRules{}, err
	}
	return observability.AlertRules{DiskHigh: vals[0] != 0, ServiceFailed: vals[1] != 0, ContainerUnhealthy: vals[2] != 0, Desktop: vals[3] != 0}, nil
}
func (s *Store) SaveAlertRules(ctx context.Context, r observability.AlertRules) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `INSERT INTO alert_rules(id,disk_high,service_failed,container_unhealthy,desktop) VALUES(1,?,?,?,?) ON CONFLICT(id) DO UPDATE SET disk_high=excluded.disk_high,service_failed=excluded.service_failed,container_unhealthy=excluded.container_unhealthy,desktop=excluded.desktop`, r.DiskHigh, r.ServiceFailed, r.ContainerUnhealthy, r.Desktop); err != nil {
		return err
	}
	for _, item := range []struct {
		rule    string
		enabled bool
	}{{"disk_high", r.DiskHigh}, {"service_failed", r.ServiceFailed}, {"container_unhealthy", r.ContainerUnhealthy}} {
		if !item.enabled {
			if _, err := tx.ExecContext(ctx, `DELETE FROM alert_state WHERE rule=?`, item.rule); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}
func (s *Store) ActiveAlerts(ctx context.Context) ([]observability.Alert, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT rule,target,acknowledged FROM alert_state ORDER BY rule,target LIMIT 1000`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []observability.Alert{}
	for rows.Next() {
		var a observability.Alert
		var ack int
		if err := rows.Scan(&a.Rule, &a.Target, &ack); err != nil {
			return nil, err
		}
		a.State = "firing"
		a.Acknowledged = ack != 0
		out = append(out, a)
	}
	return out, rows.Err()
}
func (s *Store) SaveAlertTransition(ctx context.Context, at time.Time, a observability.Alert) error {
	if at.IsZero() || !validAlertTarget(a.Rule, a.Target) || (a.State != "firing" && a.State != "resolved") {
		return errors.New("invalid alert transition")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if a.State == "firing" {
		_, err = tx.ExecContext(ctx, `INSERT INTO alert_state(rule,target,acknowledged,fired_at_ms) VALUES(?,?,0,?) ON CONFLICT(rule,target) DO UPDATE SET acknowledged=0,fired_at_ms=excluded.fired_at_ms`, a.Rule, a.Target, at.UnixMilli())
	} else {
		_, err = tx.ExecContext(ctx, `DELETE FROM alert_state WHERE rule=? AND target=?`, a.Rule, a.Target)
	}
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO events(at_ms,type,module,outcome,target) VALUES(?,?,?,?,?)`, at.UnixMilli(), "alert_transition", a.Rule, a.State, a.Target); err != nil {
		return err
	}
	return tx.Commit()
}
func (s *Store) AcknowledgeAlert(ctx context.Context, rule, target string) error {
	if !validAlertTarget(rule, target) {
		return errors.New("invalid alert target")
	}
	result, err := s.db.ExecContext(ctx, `UPDATE alert_state SET acknowledged=1 WHERE rule=? AND target=?`, rule, target)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return errors.New("alert not active")
	}
	return nil
}

// PermitAlertNotice records an attempted delivery before the session bus call.
// A failed delivery remains cooled down so an unavailable desktop cannot flood
// repeated attempts or notifications after a process restart.
func (s *Store) PermitAlertNotice(ctx context.Context, at time.Time, rule, target string, cooldown time.Duration) (bool, error) {
	if at.IsZero() || !validAlertTarget(rule, target) || cooldown < time.Minute || cooldown > 24*time.Hour {
		return false, errors.New("invalid notification permit")
	}
	result, err := s.db.ExecContext(ctx, `INSERT INTO alert_notice(rule,target,sent_at_ms) VALUES(?,?,?) ON CONFLICT(rule,target) DO UPDATE SET sent_at_ms=excluded.sent_at_ms WHERE alert_notice.sent_at_ms<=?`, rule, target, at.UnixMilli(), at.Add(-cooldown).UnixMilli())
	if err != nil {
		return false, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	return affected == 1, nil
}
