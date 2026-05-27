package services

import (
	"encoding/json"
	"strings"
	"time"
	"table-asset-coverage/src/models"
	"table-asset-coverage/src/repositories"
	"table-asset-coverage/src/schemas"
)

type WeeklyReportService struct {
	reportRepo   *repositories.WeeklyReportRepository
	coverageSvc  *CoverageService
	shiftRepo    *repositories.OwnerShiftRepository
	leaveRepo    *repositories.LeaveRecordRepository
	loadRepo     *repositories.EmployeeLoadRepository
}

func NewWeeklyReportService(
	reportRepo *repositories.WeeklyReportRepository,
	coverageSvc *CoverageService,
	shiftRepo *repositories.OwnerShiftRepository,
	leaveRepo *repositories.LeaveRecordRepository,
	loadRepo *repositories.EmployeeLoadRepository,
) *WeeklyReportService {
	return &WeeklyReportService{
		reportRepo:   reportRepo,
		coverageSvc:  coverageSvc,
		shiftRepo:    shiftRepo,
		leaveRepo:    leaveRepo,
		loadRepo:     loadRepo,
	}
}

func (s *WeeklyReportService) GenerateReport(weekNo string) (*models.WeeklyReport, error) {
	snapshot, err := s.coverageSvc.CalculateCoverage(weekNo)
	if err != nil {
		return nil, err
	}

	overloadEmployees, _ := s.loadRepo.GetOverloadedEmployees(weekNo)
	var overloadList []string
	for _, load := range overloadEmployees {
		overloadList = append(overloadList, load.EmployeeNo)
	}

	shifts, _ := s.shiftRepo.GetConfirmedShiftsByWeek(weekNo)
	var employeeNos []string
	for _, shift := range shifts {
		employeeNos = append(employeeNos, shift.PrimaryEmployeeNo)
		if shift.BackupEmployeeNo != "" {
			employeeNos = append(employeeNos, shift.BackupEmployeeNo)
		}
	}

	var leaveImpacts []map[string]interface{}
	for _, shift := range shifts {
		primaryLeaves, _ := s.leaveRepo.GetApprovedLeavesByEmployee(shift.PrimaryEmployeeNo)
		for _, leave := range primaryLeaves {
			leaveImpacts = append(leaveImpacts, map[string]interface{}{
				"employeeNo":   leave.EmployeeNo,
				"assetName":    shift.AssetFullName,
				"leaveType":    leave.LeaveType,
				"fromAt":       leave.FromAt,
				"toAt":         leave.ToAt,
			})
		}
	}

	criticalGaps := snapshot.GapAssetNames
	overloadJSON, _ := json.Marshal(overloadList)
	leaveImpactsJSON, _ := json.Marshal(leaveImpacts)

	report := &models.WeeklyReport{
		WeekNo:            weekNo,
		TotalAssets:       snapshot.AssetCount,
		CoveredAssets:     snapshot.AssetCount - len(strings.Split(snapshot.GapAssetNames, ",")),
		CriticalGaps:      criticalGaps,
		OverloadEmployees: string(overloadJSON),
		LeaveImpacts:      string(leaveImpactsJSON),
	}

	if err := s.reportRepo.Upsert(report); err != nil {
		return nil, err
	}

	return report, nil
}

func (s *WeeklyReportService) GetReportByWeek(weekNo string) (*models.WeeklyReport, error) {
	return s.reportRepo.GetByWeek(weekNo)
}

func (s *WeeklyReportService) GetReportByID(id int64) (*models.WeeklyReport, error) {
	return s.reportRepo.GetByID(id)
}

func (s *WeeklyReportService) ListReports(page, perPage int) ([]models.WeeklyReport, int64, error) {
	return s.reportRepo.List(page, perPage)
}

func (s *WeeklyReportService) DeleteReport(id int64) error {
	return s.reportRepo.Delete(id)
}

func (s *WeeklyReportService) ToResponse(report *models.WeeklyReport) *schemas.WeeklyReportResponse {
	return &schemas.WeeklyReportResponse{
		ID:                 report.ID,
		WeekNo:             report.WeekNo,
		TotalAssets:        report.TotalAssets,
		CoveredAssets:      report.CoveredAssets,
		CoveragePercentage: report.CoveragePercentage(),
		CriticalGaps:       report.CriticalGaps,
		OverloadEmployees:  report.OverloadEmployees,
		LeaveImpacts:       report.LeaveImpacts,
		GeneratedAt:        report.GeneratedAt,
		HasCriticalGaps:    report.HasCriticalGaps(),
		HasOverload:        report.HasOverload(),
	}
}

func (s *WeeklyReportService) GetReportSummary(weekNo string) (*schemas.WeeklyReportSummary, error) {
	report, err := s.reportRepo.GetByWeek(weekNo)
	if err != nil {
		return nil, err
	}

	var criticalGaps []string
	if report.CriticalGaps != "" {
		criticalGaps = strings.Split(report.CriticalGaps, ",")
	}

	var overloadEmployees []string
	json.Unmarshal([]byte(report.OverloadEmployees), &overloadEmployees)

	var leaveImpacts []map[string]interface{}
	json.Unmarshal([]byte(report.LeaveImpacts), &leaveImpacts)

	return &schemas.WeeklyReportSummary{
		WeekNo:              report.WeekNo,
		TotalAssets:         report.TotalAssets,
		CoveredAssets:       report.CoveredAssets,
		CriticalGapCount:    len(criticalGaps),
		OverloadEmployeeCount: len(overloadEmployees),
		LeaveImpactCount:    len(leaveImpacts),
		CoverageRate:        report.CoveragePercentage(),
	}, nil
}

func (s *WeeklyReportService) GetRecentReports(limit int) ([]models.WeeklyReport, error) {
	reports, _, err := s.reportRepo.List(1, limit)
	return reports, err
}

func (s *WeeklyReportService) ArchiveReport(weekNo string) error {
	report, err := s.reportRepo.GetByWeek(weekNo)
	if err != nil {
		return err
	}

	report.GeneratedAt = time.Now()
	return s.reportRepo.Update(report)
}
