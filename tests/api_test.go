package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"

	"table-asset-coverage/src/database"
	"table-asset-coverage/src/routes"
	"table-asset-coverage/src/seed"
)

var router *gin.Engine

func TestAPIMain(m *testing.M) {
	testDBPath := "./test_api.db"
	os.Remove(testDBPath)

	if err := database.InitDB(testDBPath); err != nil {
		panic("Failed to init test database: " + err.Error())
	}

	if err := database.RunMigrations(); err != nil {
		panic("Failed to run migrations: " + err.Error())
	}

	if err := seed.RunSeed(database.GetDB()); err != nil {
		panic("Failed to run seed: " + err.Error())
	}

	router = routes.SetupRouter()

	code := m.Run()

	database.CloseDB()
	os.Remove(testDBPath)
	os.Exit(code)
}

func TestHealthEndpoint(t *testing.T) {
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/health", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestCreateTableAsset(t *testing.T) {
	payload := map[string]interface{}{
		"fullName":               "test_table_asset",
		"domain":                 "test_domain",
		"tier":                   3,
		"slaHour":                24,
		"ownerGroup":             "test_group",
		"downstreamReports":      "report1,report2",
		"activePartitionPattern": "yyyyMMdd",
	}
	jsonPayload, _ := json.Marshal(payload)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/assets", bytes.NewBuffer(jsonPayload))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestListTableAssets(t *testing.T) {
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/assets", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	if !response["success"].(bool) {
		t.Error("Response should be successful")
	}
}

func TestCreateOwnerShift(t *testing.T) {
	payload := map[string]interface{}{
		"assetFullName":     "ods_user_behavior_log",
		"weekNo":            "2025-W30",
		"primaryEmployeeNo": "EMP001",
		"backupEmployeeNo":  "EMP002",
	}
	jsonPayload, _ := json.Marshal(payload)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/shifts", bytes.NewBuffer(jsonPayload))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestConfirmShift(t *testing.T) {
	payload := map[string]interface{}{
		"assetFullName":     "dws_user_summary",
		"weekNo":            "2025-W31",
		"primaryEmployeeNo": "EMP003",
		"backupEmployeeNo":  "EMP004",
	}
	jsonPayload, _ := json.Marshal(payload)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/shifts", bytes.NewBuffer(jsonPayload))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	var createResponse map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &createResponse)
	data := createResponse["data"].(map[string]interface{})
	shiftID := int(data["id"].(float64))

	confirmPayload := map[string]interface{}{
		"operator": "test_user",
		"reason":   "API test confirmation",
	}
	confirmJson, _ := json.Marshal(confirmPayload)

	w2 := httptest.NewRecorder()
	req2, _ := http.NewRequest("POST", "/api/v1/shifts/"+string(rune(shiftID))+"/confirm", bytes.NewBuffer(confirmJson))
	req2.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w2, req2)

	if w2.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d, body: %s", w2.Code, w2.Body.String())
	}
}

func TestCalculateCoverage(t *testing.T) {
	payload := map[string]interface{}{
		"weekNo": "2025-W21",
	}
	jsonPayload, _ := json.Marshal(payload)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/coverage/calculate", bytes.NewBuffer(jsonPayload))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d, body: %s", w.Code, w.Body.String())
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	data := response["data"].(map[string]interface{})
	if data["weekNo"] != "2025-W21" {
		t.Error("Week number should match")
	}
}

func TestGetCoverageRisk(t *testing.T) {
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/coverage/risk/2025-W21", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d, body: %s", w.Code, w.Body.String())
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	data := response["data"].(map[string]interface{})
	if _, ok := data["riskAssets"]; !ok {
		t.Error("Response should contain riskAssets")
	}
	if _, ok := data["overloadWarnings"]; !ok {
		t.Error("Response should contain overloadWarnings")
	}
}

func TestGenerateWeeklyReport(t *testing.T) {
	payload := map[string]interface{}{
		"weekNo": "2025-W21",
	}
	jsonPayload, _ := json.Marshal(payload)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/reports/generate", bytes.NewBuffer(jsonPayload))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestCreateLeaveRecord(t *testing.T) {
	payload := map[string]interface{}{
		"employeeNo":     "EMP001",
		"leaveType":      "annual",
		"fromAt":         "2025-06-01T00:00:00Z",
		"toAt":           "2025-06-05T00:00:00Z",
		"approvalTicket": "LEAVE-TEST-001",
	}
	jsonPayload, _ := json.Marshal(payload)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/leaves", bytes.NewBuffer(jsonPayload))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestCreateImpactSubscriber(t *testing.T) {
	payload := map[string]interface{}{
		"assetFullName":    "ods_user_behavior_log",
		"subscriberTeam":   "test_team",
		"reportSlug":       "test_report",
		"businessContact":  "test@company.com",
		"notifyPreference": "email",
	}
	jsonPayload, _ := json.Marshal(payload)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/subscribers", bytes.NewBuffer(jsonPayload))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestGetAuditLogs(t *testing.T) {
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/audit", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestGetEmployeeLoads(t *testing.T) {
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/loads/week/2025-W21", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestCheckEmployeeOverload(t *testing.T) {
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/loads/check/EMP001/2025-W21", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	data := response["data"].(map[string]interface{})
	if _, ok := data["isOverloaded"]; !ok {
		t.Error("Response should contain isOverloaded field")
	}
}
