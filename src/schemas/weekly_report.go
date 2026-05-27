package schemas

import "time"

type WeeklyReportResponse struct {
	ID                int64     `json:"id"`
	WeekNo            string    `json:"weekNo"`
	TotalAssets       int       `json:"totalAssets"`
	CoveredAssets     int       `json:"coveredAssets"`
	CoveragePercentage float64  `json:"coveragePercentage"`
	CriticalGaps      string    `json:"criticalGaps"`
	OverloadEmployees string    `json:"overloadEmployees"`
	LeaveImpacts      string    `json:"leaveImpacts"`
	GeneratedAt       time.Time `json:"generatedAt"`
	HasCriticalGaps   bool      `json:"hasCriticalGaps"`
	HasOverload       bool      `json:"hasOverload"`
}

type WeeklyReportGenerateRequest struct {
	WeekNo string `json:"weekNo" binding:"required"`
}

type WeeklyReportSummary struct {
	WeekNo              string  `json:"weekNo"`
	TotalAssets         int     `json:"totalAssets"`
	CoveredAssets       int     `json:"coveredAssets"`
	CriticalGapCount    int     `json:"criticalGapCount"`
	OverloadEmployeeCount int   `json:"overloadEmployeeCount"`
	LeaveImpactCount    int     `json:"leaveImpactCount"`
	CoverageRate        float64 `json:"coverageRate"`
}
