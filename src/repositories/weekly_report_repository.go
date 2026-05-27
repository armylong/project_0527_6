package repositories

import (
	"database/sql"
	"table-asset-coverage/src/models"
)

type WeeklyReportRepository struct {
	db *sql.DB
}

func NewWeeklyReportRepository(db *sql.DB) *WeeklyReportRepository {
	return &WeeklyReportRepository{db: db}
}

func (r *WeeklyReportRepository) Create(report *models.WeeklyReport) error {
	query := `INSERT INTO weekly_reports (week_no, total_assets, covered_assets, critical_gaps, overload_employees, leave_impacts)
	          VALUES (?, ?, ?, ?, ?, ?)`
	result, err := r.db.Exec(query, report.WeekNo, report.TotalAssets, report.CoveredAssets, report.CriticalGaps, report.OverloadEmployees, report.LeaveImpacts)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	report.ID = id
	return nil
}

func (r *WeeklyReportRepository) GetByID(id int64) (*models.WeeklyReport, error) {
	query := `SELECT id, week_no, total_assets, covered_assets, critical_gaps, overload_employees, leave_impacts, generated_at
	          FROM weekly_reports WHERE id = ?`
	report := &models.WeeklyReport{}
	err := r.db.QueryRow(query, id).Scan(&report.ID, &report.WeekNo, &report.TotalAssets, &report.CoveredAssets, &report.CriticalGaps, &report.OverloadEmployees, &report.LeaveImpacts, &report.GeneratedAt)
	if err != nil {
		return nil, err
	}
	return report, nil
}

func (r *WeeklyReportRepository) GetByWeek(weekNo string) (*models.WeeklyReport, error) {
	query := `SELECT id, week_no, total_assets, covered_assets, critical_gaps, overload_employees, leave_impacts, generated_at
	          FROM weekly_reports WHERE week_no = ?`
	report := &models.WeeklyReport{}
	err := r.db.QueryRow(query, weekNo).Scan(&report.ID, &report.WeekNo, &report.TotalAssets, &report.CoveredAssets, &report.CriticalGaps, &report.OverloadEmployees, &report.LeaveImpacts, &report.GeneratedAt)
	if err != nil {
		return nil, err
	}
	return report, nil
}

func (r *WeeklyReportRepository) Update(report *models.WeeklyReport) error {
	query := `UPDATE weekly_reports SET total_assets = ?, covered_assets = ?, critical_gaps = ?, overload_employees = ?, leave_impacts = ?, generated_at = CURRENT_TIMESTAMP
	          WHERE week_no = ?`
	_, err := r.db.Exec(query, report.TotalAssets, report.CoveredAssets, report.CriticalGaps, report.OverloadEmployees, report.LeaveImpacts, report.WeekNo)
	return err
}

func (r *WeeklyReportRepository) Upsert(report *models.WeeklyReport) error {
	existing, err := r.GetByWeek(report.WeekNo)
	if err == sql.ErrNoRows {
		return r.Create(report)
	} else if err != nil {
		return err
	}
	report.ID = existing.ID
	return r.Update(report)
}

func (r *WeeklyReportRepository) Delete(id int64) error {
	query := "DELETE FROM weekly_reports WHERE id = ?"
	_, err := r.db.Exec(query, id)
	return err
}

func (r *WeeklyReportRepository) List(page, perPage int) ([]models.WeeklyReport, int64, error) {
	countQuery := "SELECT COUNT(*) FROM weekly_reports"
	var total int64
	err := r.db.QueryRow(countQuery).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	selectQuery := `SELECT id, week_no, total_assets, covered_assets, critical_gaps, overload_employees, leave_impacts, generated_at
	                FROM weekly_reports ORDER BY week_no DESC LIMIT ? OFFSET ?`
	offset := (page - 1) * perPage

	rows, err := r.db.Query(selectQuery, perPage, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var reports []models.WeeklyReport
	for rows.Next() {
		var report models.WeeklyReport
		err := rows.Scan(&report.ID, &report.WeekNo, &report.TotalAssets, &report.CoveredAssets, &report.CriticalGaps, &report.OverloadEmployees, &report.LeaveImpacts, &report.GeneratedAt)
		if err != nil {
			return nil, 0, err
		}
		reports = append(reports, report)
	}
	return reports, total, nil
}
