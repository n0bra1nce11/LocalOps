package store

import (
	"context"
	"errors"
	"localops/internal/observability"
	"strings"
	"time"
)

func (s *Store) RecordChanges(ctx context.Context, at time.Time, changes []observability.Change) error {
	if at.IsZero() || len(changes) > 1000 {
		return errors.New("invalid changes")
	}
	for _, c := range changes {
		if !map[string]bool{"service_change": true, "container_change": true}[c.Type] || !map[string]bool{"services": true, "docker": true}[c.Module] || c.Target == "" || len(c.Target) > 256 || c.Outcome == "" || len(c.Outcome) > 64 || strings.ContainsAny(c.Target+c.Outcome, "\r\n\x00") {
			return errors.New("invalid change")
		}
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, c := range changes {
		if _, err := tx.ExecContext(ctx, `INSERT INTO events(at_ms,type,module,outcome,target) VALUES(?,?,?,?,?)`, at.UnixMilli(), c.Type, c.Module, c.Outcome, c.Target); err != nil {
			return err
		}
	}
	return tx.Commit()
}
func (s *Store) Timeline(ctx context.Context, since time.Time, limit int) ([]Event, error) {
	if since.IsZero() || limit < 1 || limit > 1000 {
		return nil, errors.New("invalid timeline query")
	}
	rows, err := s.db.QueryContext(ctx, `SELECT at_ms,type,module,outcome,target FROM events WHERE at_ms>=? AND type IN ('port_new','service_change','container_change') ORDER BY at_ms DESC,id DESC LIMIT ?`, since.UnixMilli(), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Event{}
	for rows.Next() {
		var at int64
		var e Event
		if err := rows.Scan(&at, &e.Type, &e.Module, &e.Outcome, &e.Target); err != nil {
			return nil, err
		}
		e.At = time.UnixMilli(at).UTC()
		out = append(out, e)
	}
	return out, rows.Err()
}
