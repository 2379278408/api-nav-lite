package adminext

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"api-nav/internal/dal/model"
)

func newAdminExtTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&model.StSite{}, &model.StReview{}, &model.StRating{}, &model.StSubmission{}, &model.StTag{}, &model.StAd{}); err != nil {
		t.Fatalf("migrate sqlite: %v", err)
	}
	if err := db.Create(&model.StSite{ID: 1, Title: "Site", URL: "https://example.com", IsUsed: true}).Error; err != nil {
		t.Fatalf("seed site: %v", err)
	}
	if err := db.Create(&model.StSubmission{ID: 1, URL: "https://submission.example", Title: "Submission", Status: "pending"}).Error; err != nil {
		t.Fatalf("seed submission: %v", err)
	}
	now := time.Now()
	if err := db.Create(&model.StAd{ID: 1, Name: "Ad", Slot: "sidebar", IsUsed: true, CreatedAt: &now, UpdatedAt: &now}).Error; err != nil {
		t.Fatalf("seed ad: %v", err)
	}
	return db
}

func performAdminExtJSONRequest(router *gin.Engine, method, path string, body any) *httptest.ResponseRecorder {
	payload, _ := json.Marshal(body)
	req := httptest.NewRequest(method, path, bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	return resp
}

func TestReviewList_RejectsInvalidQuery(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := newAdminExtTestDB(t)
	router := gin.New()
	handler := NewHandler(db, nil)
	router.GET("/reviews", handler.ReviewList)

	req := httptest.NewRequest(http.MethodGet, "/reviews?page=bad", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400, body = %s", resp.Code, resp.Body.String())
	}
}

func TestRatingList_RejectsInvalidSiteID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := newAdminExtTestDB(t)
	router := gin.New()
	handler := NewHandler(db, nil)
	router.GET("/ratings", handler.RatingList)

	req := httptest.NewRequest(http.MethodGet, "/ratings?site_id=bad", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400, body = %s", resp.Code, resp.Body.String())
	}
}

func TestSubmissionUpdate_RejectsInvalidStatus(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := newAdminExtTestDB(t)
	router := gin.New()
	handler := NewHandler(db, nil)
	router.PUT("/submissions/:id", handler.SubmissionUpdate)

	resp := performAdminExtJSONRequest(router, http.MethodPut, "/submissions/1", map[string]any{"status": "archived"})
	if resp.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400, body = %s", resp.Code, resp.Body.String())
	}
}

func TestTagUpdate_RejectsMalformedJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := newAdminExtTestDB(t)
	router := gin.New()
	handler := NewHandler(db, nil)
	router.PUT("/tags/:id", handler.TagUpdate)

	req := httptest.NewRequest(http.MethodPut, "/tags/1", bytes.NewBufferString("{"))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400, body = %s", resp.Code, resp.Body.String())
	}
}

func TestAdList_RejectsInvalidQuery(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := newAdminExtTestDB(t)
	router := gin.New()
	handler := NewHandler(db, nil)
	router.GET("/ads", handler.AdList)

	req := httptest.NewRequest(http.MethodGet, "/ads?page=bad", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400, body = %s", resp.Code, resp.Body.String())
	}
}
