package console

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

func (s *Store) SatellitePage(ctx context.Context, current, size int, keyword string) (Page[Satellite], error) {
	current, size, offset := pageBounds(current, size)
	keyword = "%" + strings.TrimSpace(keyword) + "%"
	page := Page[Satellite]{Records: make([]Satellite, 0), Current: current, Size: size}
	rows, err := s.pool.Query(ctx, `SELECT id,title,spacecraft_class,commissioned_on,accession_number,repository_code,storage_zone,donor_name,curator_contact,condition_status,status
		FROM console_satellites WHERE deleted_at IS NULL AND (title ILIKE $1 OR accession_number ILIKE $1)
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`, keyword, size, offset)
	if err != nil {
		return page, fmt.Errorf("查询馆藏芯片批次列表: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var item Satellite
		var date *time.Time
		if err := rows.Scan(&item.ID, &item.Title, &item.SpacecraftClass, &date, &item.AccessionNumber, &item.RepositoryCode, &item.StorageZone, &item.DonorName, &item.CuratorContact, &item.ConditionStatus, &item.Status); err != nil {
			return page, fmt.Errorf("读取馆藏芯片批次信息: %w", err)
		}
		item.CommissionedOn = formatDate(date)
		page.Records = append(page.Records, item)
	}
	if err := rows.Err(); err != nil {
		return page, fmt.Errorf("读取馆藏芯片批次列表: %w", err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM console_satellites WHERE deleted_at IS NULL AND (title ILIKE $1 OR accession_number ILIKE $1)`, keyword).Scan(&page.Total); err != nil {
		return page, fmt.Errorf("统计馆藏芯片批次数量: %w", err)
	}
	return page, nil
}

func (s *Store) SatelliteList(ctx context.Context) ([]Satellite, error) {
	page, err := s.SatellitePage(ctx, 1, 100, "")
	return page.Records, err
}

func (s *Store) SatelliteByID(ctx context.Context, id string) (Satellite, error) {
	var item Satellite
	var date *time.Time
	err := s.pool.QueryRow(ctx, `SELECT id,title,spacecraft_class,commissioned_on,accession_number,repository_code,storage_zone,donor_name,curator_contact,condition_status,status
		FROM console_satellites WHERE id=$1 AND deleted_at IS NULL`, id).Scan(
		&item.ID, &item.Title, &item.SpacecraftClass, &date, &item.AccessionNumber, &item.RepositoryCode, &item.StorageZone, &item.DonorName, &item.CuratorContact, &item.ConditionStatus, &item.Status,
	)
	item.CommissionedOn = formatDate(date)
	return item, wrap("查询馆藏芯片批次", err)
}

func (s *Store) CreateSatellite(ctx context.Context, item Satellite) (Satellite, error) {
	item.ID = uuid.NewString()
	_, err := s.pool.Exec(ctx, `INSERT INTO console_satellites(id,title,spacecraft_class,commissioned_on,accession_number,repository_code,storage_zone,donor_name,curator_contact,condition_status,status)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`, item.ID, strings.TrimSpace(item.Title), item.SpacecraftClass, parseDate(item.CommissionedOn), item.AccessionNumber, item.RepositoryCode, item.StorageZone, item.DonorName, item.CuratorContact, item.ConditionStatus, item.Status)
	return item, wrap("新增馆藏芯片批次", err)
}

func (s *Store) UpdateSatellite(ctx context.Context, item Satellite) error {
	tag, err := s.pool.Exec(ctx, `UPDATE console_satellites SET title=$1,spacecraft_class=$2,commissioned_on=$3,accession_number=$4,repository_code=$5,storage_zone=$6,donor_name=$7,curator_contact=$8,condition_status=$9,status=$10,updated_at=now()
		WHERE id=$11 AND deleted_at IS NULL`, strings.TrimSpace(item.Title), item.SpacecraftClass, parseDate(item.CommissionedOn), item.AccessionNumber, item.RepositoryCode, item.StorageZone, item.DonorName, item.CuratorContact, item.ConditionStatus, item.Status, item.ID)
	if err == nil && tag.RowsAffected() != 1 {
		return fmt.Errorf("更新馆藏芯片批次: 记录不存在")
	}
	return wrap("更新馆藏芯片批次", err)
}

func (s *Store) DeleteSatellite(ctx context.Context, id string) error {
	tag, err := s.pool.Exec(ctx, `UPDATE console_satellites SET deleted_at=now(),updated_at=now() WHERE id=$1 AND deleted_at IS NULL`, id)
	if err == nil && tag.RowsAffected() != 1 {
		return fmt.Errorf("删除馆藏芯片批次: 记录不存在")
	}
	return wrap("删除馆藏芯片批次", err)
}
