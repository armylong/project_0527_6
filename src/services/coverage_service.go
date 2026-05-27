package services

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"table-asset-coverage/src/models"
	"table-asset-coverage/src/repositories"
	"table-asset-coverage/src/schemas"
)

type CoverageService struct {
	assetRepo     *repositories.TableAssetRepository
	shiftRepo     *repositories.OwnerShiftRepository
	leaveRepo     *repositories.LeaveRecordRepository
	subscriberRepo *repositories.ImpactSubscriberRepository
	snapshotRepo  *repositories.CoverageSnapshotRepository
	loadRepo      *repositories.EmployeeLoadRepository
}

func NewCoverageService(
	assetRepo *repositories.TableAssetRepository,
	shiftRepo *repositories.OwnerShiftRepository,
	leaveRepo *repositories.LeaveRecordRepository,
	subscriberRepo *repositories.ImpactSubscriberRepository,
	snapshotRepo *repositories.CoverageSnapshotRepository,
	loadRepo *repositories.EmployeeLoadRepository,
) *CoverageService {
	return &CoverageService{
		assetRepo:     assetRepo,
		shiftRepo:     shiftRepo,
		leaveRepo:     leaveRepo,
		subscriberRepo: subscriberRepo,
		snapshotRepo:  snapshotRepo,
		loadRepo:      loadRepo,
	}
}

func (s *CoverageService) CalculateCoverage(weekNo string) (*models.CoverageSnapshot, error) {
	assets, err := s.assetRepo.GetAllAssets()
	if err != nil {
		return nil, err
	}

	shifts, err := s.shiftRepo.GetConfirmedShiftsByWeek(weekNo)
	if err != nil {
		return nil, err
	}

	shiftMap := make(map[string]*models.OwnerShift)
	for i := range shifts {
		shiftMap[shifts[i].AssetFullName] = &shifts[i]
	}

	var coveredCriticalCount int
	var totalWeight float64
	var coveredWeight float64
	var gapAssets []string

	for _, asset := range assets {
		totalWeight += asset.GetWeight()
		shift, hasShift := shiftMap[asset.FullName]

		isCovered := false
		if hasShift {
			primaryOnLeave := s.isEmployeeOnLeave(shift.PrimaryEmployeeNo)
			backupAvailable := shift.HasBackup() && !s.isEmployeeOnLeave(shift.BackupEmployeeNo)

			if !primaryOnLeave {
				isCovered = true
			} else if backupAvailable {
				isCovered = true
			}

			if isCovered {
				coveredWeight += asset.GetWeight()
				if asset.IsCritical() {
					coveredCriticalCount++
				}
			} else {
				gapAssets = append(gapAssets, asset.FullName)
			}
		} else {
			gapAssets = append(gapAssets, asset.FullName)
		}
	}

	coverageRate := float64(0)
	if totalWeight > 0 {
		coverageRate = coveredWeight / totalWeight
	}

	snapshot := &models.CoverageSnapshot{
		WeekNo:               weekNo,
		AssetCount:           len(assets),
		CoveredCriticalCount: coveredCriticalCount,
		GapAssetNames:        strings.Join(gapAssets, ","),
		CoverageRate:         coverageRate,
		CalculatedAt:         time.Now(),
	}

	if err := s.snapshotRepo.Upsert(snapshot); err != nil {
		return nil, err
	}

	s.calculateEmployeeLoads(weekNo, shifts)

	return snapshot, nil
}

func (s *CoverageService) isEmployeeOnLeave(employeeNo string) bool {
	if employeeNo == "" {
		return false
	}
	leaves, err := s.leaveRepo.GetApprovedLeavesByEmployee(employeeNo)
	if err != nil {
		return false
	}
	now := time.Now()
	for _, leave := range leaves {
		if leave.FromAt.Before(now) && leave.ToAt.After(now) {
			return true
		}
	}
	return false
}

