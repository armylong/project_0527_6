package schemas

type CreateTableAssetRequest struct {
	FullName               string `json:"fullName" binding:"required"`
	Domain                 string `json:"domain" binding:"required"`
	Tier                   int    `json:"tier" binding:"required,min=1,max=5"`
	SLAHour                int    `json:"slaHour" binding:"required,min=1"`
	OwnerGroup             string `json:"ownerGroup" binding:"required"`
	DownstreamReports      string `json:"downstreamReports"`
	ActivePartitionPattern string `json:"activePartitionPattern"`
}

type UpdateTableAssetRequest struct {
	Domain                 string `json:"domain,omitempty"`
	Tier                   int    `json:"tier,omitempty" binding:"omitempty,min=1,max=5"`
	SLAHour                int    `json:"slaHour,omitempty" binding:"omitempty,min=1"`
	OwnerGroup             string `json:"ownerGroup,omitempty"`
	DownstreamReports      string `json:"downstreamReports,omitempty"`
	ActivePartitionPattern string `json:"activePartitionPattern,omitempty"`
}

type TableAssetResponse struct {
	ID                     int64  `json:"id"`
	FullName               string `json:"fullName"`
	Domain                 string `json:"domain"`
	Tier                   int    `json:"tier"`
	SLAHour                int    `json:"slaHour"`
	OwnerGroup             string `json:"ownerGroup"`
	DownstreamReports      string `json:"downstreamReports"`
	ActivePartitionPattern string `json:"activePartitionPattern"`
	IsCritical             bool   `json:"isCritical"`
	Weight                 float64 `json:"weight"`
}

type TableAssetListRequest struct {
	Domain string `form:"domain"`
	Tier   int    `form:"tier"`
	Page   int    `form:"page" binding:"omitempty,min=1"`
	PerPage int   `form:"perPage" binding:"omitempty,min=1,max=100"`
}
