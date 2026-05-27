package schemas

import "time"

type CoverageSnapshotResponse struct {
	ID                   int64     `json:"id"`
	WeekNo               string    `json:"weekNo"`
	AssetCount           int       `json:"assetCount"`
	CoveredCriticalCount int       `json:"coveredCriticalCount"`
	GapAssetNames        string    `json:"gapAssetNames"`
	CoverageRate         float64   `json:"coverageRate"`
	CoveragePercentage   float64   `json:"coveragePercentage"`
	CalculatedAt         time.Time `json:"calculatedAt"`
	HasGaps              bool      `json:"hasGaps"`
}

type CoverageCalculateRequest struct {
	WeekNo string `json:"weekNo" binding:"required"`
}

type CoverageRiskResponse struct {
	WeekNo           string              `json:"weekNo"`
	OverallCoverage  float64             `json:"overallCoverage"`
	CriticalCoverage float64             `json:"criticalCoverage"`
	RiskAssets       []RiskAssetDetail   `json:"riskAssets"`
	OverloadWarnings []OverloadWarning   `json:"overloadWarnings"`
}

type RiskAssetDetail struct {
	AssetFullName string `json:"assetFullName"`
	Tier          int    `json:"tier"`
	RiskLevel     string `json:"riskLevel"`
	RiskReason    string `json:"riskReason"`
	PrimaryOwner  string `json:"primaryOwner"`
	BackupOwner   string `json:"backupOwner"`
}

type OverloadWarning struct {
	EmployeeNo        string   `json:"employeeNo"`
	PrimaryAssetCount int      `json:"primaryAssetCount"`
	AssetNames        []string `json:"assetNames"`
}
