package services

import (
	"errors"
	"table-asset-coverage/src/models"
	"table-asset-coverage/src/repositories"
	"table-asset-coverage/src/schemas"
)

type OwnerShiftService struct {
	shiftRepo   *repositories.OwnerShiftRepository
	assetRepo   *repositories.TableAssetRepository
	auditRepo   *repositories.ShiftAuditLogRepository
	coverageSvc *CoverageService
}

func NewOwnerShiftService(shiftRepo *repositories.OwnerShiftRepository, assetRepo *repositories.TableAssetRepository, auditRepo *repositories.ShiftAuditLogRepository, coverageSvc *CoverageService) *OwnerShiftService {
	return &OwnerShiftService{
		shiftRepo:   shiftRepo,
		assetRepo:   assetRepo,
		auditRepo:   auditRepo,
		coverageSvc: coverageSvc,
	}
}

func (s *OwnerShiftService) Create(req *schemas.CreateOwnerShiftRequest) (*models.OwnerShift, error) {
	_, err := s.assetRepo.GetByFullName(req.AssetFullName)
	if err != nil {
		return nil, errors.New("table asset not found")
	}

	existing, _ := s.shiftRepo.GetByAssetAndWeek(req.AssetFullName, req.WeekNo)
	if existing != nil {
		return nil, errors.New("shift already exists for this asset and week")
	}

	shift := &models.OwnerShift{
		AssetFullName:     req.AssetFullName,
		WeekNo:            req.WeekNo,
		PrimaryEmployeeNo: req.PrimaryEmployeeNo,
		BackupEmployeeNo:  req.BackupEmployeeNo,
		LeaveCalendarRef:  req.LeaveCalendarRef,
		HandoverStartAt:   req.HandoverStartAt,
		HandoverEndAt:     req.HandoverEndAt,
		Status:            models.ShiftStatusPending,
	}

	if err := s.shiftRepo.Create(shift); err != nil {
		return nil, err
	}

	return shift, nil
}

func (s *OwnerShiftService) GetByID(id int64) (*models.OwnerShift, error) {
	return s.shiftRepo.GetByID(id)
}

func (s *OwnerShiftService) List(req *schemas.OwnerShiftListRequest) ([]models.OwnerShift, int64, error) {
	page := req.Page
	if page < 1 {
		page = 1
	}
	perPage := req.PerPage
	if perPage < 1 {
		perPage = 20
	}

	filter := map[string]interface{}{
		"weekNo":            req.WeekNo,
		"assetFullName":     req.AssetFullName,
		"primaryEmployeeNo": req.PrimaryEmployeeNo,
		"status":            req.Status,
	}

	return s.shiftRepo.List(filter, page, perPage)
}

func (s *OwnerShiftService) Update(id int64, req *schemas.UpdateOwnerShiftRequest, operator string) (*models.OwnerShift, error) {
	shift, err := s.shiftRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	oldPrimary := shift.PrimaryEmployeeNo
	oldBackup := shift.BackupEmployeeNo

	if req.PrimaryEmployeeNo != "" {
		shift.PrimaryEmployeeNo = req.PrimaryEmployeeNo
	}
	if req.BackupEmployeeNo != "" {
		shift.BackupEmployeeNo = req.BackupEmployeeNo
	}
	if req.LeaveCalendarRef != "" {
		shift.LeaveCalendarRef = req.LeaveCalendarRef
	}
	if req.HandoverStartAt != nil {
		shift.HandoverStartAt = req.HandoverStartAt
	}
	if req.HandoverEndAt != nil {
		shift.HandoverEndAt = req.HandoverEndAt
	}

	if err := s.shiftRepo.Update(shift); err != nil {
		return nil, err
	}

	if oldPrimary != shift.PrimaryEmployeeNo || oldBackup != shift.BackupEmployeeNo {
		auditLog := &models.ShiftAuditLog{
			ShiftID:              shift.ID,
			Action:               models.AuditActionUpdate,
			OldPrimaryEmployeeNo: oldPrimary,
			NewPrimaryEmployeeNo: shift.PrimaryEmployeeNo,
			OldBackupEmployeeNo:  oldBackup,
			NewBackupEmployeeNo:  shift.BackupEmployeeNo,
			Operator:             operator,
		}
		s.auditRepo.Create(auditLog)
	}

	return shift, nil
}

