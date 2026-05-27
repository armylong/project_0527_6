package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"table-asset-coverage/src/schemas"
	"table-asset-coverage/src/services"
)

type WeeklyReportHandler struct {
	service *services.WeeklyReportService
}

func NewWeeklyReportHandler(service *services.WeeklyReportService) *WeeklyReportHandler {
	return &WeeklyReportHandler{service: service}
}

func (h *WeeklyReportHandler) Generate(c *gin.Context) {
	var req schemas.WeeklyReportGenerateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	report, err := h.service.GenerateReport(req.WeekNo)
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
		Message: "Weekly report generated successfully",
		Data:    h.service.ToResponse(report),
	})
}

func (h *WeeklyReportHandler) GetByWeek(c *gin.Context) {
	weekNo := c.Param("weekNo")
	if weekNo == "" {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   "Week number is required",
			Code:    http.StatusBadRequest,
		})
		return
	}

	report, err := h.service.GetReportByWeek(weekNo)
	if err != nil {
		c.JSON(http.StatusNotFound, schemas.ErrorResponse{
			Success: false,
			Error:   "Weekly report not found",
			Code:    http.StatusNotFound,
		})
		return
	}

	c.JSON(http.StatusOK, schemas.CommonResponse{
		Success: true,
		Data:    h.service.ToResponse(report),
	})
}

func (h *WeeklyReportHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   "Invalid ID",
			Code:    http.StatusBadRequest,
		})
		return
	}

	report, err := h.service.GetReportByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, schemas.ErrorResponse{
			Success: false,
			Error:   "Weekly report not found",
			Code:    http.StatusNotFound,
		})
		return
	}

	c.JSON(http.StatusOK, schemas.CommonResponse{
		Success: true,
		Data:    h.service.ToResponse(report),
	})
}

func (h *WeeklyReportHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("perPage", "20"))

	reports, total, err := h.service.ListReports(page, perPage)
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}

	var responses []schemas.WeeklyReportResponse
	for _, report := range reports {
		responses = append(responses, *h.service.ToResponse(&report))
	}

	c.JSON(http.StatusOK, schemas.PaginatedResponse{
		Success: true,
		Data:    responses,
		Total:   total,
		Page:    page,
		PerPage: perPage,
	})
}

func (h *WeeklyReportHandler) GetSummary(c *gin.Context) {
	weekNo := c.Param("weekNo")
	if weekNo == "" {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   "Week number is required",
			Code:    http.StatusBadRequest,
		})
		return
	}

	summary, err := h.service.GetReportSummary(weekNo)
	if err != nil {
		c.JSON(http.StatusNotFound, schemas.ErrorResponse{
			Success: false,
			Error:   "Weekly report not found",
			Code:    http.StatusNotFound,
		})
		return
	}

	c.JSON(http.StatusOK, schemas.CommonResponse{
		Success: true,
		Data:    summary,
	})
}

func (h *WeeklyReportHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   "Invalid ID",
			Code:    http.StatusBadRequest,
		})
		return
	}

	if err := h.service.DeleteReport(id); err != nil {
		c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, schemas.CommonResponse{
		Success: true,
		Message: "Weekly report deleted successfully",
	})
}

func (h *WeeklyReportHandler) Archive(c *gin.Context) {
	weekNo := c.Param("weekNo")
	if weekNo == "" {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   "Week number is required",
			Code:    http.StatusBadRequest,
		})
		return
	}

	if err := h.service.ArchiveReport(weekNo); err != nil {
		c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, schemas.CommonResponse{
		Success: true,
		Message: "Weekly report archived successfully",
	})
}
