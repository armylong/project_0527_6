package schemas

import "time"

type CreateLeaveRecordRequest struct {
	EmployeeNo     string     `json:"employeeNo" binding:"required"`
	LeaveType      string     `json:"leaveType" binding:"required"`
	FromAt         time.Time  `json:"fromAt" binding:"required"`
	ToAt           time.Time  `json:"toAt" binding:"required"`
	ApprovalTicket string     `json:"approvalTicket"`
}

type UpdateLeaveRecordRequest struct {
	LeaveType      string    `json:"leaveType,omitempty"`
	FromAt         time.Time `json:"fromAt,omitempty"`
	ToAt           time.Time `json:"toAt,omitempty"`
	ApprovalTicket string    `json:"approvalTicket,omitempty"`
	Status         string    `json:"status,omitempty"`
}

type LeaveRecordResponse struct {
	ID             int64     `json:"id"`
	EmployeeNo     string    `json:"employeeNo"`
	LeaveType      string    `json:"leaveType"`
	FromAt         time.Time `json:"fromAt"`
	ToAt           time.Time `json:"toAt"`
	ApprovalTicket string    `json:"approvalTicket"`
	Status         string    `json:"status"`
	DurationDays   int       `json:"durationDays"`
}

type LeaveRecordListRequest struct {
	EmployeeNo string `form:"employeeNo"`
	Status     string `form:"status"`
	LeaveType  string `form:"leaveType"`
	FromAt     string `form:"fromAt"`
	ToAt       string `form:"toAt"`
	Page       int    `form:"page" binding:"omitempty,min=1"`
	PerPage    int    `form:"perPage" binding:"omitempty,min=1,max=100"`
}
