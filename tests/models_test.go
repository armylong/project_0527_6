package tests

import (
	"testing"
	"time"

	"table-asset-coverage/src/models"
)

func TestTableAssetIsCritical(t *testing.T) {
	tests := []struct {
		tier     int
		expected bool
	}{
		{1, false},
		{2, false},
		{3, true},
		{4, true},
		{5, true},
	}

	for _, tt := range tests {
		asset := &models.TableAsset{Tier: tt.tier}
		if asset.IsCritical() != tt.expected {
			t.Errorf("Tier %d: expected IsCritical=%v, got %v", tt.tier, tt.expected, asset.IsCritical())
		}
	}
}

func TestTableAssetGetWeight(t *testing.T) {
	tests := []struct {
		tier     int
		expected float64
	}{
		{1, 0.8},
		{2, 1.0},
		{3, 1.2},
		{4, 1.5},
		{5, 2.0},
	}

	for _, tt := range tests {
		asset := &models.TableAsset{Tier: tt.tier}
		if asset.GetWeight() != tt.expected {
			t.Errorf("Tier %d: expected weight=%v, got %v", tt.tier, tt.expected, asset.GetWeight())
		}
	}
}

func TestOwnerShiftHasBackup(t *testing.T) {
	shiftWithBackup := &models.OwnerShift{BackupEmployeeNo: "EMP001"}
	if !shiftWithBackup.HasBackup() {
		t.Error("Shift with backup should return true")
	}

	shiftWithoutBackup := &models.OwnerShift{BackupEmployeeNo: ""}
	if shiftWithoutBackup.HasBackup() {
		t.Error("Shift without backup should return false")
	}
}

func TestOwnerShiftIsConfirmed(t *testing.T) {
	confirmedShift := &models.OwnerShift{Status: models.ShiftStatusConfirmed}
	if !confirmedShift.IsConfirmed() {
		t.Error("Confirmed shift should return true")
	}

	pendingShift := &models.OwnerShift{Status: models.ShiftStatusPending}
	if pendingShift.IsConfirmed() {
		t.Error("Pending shift should return false")
	}
}

func TestLeaveRecordDurationDays(t *testing.T) {
	now := time.Now()
	leave := &models.LeaveRecord{
		FromAt: now,
		ToAt:   now.AddDate(0, 0, 3),
	}

	days := leave.DurationDays()
	if days != 4 {
		t.Errorf("Expected 4 days, got %d", days)
	}
}

func TestLeaveRecordOverlapsWith(t *testing.T) {
	now := time.Now()
	leave := &models.LeaveRecord{
		FromAt: now,
		ToAt:   now.AddDate(0, 0, 5),
	}

	if !leave.OverlapsWith(now.AddDate(0, 0, 2), now.AddDate(0, 0, 4)) {
		t.Error("Should overlap with date range inside leave period")
	}

	if leave.OverlapsWith(now.AddDate(0, 0, 10), now.AddDate(0, 0, 15)) {
		t.Error("Should not overlap with date range outside leave period")
	}
}

func TestImpactSubscriberShouldNotify(t *testing.T) {
	tests := []struct {
		pref     models.NotifyPreference
		expected bool
	}{
		{models.NotifyPreferenceEmail, true},
		{models.NotifyPreferenceSlack, true},
		{models.NotifyPreferenceBoth, true},
		{models.NotifyPreferenceNone, false},
	}

	for _, tt := range tests {
		sub := &models.ImpactSubscriber{NotifyPreference: tt.pref}
		if sub.ShouldNotify() != tt.expected {
			t.Errorf("Preference %s: expected ShouldNotify=%v, got %v", tt.pref, tt.expected, sub.ShouldNotify())
		}
	}
}

func TestCoverageSnapshotCoveragePercentage(t *testing.T) {
	snapshot := &models.CoverageSnapshot{
		AssetCount:   100,
		CoverageRate: 0.85,
	}

	if snapshot.CoveragePercentage() != 85.0 {
		t.Errorf("Expected 85.0%%, got %f%%", snapshot.CoveragePercentage())
	}

	zeroSnapshot := &models.CoverageSnapshot{AssetCount: 0}
	if zeroSnapshot.CoveragePercentage() != 0 {
		t.Error("Zero asset count should return 0%")
	}
}

func TestEmployeeLoadCheckOverload(t *testing.T) {
	load := &models.EmployeeLoad{PrimaryAssetCount: 7}
	load.CheckOverload()

	if !load.IsOverloaded {
		t.Error("Employee with 7 primary assets should be overloaded")
	}

	load2 := &models.EmployeeLoad{PrimaryAssetCount: 6}
	load2.CheckOverload()

	if load2.IsOverloaded {
		t.Error("Employee with 6 primary assets should not be overloaded")
	}
}

func TestEmployeeLoadTotalLoad(t *testing.T) {
	load := &models.EmployeeLoad{
		PrimaryAssetCount: 4,
		BackupAssetCount:  6,
	}

	expected := 4 + 6/2
	if load.TotalLoad() != expected {
		t.Errorf("Expected total load %d, got %d", expected, load.TotalLoad())
	}
}

func TestShiftAuditLogIsPrimaryChange(t *testing.T) {
	log := &models.ShiftAuditLog{
		OldPrimaryEmployeeNo: "EMP001",
		NewPrimaryEmployeeNo: "EMP002",
	}

	if !log.IsPrimaryChange() {
		t.Error("Should detect primary change")
	}

	log2 := &models.ShiftAuditLog{
		OldPrimaryEmployeeNo: "EMP001",
		NewPrimaryEmployeeNo: "EMP001",
	}

	if log2.IsPrimaryChange() {
		t.Error("Should not detect primary change when same")
	}
}

func TestWeeklyReportCoveragePercentage(t *testing.T) {
	report := &models.WeeklyReport{
		TotalAssets:   100,
		CoveredAssets: 80,
	}

	if report.CoveragePercentage() != 80.0 {
		t.Errorf("Expected 80.0%%, got %f%%", report.CoveragePercentage())
	}
}
