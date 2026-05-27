package services

import (
	"table-asset-coverage/src/models"
	"table-asset-coverage/src/repositories"
	"table-asset-coverage/src/schemas"
)

type ImpactSubscriberService struct {
	repo *repositories.ImpactSubscriberRepository
}

func NewImpactSubscriberService(repo *repositories.ImpactSubscriberRepository) *ImpactSubscriberService {
	return &ImpactSubscriberService{repo: repo}
}

func (s *ImpactSubscriberService) Create(req *schemas.CreateImpactSubscriberRequest) (*models.ImpactSubscriber, error) {
	pref := models.NotifyPreferenceEmail
	if req.NotifyPreference != "" {
		pref = models.NotifyPreference(req.NotifyPreference)
	}

	subscriber := &models.ImpactSubscriber{
		AssetFullName:    req.AssetFullName,
		SubscriberTeam:   req.SubscriberTeam,
		ReportSlug:       req.ReportSlug,
		BusinessContact:  req.BusinessContact,
		NotifyPreference: pref,
	}

	if err := s.repo.Create(subscriber); err != nil {
		return nil, err
	}

	return subscriber, nil
}

func (s *ImpactSubscriberService) GetByID(id int64) (*models.ImpactSubscriber, error) {
	return s.repo.GetByID(id)
}

func (s *ImpactSubscriberService) GetByAsset(assetFullName string) ([]models.ImpactSubscriber, error) {
	return s.repo.GetByAsset(assetFullName)
}

func (s *ImpactSubscriberService) List(req *schemas.ImpactSubscriberListRequest) ([]models.ImpactSubscriber, int64, error) {
	page := req.Page
	if page < 1 {
		page = 1
	}
	perPage := req.PerPage
	if perPage < 1 {
		perPage = 20
	}

	filter := map[string]interface{}{
		"assetFullName":  req.AssetFullName,
		"subscriberTeam": req.SubscriberTeam,
	}

	return s.repo.List(filter, page, perPage)
}

func (s *ImpactSubscriberService) Update(id int64, req *schemas.UpdateImpactSubscriberRequest) (*models.ImpactSubscriber, error) {
	subscriber, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.SubscriberTeam != "" {
		subscriber.SubscriberTeam = req.SubscriberTeam
	}
	if req.ReportSlug != "" {
		subscriber.ReportSlug = req.ReportSlug
	}
	if req.BusinessContact != "" {
		subscriber.BusinessContact = req.BusinessContact
	}
	if req.NotifyPreference != "" {
		subscriber.NotifyPreference = models.NotifyPreference(req.NotifyPreference)
	}

	if err := s.repo.Update(subscriber); err != nil {
		return nil, err
	}

	return subscriber, nil
}

func (s *ImpactSubscriberService) Delete(id int64) error {
	return s.repo.Delete(id)
}

func (s *ImpactSubscriberService) GetSubscribersByAssets(assetNames []string) ([]models.ImpactSubscriber, error) {
	return s.repo.GetSubscribersByAssets(assetNames)
}

func (s *ImpactSubscriberService) ToResponse(subscriber *models.ImpactSubscriber) *schemas.ImpactSubscriberResponse {
	return &schemas.ImpactSubscriberResponse{
		ID:               subscriber.ID,
		AssetFullName:    subscriber.AssetFullName,
		SubscriberTeam:   subscriber.SubscriberTeam,
		ReportSlug:       subscriber.ReportSlug,
		BusinessContact:  subscriber.BusinessContact,
		NotifyPreference: string(subscriber.NotifyPreference),
		ShouldNotify:     subscriber.ShouldNotify(),
	}
}
