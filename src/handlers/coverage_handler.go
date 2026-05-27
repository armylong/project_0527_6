package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"table-asset-coverage/src/schemas"
	"table-asset-coverage/src/services"
)

type CoverageHandler struct {
	service *services.CoverageService
}

func NewCoverageHandler(service *services.CoverageService) *CoverageHandler {
	return &CoverageHandler{service: service}
}

func (h *CoverageHandler) Calculate(c *gin.Context) {
	var req schemas.CoverageCalculateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	snapshot, err := h.service.CalculateCoverage(req.WeekNo)
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, schemas.CommonResponse{
		Success: true,
		Message: "Coverage calculated successfully",
		Data:    h.service.ToResponse(snapshot),
	})
}

func (h *CoverageHandler) GetByWeek(c *gin.Context) {
	weekNo := c.Param("weekNo")
	if weekNo == "" {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   "Week number is required",
			Code:    http.StatusBadRequest,
		})
		return
	}

	snapshot, err := h.service.GetCoverageByWeek(weekNo)
	if err != nil {
		c.JSON(http.StatusNotFound, schemas.ErrorResponse{
			Success: false,
			Error:   "Coverage snapshot not found",
			Code:    http.StatusNotFound,
		})
		return
	}

	c.JSON(http.StatusOK, schemas.CommonResponse{
		Success: true,
		Data:    h.service.ToResponse(snapshot),
	})
}

func (h *CoverageHandler) GetRisk(c *gin.Context) {
	weekNo := c.Param("weekNo")
	if weekNo == "" {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   "Week number is required",
			Code:    http.StatusBadRequest,
		})
		return
	}

	risk, err := h.service.GetCoverageRisk(weekNo)
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, schemas.CommonResponse{
		Success: true,
		Data:    risk,
	})
}

func (h *CoverageHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("perPage", "20"))

	snapshots, total, err := h.service.ListSnapshots(page, perPage)
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}

	var responses []schemas.CoverageSnapshotResponse
	for _, snapshot := range snapshots {
		responses = append(responses, *h.service.ToResponse(&snapshot))
	}

	c.JSON(http.StatusOK, schemas.PaginatedResponse{
		Success: true,
		Data:    responses,
		Total:   total,
		Page:    page,
		PerPage: perPage,
	})
}

func (h *CoverageHandler) GetLatest(c *gin.Context) {
	snapshot, err := h.service.GetLatestSnapshot()
	if err != nil {
		c.JSON(http.StatusNotFound, schemas.ErrorResponse{
			Success: false,
			Error:   "No coverage snapshot found",
			Code:    http.StatusNotFound,
		})
		return
	}

	c.JSON(http.StatusOK, schemas.CommonResponse{
		Success: true,
		Data:    h.service.ToResponse(snapshot),
	})
}

func (h *CoverageHandler) GetSubscriberImpacts(c *gin.Context) {
	weekNo := c.Query("weekNo")
	if weekNo == "" {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   "Week number is required",
			Code:    http.StatusBadRequest,
		})
		return
	}

	gapAssets, err := h.service.GetGapAssets(weekNo)
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}

	if len(gapAssets) == 0 {
		c.JSON(http.StatusOK, schemas.CommonResponse{
			Success: true,
			Message: "No gap assets found for this week",
			Data:    []schemas.SubscriberImpactResponse{},
		})
		return
	}

	impacts, err := h.service.GetSubscriberImpacts(gapAssets)
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, schemas.CommonResponse{
		Success: true,
		Data:    impacts,
	})
}

func (h *CoverageHandler) GetOverloadWarnings(c *gin.Context) {
	weekNo := c.Param("weekNo")
	if weekNo == "" {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   "Week number is required",
			Code:    http.StatusBadRequest,
		})
		return
	}

	warnings, err := h.service.GetOverloadWarnings(weekNo)
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, schemas.CommonResponse{
		Success: true,
		Data:    warnings,
	})
}

func (h *CoverageHandler) GetEmployeeLoads(c *gin.Context) {
	weekNo := c.Param("weekNo")
	if weekNo == "" {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   "Week number is required",
			Code:    http.StatusBadRequest,
		})
		return
	}

	loads, err := h.service.GetEmployeeLoadSummary(weekNo)
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, schemas.CommonResponse{
		Success: true,
		Data:    loads,
	})
}

func (h *CoverageHandler) ExportReport(c *gin.Context) {
	weekNo := c.Param("weekNo")
	if weekNo == "" {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   "Week number is required",
			Code:    http.StatusBadRequest,
		})
		return
	}

	report, err := h.service.ExportCoverageReport(weekNo)
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.Data(http.StatusOK, "application/json", []byte(report))
}
