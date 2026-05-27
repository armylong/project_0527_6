package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"table-asset-coverage/src/schemas"
	"table-asset-coverage/src/services"
)

type EmployeeLoadHandler struct {
	service *services.EmployeeLoadService
}

func NewEmployeeLoadHandler(service *services.EmployeeLoadService) *EmployeeLoadHandler {
	return &EmployeeLoadHandler{service: service}
}

func (h *EmployeeLoadHandler) GetByEmployeeAndWeek(c *gin.Context) {
	employeeNo := c.Param("employeeNo")
	weekNo := c.Param("weekNo")

	if employeeNo == "" || weekNo == "" {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   "Employee number and week number are required",
			Code:    http.StatusBadRequest,
		})
		return
	}

	load, err := h.service.GetByEmployeeAndWeek(employeeNo, weekNo)
	if err != nil {
		c.JSON(http.StatusNotFound, schemas.ErrorResponse{
			Success: false,
			Error:   "Employee load not found",
			Code:    http.StatusNotFound,
		})
		return
	}

	c.JSON(http.StatusOK, schemas.CommonResponse{
		Success: true,
		Data:    h.service.ToResponse(load),
	})
}

func (h *EmployeeLoadHandler) List(c *gin.Context) {
	var req schemas.EmployeeLoadListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	loads, total, err := h.service.List(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}

	var responses []schemas.EmployeeLoadResponse
	for _, load := range loads {
		responses = append(responses, *h.service.ToResponse(&load))
	}

	c.JSON(http.StatusOK, schemas.PaginatedResponse{
		Success: true,
		Data:    responses,
		Total:   total,
		Page:    req.Page,
		PerPage: req.PerPage,
	})
}

func (h *EmployeeLoadHandler) GetOverloaded(c *gin.Context) {
	weekNo := c.Param("weekNo")
	if weekNo == "" {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   "Week number is required",
			Code:    http.StatusBadRequest,
		})
		return
	}

	loads, err := h.service.GetOverloadedEmployees(weekNo)
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}

	var responses []schemas.EmployeeLoadResponse
	for _, load := range loads {
		responses = append(responses, *h.service.ToResponse(&load))
	}

	c.JSON(http.StatusOK, schemas.CommonResponse{
		Success: true,
		Data:    responses,
	})
}

func (h *EmployeeLoadHandler) CheckOverload(c *gin.Context) {
	employeeNo := c.Param("employeeNo")
	weekNo := c.Param("weekNo")

	if employeeNo == "" || weekNo == "" {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   "Employee number and week number are required",
			Code:    http.StatusBadRequest,
		})
		return
	}

	isOverloaded, count, err := h.service.CheckEmployeeOverload(employeeNo, weekNo)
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
		Data: map[string]interface{}{
			"employeeNo":        employeeNo,
			"weekNo":            weekNo,
			"primaryAssetCount": count,
			"isOverloaded":      isOverloaded,
			"maxAllowed":        6,
		},
	})
}

func (h *EmployeeLoadHandler) GetByWeek(c *gin.Context) {
	weekNo := c.Param("weekNo")
	if weekNo == "" {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   "Week number is required",
			Code:    http.StatusBadRequest,
		})
		return
	}

	loads, err := h.service.GetLoadByWeek(weekNo)
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}

	var responses []schemas.EmployeeLoadResponse
	for _, load := range loads {
		responses = append(responses, *h.service.ToResponse(&load))
	}

	c.JSON(http.StatusOK, schemas.CommonResponse{
		Success: true,
		Data:    responses,
	})
}

func (h *EmployeeLoadHandler) ListWithPage(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("perPage", "20"))

	req := &schemas.EmployeeLoadListRequest{
		Page:    page,
		PerPage: perPage,
	}

	loads, total, err := h.service.List(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}

	var responses []schemas.EmployeeLoadResponse
	for _, load := range loads {
		responses = append(responses, *h.service.ToResponse(&load))
	}

	c.JSON(http.StatusOK, schemas.PaginatedResponse{
		Success: true,
		Data:    responses,
		Total:   total,
		Page:    page,
		PerPage: perPage,
	})
}
