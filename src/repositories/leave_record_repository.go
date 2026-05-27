package repositories

import (
	"database/sql"
	"table-asset-coverage/src/models"
)

type LeaveRecordRepository struct {
	db *sql.DB
}

func NewLeaveRecordRepository(db *sql.DB) *LeaveRecordRepository {
	return &LeaveRecordRepository{db: db}
}

func (r *LeaveRecordRepository) Create(record *models.LeaveRecord) error {
	query := `INSERT INTO leave_records (employee_no, leave_type, from_at, to_at, approval_ticket, status)
	          VALUES (?, ?, ?, ?, ?, ?)`
	result, err := r.db.Exec(query, record.EmployeeNo, record.LeaveType, record.FromAt, record.ToAt, record.ApprovalTicket, record.Status)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	record.ID = id
	return nil
}

func (r *LeaveRecordRepository) GetByID(id int64) (*models.LeaveRecord, error) {
	query := `SELECT id, employee_no, leave_type, from_at, to_at, approval_ticket, status, created_at, updated_at
	          FROM leave_records WHERE id = ?`
	record := &models.LeaveRecord{}
	err := r.db.QueryRow(query, id).Scan(&record.ID, &record.EmployeeNo, &record.LeaveType, &record.FromAt, &record.ToAt, &record.ApprovalTicket, &record.Status, &record.CreatedAt, &record.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return record, nil
}

func (r *LeaveRecordRepository) GetByEmployee(employeeNo string) ([]models.LeaveRecord, error) {
	query := `SELECT id, employee_no, leave_type, from_at, to_at, approval_ticket, status, created_at, updated_at
	          FROM leave_records WHERE employee_no = ? ORDER BY from_at DESC`
	rows, err := r.db.Query(query, employeeNo)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []models.LeaveRecord
	for rows.Next() {
		var record models.LeaveRecord
		err := rows.Scan(&record.ID, &record.EmployeeNo, &record.LeaveType, &record.FromAt, &record.ToAt, &record.ApprovalTicket, &record.Status, &record.CreatedAt, &record.UpdatedAt)
		if err != nil {
			return nil, err
		}
		records = append(records, record)
	}
	return records, nil
}

func (r *LeaveRecordRepository) GetApprovedLeavesByEmployee(employeeNo string) ([]models.LeaveRecord, error) {
	query := `SELECT id, employee_no, leave_type, from_at, to_at, approval_ticket, status, created_at, updated_at
	          FROM leave_records WHERE employee_no = ? AND status = ? ORDER BY from_at DESC`
	rows, err := r.db.Query(query, employeeNo, models.LeaveStatusApproved)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []models.LeaveRecord
	for rows.Next() {
		var record models.LeaveRecord
		err := rows.Scan(&record.ID, &record.EmployeeNo, &record.LeaveType, &record.FromAt, &record.ToAt, &record.ApprovalTicket, &record.Status, &record.CreatedAt, &record.UpdatedAt)
		if err != nil {
			return nil, err
		}
		records = append(records, record)
	}
	return records, nil
}

func (r *LeaveRecordRepository) Update(record *models.LeaveRecord) error {
	query := `UPDATE leave_records SET leave_type = ?, from_at = ?, to_at = ?, approval_ticket = ?, status = ?, updated_at = CURRENT_TIMESTAMP
	          WHERE id = ?`
	_, err := r.db.Exec(query, record.LeaveType, record.FromAt, record.ToAt, record.ApprovalTicket, record.Status, record.ID)
	return err
}

func (r *LeaveRecordRepository) UpdateStatus(id int64, status models.LeaveStatus) error {
	query := "UPDATE leave_records SET status = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?"
	_, err := r.db.Exec(query, status, id)
	return err
}

func (r *LeaveRecordRepository) Delete(id int64) error {
	query := "DELETE FROM leave_records WHERE id = ?"
	_, err := r.db.Exec(query, id)
	return err
}

func (r *LeaveRecordRepository) List(filter map[string]interface{}, page, perPage int) ([]models.LeaveRecord, int64, error) {
	baseQuery := "FROM leave_records WHERE 1=1"
	var args []interface{}

	if employeeNo, ok := filter["employeeNo"].(string); ok && employeeNo != "" {
		baseQuery += " AND employee_no = ?"
		args = append(args, employeeNo)
	}
	if status, ok := filter["status"].(string); ok && status != "" {
		baseQuery += " AND status = ?"
		args = append(args, status)
	}
	if leaveType, ok := filter["leaveType"].(string); ok && leaveType != "" {
		baseQuery += " AND leave_type = ?"
		args = append(args, leaveType)
	}

	countQuery := "SELECT COUNT(*) " + baseQuery
	var total int64
	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	selectQuery := "SELECT id, employee_no, leave_type, from_at, to_at, approval_ticket, status, created_at, updated_at " + baseQuery + " ORDER BY from_at DESC LIMIT ? OFFSET ?"
	offset := (page - 1) * perPage
	args = append(args, perPage, offset)

	rows, err := r.db.Query(selectQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var records []models.LeaveRecord
	for rows.Next() {
		var record models.LeaveRecord
		err := rows.Scan(&record.ID, &record.EmployeeNo, &record.LeaveType, &record.FromAt, &record.ToAt, &record.ApprovalTicket, &record.Status, &record.CreatedAt, &record.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		records = append(records, record)
	}
	return records, total, nil
}

func (r *LeaveRecordRepository) GetOverlappingLeaves(employeeNos []string, start, end string) ([]models.LeaveRecord, error) {
	query := `SELECT id, employee_no, leave_type, from_at, to_at, approval_ticket, status, created_at, updated_at
	          FROM leave_records WHERE employee_no IN (` + placeholders(len(employeeNos)) + `) AND status = ? AND from_at < ? AND to_at > ?`
	args := make([]interface{}, len(employeeNos)+3)
	for i, no := range employeeNos {
		args[i] = no
	}
	args[len(employeeNos)] = models.LeaveStatusApproved
	args[len(employeeNos)+1] = end
	args[len(employeeNos)+2] = start

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []models.LeaveRecord
	for rows.Next() {
		var record models.LeaveRecord
		err := rows.Scan(&record.ID, &record.EmployeeNo, &record.LeaveType, &record.FromAt, &record.ToAt, &record.ApprovalTicket, &record.Status, &record.CreatedAt, &record.UpdatedAt)
		if err != nil {
			return nil, err
		}
		records = append(records, record)
	}
	return records, nil
}

func placeholders(n int) string {
	if n <= 0 {
		return ""
	}
	result := "?"
	for i := 1; i < n; i++ {
		result += ",?"
	}
	return result
}
