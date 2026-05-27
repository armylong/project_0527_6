package repositories

import (
	"database/sql"
	"table-asset-coverage/src/models"
)

type CoverageSnapshotRepository struct {
	db *sql.DB
}

func NewCoverageSnapshotRepository(db *sql.DB) *CoverageSnapshotRepository {
	return &CoverageSnapshotRepository{db: db}
}

func (r *CoverageSnapshotRepository) Create(snapshot *models.CoverageSnapshot) error {
	query := `INSERT INTO coverage_snapshots (week_no, asset_count, covered_critical_count, gap_asset_names, coverage_rate, calculated_at)
	          VALUES (?, ?, ?, ?, ?, ?)`
	result, err := r.db.Exec(query, snapshot.WeekNo, snapshot.AssetCount, snapshot.CoveredCriticalCount, snapshot.GapAssetNames, snapshot.CoverageRate, snapshot.CalculatedAt)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	snapshot.ID = id
	return nil
}

func (r *CoverageSnapshotRepository) GetByID(id int64) (*models.CoverageSnapshot, error) {
	query := `SELECT id, week_no, asset_count, covered_critical_count, gap_asset_names, coverage_rate, calculated_at
	          FROM coverage_snapshots WHERE id = ?`
	snapshot := &models.CoverageSnapshot{}
	err := r.db.QueryRow(query, id).Scan(&snapshot.ID, &snapshot.WeekNo, &snapshot.AssetCount, &snapshot.CoveredCriticalCount, &snapshot.GapAssetNames, &snapshot.CoverageRate, &snapshot.CalculatedAt)
	if err != nil {
		return nil, err
	}
	return snapshot, nil
}

func (r *CoverageSnapshotRepository) GetByWeek(weekNo string) (*models.CoverageSnapshot, error) {
	query := `SELECT id, week_no, asset_count, covered_critical_count, gap_asset_names, coverage_rate, calculated_at
	          FROM coverage_snapshots WHERE week_no = ?`
	snapshot := &models.CoverageSnapshot{}
	err := r.db.QueryRow(query, weekNo).Scan(&snapshot.ID, &snapshot.WeekNo, &snapshot.AssetCount, &snapshot.CoveredCriticalCount, &snapshot.GapAssetNames, &snapshot.CoverageRate, &snapshot.CalculatedAt)
	if err != nil {
		return nil, err
	}
	return snapshot, nil
}

func (r *CoverageSnapshotRepository) Update(snapshot *models.CoverageSnapshot) error {
	query := `UPDATE coverage_snapshots SET asset_count = ?, covered_critical_count = ?, gap_asset_names = ?, coverage_rate = ?, calculated_at = ?
	          WHERE week_no = ?`
	_, err := r.db.Exec(query, snapshot.AssetCount, snapshot.CoveredCriticalCount, snapshot.GapAssetNames, snapshot.CoverageRate, snapshot.CalculatedAt, snapshot.WeekNo)
	return err
}

func (r *CoverageSnapshotRepository) Upsert(snapshot *models.CoverageSnapshot) error {
	existing, err := r.GetByWeek(snapshot.WeekNo)
	if err == sql.ErrNoRows {
		return r.Create(snapshot)
	} else if err != nil {
		return err
	}
	snapshot.ID = existing.ID
	return r.Update(snapshot)
}

func (r *CoverageSnapshotRepository) Delete(id int64) error {
	query := "DELETE FROM coverage_snapshots WHERE id = ?"
	_, err := r.db.Exec(query, id)
	return err
}

func (r *CoverageSnapshotRepository) List(page, perPage int) ([]models.CoverageSnapshot, int64, error) {
	countQuery := "SELECT COUNT(*) FROM coverage_snapshots"
	var total int64
	err := r.db.QueryRow(countQuery).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	selectQuery := `SELECT id, week_no, asset_count, covered_critical_count, gap_asset_names, coverage_rate, calculated_at
	                FROM coverage_snapshots ORDER BY week_no DESC LIMIT ? OFFSET ?`
	offset := (page - 1) * perPage

	rows, err := r.db.Query(selectQuery, perPage, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var snapshots []models.CoverageSnapshot
	for rows.Next() {
		var snapshot models.CoverageSnapshot
		err := rows.Scan(&snapshot.ID, &snapshot.WeekNo, &snapshot.AssetCount, &snapshot.CoveredCriticalCount, &snapshot.GapAssetNames, &snapshot.CoverageRate, &snapshot.CalculatedAt)
		if err != nil {
			return nil, 0, err
		}
		snapshots = append(snapshots, snapshot)
	}
	return snapshots, total, nil
}

func (r *CoverageSnapshotRepository) GetLatest() (*models.CoverageSnapshot, error) {
	query := `SELECT id, week_no, asset_count, covered_critical_count, gap_asset_names, coverage_rate, calculated_at
	          FROM coverage_snapshots ORDER BY calculated_at DESC LIMIT 1`
	snapshot := &models.CoverageSnapshot{}
	err := r.db.QueryRow(query).Scan(&snapshot.ID, &snapshot.WeekNo, &snapshot.AssetCount, &snapshot.CoveredCriticalCount, &snapshot.GapAssetNames, &snapshot.CoverageRate, &snapshot.CalculatedAt)
	if err != nil {
		return nil, err
	}
	return snapshot, nil
}
