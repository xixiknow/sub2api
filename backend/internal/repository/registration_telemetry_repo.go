package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

type registrationTelemetryRepository struct {
	db *sql.DB
}

func NewRegistrationTelemetryRepository(sqlDB *sql.DB) service.RegistrationTelemetryRepository {
	return &registrationTelemetryRepository{db: sqlDB}
}

func (r *registrationTelemetryRepository) Insert(ctx context.Context, ev *service.RegistrationTelemetryEvent) error {
	if r == nil || r.db == nil || ev == nil {
		return nil
	}
	var metaJSON any
	if len(ev.Meta) > 0 {
		if b, err := json.Marshal(ev.Meta); err == nil {
			metaJSON = string(b)
		}
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO registration_telemetry_events (
			flow_id, event_name, source, entry_type, user_id,
			email_hash, invite_code, browser_fp_hash, client_ip, user_agent,
			captcha_verified, email_verified, outcome, reason, meta
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15::jsonb)
	`,
		ev.FlowID, ev.EventName, ev.Source, ev.EntryType, ev.UserID,
		ev.EmailHash, ev.InviteCode, ev.BrowserFPHash, ev.ClientIP, ev.UserAgent,
		ev.CaptchaVerified, ev.EmailVerified, ev.Outcome, ev.Reason, metaJSON,
	)
	return err
}

func (r *registrationTelemetryRepository) List(ctx context.Context, filter service.RegistrationTelemetryFilter, params pagination.PaginationParams) ([]service.RegistrationTelemetryEvent, *pagination.PaginationResult, error) {
	if r == nil || r.db == nil {
		return []service.RegistrationTelemetryEvent{}, &pagination.PaginationResult{}, nil
	}
	var where []string
	var args []any
	idx := 1
	if v := strings.TrimSpace(filter.FlowID); v != "" {
		where = append(where, fmt.Sprintf("flow_id = $%d", idx))
		args = append(args, v)
		idx++
	}
	if v := strings.TrimSpace(filter.EventName); v != "" {
		where = append(where, fmt.Sprintf("event_name = $%d", idx))
		args = append(args, v)
		idx++
	}
	if v := strings.TrimSpace(filter.Source); v != "" {
		where = append(where, fmt.Sprintf("source = $%d", idx))
		args = append(args, v)
		idx++
	}
	if v := strings.TrimSpace(filter.EntryType); v != "" {
		where = append(where, fmt.Sprintf("entry_type = $%d", idx))
		args = append(args, v)
		idx++
	}
	if v := strings.TrimSpace(filter.ClientIP); v != "" {
		where = append(where, fmt.Sprintf("client_ip = $%d", idx))
		args = append(args, v)
		idx++
	}
	if filter.UserID != nil && *filter.UserID > 0 {
		where = append(where, fmt.Sprintf("user_id = $%d", idx))
		args = append(args, *filter.UserID)
		idx++
	}
	whereSQL := ""
	if len(where) > 0 {
		whereSQL = "WHERE " + strings.Join(where, " AND ")
	}

	var total int64
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM registration_telemetry_events "+whereSQL, args...).Scan(&total); err != nil {
		return nil, nil, err
	}

	page := params.Page
	if page < 1 {
		page = 1
	}
	pageSize := params.Limit()
	offset := params.Offset()
	args = append(args, pageSize, offset)

	rows, err := r.db.QueryContext(ctx, fmt.Sprintf(`
		SELECT id, flow_id, event_name, source, entry_type, user_id,
		       email_hash, invite_code, browser_fp_hash, client_ip, user_agent,
		       captcha_verified, email_verified, outcome, reason, meta, created_at
		FROM registration_telemetry_events
		%s
		ORDER BY created_at DESC, id DESC
		LIMIT $%d OFFSET $%d
	`, whereSQL, idx, idx+1), args...)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.RegistrationTelemetryEvent, 0)
	for rows.Next() {
		var item service.RegistrationTelemetryEvent
		var metaBytes []byte
		if err := rows.Scan(
			&item.ID, &item.FlowID, &item.EventName, &item.Source, &item.EntryType, &item.UserID,
			&item.EmailHash, &item.InviteCode, &item.BrowserFPHash, &item.ClientIP, &item.UserAgent,
			&item.CaptchaVerified, &item.EmailVerified, &item.Outcome, &item.Reason, &metaBytes, &item.CreatedAt,
		); err != nil {
			return nil, nil, err
		}
		if len(metaBytes) > 0 {
			var m map[string]any
			if err := json.Unmarshal(metaBytes, &m); err == nil {
				item.Meta = m
			}
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	return items, buildGiftPaginationResult(total, page, pageSize), nil
}
