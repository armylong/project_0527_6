package services

import (
	"table-asset-coverage/src/models"
	"table-asset-coverage/src/repositories"
	"table-asset-coverage/src/schemas"
)

type EmployeeLoadService struct {
	loadRepo  *repositories.EmployeeLoadRepository
	shiftRepo *repositories.OwnerShiftRepository
}

func NewEmployeeLoadService(loadRepo *repositories.EmployeeLoadRepository, shiftRepo *repositories.OwnerShiftRepository) *EmployeeLoadService {
	return &EmployeeLoadService{
		loadRepo:  loadRepo,
		shiftRepo: shiftRepo,
	}
}

func (s *EmployeeLoadService) GetByEmployeeAndWeek(employeeNo, weekNo string) (*models.EmployeeLoad, error) {
	return s.loadRepo.GetByEmployeeAndWeek(employeeNo, weekNo)
}

func (s *EmployeeLoadService) List(req *schemas.EmployeeLoadListRequest) ([]models.EmployeeLoad, int64, error) {
	page := req.Page
	if page < 1 {
		page = 1
	}
	perPage := req.PerPage
	if perPage < 1 {
		perPage = 20
	}

	filter := map[string]interface{}{
		"employeeNo": req.EmployeeNo,
		"weekNo":     req.WeekNo,
		"overloaded": req.Overloaded,
	}

	return s.loadRepo.List(filter, page, perPage)
}

func (s *EmployeeLoadService) GetOverloadedEmployees(weekNo string) ([]models.EmployeeLoad, error) {
	return s.loadRepo.GetOverloadedEmployees(weekNo)
}

func (s *EmployeeLoadService) ToResponse(load *models.EmployeeLoad) *schemas.EmployeeLoadResponse {
	return &schemas.EmployeeLoadResponse{
		ID:                load.ID,
		EmployeeNo:        load.EmployeeNo,
		WeekNo:            load.WeekNo,
		PrimaryAssetCount: load.PrimaryAssetCount,
		BackupAssetCount:  load.BackupAssetCount,
		TotalLoad:         load.TotalLoad(),
		IsOverloaded:      load.IsOverloaded,
	}
}

func (s *EmployeeLoadService) CheckEmployeeOverload(employeeNo, weekNo string) (bool, int, error) {
	count, err := s.shiftRepo.CountByPrimaryEmployee(employeeNo, weekNo)
	if err != nil {
		return false, 0, err
	}
	return count > models.MaxPrimaryAssetsPerEmployee, count, nil
}

func (s *EmployeeLoadService) GetLoadByWeek(weekNo string) ([]models.EmployeeLoad, error) {
	return s.loadRepo.GetByWeek(weekNo)
}
