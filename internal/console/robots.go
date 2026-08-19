package console

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

func (s *Store) ManuscriptPage(ctx context.Context, current, size int, keyword string) (Page[Manuscript], error) {
	current, size, offset := pageBounds(current, size)
	keyword = "%" + strings.TrimSpace(keyword) + "%"
	page := Page[Manuscript]{Records: make([]Manuscript, 0), Current: current, Size: size}
	rows, err := s.pool.Query(ctx, `SELECT id,title,material_class,cataloged_on,accession_number,repository_code,storage_zone,donor_name,curator_contact,condition_status,status
		FROM console_manuscripts WHERE deleted_at IS NULL AND (title ILIKE $1 OR accession_number ILIKE $1)
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`, keyword, size, offset)
	if err != nil {
		return page, fmt.Errorf("查询馆藏古籍列表: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var item Manuscript
		var date *time.Time
		if err := rows.Scan(&item.ID, &item.Title, &item.MaterialClass, &date, &item.AccessionNumber, &item.RepositoryCode, &item.StorageZone, &item.DonorName, &item.CuratorContact, &item.ConditionStatus, &item.Status); err != nil {
			return page, fmt.Errorf("读取馆藏古籍信息: %w", err)
		}
		item.CatalogedOn = formatDate(date)
		page.Records = append(page.Records, item)
	}
	if err := rows.Err(); err != nil {
		return page, fmt.Errorf("读取馆藏古籍列表: %w", err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM console_manuscripts WHERE deleted_at IS NULL AND (title ILIKE $1 OR accession_number ILIKE $1)`, keyword).Scan(&page.Total); err != nil {
		return page, fmt.Errorf("统计馆藏古籍数量: %w", err)
	}
	return page, nil
}

func (s *Store) ManuscriptList(ctx context.Context) ([]Manuscript, error) {
	page, err := s.ManuscriptPage(ctx, 1, 100, "")
	return page.Records, err
}

func (s *Store) ManuscriptByID(ctx context.Context, id string) (Manuscript, error) {
	var item Manuscript
	var date *time.Time
	err := s.pool.QueryRow(ctx, `SELECT id,title,material_class,cataloged_on,accession_number,repository_code,storage_zone,donor_name,curator_contact,condition_status,status
		FROM console_manuscripts WHERE id=$1 AND deleted_at IS NULL`, id).Scan(
		&item.ID, &item.Title, &item.MaterialClass, &date, &item.AccessionNumber, &item.RepositoryCode, &item.StorageZone, &item.DonorName, &item.CuratorContact, &item.ConditionStatus, &item.Status,
	)
	item.CatalogedOn = formatDate(date)
	return item, wrap("查询馆藏古籍", err)
}

func (s *Store) CreateManuscript(ctx context.Context, item Manuscript) (Manuscript, error) {
	item.ID = uuid.NewString()
	_, err := s.pool.Exec(ctx, `INSERT INTO console_manuscripts(id,title,material_class,cataloged_on,accession_number,repository_code,storage_zone,donor_name,curator_contact,condition_status,status)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`, item.ID, strings.TrimSpace(item.Title), item.MaterialClass, parseDate(item.CatalogedOn), item.AccessionNumber, item.RepositoryCode, item.StorageZone, item.DonorName, item.CuratorContact, item.ConditionStatus, item.Status)
	return item, wrap("新增馆藏古籍", err)
}

func (s *Store) UpdateManuscript(ctx context.Context, item Manuscript) error {
	tag, err := s.pool.Exec(ctx, `UPDATE console_manuscripts SET title=$1,material_class=$2,cataloged_on=$3,accession_number=$4,repository_code=$5,storage_zone=$6,donor_name=$7,curator_contact=$8,condition_status=$9,status=$10,updated_at=now()
		WHERE id=$11 AND deleted_at IS NULL`, strings.TrimSpace(item.Title), item.MaterialClass, parseDate(item.CatalogedOn), item.AccessionNumber, item.RepositoryCode, item.StorageZone, item.DonorName, item.CuratorContact, item.ConditionStatus, item.Status, item.ID)
	if err == nil && tag.RowsAffected() != 1 {
		return fmt.Errorf("更新馆藏古籍: 记录不存在")
	}
	return wrap("更新馆藏古籍", err)
}

func (s *Store) DeleteManuscript(ctx context.Context, id string) error {
	tag, err := s.pool.Exec(ctx, `UPDATE console_manuscripts SET deleted_at=now(),updated_at=now() WHERE id=$1 AND deleted_at IS NULL`, id)
	if err == nil && tag.RowsAffected() != 1 {
		return fmt.Errorf("删除馆藏古籍: 记录不存在")
	}
	return wrap("删除馆藏古籍", err)
}
