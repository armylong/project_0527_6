package services

import (
	"table-asset-coverage/src/models"
	"table-asset-coverage/src/repositories"
	"table-asset-coverage/src/schemas"
)

type AuditService struct {
	auditRepo *repositories.ShiftAuditLogRepository
	shiftRepo *repositories.OwnerShiftRepository
}

func NewAuditService(auditRepo *repositories.ShiftAuditLogRepository, shiftRepo *repositories.OwnerShiftRepository) *AuditService {
	return &AuditService{
		auditRepo: auditRepo,
		shiftRepo: shiftRepo,
	}
}

func (s *AuditService) CreateLog(log *models.ShiftAuditLog) error {
	return s.auditRepo.Create(log)
}

func (s *AuditService) GetLogByID(id int64) (*models.ShiftAuditLog, error) {
	return s.auditRepo.GetByID(id)
}

func (s *AuditService) GetLogsByShiftID(shiftID int64) ([]models.ShiftAuditLog, error) {
	return s.auditRepo.GetByShiftID(shiftID)
}

func (s *AuditService) ListLogs(req *schemas.AuditTimelineRequest) (*schemas.AuditTimelineResponse, error) {
	page := req.Page
	if page < 1 {
		page = 1
	}
	perPage := req.PerPage
	if perPage < 1 {
		perPage = 20
	}

	filter := map[string]interface{}{
		"shiftID":  req.ShiftID,
		"operator": req.Operator,
		"action":   req.Action,
	}

	logs, total, err := s.auditRepo.List(filter, page, perPage)
	if err != nil {
		return nil, err
	}

	var responses []schemas.ShiftAuditLogResponse
	for _, log := range logs {
		responses = append(responses, *s.ToResponse(&log))
	}

	return &schemas.AuditTimelineResponse{
		Logs:  responses,
		Total: total,
	}, nil
}

func (s *AuditService) ToResponse(log *models.ShiftAuditLog) *schemas.ShiftAuditLogResponse {
	return &schemas.ShiftAuditLogResponse{
		ID:                   log.ID,
		ShiftID:              log.ShiftID,
		Action:               string(log.Action),
		OldPrimaryEmployeeNo: log.OldPrimaryEmployeeNo,
		NewPrimaryEmployeeNo: log.NewPrimaryEmployeeNo,
		OldBackupEmployeeNo:  log.OldBackupEmployeeNo,
		NewBackupEmployeeNo:  log.NewBackupEmployeeNo,
		Operator:             log.Operator,
		Reason:               log.Reason,
		CreatedAt:            log.CreatedAt,
		IsPrimaryChange:      log.IsPrimaryChange(),
		IsBackupChange:       log.IsBackupChange(),
	}
}

func (s *AuditService) GetShiftHistory(shiftID int64) ([]models.ShiftAuditLog, error) {
	return s.auditRepo.GetByShiftID(shiftID)
}

func (s *AuditService) GetOperatorHistory(operator string, page, perPage int) ([]models.ShiftAuditLog, int64, error) {
	filter := map[string]interface{}{
		"operator": operator,
	}
	return s.auditRepo.List(filter, page, perPage)
}
