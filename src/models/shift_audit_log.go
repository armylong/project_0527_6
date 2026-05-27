package models

import "time"

type AuditAction string

const (
	AuditActionCreate   AuditAction = "create"
	AuditActionUpdate   AuditAction = "update"
	AuditActionConfirm  AuditAction = "confirm"
	AuditActionCancel   AuditAction = "cancel"
	AuditActionHandover AuditAction = "handover"
)

type ShiftAuditLog struct {
	ID                   int64       `json:"id"`
	ShiftID              int64       `json:"shiftId"`
	Action               AuditAction `json:"action"`
	OldPrimaryEmployeeNo string      `json:"oldPrimaryEmployeeNo"`
	NewPrimaryEmployeeNo string      `json:"newPrimaryEmployeeNo"`
	OldBackupEmployeeNo  string      `json:"oldBackupEmployeeNo"`
	NewBackupEmployeeNo  string      `json:"newBackupEmployeeNo"`
	Operator             string      `json:"operator"`
	Reason               string      `json:"reason"`
	CreatedAt            time.Time   `json:"createdAt"`
}

func (l *ShiftAuditLog) IsPrimaryChange() bool {
	return l.OldPrimaryEmployeeNo != l.NewPrimaryEmployeeNo
}

func (l *ShiftAuditLog) IsBackupChange() bool {
	return l.OldBackupEmployeeNo != l.NewBackupEmployeeNo
}