func (s *CoverageService) calculateEmployeeLoads(weekNo string, shifts []models.OwnerShift) {
	primaryCount := make(map[string]int)
	backupCount := make(map[string]int)
	primaryAssets := make(map[string][]string)
	backupAssets := make(map[string][]string)

	for _, shift := range shifts {
		if shift.Status == models.ShiftStatusConfirmed {
			primaryCount[shift.PrimaryEmployeeNo]++
			primaryAssets[shift.PrimaryEmployeeNo] = append(primaryAssets[shift.PrimaryEmployeeNo], shift.AssetFullName)
			if shift.BackupEmployeeNo != "" {
				backupCount[shift.BackupEmployeeNo]++
				backupAssets[shift.BackupEmployeeNo] = append(backupAssets[shift.BackupEmployeeNo], shift.AssetFullName)
			}
		}
	}

	for employeeNo, count := range primaryCount {
		load := &models.EmployeeLoad{
			EmployeeNo:        employeeNo,
			WeekNo:            weekNo,
			PrimaryAssetCount: count,
			BackupAssetCount:  backupCount[employeeNo],
		}
		load.CheckOverload()
		s.loadRepo.Upsert(load)
	}
}

func (s *CoverageService) RecalculateCoverage(weekNo string) error {
	_, err := s.CalculateCoverage(weekNo)
	return err
}

func (s *CoverageService) GetCoverageByWeek(weekNo string) (*models.CoverageSnapshot, error) {
	return s.snapshotRepo.GetByWeek(weekNo)
}

func (s *CoverageService) GetCoverageRisk(weekNo string) (*schemas.CoverageRiskResponse, error) {
	assets, err := s.assetRepo.GetAllAssets()
	if err != nil {
		return nil, err
	}

	shifts, err := s.shiftRepo.GetConfirmedShiftsByWeek(weekNo)
	if err != nil {
		return nil, err
	}

	shiftMap := make(map[string]*models.OwnerShift)
	for i := range shifts {
		shiftMap[shifts[i].AssetFullName] = &shifts[i]
	}

	overloadEmployees, _ := s.loadRepo.GetOverloadedEmployees(weekNo)

	var riskAssets []schemas.RiskAssetDetail
	var overloadWarnings []schemas.OverloadWarning

	for _, asset := range assets {
		shift, hasShift := shiftMap[asset.FullName]

		if !hasShift {
			riskAssets = append(riskAssets, schemas.RiskAssetDetail{
				AssetFullName: asset.FullName,
				Tier:          asset.Tier,
				RiskLevel:     "high",
				RiskReason:    "no_shift_assigned",
				PrimaryOwner:  "",
				BackupOwner:   "",
			})
			continue
		}

		primaryOnLeave := s.isEmployeeOnLeave(shift.PrimaryEmployeeNo)
		backupAvailable := shift.HasBackup() && !s.isEmployeeOnLeave(shift.BackupEmployeeNo)

		if primaryOnLeave && !backupAvailable {
			riskLevel := "medium"
			if asset.IsCritical() {
				riskLevel = "high"
			}
			riskAssets = append(riskAssets, schemas.RiskAssetDetail{
				AssetFullName: asset.FullName,
				Tier:          asset.Tier,
				RiskLevel:     riskLevel,
				RiskReason:    "primary_on_leave_no_backup",
				PrimaryOwner:  shift.PrimaryEmployeeNo,
				BackupOwner:   shift.BackupEmployeeNo,
			})
		} else if !shift.HasBackup() && asset.IsCritical() {
			riskAssets = append(riskAssets, schemas.RiskAssetDetail{
				AssetFullName: asset.FullName,
				Tier:          asset.Tier,
				RiskLevel:     "low",
				RiskReason:    "critical_no_backup",
				PrimaryOwner:  shift.PrimaryEmployeeNo,
				BackupOwner:   "",
			})
		}
	}

	for _, load := range overloadEmployees {
		shiftsForEmployee, _ := s.shiftRepo.GetByPrimaryEmployee(load.EmployeeNo, weekNo)
		var assetNames []string
		for _, shift := range shiftsForEmployee {
			assetNames = append(assetNames, shift.AssetFullName)
		}
		overloadWarnings = append(overloadWarnings, schemas.OverloadWarning{
			EmployeeNo:        load.EmployeeNo,
			PrimaryAssetCount: load.PrimaryAssetCount,
			AssetNames:        assetNames,
		})
	}

	snapshot, _ := s.snapshotRepo.GetByWeek(weekNo)
	overallCoverage := float64(0)
	criticalCoverage := float64(0)
	if snapshot != nil {
		overallCoverage = snapshot.CoverageRate
		criticalAssets, _ := s.assetRepo.GetCriticalAssets()
		if len(criticalAssets) > 0 {
			criticalCoverage = float64(snapshot.CoveredCriticalCount) / float64(len(criticalAssets))
		}
	}

	return &schemas.CoverageRiskResponse{
		WeekNo:           weekNo,
		OverallCoverage:  overallCoverage,
		CriticalCoverage: criticalCoverage,
		RiskAssets:       riskAssets,
		OverloadWarnings: overloadWarnings,
	}, nil
}

