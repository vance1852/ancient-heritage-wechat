package console

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

func (s *Store) ConditionRecordPage(ctx context.Context, current, size int, manuscriptID string) (Page[ConditionRecord], error) {
	current, size, offset := pageBounds(current, size)
	page := Page[ConditionRecord]{Records: make([]ConditionRecord, 0), Current: current, Size: size}
	where := ""
	args := []any{size, offset}
	if manuscriptID != "" {
		where = "WHERE h.manuscript_id=$3"
		args = append(args, manuscriptID)
	}
	rows, err := s.pool.Query(ctx, `SELECT h.id,h.manuscript_id,e.title,h.relative_humidity,h.temperature_c,h.illuminance_lux,h.acidity_ph,h.pest_index,h.remark,h.recorded_at
		FROM console_condition_records h JOIN console_manuscripts e ON e.id=h.manuscript_id `+where+` ORDER BY h.recorded_at DESC LIMIT $1 OFFSET $2`, args...)
	if err != nil {
		return page, fmt.Errorf("查询保存环境记录: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var item ConditionRecord
		if err := rows.Scan(&item.ID, &item.ManuscriptID, &item.ManuscriptTitle, &item.RelativeHumidity, &item.TemperatureC, &item.IlluminanceLux, &item.AcidityPH, &item.PestIndex, &item.Remark, &item.RecordedAt); err != nil {
			return page, fmt.Errorf("读取保存环境记录: %w", err)
		}
		page.Records = append(page.Records, item)
	}
	countQuery := `SELECT count(*) FROM console_condition_records`
	countArgs := []any{}
	if manuscriptID != "" {
		countQuery += ` WHERE manuscript_id=$1`
		countArgs = append(countArgs, manuscriptID)
	}
	if err := s.pool.QueryRow(ctx, countQuery, countArgs...).Scan(&page.Total); err != nil {
		return page, fmt.Errorf("统计保存环境记录: %w", err)
	}
	return page, rows.Err()
}

func (s *Store) CreateConditionRecord(ctx context.Context, item ConditionRecord) (ConditionRecord, error) {
	item.ID = uuid.NewString()
	if item.RecordedAt.IsZero() {
		if err := s.pool.QueryRow(ctx, `INSERT INTO console_condition_records(id,manuscript_id,relative_humidity,temperature_c,illuminance_lux,acidity_ph,pest_index,remark)
			VALUES($1,$2,$3,$4,$5,$6,$7,$8) RETURNING recorded_at`, item.ID, item.ManuscriptID, item.RelativeHumidity, item.TemperatureC, item.IlluminanceLux, item.AcidityPH, item.PestIndex, item.Remark).Scan(&item.RecordedAt); err != nil {
			return ConditionRecord{}, wrap("新增保存环境记录", err)
		}
	} else {
		_, err := s.pool.Exec(ctx, `INSERT INTO console_condition_records(id,manuscript_id,relative_humidity,temperature_c,illuminance_lux,acidity_ph,pest_index,remark,recorded_at)
			VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`, item.ID, item.ManuscriptID, item.RelativeHumidity, item.TemperatureC, item.IlluminanceLux, item.AcidityPH, item.PestIndex, item.Remark, item.RecordedAt)
		if err != nil {
			return ConditionRecord{}, wrap("新增保存环境记录", err)
		}
	}
	return item, nil
}

func (s *Store) LogPage(ctx context.Context, current, size int) (Page[Log], error) {
	current, size, offset := pageBounds(current, size)
	page := Page[Log]{Records: make([]Log, 0), Current: current, Size: size}
	rows, err := s.pool.Query(ctx, `SELECT id,username,operation,method,ip,created_at FROM console_logs ORDER BY created_at DESC LIMIT $1 OFFSET $2`, size, offset)
	if err != nil {
		return page, fmt.Errorf("查询日志: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var item Log
		if err := rows.Scan(&item.ID, &item.Username, &item.Operation, &item.Method, &item.IP, &item.CreateTime); err != nil {
			return page, fmt.Errorf("读取日志: %w", err)
		}
		page.Records = append(page.Records, item)
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM console_logs`).Scan(&page.Total); err != nil {
		return page, fmt.Errorf("统计日志: %w", err)
	}
	return page, rows.Err()
}
