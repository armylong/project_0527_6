package schemas

type EmployeeLoadResponse struct {
	ID                int64  `json:"id"`
	EmployeeNo        string `json:"employeeNo"`
	WeekNo            string `json:"weekNo"`
	PrimaryAssetCount int    `json:"primaryAssetCount"`
	BackupAssetCount  int    `json:"backupAssetCount"`
	TotalLoad         int    `json:"totalLoad"`
	IsOverloaded      bool   `json:"isOverloaded"`
}

type EmployeeLoadListRequest struct {
	EmployeeNo string `form:"employeeNo"`
	WeekNo     string `form:"weekNo"`
	Overloaded bool   `form:"overloaded"`
	Page       int    `form:"page" binding:"omitempty,min=1"`
	PerPage    int    `form:"perPage" binding:"omitempty,min=1,max=100"`
}

type EmployeeLoadSummary struct {
	EmployeeNo        string   `json:"employeeNo"`
	PrimaryAssetCount int      `json:"primaryAssetCount"`
	BackupAssetCount  int      `json:"backupAssetCount"`
	PrimaryAssets     []string `json:"primaryAssets"`
	BackupAssets      []string `json:"backupAssets"`
	IsOverloaded      bool     `json:"isOverloaded"`
}
