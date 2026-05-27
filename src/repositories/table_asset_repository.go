package repositories

import (
	"database/sql"
	"table-asset-coverage/src/models"
)

type TableAssetRepository struct {
	db *sql.DB
}

func NewTableAssetRepository(db *sql.DB) *TableAssetRepository {
	return &TableAssetRepository{db: db}
}

func (r *TableAssetRepository) Create(asset *models.TableAsset) error {
	query := `INSERT INTO table_assets (full_name, domain, tier, sla_hour, owner_group, downstream_reports, active_partition_pattern)
	          VALUES (?, ?, ?, ?, ?, ?, ?)`
	result, err := r.db.Exec(query, asset.FullName, asset.Domain, asset.Tier, asset.SLAHour, asset.OwnerGroup, asset.DownstreamReports, asset.ActivePartitionPattern)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	asset.ID = id
	return nil
}

func (r *TableAssetRepository) GetByID(id int64) (*models.TableAsset, error) {
	query := `SELECT id, full_name, domain, tier, sla_hour, owner_group, downstream_reports, active_partition_pattern, created_at, updated_at
	          FROM table_assets WHERE id = ?`
	asset := &models.TableAsset{}
	err := r.db.QueryRow(query, id).Scan(&asset.ID, &asset.FullName, &asset.Domain, &asset.Tier, &asset.SLAHour, &asset.OwnerGroup, &asset.DownstreamReports, &asset.ActivePartitionPattern, &asset.CreatedAt, &asset.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return asset, nil
}

func (r *TableAssetRepository) GetByFullName(fullName string) (*models.TableAsset, error) {
	query := `SELECT id, full_name, domain, tier, sla_hour, owner_group, downstream_reports, active_partition_pattern, created_at, updated_at
	          FROM table_assets WHERE full_name = ?`
	asset := &models.TableAsset{}
	err := r.db.QueryRow(query, fullName).Scan(&asset.ID, &asset.FullName, &asset.Domain, &asset.Tier, &asset.SLAHour, &asset.OwnerGroup, &asset.DownstreamReports, &asset.ActivePartitionPattern, &asset.CreatedAt, &asset.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return asset, nil
}

func (r *TableAssetRepository) GetAll(domain string, tier int, page, perPage int) ([]models.TableAsset, int64, error) {
	var args []interface{}
	baseQuery := "FROM table_assets WHERE 1=1"
	countQuery := "SELECT COUNT(*) " + baseQuery
	selectQuery := "SELECT id, full_name, domain, tier, sla_hour, owner_group, downstream_reports, active_partition_pattern, created_at, updated_at " + baseQuery

	if domain != "" {
		baseQuery += " AND domain = ?"
		countQuery = "SELECT COUNT(*) FROM table_assets WHERE domain = ?"
		args = append(args, domain)
	}
	if tier > 0 {
		baseQuery += " AND tier = ?"
		args = append(args, tier)
	}

	var total int64
	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * perPage
	selectQuery += " ORDER BY tier DESC, full_name ASC LIMIT ? OFFSET ?"
	args = append(args, perPage, offset)

	rows, err := r.db.Query(selectQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var assets []models.TableAsset
	for rows.Next() {
		var asset models.TableAsset
		err := rows.Scan(&asset.ID, &asset.FullName, &asset.Domain, &asset.Tier, &asset.SLAHour, &asset.OwnerGroup, &asset.DownstreamReports, &asset.ActivePartitionPattern, &asset.CreatedAt, &asset.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		assets = append(assets, asset)
	}
	return assets, total, nil
}

func (r *TableAssetRepository) Update(asset *models.TableAsset) error {
	query := `UPDATE table_assets SET domain = ?, tier = ?, sla_hour = ?, owner_group = ?, downstream_reports = ?, active_partition_pattern = ?, updated_at = CURRENT_TIMESTAMP
	          WHERE id = ?`
	_, err := r.db.Exec(query, asset.Domain, asset.Tier, asset.SLAHour, asset.OwnerGroup, asset.DownstreamReports, asset.ActivePartitionPattern, asset.ID)
	return err
}

func (r *TableAssetRepository) Delete(id int64) error {
	query := "DELETE FROM table_assets WHERE id = ?"
	_, err := r.db.Exec(query, id)
	return err
}

func (r *TableAssetRepository) GetCriticalAssets() ([]models.TableAsset, error) {
	query := `SELECT id, full_name, domain, tier, sla_hour, owner_group, downstream_reports, active_partition_pattern, created_at, updated_at
	          FROM table_assets WHERE tier >= 3 ORDER BY tier DESC`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var assets []models.TableAsset
	for rows.Next() {
		var asset models.TableAsset
		err := rows.Scan(&asset.ID, &asset.FullName, &asset.Domain, &asset.Tier, &asset.SLAHour, &asset.OwnerGroup, &asset.DownstreamReports, &asset.ActivePartitionPattern, &asset.CreatedAt, &asset.UpdatedAt)
		if err != nil {
			return nil, err
		}
		assets = append(assets, asset)
	}
	return assets, nil
}

func (r *TableAssetRepository) GetAllAssets() ([]models.TableAsset, error) {
	query := `SELECT id, full_name, domain, tier, sla_hour, owner_group, downstream_reports, active_partition_pattern, created_at, updated_at
	          FROM table_assets ORDER BY tier DESC, full_name ASC`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var assets []models.TableAsset
	for rows.Next() {
		var asset models.TableAsset
		err := rows.Scan(&asset.ID, &asset.FullName, &asset.Domain, &asset.Tier, &asset.SLAHour, &asset.OwnerGroup, &asset.DownstreamReports, &asset.ActivePartitionPattern, &asset.CreatedAt, &asset.UpdatedAt)
		if err != nil {
			return nil, err
		}
		assets = append(assets, asset)
	}
	return assets, nil
}
