package models

import "time"

type CoverageSnapshot struct {
	ID                   int64     `json:"id"`
	WeekNo               string    `json:"weekNo"`
	AssetCount           int       `json:"assetCount"`
	CoveredCriticalCount int       `json:"coveredCriticalCount"`
	GapAssetNames        string    `json:"gapAssetNames"`
	CoverageRate         float64   `json:"coverageRate"`
	CalculatedAt         time.Time `json:"calculatedAt"`
}

func (c *CoverageSnapshot) HasGaps() bool {
	return c.GapAssetNames != ""
}

func (c *CoverageSnapshot) CoveragePercentage() float64 {
	if c.AssetCount == 0 {
		return 0
	}
	return c.CoverageRate * 100
}
