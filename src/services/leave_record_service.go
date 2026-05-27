package services

import (
	"table-asset-coverage/src/models"
	"table-asset-coverage/src/repositories"
	"table-asset-coverage/src/schemas"
)

type LeaveRecordService struct {
	repo *repositories.LeaveRecordRepository
}

func NewLeaveRecordService(repo *repositories.LeaveRecordRepository) *LeaveRecordService {
	return &LeaveRecordService{repo: repo}
}

func (s *LeaveRecordService) Create(req *schemas.CreateLeaveRecordRequest) (*models.LeaveRecord, error) {
	record := &models.LeaveRecord{
		EmployeeNo:     req.EmployeeNo,
		LeaveType:      models.LeaveType(req.LeaveType),
		FromAt:         req.FromAt,
		ToAt:           req.ToAt,
		ApprovalTicket: req.ApprovalTicket,
		Status:         models.LeaveStatusPending,
	}

	if err := s.repo.Create(record); err != nil {
		return nil, err
	}

	return record, nil
}

func (s *LeaveRecordService) GetByID(id int64) (*models.LeaveRecord, error) {
	return s.repo.GetByID(id)
}

func (s *LeaveRecordService) List(req *schemas.LeaveRecordListRequest) ([]models.LeaveRecord, int64, error) {
	page := req.Page
	if page < 1 {
		page = 1
	}
	perPage := req.PerPage
	if perPage < 1 {
		perPage = 20
	}

	filter := map[string]interface{}{
		"employeeNo": req.EmployeeNo,
		"status":     req.Status,
		"leaveType":  req.LeaveType,
	}

	return s.repo.List(filter, page, perPage)
}

func (s *LeaveRecordService) Update(id int64, req *schemas.UpdateLeaveRecordRequest) (*models.LeaveRecord, error) {
	record, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.LeaveType != "" {
		record.LeaveType = models.LeaveType(req.LeaveType)
	}
	if !req.FromAt.IsZero() {
		record.FromAt = req.FromAt
	}
	if !req.ToAt.IsZero() {
		record.ToAt = req.ToAt
	}
	if req.ApprovalTicket != "" {
		record.ApprovalTicket = req.ApprovalTicket
	}
	if req.Status != "" {
		record.Status = models.LeaveStatus(req.Status)
	}

	if err := s.repo.Update(record); err != nil {
		return nil, err
	}

	return record, nil
}

func (s *LeaveRecordService) Approve(id int64) (*models.LeaveRecord, error) {
	record, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	record.Status = models.LeaveStatusApproved
	if err := s.repo.Update(record); err != nil {
		return nil, err
	}

	return record, nil
}

func (s *LeaveRecordService) Reject(id int64) (*models.LeaveRecord, error) {
	record, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	record.Status = models.LeaveStatusRejected
	if err := s.repo.Update(record); err != nil {
		return nil, err
	}

	return record, nil
}

func (s *LeaveRecordService) Delete(id int64) error {
	return s.repo.Delete(id)
}

func (s *LeaveRecordService) GetApprovedLeavesByEmployee(employeeNo string) ([]models.LeaveRecord, error) {
	return s.repo.GetApprovedLeavesByEmployee(employeeNo)
}

func (s *LeaveRecordService) GetOverlappingLeaves(employeeNos []string, start, end string) ([]models.LeaveRecord, error) {
	return s.repo.GetOverlappingLeaves(employeeNos, start, end)
}

func (s *LeaveRecordService) ToResponse(record *models.LeaveRecord) *schemas.LeaveRecordResponse {
	return &schemas.LeaveRecordResponse{
		ID:             record.ID,
		EmployeeNo:     record.EmployeeNo,
		LeaveType:      string(record.LeaveType),
		FromAt:         record.FromAt,
		ToAt:           record.ToAt,
		ApprovalTicket: record.ApprovalTicket,
		Status:         string(record.Status),
		DurationDays:   record.DurationDays(),
	}
}
