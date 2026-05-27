package schemas

import "time"

type CreateOwnerShiftRequest struct {
	AssetFullName     string     `json:"assetFullName" binding:"required"`
	WeekNo            string     `json:"weekNo" binding:"required"`
	PrimaryEmployeeNo string     `json:"primaryEmployeeNo" binding:"required"`
	BackupEmployeeNo  string     `json:"backupEmployeeNo"`
	LeaveCalendarRef  string     `json:"leaveCalendarRef"`
	HandoverStartAt   *time.Time `json:"handoverStartAt"`
	HandoverEndAt     *time.Time `json:"handoverEndAt"`
}

type UpdateOwnerShiftRequest struct {
	PrimaryEmployeeNo string     `json:"primaryEmployeeNo,omitempty"`
	BackupEmployeeNo  string     `json:"backupEmployeeNo,omitempty"`
	LeaveCalendarRef  string     `json:"leaveCalendarRef,omitempty"`
	HandoverStartAt   *time.Time `json:"handoverStartAt,omitempty"`
	HandoverEndAt     *time.Time `json:"handoverEndAt,omitempty"`
}

type ConfirmShiftRequest struct {
	Operator string `json:"operator" binding:"required"`
	Reason   string `json:"reason"`
}

type OwnerShiftResponse struct {
	ID                 int64     `json:"id"`
	AssetFullName      string    `json:"assetFullName"`
	WeekNo             string    `json:"weekNo"`
	PrimaryEmployeeNo  string    `json:"primaryEmployeeNo"`
	BackupEmployeeNo   string    `json:"backupEmployeeNo"`
	LeaveCalendarRef   string    `json:"leaveCalendarRef"`
	HandoverStartAt    *time.Time `json:"handoverStartAt"`
	HandoverEndAt      *time.Time `json:"handoverEndAt"`
	Status             string    `json:"status"`
	HasBackup          bool      `json:"hasBackup"`
	HasHandover        bool      `json:"hasHandover"`
}

type OwnerShiftListRequest struct {
	WeekNo            string `form:"weekNo"`
	AssetFullName     string `form:"assetFullName"`
	PrimaryEmployeeNo string `form:"primaryEmployeeNo"`
	Status            string `form:"status"`
	Page              int    `form:"page" binding:"omitempty,min=1"`
	PerPage           int    `form:"perPage" binding:"omitempty,min=1,max=100"`
}

type ImportShiftsRequest struct {
	Shifts []CreateOwnerShiftRequest `json:"shifts" binding:"required,dive"`
}

type ImportShiftsResponse struct {
	SuccessCount int      `json:"successCount"`
	FailedCount  int      `json:"failedCount"`
	Errors       []string `json:"errors,omitempty"`
}
