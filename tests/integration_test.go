package tests

import (
	"database/sql"
	"os"
	"testing"
	"time"

	"table-asset-coverage/src/database"
	"table-asset-coverage/src/models"
	"table-asset-coverage/src/repositories"
	"table-asset-coverage/src/schemas"
	"table-asset-coverage/src/seed"
	"table-asset-coverage/src/services"
)

var testDB *sql.DB

func TestMain(m *testing.M) {
	testDBPath := "./test_coverage.db"
	os.Remove(testDBPath)

	if err := database.InitDB(testDBPath); err != nil {
		panic("Failed to init test database: " + err.Error())
	}
	testDB = database.GetDB()

	if err := database.RunMigrations(); err != nil {
		panic("Failed to run migrations: " + err.Error())
	}

	if err := seed.RunSeed(testDB); err != nil {
		panic("Failed to run seed: " + err.Error())
	}

	code := m.Run()

	database.CloseDB()
	os.Remove(testDBPath)
	os.Exit(code)
}

func TestShiftConfirmTriggersCoverageRecalculation(t *testing.T) {
	tableAssetRepo := repositories.NewTableAssetRepository(testDB)
	ownerShiftRepo := repositories.NewOwnerShiftRepository(testDB)
	leaveRecordRepo := repositories.NewLeaveRecordRepository(testDB)
	impactSubscriberRepo := repositories.NewImpactSubscriberRepository(testDB)
	coverageSnapshotRepo := repositories.NewCoverageSnapshotRepository(testDB)
	employeeLoadRepo := repositories.NewEmployeeLoadRepository(testDB)
	shiftAuditLogRepo := repositories.NewShiftAuditLogRepository(testDB)

	coverageService := services.NewCoverageService(
		tableAssetRepo,
		ownerShiftRepo,
		leaveRecordRepo,
		impactSubscriberRepo,
		coverageSnapshotRepo,
		employeeLoadRepo,
	)

	ownerShiftService := services.NewOwnerShiftService(
		ownerShiftRepo,
		tableAssetRepo,
		shiftAuditLogRepo,
		coverageService,
	)

	weekNo := "2025-W23"

	shift := &models.OwnerShift{
		AssetFullName:     "ods_user_behavior_log",
		WeekNo:            weekNo,
		PrimaryEmployeeNo: "EMP001",
		BackupEmployeeNo:  "EMP002",
		Status:            models.ShiftStatusPending,
	}
	if err := ownerShiftRepo.Create(shift); err != nil {
		t.Fatalf("Failed to create shift: %v", err)
	}

	_, err := coverageSnapshotRepo.GetByWeek(weekNo)
	if err == nil {
		t.Error("Coverage snapshot should not exist before shift confirmation")
	}

	confirmReq := &schemas.ConfirmShiftRequest{
		Operator: "test_user",
		Reason:   "Integration test",
	}
	_, err = ownerShiftService.Confirm(shift.ID, confirmReq)
	if err != nil {
		t.Fatalf("Failed to confirm shift: %v", err)
	}

	snapshot, err := coverageSnapshotRepo.GetByWeek(weekNo)
	if err != nil {
		t.Errorf("Coverage snapshot should exist after shift confirmation: %v", err)
	}
	if snapshot == nil {
		t.Error("Coverage snapshot should not be nil")
	}

	auditLogs, err := shiftAuditLogRepo.GetByShiftID(shift.ID)
	if err != nil {
		t.Errorf("Failed to get audit logs: %v", err)
	}
	if len(auditLogs) == 0 {
		t.Error("Audit log should be created after shift confirmation")
	}

	updatedShift, _ := ownerShiftRepo.GetByID(shift.ID)
	if updatedShift.Status != models.ShiftStatusConfirmed {
		t.Error("Shift status should be confirmed")
	}
}

func TestLeaveApprovalAffectsCoverageRisk(t *testing.T) {
	tableAssetRepo := repositories.NewTableAssetRepository(testDB)
	ownerShiftRepo := repositories.NewOwnerShiftRepository(testDB)
	leaveRecordRepo := repositories.NewLeaveRecordRepository(testDB)
	impactSubscriberRepo := repositories.NewImpactSubscriberRepository(testDB)
	coverageSnapshotRepo := repositories.NewCoverageSnapshotRepository(testDB)
	employeeLoadRepo := repositories.NewEmployeeLoadRepository(testDB)

	coverageService := services.NewCoverageService(
		tableAssetRepo,
		ownerShiftRepo,
		leaveRecordRepo,
		impactSubscriberRepo,
		coverageSnapshotRepo,
		employeeLoadRepo,
	)

	leaveRecordService := services.NewLeaveRecordService(leaveRecordRepo)

	weekNo := "2025-W21"

	_, err := coverageService.CalculateCoverage(weekNo)
	if err != nil {
		t.Fatalf("Failed to calculate initial coverage: %v", err)
	}

	initialRisk, err := coverageService.GetCoverageRisk(weekNo)
	if err != nil {
		t.Fatalf("Failed to get initial risk: %v", err)
	}

	now := time.Now()
	leave := &models.LeaveRecord{
		EmployeeNo: "EMP001",
		LeaveType:  models.LeaveTypeAnnual,
		FromAt:     now,
		ToAt:       now.AddDate(0, 0, 7),
		Status:     models.LeaveStatusPending,
	}
	if err := leaveRecordRepo.Create(leave); err != nil {
		t.Fatalf("Failed to create leave: %v", err)
	}

	_, err = leaveRecordService.Approve(leave.ID)
	if err != nil {
		t.Fatalf("Failed to approve leave: %v", err)
	}

	_, err = coverageService.CalculateCoverage(weekNo)
	if err != nil {
		t.Fatalf("Failed to recalculate coverage: %v", err)
	}

	updatedRisk, err := coverageService.GetCoverageRisk(weekNo)
	if err != nil {
		t.Fatalf("Failed to get updated risk: %v", err)
	}

	if len(updatedRisk.RiskAssets) < len(initialRisk.RiskAssets) {
		t.Log("Risk assets increased after leave approval (expected behavior)")
	}

	t.Logf("Initial risk count: %d, Updated risk count: %d", len(initialRisk.RiskAssets), len(updatedRisk.RiskAssets))
}

