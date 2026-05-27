package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"table-asset-coverage/src/schemas"
	"table-asset-coverage/src/services"
)

type ImpactSubscriberHandler struct {
	service *services.ImpactSubscriberService
}

func NewImpactSubscriberHandler(service *services.ImpactSubscriberService) *ImpactSubscriberHandler {
	return &ImpactSubscriberHandler{service: service}
}

func (h *ImpactSubscriberHandler) Create(c *gin.Context) {
	var req schemas.CreateImpactSubscriberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	subscriber, err := h.service.Create(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusCreated, schemas.CommonResponse{
		Success: true,
		Message: "Impact subscriber created successfully",
		Data:    h.service.ToResponse(subscriber),
	})
}

func (h *ImpactSubscriberHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   "Invalid ID",
			Code:    http.StatusBadRequest,
		})
		return
	}

	subscriber, err := h.service.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, schemas.ErrorResponse{
			Success: false,
			Error:   "Impact subscriber not found",
			Code:    http.StatusNotFound,
		})
		return
	}

	c.JSON(http.StatusOK, schemas.CommonResponse{
		Success: true,
		Data:    h.service.ToResponse(subscriber),
	})
}

func (h *ImpactSubscriberHandler) List(c *gin.Context) {
	var req schemas.ImpactSubscriberListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	subscribers, total, err := h.service.List(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}

	var responses []schemas.ImpactSubscriberResponse
	for _, subscriber := range subscribers {
		responses = append(responses, *h.service.ToResponse(&subscriber))
	}

	c.JSON(http.StatusOK, schemas.PaginatedResponse{
		Success: true,
		Data:    responses,
		Total:   total,
		Page:    req.Page,
		PerPage: req.PerPage,
	})
}

func (h *ImpactSubscriberHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   "Invalid ID",
			Code:    http.StatusBadRequest,
		})
		return
	}

	var req schemas.UpdateImpactSubscriberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	subscriber, err := h.service.Update(id, &req)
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
		Message: "Impact subscriber updated successfully",
		Data:    h.service.ToResponse(subscriber),
	})
}

func (h *ImpactSubscriberHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   "Invalid ID",
			Code:    http.StatusBadRequest,
		})
		return
	}

	if err := h.service.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, schemas.CommonResponse{
		Success: true,
		Message: "Impact subscriber deleted successfully",
	})
}

func (h *ImpactSubscriberHandler) GetByAsset(c *gin.Context) {
	assetFullName := c.Param("assetFullName")
	if assetFullName == "" {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   "Asset full name is required",
			Code:    http.StatusBadRequest,
		})
		return
	}

	subscribers, err := h.service.GetByAsset(assetFullName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}

	var responses []schemas.ImpactSubscriberResponse
	for _, subscriber := range subscribers {
		responses = append(responses, *h.service.ToResponse(&subscriber))
	}

	c.JSON(http.StatusOK, schemas.CommonResponse{
		Success: true,
		Data:    responses,
	})
}
