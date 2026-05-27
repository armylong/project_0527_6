package services

import (
	"errors"
	"table-asset-coverage/src/models"
	"table-asset-coverage/src/repositories"
	"table-asset-coverage/src/schemas"
)

type TableAssetService struct {
	repo *repositories.TableAssetRepository
}

func NewTableAssetService(repo *repositories.TableAssetRepository) *TableAssetService {
	return &TableAssetService{repo: repo}
}

func (s *TableAssetService) Create(req *schemas.CreateTableAssetRequest) (*models.TableAsset, error) {
	existing, _ := s.repo.GetByFullName(req.FullName)
	if existing != nil {
		return nil, errors.New("table asset with this full name already exists")
	}

	asset := &models.TableAsset{
		FullName:               req.FullName,
		Domain:                 req.Domain,
		Tier:                   req.Tier,
		SLAHour:                req.SLAHour,
		OwnerGroup:             req.OwnerGroup,
		DownstreamReports:      req.DownstreamReports,
		ActivePartitionPattern: req.ActivePartitionPattern,
	}

	if err := s.repo.Create(asset); err != nil {
		return nil, err
	}

	return asset, nil
}

func (s *TableAssetService) GetByID(id int64) (*models.TableAsset, error) {
	return s.repo.GetByID(id)
}

func (s *TableAssetService) GetByFullName(fullName string) (*models.TableAsset, error) {
	return s.repo.GetByFullName(fullName)
}

func (s *TableAssetService) List(req *schemas.TableAssetListRequest) ([]models.TableAsset, int64, error) {
	page := req.Page
	if page < 1 {
		page = 1
	}
	perPage := req.PerPage
	if perPage < 1 {
		perPage = 20
	}
	return s.repo.GetAll(req.Domain, req.Tier, page, perPage)
}

func (s *TableAssetService) Update(id int64, req *schemas.UpdateTableAssetRequest) (*models.TableAsset, error) {
	asset, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.Domain != "" {
		asset.Domain = req.Domain
	}
	if req.Tier > 0 {
		asset.Tier = req.Tier
	}
	if req.SLAHour > 0 {
		asset.SLAHour = req.SLAHour
	}
	if req.OwnerGroup != "" {
		asset.OwnerGroup = req.OwnerGroup
	}
	if req.DownstreamReports != "" {
		asset.DownstreamReports = req.DownstreamReports
	}
	if req.ActivePartitionPattern != "" {
		asset.ActivePartitionPattern = req.ActivePartitionPattern
	}

	if err := s.repo.Update(asset); err != nil {
		return nil, err
	}

	return asset, nil
}

func (s *TableAssetService) Delete(id int64) error {
	_, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	return s.repo.Delete(id)
}

func (s *TableAssetService) GetCriticalAssets() ([]models.TableAsset, error) {
	return s.repo.GetCriticalAssets()
}

func (s *TableAssetService) GetAllAssets() ([]models.TableAsset, error) {
	return s.repo.GetAllAssets()
}

func (s *TableAssetService) ToResponse(asset *models.TableAsset) *schemas.TableAssetResponse {
	return &schemas.TableAssetResponse{
		ID:                     asset.ID,
		FullName:               asset.FullName,
		Domain:                 asset.Domain,
		Tier:                   asset.Tier,
		SLAHour:                asset.SLAHour,
		OwnerGroup:             asset.OwnerGroup,
		DownstreamReports:      asset.DownstreamReports,
		ActivePartitionPattern: asset.ActivePartitionPattern,
		IsCritical:             asset.IsCritical(),
		Weight:                 asset.GetWeight(),
	}
}
