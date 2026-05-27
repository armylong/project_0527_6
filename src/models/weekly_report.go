package models

import "time"

type WeeklyReport struct {
	ID               int64     `json:"id"`
	WeekNo           string    `json:"weekNo"`
	TotalAssets      int       `json:"totalAssets"`
	CoveredAssets    int       `json:"coveredAssets"`
	CriticalGaps     string    `json:"criticalGaps"`
	OverloadEmployees string   `json:"overloadEmployees"`
	LeaveImpacts     string    `json:"leaveImpacts"`
	GeneratedAt      time.Time `json:"generatedAt"`
}

func (r *WeeklyReport) CoveragePercentage() float64 {
	if r.TotalAssets == 0 {
		return 0
	}
	return float64(r.CoveredAssets) / float64(r.TotalAssets) * 100
}

func (r *WeeklyReport) HasCriticalGaps() bool {
	return r.CriticalGaps != ""
}

func (r *WeeklyReport) HasOverload() bool {
	return r.OverloadEmployees != ""
}
