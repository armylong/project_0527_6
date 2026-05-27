package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"table-asset-coverage/src/schemas"
	"table-asset-coverage/src/services"
)

type LeaveRecordHandler struct {
	service *services.LeaveRecordService
}

func NewLeaveRecordHandler(service *services.LeaveRecordService) *LeaveRecordHandler {
	return &LeaveRecordHandler{service: service}
}

func (h *LeaveRecordHandler) Create(c *gin.Context) {
	var req schemas.CreateLeaveRecordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	record, err := h.service.Create(&req)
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
		Message: "Leave record created successfully",
		Data:    h.service.ToResponse(record),
	})
}

func (h *LeaveRecordHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   "Invalid ID",
			Code:    http.StatusBadRequest,
		})
		return
	}

	record, err := h.service.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, schemas.ErrorResponse{
			Success: false,
			Error:   "Leave record not found",
			Code:    http.StatusNotFound,
		})
		return
	}

	c.JSON(http.StatusOK, schemas.CommonResponse{
		Success: true,
		Data:    h.service.ToResponse(record),
	})
}

func (h *LeaveRecordHandler) List(c *gin.Context) {
	var req schemas.LeaveRecordListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	records, total, err := h.service.List(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}

	var responses []schemas.LeaveRecordResponse
	for _, record := range records {
		responses = append(responses, *h.service.ToResponse(&record))
	}

	c.JSON(http.StatusOK, schemas.PaginatedResponse{
		Success: true,
		Data:    responses,
		Total:   total,
		Page:    req.Page,
		PerPage: req.PerPage,
	})
}

func (h *LeaveRecordHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   "Invalid ID",
			Code:    http.StatusBadRequest,
		})
		return
	}

	var req schemas.UpdateLeaveRecordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	record, err := h.service.Update(id, &req)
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
		Message: "Leave record updated successfully",
		Data:    h.service.ToResponse(record),
	})
}

func (h *LeaveRecordHandler) Approve(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   "Invalid ID",
			Code:    http.StatusBadRequest,
		})
		return
	}

	record, err := h.service.Approve(id)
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
		Message: "Leave record approved successfully",
		Data:    h.service.ToResponse(record),
	})
}

func (h *LeaveRecordHandler) Reject(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   "Invalid ID",
			Code:    http.StatusBadRequest,
		})
		return
	}

	record, err := h.service.Reject(id)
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
		Message: "Leave record rejected successfully",
		Data:    h.service.ToResponse(record),
	})
}

func (h *LeaveRecordHandler) Delete(c *gin.Context) {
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
		Message: "Leave record deleted successfully",
	})
}
