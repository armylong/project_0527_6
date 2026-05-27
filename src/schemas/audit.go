package schemas

import "time"

type ShiftAuditLogResponse struct {
	ID                   int64     `json:"id"`
	ShiftID              int64     `json:"shiftId"`
	Action               string    `json:"action"`
	OldPrimaryEmployeeNo string    `json:"oldPrimaryEmployeeNo"`
	NewPrimaryEmployeeNo string    `json:"newPrimaryEmployeeNo"`
	OldBackupEmployeeNo  string    `json:"oldBackupEmployeeNo"`
	NewBackupEmployeeNo  string    `json:"newBackupEmployeeNo"`
	Operator             string    `json:"operator"`
	Reason               string    `json:"reason"`
	CreatedAt            time.Time `json:"createdAt"`
	IsPrimaryChange      bool      `json:"isPrimaryChange"`
	IsBackupChange       bool      `json:"isBackupChange"`
}

type AuditTimelineRequest struct {
	ShiftID    int64  `form:"shiftId"`
	AssetName  string `form:"assetName"`
	WeekNo     string `form:"weekNo"`
	Operator   string `form:"operator"`
	Action     string `form:"action"`
	StartDate  string `form:"startDate"`
	EndDate    string `form:"endDate"`
	Page       int    `form:"page" binding:"omitempty,min=1"`
	PerPage    int    `form:"perPage" binding:"omitempty,min=1,max=100"`
}

type AuditTimelineResponse struct {
	Logs  []ShiftAuditLogResponse `json:"logs"`
	Total int64                   `json:"total"`
}
