package models

import "time"

type EmployeeLoad struct {
	ID                int64     `json:"id"`
	EmployeeNo        string    `json:"employeeNo"`
	WeekNo            string    `json:"weekNo"`
	PrimaryAssetCount int       `json:"primaryAssetCount"`
	BackupAssetCount  int       `json:"backupAssetCount"`
	IsOverloaded      bool      `json:"isOverloaded"`
	CalculatedAt      time.Time `json:"calculatedAt"`
}

const MaxPrimaryAssetsPerEmployee = 6

func (e *EmployeeLoad) TotalLoad() int {
	return e.PrimaryAssetCount + e.BackupAssetCount/2
}

func (e *EmployeeLoad) CheckOverload() bool {
	e.IsOverloaded = e.PrimaryAssetCount > MaxPrimaryAssetsPerEmployee
	return e.IsOverloaded
}