func (s *CoverageService) GetSubscriberImpacts(assetNames []string) ([]schemas.SubscriberImpactResponse, error) {
	subscribers, err := s.subscriberRepo.GetSubscribersByAssets(assetNames)
	if err != nil {
		return nil, err
	}

	subscriberMap := make(map[string][]models.ImpactSubscriber)
	for _, sub := range subscribers {
		subscriberMap[sub.AssetFullName] = append(subscriberMap[sub.AssetFullName], sub)
	}

	var responses []schemas.SubscriberImpactResponse
	for _, assetName := range assetNames {
		asset, _ := s.assetRepo.GetByFullName(assetName)
		if asset == nil {
			continue
		}

		shifts, _ := s.shiftRepo.GetByWeek(fmt.Sprintf("%d", time.Now().Year()))
		var currentShift *models.OwnerShift
		for i := range shifts {
			if shifts[i].AssetFullName == assetName {
				currentShift = &shifts[i]
				break
			}
		}

		var subscriberResponses []schemas.ImpactSubscriberResponse
		for _, sub := range subscriberMap[assetName] {
			subscriberResponses = append(subscriberResponses, *s.subscriberToResponse(&sub))
		}

		response := schemas.SubscriberImpactResponse{
			AssetFullName: assetName,
			AssetTier:     asset.Tier,
			PrimaryOwner:  "",
			BackupOwner:   "",
			HasGap:        false,
			Subscribers:   subscriberResponses,
		}

		if currentShift != nil {
			response.PrimaryOwner = currentShift.PrimaryEmployeeNo
			response.BackupOwner = currentShift.BackupEmployeeNo
			if s.isEmployeeOnLeave(currentShift.PrimaryEmployeeNo) && !currentShift.HasBackup() {
				response.HasGap = true
				response.GapReason = "primary_on_leave_no_backup"
			}
		} else {
			response.HasGap = true
			response.GapReason = "no_shift_assigned"
		}

		responses = append(responses, response)
	}

	return responses, nil
}

func (s *CoverageService) subscriberToResponse(subscriber *models.ImpactSubscriber) *schemas.ImpactSubscriberResponse {
	return &schemas.ImpactSubscriberResponse{
		ID:               subscriber.ID,
		AssetFullName:    subscriber.AssetFullName,
		SubscriberTeam:   subscriber.SubscriberTeam,
		ReportSlug:       subscriber.ReportSlug,
		BusinessContact:  subscriber.BusinessContact,
		NotifyPreference: string(subscriber.NotifyPreference),
		ShouldNotify:     subscriber.ShouldNotify(),
	}
}

