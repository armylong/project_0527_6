package repositories

import (
	"database/sql"
	"table-asset-coverage/src/models"
)

type ShiftAuditLogRepository struct {
	db *sql.DB
}

func NewShiftAuditLogRepository(db *sql.DB) *ShiftAuditLogRepository {
	return &ShiftAuditLogRepository{db: db}
}

func (r *ShiftAuditLogRepository) Create(log *models.ShiftAuditLog) error {
	query := `INSERT INTO shift_audit_logs (shift_id, action, old_primary_employee_no, new_primary_employee_no, old_backup_employee_no, new_backup_employee_no, operator, reason)
	          VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
	result, err := r.db.Exec(query, log.ShiftID, log.Action, log.OldPrimaryEmployeeNo, log.NewPrimaryEmployeeNo, log.OldBackupEmployeeNo, log.NewBackupEmployeeNo, log.Operator, log.Reason)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	log.ID = id
	return nil
}

func (r *ShiftAuditLogRepository) GetByID(id int64) (*models.ShiftAuditLog, error) {
	query := `SELECT id, shift_id, action, old_primary_employee_no, new_primary_employee_no, old_backup_employee_no, new_backup_employee_no, operator, reason, created_at
	          FROM shift_audit_logs WHERE id = ?`
	log := &models.ShiftAuditLog{}
	err := r.db.QueryRow(query, id).Scan(&log.ID, &log.ShiftID, &log.Action, &log.OldPrimaryEmployeeNo, &log.NewPrimaryEmployeeNo, &log.OldBackupEmployeeNo, &log.NewBackupEmployeeNo, &log.Operator, &log.Reason, &log.CreatedAt)
	if err != nil {
		return nil, err
	}
	return log, nil
}

func (r *ShiftAuditLogRepository) GetByShiftID(shiftID int64) ([]models.ShiftAuditLog, error) {
	query := `SELECT id, shift_id, action, old_primary_employee_no, new_primary_employee_no, old_backup_employee_no, new_backup_employee_no, operator, reason, created_at
	          FROM shift_audit_logs WHERE shift_id = ? ORDER BY created_at DESC`
	rows, err := r.db.Query(query, shiftID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []models.ShiftAuditLog
	for rows.Next() {
		var log models.ShiftAuditLog
		err := rows.Scan(&log.ID, &log.ShiftID, &log.Action, &log.OldPrimaryEmployeeNo, &log.NewPrimaryEmployeeNo, &log.OldBackupEmployeeNo, &log.NewBackupEmployeeNo, &log.Operator, &log.Reason, &log.CreatedAt)
		if err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}
	return logs, nil
}

func (r *ShiftAuditLogRepository) List(filter map[string]interface{}, page, perPage int) ([]models.ShiftAuditLog, int64, error) {
	baseQuery := "FROM shift_audit_logs WHERE 1=1"
	var args []interface{}

	if shiftID, ok := filter["shiftID"].(int64); ok && shiftID > 0 {
		baseQuery += " AND shift_id = ?"
		args = append(args, shiftID)
	}
	if operator, ok := filter["operator"].(string); ok && operator != "" {
		baseQuery += " AND operator = ?"
		args = append(args, operator)
	}
	if action, ok := filter["action"].(string); ok && action != "" {
		baseQuery += " AND action = ?"
		args = append(args, action)
	}

	countQuery := "SELECT COUNT(*) " + baseQuery
	var total int64
	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	selectQuery := "SELECT id, shift_id, action, old_primary_employee_no, new_primary_employee_no, old_backup_employee_no, new_backup_employee_no, operator, reason, created_at " + baseQuery + " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	offset := (page - 1) * perPage
	args = append(args, perPage, offset)

	rows, err := r.db.Query(selectQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var logs []models.ShiftAuditLog
	for rows.Next() {
		var log models.ShiftAuditLog
		err := rows.Scan(&log.ID, &log.ShiftID, &log.Action, &log.OldPrimaryEmployeeNo, &log.NewPrimaryEmployeeNo, &log.OldBackupEmployeeNo, &log.NewBackupEmployeeNo, &log.Operator, &log.Reason, &log.CreatedAt)
		if err != nil {
			return nil, 0, err
		}
		logs = append(logs, log)
	}
	return logs, total, nil
}
