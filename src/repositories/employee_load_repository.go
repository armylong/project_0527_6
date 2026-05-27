package repositories

import (
	"database/sql"
	"table-asset-coverage/src/models"
)

type EmployeeLoadRepository struct {
	db *sql.DB
}

func NewEmployeeLoadRepository(db *sql.DB) *EmployeeLoadRepository {
	return &EmployeeLoadRepository{db: db}
}

func (r *EmployeeLoadRepository) Create(load *models.EmployeeLoad) error {
	query := `INSERT INTO employee_loads (employee_no, week_no, primary_asset_count, backup_asset_count, is_overloaded)
	          VALUES (?, ?, ?, ?, ?)`
	result, err := r.db.Exec(query, load.EmployeeNo, load.WeekNo, load.PrimaryAssetCount, load.BackupAssetCount, load.IsOverloaded)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	load.ID = id
	return nil
}

func (r *EmployeeLoadRepository) GetByID(id int64) (*models.EmployeeLoad, error) {
	query := `SELECT id, employee_no, week_no, primary_asset_count, backup_asset_count, is_overloaded, calculated_at
	          FROM employee_loads WHERE id = ?`
	load := &models.EmployeeLoad{}
	err := r.db.QueryRow(query, id).Scan(&load.ID, &load.EmployeeNo, &load.WeekNo, &load.PrimaryAssetCount, &load.BackupAssetCount, &load.IsOverloaded, &load.CalculatedAt)
	if err != nil {
		return nil, err
	}
	return load, nil
}

func (r *EmployeeLoadRepository) GetByEmployeeAndWeek(employeeNo, weekNo string) (*models.EmployeeLoad, error) {
	query := `SELECT id, employee_no, week_no, primary_asset_count, backup_asset_count, is_overloaded, calculated_at
	          FROM employee_loads WHERE employee_no = ? AND week_no = ?`
	load := &models.EmployeeLoad{}
	err := r.db.QueryRow(query, employeeNo, weekNo).Scan(&load.ID, &load.EmployeeNo, &load.WeekNo, &load.PrimaryAssetCount, &load.BackupAssetCount, &load.IsOverloaded, &load.CalculatedAt)
	if err != nil {
		return nil, err
	}
	return load, nil
}

func (r *EmployeeLoadRepository) Update(load *models.EmployeeLoad) error {
	query := `UPDATE employee_loads SET primary_asset_count = ?, backup_asset_count = ?, is_overloaded = ?, calculated_at = CURRENT_TIMESTAMP
	          WHERE employee_no = ? AND week_no = ?`
	_, err := r.db.Exec(query, load.PrimaryAssetCount, load.BackupAssetCount, load.IsOverloaded, load.EmployeeNo, load.WeekNo)
	return err
}

func (r *EmployeeLoadRepository) Upsert(load *models.EmployeeLoad) error {
	existing, err := r.GetByEmployeeAndWeek(load.EmployeeNo, load.WeekNo)
	if err == sql.ErrNoRows {
		return r.Create(load)
	} else if err != nil {
		return err
	}
	load.ID = existing.ID
	return r.Update(load)
}

func (r *EmployeeLoadRepository) Delete(id int64) error {
	query := "DELETE FROM employee_loads WHERE id = ?"
	_, err := r.db.Exec(query, id)
	return err
}

func (r *EmployeeLoadRepository) List(filter map[string]interface{}, page, perPage int) ([]models.EmployeeLoad, int64, error) {
	baseQuery := "FROM employee_loads WHERE 1=1"
	var args []interface{}

	if employeeNo, ok := filter["employeeNo"].(string); ok && employeeNo != "" {
		baseQuery += " AND employee_no = ?"
		args = append(args, employeeNo)
	}
	if weekNo, ok := filter["weekNo"].(string); ok && weekNo != "" {
		baseQuery += " AND week_no = ?"
		args = append(args, weekNo)
	}
	if overloaded, ok := filter["overloaded"].(bool); ok {
		baseQuery += " AND is_overloaded = ?"
		args = append(args, overloaded)
	}

	countQuery := "SELECT COUNT(*) " + baseQuery
	var total int64
	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	selectQuery := "SELECT id, employee_no, week_no, primary_asset_count, backup_asset_count, is_overloaded, calculated_at " + baseQuery + " ORDER BY week_no DESC, primary_asset_count DESC LIMIT ? OFFSET ?"
	offset := (page - 1) * perPage
	args = append(args, perPage, offset)

	rows, err := r.db.Query(selectQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var loads []models.EmployeeLoad
	for rows.Next() {
		var load models.EmployeeLoad
		err := rows.Scan(&load.ID, &load.EmployeeNo, &load.WeekNo, &load.PrimaryAssetCount, &load.BackupAssetCount, &load.IsOverloaded, &load.CalculatedAt)
		if err != nil {
			return nil, 0, err
		}
		loads = append(loads, load)
	}
	return loads, total, nil
}

func (r *EmployeeLoadRepository) GetOverloadedEmployees(weekNo string) ([]models.EmployeeLoad, error) {
	query := `SELECT id, employee_no, week_no, primary_asset_count, backup_asset_count, is_overloaded, calculated_at
	          FROM employee_loads WHERE week_no = ? AND is_overloaded = ?`
	rows, err := r.db.Query(query, weekNo, true)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var loads []models.EmployeeLoad
	for rows.Next() {
		var load models.EmployeeLoad
		err := rows.Scan(&load.ID, &load.EmployeeNo, &load.WeekNo, &load.PrimaryAssetCount, &load.BackupAssetCount, &load.IsOverloaded, &load.CalculatedAt)
		if err != nil {
			return nil, err
		}
		loads = append(loads, load)
	}
	return loads, nil
}

func (r *EmployeeLoadRepository) GetByWeek(weekNo string) ([]models.EmployeeLoad, error) {
	query := `SELECT id, employee_no, week_no, primary_asset_count, backup_asset_count, is_overloaded, calculated_at
	          FROM employee_loads WHERE week_no = ?`
	rows, err := r.db.Query(query, weekNo)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var loads []models.EmployeeLoad
	for rows.Next() {
		var load models.EmployeeLoad
		err := rows.Scan(&load.ID, &load.EmployeeNo, &load.WeekNo, &load.PrimaryAssetCount, &load.BackupAssetCount, &load.IsOverloaded, &load.CalculatedAt)
		if err != nil {
			return nil, err
		}
		loads = append(loads, load)
	}
	return loads, nil
}