func (s *CoverageService) ToResponse(snapshot *models.CoverageSnapshot) *schemas.CoverageSnapshotResponse {
	return &schemas.CoverageSnapshotResponse{
		ID:                   snapshot.ID,
		WeekNo:               snapshot.WeekNo,
		AssetCount:           snapshot.AssetCount,
		CoveredCriticalCount: snapshot.CoveredCriticalCount,
		GapAssetNames:        snapshot.GapAssetNames,
		CoverageRate:         snapshot.CoverageRate,
		CoveragePercentage:   snapshot.CoveragePercentage(),
		CalculatedAt:         snapshot.CalculatedAt,
		HasGaps:              snapshot.HasGaps(),
	}
}

func (s *CoverageService) ListSnapshots(page, perPage int) ([]models.CoverageSnapshot, int64, error) {
	return s.snapshotRepo.List(page, perPage)
}

func (s *CoverageService) GetLatestSnapshot() (*models.CoverageSnapshot, error) {
	return s.snapshotRepo.GetLatest()
}

func (s *CoverageService) GetOverloadWarnings(weekNo string) ([]schemas.OverloadWarning, error) {
	overloadEmployees, err := s.loadRepo.GetOverloadedEmployees(weekNo)
	if err != nil {
		return nil, err
	}

	var warnings []schemas.OverloadWarning
	for _, load := range overloadEmployees {
		shifts, _ := s.shiftRepo.GetByPrimaryEmployee(load.EmployeeNo, weekNo)
		var assetNames []string
		for _, shift := range shifts {
			assetNames = append(assetNames, shift.AssetFullName)
		}
		warnings = append(warnings, schemas.OverloadWarning{
			EmployeeNo:        load.EmployeeNo,
			PrimaryAssetCount: load.PrimaryAssetCount,
			AssetNames:        assetNames,
		})
	}
	return warnings, nil
}

func (s *CoverageService) GetEmployeeLoadSummary(weekNo string) ([]schemas.EmployeeLoadSummary, error) {
	loads, err := s.loadRepo.GetByWeek(weekNo)
	if err != nil {
		return nil, err
	}

	var summaries []schemas.EmployeeLoadSummary
	for _, load := range loads {
		primaryShifts, _ := s.shiftRepo.GetByPrimaryEmployee(load.EmployeeNo, weekNo)
		var primaryAssets []string
		for _, shift := range primaryShifts {
			primaryAssets = append(primaryAssets, shift.AssetFullName)
		}

		summary := schemas.EmployeeLoadSummary{
			EmployeeNo:        load.EmployeeNo,
			PrimaryAssetCount: load.PrimaryAssetCount,
			BackupAssetCount:  load.BackupAssetCount,
			PrimaryAssets:     primaryAssets,
			BackupAssets:      []string{},
			IsOverloaded:      load.IsOverloaded,
		}
		summaries = append(summaries, summary)
	}
	return summaries, nil
}

func (s *CoverageService) GetGapAssets(weekNo string) ([]string, error) {
	snapshot, err := s.snapshotRepo.GetByWeek(weekNo)
	if err != nil {
		return nil, err
	}
	if snapshot.GapAssetNames == "" {
		return []string{}, nil
	}
	return strings.Split(snapshot.GapAssetNames, ","), nil
}

func (s *CoverageService) ExportCoverageReport(weekNo string) (string, error) {
	snapshot, err := s.snapshotRepo.GetByWeek(weekNo)
	if err != nil {
		return "", err
	}

	risk, err := s.GetCoverageRisk(weekNo)
	if err != nil {
		return "", err
	}

	report := map[string]interface{}{
		"weekNo":           weekNo,
		"coverageRate":     snapshot.CoverageRate,
		"assetCount":       snapshot.AssetCount,
		"coveredCritical":  snapshot.CoveredCriticalCount,
		"gapAssets":        snapshot.GapAssetNames,
		"riskAssets":       risk.RiskAssets,
		"overloadWarnings": risk.OverloadWarnings,
		"calculatedAt":     snapshot.CalculatedAt,
	}

	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}
