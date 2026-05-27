package models

import "time"

type TableAsset struct {
	ID                    int64     `json:"id"`
	FullName              string    `json:"fullName"`
	Domain                string    `json:"domain"`
	Tier                  int       `json:"tier"`
	SLAHour               int       `json:"slaHour"`
	OwnerGroup            string    `json:"ownerGroup"`
	DownstreamReports     string    `json:"downstreamReports"`
	ActivePartitionPattern string   `json:"activePartitionPattern"`
	CreatedAt             time.Time `json:"createdAt"`
	UpdatedAt             time.Time `json:"updatedAt"`
}

func (t *TableAsset) IsCritical() bool {
	return t.Tier >= 3
}

func (t *TableAsset) GetWeight() float64 {
	switch t.Tier {
	case 5:
		return 2.0
	case 4:
		return 1.5
	case 3:
		return 1.2
	case 2:
		return 1.0
	default:
		return 0.8
	}
}
