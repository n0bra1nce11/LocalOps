package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"localops/internal/observability"
)

func (s *Store) SavePortBaseline(ctx context.Context, at time.Time, bindings []observability.PortBinding) error {
	if at.IsZero() || len(bindings) > 4096 {
		return errors.New("invalid port baseline")
	}
	for _, item := range bindings {
		if !item.Valid() {
			return errors.New("invalid port binding")
		}
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM port_baseline_bindings`); err != nil {
		return err
	}
	seen := make(map[string]bool, len(bindings))
	for _, item := range bindings {
		if seen[item.Key()] {
			continue
		}
		seen[item.Key()] = true
		if _, err := tx.ExecContext(ctx, `INSERT INTO port_baseline_bindings(protocol,family,address,port,binding) VALUES(?,?,?,?,?)`, item.Protocol, item.Family, item.Address, item.Port, item.Binding); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO port_baseline(id,saved_at_ms) VALUES(1,?) ON CONFLICT(id) DO UPDATE SET saved_at_ms=excluded.saved_at_ms`, at.UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) LoadPortBaseline(ctx context.Context) ([]observability.PortBinding, bool, error) {
	var at int64
	if err := s.db.QueryRowContext(ctx, `SELECT saved_at_ms FROM port_baseline WHERE id=1`).Scan(&at); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, false, nil
		}
		return nil, false, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT protocol,family,address,port,binding FROM port_baseline_bindings ORDER BY protocol,family,address,port`)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	items := make([]observability.PortBinding, 0)
	for rows.Next() {
		var item observability.PortBinding
		var port int64
		if err := rows.Scan(&item.Protocol, &item.Family, &item.Address, &port, &item.Binding); err != nil {
			return nil, false, err
		}
		if port < 1 || port > 65535 {
			return nil, false, errors.New("invalid stored port")
		}
		item.Port = uint16(port)
		if !item.Valid() {
			return nil, false, errors.New("invalid stored binding")
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	return items, true, nil
}
