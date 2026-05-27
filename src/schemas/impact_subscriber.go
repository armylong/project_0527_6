package schemas

type CreateImpactSubscriberRequest struct {
	AssetFullName    string `json:"assetFullName" binding:"required"`
	SubscriberTeam   string `json:"subscriberTeam" binding:"required"`
	ReportSlug       string `json:"reportSlug" binding:"required"`
	BusinessContact  string `json:"businessContact" binding:"required"`
	NotifyPreference string `json:"notifyPreference"`
}

type UpdateImpactSubscriberRequest struct {
	SubscriberTeam   string `json:"subscriberTeam,omitempty"`
	ReportSlug       string `json:"reportSlug,omitempty"`
	BusinessContact  string `json:"businessContact,omitempty"`
	NotifyPreference string `json:"notifyPreference,omitempty"`
}

type ImpactSubscriberResponse struct {
	ID               int64  `json:"id"`
	AssetFullName    string `json:"assetFullName"`
	SubscriberTeam   string `json:"subscriberTeam"`
	ReportSlug       string `json:"reportSlug"`
	BusinessContact  string `json:"businessContact"`
	NotifyPreference string `json:"notifyPreference"`
	ShouldNotify     bool   `json:"shouldNotify"`
}

type ImpactSubscriberListRequest struct {
	AssetFullName  string `form:"assetFullName"`
	SubscriberTeam string `form:"subscriberTeam"`
	Page           int    `form:"page" binding:"omitempty,min=1"`
	PerPage        int    `form:"perPage" binding:"omitempty,min=1,max=100"`
}

type SubscriberImpactResponse struct {
	AssetFullName   string                  `json:"assetFullName"`
	AssetTier       int                     `json:"assetTier"`
	PrimaryOwner    string                  `json:"primaryOwner"`
	BackupOwner     string                  `json:"backupOwner"`
	HasGap          bool                    `json:"hasGap"`
	GapReason       string                  `json:"gapReason,omitempty"`
	Subscribers     []ImpactSubscriberResponse `json:"subscribers"`
}
