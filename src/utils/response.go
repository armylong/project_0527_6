package utils

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func WriteJSONResponse(w http.ResponseWriter, statusCode int, data interface{}) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	return json.NewEncoder(w).Encode(data)
}

func WriteErrorResponse(w http.ResponseWriter, statusCode int, message string) error {
	return WriteJSONResponse(w, statusCode, map[string]interface{}{
		"success": false,
		"error":   message,
		"code":    statusCode,
	})
}

func WriteSuccessResponse(w http.ResponseWriter, data interface{}) error {
	return WriteJSONResponse(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    data,
	})
}

func WriteCreatedResponse(w http.ResponseWriter, data interface{}) error {
	return WriteJSONResponse(w, http.StatusCreated, map[string]interface{}{
		"success": true,
		"message": "Resource created successfully",
		"data":    data,
	})
}

func WritePaginatedResponse(w http.ResponseWriter, data interface{}, total int64, page, perPage int) error {
	return WriteJSONResponse(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    data,
		"total":   total,
		"page":    page,
		"perPage": perPage,
	})
}

func ParseJSONBody(r *http.Request, v interface{}) error {
	if r.Body == nil {
		return fmt.Errorf("request body is empty")
	}
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}