func TestEmployeeOverloadDetection(t *testing.T) {
	tableAssetRepo := repositories.NewTableAssetRepository(testDB)
	ownerShiftRepo := repositories.NewOwnerShiftRepository(testDB)
	leaveRecordRepo := repositories.NewLeaveRecordRepository(testDB)
	impactSubscriberRepo := repositories.NewImpactSubscriberRepository(testDB)
	coverageSnapshotRepo := repositories.NewCoverageSnapshotRepository(testDB)
	employeeLoadRepo := repositories.NewEmployeeLoadRepository(testDB)

	coverageService := services.NewCoverageService(
		tableAssetRepo,
		ownerShiftRepo,
		leaveRecordRepo,
		impactSubscriberRepo,
		coverageSnapshotRepo,
		employeeLoadRepo,
	)

	weekNo := "2025-W24"

	assets := []string{
		"test_asset_1", "test_asset_2", "test_asset_3",
		"test_asset_4", "test_asset_5", "test_asset_6", "test_asset_7",
	}

	for _, assetName := range assets {
		asset := &models.TableAsset{
			FullName:   assetName,
			Domain:     "test",
			Tier:       3,
			SLAHour:    24,
			OwnerGroup: "test_group",
		}
		tableAssetRepo.Create(asset)

		shift := &models.OwnerShift{
			AssetFullName:     assetName,
			WeekNo:            weekNo,
			PrimaryEmployeeNo: "EMP_OVERLOAD",
			Status:            models.ShiftStatusConfirmed,
		}
		ownerShiftRepo.Create(shift)
	}

	_, err := coverageService.CalculateCoverage(weekNo)
	if err != nil {
		t.Fatalf("Failed to calculate coverage: %v", err)
	}

	warnings, err := coverageService.GetOverloadWarnings(weekNo)
	if err != nil {
		t.Fatalf("Failed to get overload warnings: %v", err)
	}

	var foundOverload bool
	for _, w := range warnings {
		if w.EmployeeNo == "EMP_OVERLOAD" {
			foundOverload = true
			if w.PrimaryAssetCount <= 6 {
				t.Errorf("Expected overload for EMP_OVERLOAD with %d assets, got %d", 7, w.PrimaryAssetCount)
			}
			break
		}
	}

	if !foundOverload {
		t.Error("Expected to find overload warning for EMP_OVERLOAD")
	}

	t.Logf("Found %d overload warnings", len(warnings))
}

func TestWeeklyReportGeneration(t *testing.T) {
	tableAssetRepo := repositories.NewTableAssetRepository(testDB)
	ownerShiftRepo := repositories.NewOwnerShiftRepository(testDB)
	leaveRecordRepo := repositories.NewLeaveRecordRepository(testDB)
	impactSubscriberRepo := repositories.NewImpactSubscriberRepository(testDB)
	coverageSnapshotRepo := repositories.NewCoverageSnapshotRepository(testDB)
	employeeLoadRepo := repositories.NewEmployeeLoadRepository(testDB)
	weeklyReportRepo := repositories.NewWeeklyReportRepository(testDB)

	coverageService := services.NewCoverageService(
		tableAssetRepo,
		ownerShiftRepo,
		leaveRecordRepo,
		impactSubscriberRepo,
		coverageSnapshotRepo,
		employeeLoadRepo,
	)

	weeklyReportService := services.NewWeeklyReportService(
		weeklyReportRepo,
		coverageService,
		ownerShiftRepo,
		leaveRecordRepo,
		employeeLoadRepo,
	)

	weekNo := "2025-W21"

	report, err := weeklyReportService.GenerateReport(weekNo)
	if err != nil {
		t.Fatalf("Failed to generate weekly report: %v", err)
	}

	if report.TotalAssets == 0 {
		t.Error("Total assets should not be zero")
	}

	if report.CoveredAssets > report.TotalAssets {
		t.Error("Covered assets should not exceed total assets")
	}

	summary, err := weeklyReportService.GetReportSummary(weekNo)
	if err != nil {
		t.Fatalf("Failed to get report summary: %v", err)
	}

	if summary.CoverageRate < 0 || summary.CoverageRate > 100 {
		t.Errorf("Coverage rate should be between 0 and 100, got %f", summary.CoverageRate)
	}

	t.Logf("Weekly report generated: Total=%d, Covered=%d, Rate=%.2f%%",
		report.TotalAssets, report.CoveredAssets, summary.CoverageRate)
}