func (s *OwnerShiftService) Confirm(id int64, req *schemas.ConfirmShiftRequest) (*models.OwnerShift, error) {
	shift, err := s.shiftRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if shift.Status == models.ShiftStatusConfirmed {
		return nil, errors.New("shift is already confirmed")
	}

	oldPrimary := shift.PrimaryEmployeeNo
	oldBackup := shift.BackupEmployeeNo

	shift.Status = models.ShiftStatusConfirmed
	if err := s.shiftRepo.Update(shift); err != nil {
		return nil, err
	}

	auditLog := &models.ShiftAuditLog{
		ShiftID:              shift.ID,
		Action:               models.AuditActionConfirm,
		OldPrimaryEmployeeNo: oldPrimary,
		NewPrimaryEmployeeNo: shift.PrimaryEmployeeNo,
		OldBackupEmployeeNo:  oldBackup,
		NewBackupEmployeeNo:  shift.BackupEmployeeNo,
		Operator:             req.Operator,
		Reason:               req.Reason,
	}
	s.auditRepo.Create(auditLog)

	s.coverageSvc.RecalculateCoverage(shift.WeekNo)

	return shift, nil
}

func (s *OwnerShiftService) Cancel(id int64, operator, reason string) (*models.OwnerShift, error) {
	shift, err := s.shiftRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	shift.Status = models.ShiftStatusCancelled
	if err := s.shiftRepo.Update(shift); err != nil {
		return nil, err
	}

	auditLog := &models.ShiftAuditLog{
		ShiftID:  shift.ID,
		Action:   models.AuditActionCancel,
		Operator: operator,
		Reason:   reason,
	}
	s.auditRepo.Create(auditLog)

	s.coverageSvc.RecalculateCoverage(shift.WeekNo)

	return shift, nil
}

func (s *OwnerShiftService) Delete(id int64) error {
	return s.shiftRepo.Delete(id)
}

func (s *OwnerShiftService) ImportShifts(req *schemas.ImportShiftsRequest) (*schemas.ImportShiftsResponse, error) {
	var successCount, failedCount int
	var errors []string

	for i, shiftReq := range req.Shifts {
		_, err := s.Create(&shiftReq)
		if err != nil {
			failedCount++
			errors = append(errors, "shift "+shiftReq.AssetFullName+" week "+shiftReq.WeekNo+": "+err.Error())
		} else {
			successCount++
		}

		if i > 0 && i%10 == 0 {
		}
	}

	return &schemas.ImportShiftsResponse{
		SuccessCount: successCount,
		FailedCount:  failedCount,
		Errors:       errors,
	}, nil
}

func (s *OwnerShiftService) GetShiftsByWeek(weekNo string) ([]models.OwnerShift, error) {
	return s.shiftRepo.GetByWeek(weekNo)
}

func (s *OwnerShiftService) GetConfirmedShiftsByWeek(weekNo string) ([]models.OwnerShift, error) {
	return s.shiftRepo.GetConfirmedShiftsByWeek(weekNo)
}

func (s *OwnerShiftService) ToResponse(shift *models.OwnerShift) *schemas.OwnerShiftResponse {
	return &schemas.OwnerShiftResponse{
		ID:                shift.ID,
		AssetFullName:     shift.AssetFullName,
		WeekNo:            shift.WeekNo,
		PrimaryEmployeeNo: shift.PrimaryEmployeeNo,
		BackupEmployeeNo:  shift.BackupEmployeeNo,
		LeaveCalendarRef:  shift.LeaveCalendarRef,
		HandoverStartAt:   shift.HandoverStartAt,
		HandoverEndAt:     shift.HandoverEndAt,
		Status:            string(shift.Status),
		HasBackup:         shift.HasBackup(),
		HasHandover:       shift.HasHandover(),
	}
}
