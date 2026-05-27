package repositories

import (
	"database/sql"
	"table-asset-coverage/src/models"
)

type OwnerShiftRepository struct {
	db *sql.DB
}

func NewOwnerShiftRepository(db *sql.DB) *OwnerShiftRepository {
	return &OwnerShiftRepository{db: db}
}

func (r *OwnerShiftRepository) Create(shift *models.OwnerShift) error {
	query := `INSERT INTO owner_shifts (asset_full_name, week_no, primary_employee_no, backup_employee_no, leave_calendar_ref, handover_start_at, handover_end_at, status)
	          VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
	result, err := r.db.Exec(query, shift.AssetFullName, shift.WeekNo, shift.PrimaryEmployeeNo, shift.BackupEmployeeNo, shift.LeaveCalendarRef, shift.HandoverStartAt, shift.HandoverEndAt, shift.Status)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	shift.ID = id
	return nil
}

func (r *OwnerShiftRepository) GetByID(id int64) (*models.OwnerShift, error) {
	query := `SELECT id, asset_full_name, week_no, primary_employee_no, backup_employee_no, leave_calendar_ref, handover_start_at, handover_end_at, status, created_at, updated_at
	          FROM owner_shifts WHERE id = ?`
	shift := &models.OwnerShift{}
	err := r.db.QueryRow(query, id).Scan(&shift.ID, &shift.AssetFullName, &shift.WeekNo, &shift.PrimaryEmployeeNo, &shift.BackupEmployeeNo, &shift.LeaveCalendarRef, &shift.HandoverStartAt, &shift.HandoverEndAt, &shift.Status, &shift.CreatedAt, &shift.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return shift, nil
}

func (r *OwnerShiftRepository) GetByAssetAndWeek(assetFullName, weekNo string) (*models.OwnerShift, error) {
	query := `SELECT id, asset_full_name, week_no, primary_employee_no, backup_employee_no, leave_calendar_ref, handover_start_at, handover_end_at, status, created_at, updated_at
	          FROM owner_shifts WHERE asset_full_name = ? AND week_no = ?`
	shift := &models.OwnerShift{}
	err := r.db.QueryRow(query, assetFullName, weekNo).Scan(&shift.ID, &shift.AssetFullName, &shift.WeekNo, &shift.PrimaryEmployeeNo, &shift.BackupEmployeeNo, &shift.LeaveCalendarRef, &shift.HandoverStartAt, &shift.HandoverEndAt, &shift.Status, &shift.CreatedAt, &shift.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return shift, nil
}

func (r *OwnerShiftRepository) GetByWeek(weekNo string) ([]models.OwnerShift, error) {
	query := `SELECT id, asset_full_name, week_no, primary_employee_no, backup_employee_no, leave_calendar_ref, handover_start_at, handover_end_at, status, created_at, updated_at
	          FROM owner_shifts WHERE week_no = ?`
	rows, err := r.db.Query(query, weekNo)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var shifts []models.OwnerShift
	for rows.Next() {
		var shift models.OwnerShift
		err := rows.Scan(&shift.ID, &shift.AssetFullName, &shift.WeekNo, &shift.PrimaryEmployeeNo, &shift.BackupEmployeeNo, &shift.LeaveCalendarRef, &shift.HandoverStartAt, &shift.HandoverEndAt, &shift.Status, &shift.CreatedAt, &shift.UpdatedAt)
		if err != nil {
			return nil, err
		}
		shifts = append(shifts, shift)
	}
	return shifts, nil
}

func (r *OwnerShiftRepository) GetByPrimaryEmployee(employeeNo string, weekNo string) ([]models.OwnerShift, error) {
	query := `SELECT id, asset_full_name, week_no, primary_employee_no, backup_employee_no, leave_calendar_ref, handover_start_at, handover_end_at, status, created_at, updated_at
	          FROM owner_shifts WHERE primary_employee_no = ? AND week_no = ?`
	rows, err := r.db.Query(query, employeeNo, weekNo)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var shifts []models.OwnerShift
	for rows.Next() {
		var shift models.OwnerShift
		err := rows.Scan(&shift.ID, &shift.AssetFullName, &shift.WeekNo, &shift.PrimaryEmployeeNo, &shift.BackupEmployeeNo, &shift.LeaveCalendarRef, &shift.HandoverStartAt, &shift.HandoverEndAt, &shift.Status, &shift.CreatedAt, &shift.UpdatedAt)
		if err != nil {
			return nil, err
		}
		shifts = append(shifts, shift)
	}
	return shifts, nil
}

func (r *OwnerShiftRepository) Update(shift *models.OwnerShift) error {
	query := `UPDATE owner_shifts SET primary_employee_no = ?, backup_employee_no = ?, leave_calendar_ref = ?, handover_start_at = ?, handover_end_at = ?, status = ?, updated_at = CURRENT_TIMESTAMP
	          WHERE id = ?`
	_, err := r.db.Exec(query, shift.PrimaryEmployeeNo, shift.BackupEmployeeNo, shift.LeaveCalendarRef, shift.HandoverStartAt, shift.HandoverEndAt, shift.Status, shift.ID)
	return err
}

func (r *OwnerShiftRepository) UpdateStatus(id int64, status models.ShiftStatus) error {
	query := "UPDATE owner_shifts SET status = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?"
	_, err := r.db.Exec(query, status, id)
	return err
}

func (r *OwnerShiftRepository) Delete(id int64) error {
	query := "DELETE FROM owner_shifts WHERE id = ?"
	_, err := r.db.Exec(query, id)
	return err
}

func (r *OwnerShiftRepository) List(filter map[string]interface{}, page, perPage int) ([]models.OwnerShift, int64, error) {
	baseQuery := "FROM owner_shifts WHERE 1=1"
	var args []interface{}

	if weekNo, ok := filter["weekNo"].(string); ok && weekNo != "" {
		baseQuery += " AND week_no = ?"
		args = append(args, weekNo)
	}
	if assetFullName, ok := filter["assetFullName"].(string); ok && assetFullName != "" {
		baseQuery += " AND asset_full_name = ?"
		args = append(args, assetFullName)
	}
	if primaryEmployeeNo, ok := filter["primaryEmployeeNo"].(string); ok && primaryEmployeeNo != "" {
		baseQuery += " AND primary_employee_no = ?"
		args = append(args, primaryEmployeeNo)
	}
	if status, ok := filter["status"].(string); ok && status != "" {
		baseQuery += " AND status = ?"
		args = append(args, status)
	}

	countQuery := "SELECT COUNT(*) " + baseQuery
	var total int64
	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	selectQuery := "SELECT id, asset_full_name, week_no, primary_employee_no, backup_employee_no, leave_calendar_ref, handover_start_at, handover_end_at, status, created_at, updated_at " + baseQuery + " ORDER BY week_no DESC, asset_full_name ASC LIMIT ? OFFSET ?"
	offset := (page - 1) * perPage
	args = append(args, perPage, offset)

	rows, err := r.db.Query(selectQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var shifts []models.OwnerShift
	for rows.Next() {
		var shift models.OwnerShift
		err := rows.Scan(&shift.ID, &shift.AssetFullName, &shift.WeekNo, &shift.PrimaryEmployeeNo, &shift.BackupEmployeeNo, &shift.LeaveCalendarRef, &shift.HandoverStartAt, &shift.HandoverEndAt, &shift.Status, &shift.CreatedAt, &shift.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		shifts = append(shifts, shift)
	}
	return shifts, total, nil
}

func (r *OwnerShiftRepository) CountByPrimaryEmployee(employeeNo, weekNo string) (int, error) {
	query := "SELECT COUNT(*) FROM owner_shifts WHERE primary_employee_no = ? AND week_no = ? AND status != ?"
	var count int
	err := r.db.QueryRow(query, employeeNo, weekNo, models.ShiftStatusCancelled).Scan(&count)
	return count, err
}

func (r *OwnerShiftRepository) GetConfirmedShiftsByWeek(weekNo string) ([]models.OwnerShift, error) {
	query := `SELECT id, asset_full_name, week_no, primary_employee_no, backup_employee_no, leave_calendar_ref, handover_start_at, handover_end_at, status, created_at, updated_at
	          FROM owner_shifts WHERE week_no = ? AND status = ?`
	rows, err := r.db.Query(query, weekNo, models.ShiftStatusConfirmed)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var shifts []models.OwnerShift
	for rows.Next() {
		var shift models.OwnerShift
		err := rows.Scan(&shift.ID, &shift.AssetFullName, &shift.WeekNo, &shift.PrimaryEmployeeNo, &shift.BackupEmployeeNo, &shift.LeaveCalendarRef, &shift.HandoverStartAt, &shift.HandoverEndAt, &shift.Status, &shift.CreatedAt, &shift.UpdatedAt)
		if err != nil {
			return nil, err
		}
		shifts = append(shifts, shift)
	}
	return shifts, nil
}