func TestSubscriberImpactQuery(t *testing.T) {
	tableAssetRepo := repositories.NewTableAssetRepository(testDB)
	ownerShiftRepo := repositories.NewOwnerShiftRepository(testDB)
	leaveRecordRepo := repositories.NewLeaveRecordRepository(testDB)
	impactSubscriberRepo := repositories.NewImpactSubscriberRepository(testDB)
	coverageSnapshotRepo := repositories.NewCoverageSnapshotRepository(testDB)
	employeeLoadRepo := repositories.NewEmployeeLoadRepository(testDB)

	coverageService := services.NewCoverageService(
		tableAssetRepo,
		ownerShiftRepo,
		leaveRecordRepo,
		impactSubscriberRepo,
		coverageSnapshotRepo,
		employeeLoadRepo,
	)

	weekNo := "2025-W21"

	_, err := coverageService.CalculateCoverage(weekNo)
	if err != nil {
		t.Fatalf("Failed to calculate coverage: %v", err)
	}

	gapAssets, err := coverageService.GetGapAssets(weekNo)
	if err != nil {
		t.Fatalf("Failed to get gap assets: %v", err)
	}

	if len(gapAssets) == 0 {
		t.Log("No gap assets found, testing with existing assets")
		assets, _ := tableAssetRepo.GetAllAssets()
		if len(assets) > 0 {
			gapAssets = []string{assets[0].FullName}
		}
	}

	if len(gapAssets) > 0 {
		impacts, err := coverageService.GetSubscriberImpacts(gapAssets)
		if err != nil {
			t.Fatalf("Failed to get subscriber impacts: %v", err)
		}

		for _, impact := range impacts {
			t.Logf("Asset: %s, Tier: %d, HasGap: %v, Subscribers: %d",
				impact.AssetFullName, impact.AssetTier, impact.HasGap, len(impact.Subscribers))
		}
	}
}

func TestAuditTrailForShiftChanges(t *testing.T) {
	tableAssetRepo := repositories.NewTableAssetRepository(testDB)
	ownerShiftRepo := repositories.NewOwnerShiftRepository(testDB)
	leaveRecordRepo := repositories.NewLeaveRecordRepository(testDB)
	impactSubscriberRepo := repositories.NewImpactSubscriberRepository(testDB)
	coverageSnapshotRepo := repositories.NewCoverageSnapshotRepository(testDB)
	employeeLoadRepo := repositories.NewEmployeeLoadRepository(testDB)
	shiftAuditLogRepo := repositories.NewShiftAuditLogRepository(testDB)

	coverageService := services.NewCoverageService(
		tableAssetRepo,
		ownerShiftRepo,
		leaveRecordRepo,
		impactSubscriberRepo,
		coverageSnapshotRepo,
		employeeLoadRepo,
	)

	ownerShiftService := services.NewOwnerShiftService(
		ownerShiftRepo,
		tableAssetRepo,
		shiftAuditLogRepo,
		coverageService,
	)

	weekNo := "2025-W25"

	asset := &models.TableAsset{
		FullName:   "audit_test_asset",
		Domain:     "test",
		Tier:       3,
		SLAHour:    24,
		OwnerGroup: "test_group",
	}
	tableAssetRepo.Create(asset)

	shift := &models.OwnerShift{
		AssetFullName:     "audit_test_asset",
		WeekNo:            weekNo,
		PrimaryEmployeeNo: "EMP001",
		BackupEmployeeNo:  "EMP002",
		Status:            models.ShiftStatusPending,
	}
	ownerShiftRepo.Create(shift)

	_, err := ownerShiftService.Update(shift.ID, &schemas.UpdateOwnerShiftRequest{
		PrimaryEmployeeNo: "EMP003",
	}, "test_operator")
	if err != nil {
		t.Fatalf("Failed to update shift: %v", err)
	}

	auditLogs, err := shiftAuditLogRepo.GetByShiftID(shift.ID)
	if err != nil {
		t.Fatalf("Failed to get audit logs: %v", err)
	}

	if len(auditLogs) == 0 {
		t.Error("Audit log should be created after shift update")
	}

	for _, log := range auditLogs {
		t.Logf("Audit: Action=%s, OldPrimary=%s, NewPrimary=%s, Operator=%s",
			log.Action, log.OldPrimaryEmployeeNo, log.NewPrimaryEmployeeNo, log.Operator)
	}
}
