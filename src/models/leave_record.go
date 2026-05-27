package models

import "time"

type LeaveType string
type LeaveStatus string

const (
	LeaveTypeAnnual  LeaveType = "annual"
	LeaveTypeSick    LeaveType = "sick"
	LeaveTypePersonal LeaveType = "personal"
	LeaveTypeOther   LeaveType = "other"
)

const (
	LeaveStatusPending  LeaveStatus = "pending"
	LeaveStatusApproved LeaveStatus = "approved"
	LeaveStatusRejected LeaveStatus = "rejected"
	LeaveStatusCancelled LeaveStatus = "cancelled"
)

type LeaveRecord struct {
	ID             int64       `json:"id"`
	EmployeeNo     string      `json:"employeeNo"`
	LeaveType      LeaveType   `json:"leaveType"`
	FromAt         time.Time   `json:"fromAt"`
	ToAt           time.Time   `json:"toAt"`
	ApprovalTicket string      `json:"approvalTicket"`
	Status         LeaveStatus `json:"status"`
	CreatedAt      time.Time   `json:"createdAt"`
	UpdatedAt      time.Time   `json:"updatedAt"`
}

func (l *LeaveRecord) IsApproved() bool {
	return l.Status == LeaveStatusApproved
}

func (l *LeaveRecord) DurationDays() int {
	return int(l.ToAt.Sub(l.FromAt).Hours()/24) + 1
}

func (l *LeaveRecord) OverlapsWith(start, end time.Time) bool {
	return l.FromAt.Before(end) && l.ToAt.After(start)
}
