package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"table-asset-coverage/src/schemas"
	"table-asset-coverage/src/services"
)

type TableAssetHandler struct {
	service *services.TableAssetService
}

func NewTableAssetHandler(service *services.TableAssetService) *TableAssetHandler {
	return &TableAssetHandler{service: service}
}

func (h *TableAssetHandler) Create(c *gin.Context) {
	var req schemas.CreateTableAssetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	asset, err := h.service.Create(&req)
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
		Message: "Table asset created successfully",
		Data:    h.service.ToResponse(asset),
	})
}

func (h *TableAssetHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   "Invalid ID",
			Code:    http.StatusBadRequest,
		})
		return
	}

	asset, err := h.service.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, schemas.ErrorResponse{
			Success: false,
			Error:   "Table asset not found",
			Code:    http.StatusNotFound,
		})
		return
	}

	c.JSON(http.StatusOK, schemas.CommonResponse{
		Success: true,
		Data:    h.service.ToResponse(asset),
	})
}

func (h *TableAssetHandler) List(c *gin.Context) {
	var req schemas.TableAssetListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	assets, total, err := h.service.List(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}

	var responses []schemas.TableAssetResponse
	for _, asset := range assets {
		responses = append(responses, *h.service.ToResponse(&asset))
	}

	c.JSON(http.StatusOK, schemas.PaginatedResponse{
		Success: true,
		Data:    responses,
		Total:   total,
		Page:    req.Page,
		PerPage: req.PerPage,
	})
}

func (h *TableAssetHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   "Invalid ID",
			Code:    http.StatusBadRequest,
		})
		return
	}

	var req schemas.UpdateTableAssetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	asset, err := h.service.Update(id, &req)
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
		Message: "Table asset updated successfully",
		Data:    h.service.ToResponse(asset),
	})
}

func (h *TableAssetHandler) Delete(c *gin.Context) {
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
		Message: "Table asset deleted successfully",
	})
}

func (h *TableAssetHandler) GetCritical(c *gin.Context) {
	assets, err := h.service.GetCriticalAssets()
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}

	var responses []schemas.TableAssetResponse
	for _, asset := range assets {
		responses = append(responses, *h.service.ToResponse(&asset))
	}

	c.JSON(http.StatusOK, schemas.CommonResponse{
		Success: true,
		Data:    responses,
	})
}
