package models

import "time"

type NotifyPreference string

const (
	NotifyPreferenceEmail  NotifyPreference = "email"
	NotifyPreferenceSlack  NotifyPreference = "slack"
	NotifyPreferenceBoth   NotifyPreference = "both"
	NotifyPreferenceNone   NotifyPreference = "none"
)

type ImpactSubscriber struct {
	ID              int64           `json:"id"`
	AssetFullName   string          `json:"assetFullName"`
	SubscriberTeam  string          `json:"subscriberTeam"`
	ReportSlug      string          `json:"reportSlug"`
	BusinessContact string          `json:"businessContact"`
	NotifyPreference NotifyPreference `json:"notifyPreference"`
	CreatedAt       time.Time       `json:"createdAt"`
	UpdatedAt       time.Time       `json:"updatedAt"`
}

func (s *ImpactSubscriber) ShouldNotify() bool {
	return s.NotifyPreference != NotifyPreferenceNone
}

func (s *ImpactSubscriber) NotifyViaEmail() bool {
	return s.NotifyPreference == NotifyPreferenceEmail || s.NotifyPreference == NotifyPreferenceBoth
}

func (s *ImpactSubscriber) NotifyViaSlack() bool {
	return s.NotifyPreference == NotifyPreferenceSlack || s.NotifyPreference == NotifyPreferenceBoth
}
