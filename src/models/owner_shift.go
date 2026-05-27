package models

import "time"

type ShiftStatus string

const (
	ShiftStatusPending   ShiftStatus = "pending"
	ShiftStatusConfirmed ShiftStatus = "confirmed"
	ShiftStatusCancelled ShiftStatus = "cancelled"
)

type OwnerShift struct {
	ID                 int64       `json:"id"`
	AssetFullName      string      `json:"assetFullName"`
	WeekNo             string      `json:"weekNo"`
	PrimaryEmployeeNo  string      `json:"primaryEmployeeNo"`
	BackupEmployeeNo   string      `json:"backupEmployeeNo"`
	LeaveCalendarRef   string      `json:"leaveCalendarRef"`
	HandoverStartAt    *time.Time  `json:"handoverStartAt"`
	HandoverEndAt      *time.Time  `json:"handoverEndAt"`
	Status             ShiftStatus `json:"status"`
	CreatedAt          time.Time   `json:"createdAt"`
	UpdatedAt          time.Time   `json:"updatedAt"`
}

func (s *OwnerShift) IsConfirmed() bool {
	return s.Status == ShiftStatusConfirmed
}

func (s *OwnerShift) HasBackup() bool {
	return s.BackupEmployeeNo != ""
}

func (s *OwnerShift) HasHandover() bool {
	return s.HandoverStartAt != nil && s.HandoverEndAt != nil
}
