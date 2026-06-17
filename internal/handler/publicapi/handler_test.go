package publicapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	v1 "api-nav/api/v1"
	"api-nav/internal/dal/model"
)

func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}

	if err := db.AutoMigrate(&model.SysConfig{}, &model.StCategory{}, &model.StSite{}, &model.StSiteTag{}, &model.StRating{}, &model.StReview{}, &model.StSubmission{}); err != nil {
		t.Fatalf("migrate sqlite: %v", err)
	}

	if err := db.Create(&model.SysConfig{ID: 1, AllowAnonymousRating: true}).Error; err != nil {
		t.Fatalf("seed config: %v", err)
	}
	if err := db.Create(&model.StSite{ID: 1, Title: "Site", URL: "https://example.com", IsUsed: true}).Error; err != nil {
		t.Fatalf("seed site: %v", err)
	}

	return db
}

func performJSONRequest(router *gin.Engine, method, path string, body any, remoteAddr string) *httptest.ResponseRecorder {
	payload, _ := json.Marshal(body)
	req := httptest.NewRequest(method, path, bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = remoteAddr
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func TestSubmitRating_UpsertsByVisitor(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := newTestDB(t)
	router := gin.New()
	handler := NewHandler(db, nil)
	router.POST("/api/public/site/:id/rating", handler.SubmitRating)

	first := performJSONRequest(router, http.MethodPost, "/api/public/site/1/rating", v1.SubmitRatingReq{Score: 5}, "1.1.1.1:1234")
	if first.Code != http.StatusOK {
		t.Fatalf("first rating status = %d, body = %s", first.Code, first.Body.String())
	}

	second := performJSONRequest(router, http.MethodPost, "/api/public/site/1/rating", v1.SubmitRatingReq{Score: 3}, "1.1.1.1:1234")
	if second.Code != http.StatusOK {
		t.Fatalf("second rating status = %d, body = %s", second.Code, second.Body.String())
	}

	var ratings []model.StRating
	if err := db.Find(&ratings).Error; err != nil {
		t.Fatalf("query ratings: %v", err)
	}
	if len(ratings) != 1 {
		t.Fatalf("rating count = %d, want 1", len(ratings))
	}
	if ratings[0].Score != 3 {
		t.Fatalf("rating score = %d, want 3", ratings[0].Score)
	}

	var site model.StSite
	if err := db.First(&site, 1).Error; err != nil {
		t.Fatalf("query site: %v", err)
	}
	if site.RatingCount != 1 {
		t.Fatalf("site rating_count = %d, want 1", site.RatingCount)
	}
	if site.AvgRating != 3 {
		t.Fatalf("site avg_rating = %v, want 3", site.AvgRating)
	}

	var resp v1.SubmitRatingResp
	if err := json.Unmarshal(second.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.RatingCount != 1 || resp.AvgRating != 3 {
		t.Fatalf("response = %+v, want avg=3 count=1", resp)
	}
}

func TestSubmitRating_RejectsOutOfRangeScore(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := newTestDB(t)
	router := gin.New()
	handler := NewHandler(db, nil)
	router.POST("/api/public/site/:id/rating", handler.SubmitRating)

	resp := performJSONRequest(router, http.MethodPost, "/api/public/site/1/rating", v1.SubmitRatingReq{Score: 6}, "1.1.1.1:1234")
	if resp.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400, body = %s", resp.Code, resp.Body.String())
	}

	var count int64
	if err := db.Model(&model.StRating{}).Count(&count).Error; err != nil {
		t.Fatalf("count ratings: %v", err)
	}
	if count != 0 {
		t.Fatalf("rating rows = %d, want 0", count)
	}
}

func TestSiteList_FiltersSupportedModelsByExactID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := newTestDB(t)
	if err := db.Model(&model.StSite{}).Where("id = ?", 1).Update("supported_models", "[1,12]").Error; err != nil {
		t.Fatalf("update primary site models: %v", err)
	}
	if err := db.Create(&model.StSite{ID: 2, Title: "Other", URL: "https://other.example", IsUsed: true, SupportedModels: "[10,21]"}).Error; err != nil {
		t.Fatalf("seed secondary site: %v", err)
	}

	router := gin.New()
	handler := NewHandler(db, nil)
	router.GET("/api/public/sites", handler.SiteList)

	req := httptest.NewRequest(http.MethodGet, "/api/public/sites?model_id=1", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body = %s", resp.Code, resp.Body.String())
	}
	body := resp.Body.String()
	if !strings.Contains(body, "\"id\":1") {
		t.Fatalf("response missing expected site: %s", body)
	}
	if strings.Contains(body, "\"id\":2") {
		t.Fatalf("response included mismatched site: %s", body)
	}
}

func TestSiteDetail_HidesDisabledSite(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := newTestDB(t)
	if err := db.Create(&model.StSite{ID: 2, Title: "Hidden", URL: "https://hidden.example", IsUsed: false}).Error; err != nil {
		t.Fatalf("seed hidden site: %v", err)
	}

	router := gin.New()
	handler := NewHandler(db, nil)
	router.GET("/api/public/sites/:id", handler.SiteDetail)

	req := httptest.NewRequest(http.MethodGet, "/api/public/sites/2", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404, body = %s", resp.Code, resp.Body.String())
	}
}

func TestSubmitReview_RejectsDisabledSite(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := newTestDB(t)
	if err := db.Model(&model.SysConfig{}).Where("id = ?", 1).Update("allow_anonymous_review", true).Error; err != nil {
		t.Fatalf("enable review: %v", err)
	}
	if err := db.Create(&model.StSite{ID: 3, Title: "Hidden", URL: "https://hidden.example", IsUsed: false}).Error; err != nil {
		t.Fatalf("seed hidden site: %v", err)
	}

	router := gin.New()
	handler := NewHandler(db, nil)
	router.POST("/api/public/sites/:id/review", handler.SubmitReview)

	resp := performJSONRequest(router, http.MethodPost, "/api/public/sites/3/review", v1.SubmitReviewReq{
		Nickname: "tester",
		Content:  "this review should be rejected",
	}, "1.1.1.1:1234")
	if resp.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404, body = %s", resp.Code, resp.Body.String())
	}

	var count int64
	if err := db.Model(&model.StReview{}).Count(&count).Error; err != nil {
		t.Fatalf("count reviews: %v", err)
	}
	if count != 0 {
		t.Fatalf("review rows = %d, want 0", count)
	}
}

func TestReviewList_HidesDisabledSite(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := newTestDB(t)
	if err := db.Create(&model.StSite{ID: 4, Title: "Hidden", URL: "https://hidden.example", IsUsed: false}).Error; err != nil {
		t.Fatalf("seed hidden site: %v", err)
	}
	if err := db.Create(&model.StReview{SiteID: 4, Nickname: "tester", Content: "approved review", Status: "approved"}).Error; err != nil {
		t.Fatalf("seed review: %v", err)
	}

	router := gin.New()
	handler := NewHandler(db, nil)
	router.GET("/api/public/sites/:id/reviews", handler.ReviewList)

	req := httptest.NewRequest(http.MethodGet, "/api/public/sites/4/reviews", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404, body = %s", resp.Code, resp.Body.String())
	}
}

func TestSubmitReview_RejectsWhitespaceOnlyContent(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := newTestDB(t)
	if err := db.Model(&model.SysConfig{}).Where("id = ?", 1).Update("allow_anonymous_review", true).Error; err != nil {
		t.Fatalf("enable review: %v", err)
	}

	router := gin.New()
	handler := NewHandler(db, nil)
	router.POST("/api/public/sites/:id/review", handler.SubmitReview)

	resp := performJSONRequest(router, http.MethodPost, "/api/public/sites/1/review", v1.SubmitReviewReq{
		Nickname: "tester",
		Content:  "          ",
	}, "1.1.1.1:1234")
	if resp.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400, body = %s", resp.Code, resp.Body.String())
	}

	var count int64
	if err := db.Model(&model.StReview{}).Count(&count).Error; err != nil {
		t.Fatalf("count reviews: %v", err)
	}
	if count != 0 {
		t.Fatalf("review rows = %d, want 0", count)
	}
}

func TestSubmitReview_RejectsWhenReviewsDisabled(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := newTestDB(t)
	router := gin.New()
	handler := NewHandler(db, nil)
	router.POST("/api/public/sites/:id/review", handler.SubmitReview)

	resp := performJSONRequest(router, http.MethodPost, "/api/public/sites/1/review", v1.SubmitReviewReq{
		Nickname: "tester",
		Content:  "this review should be forbidden",
	}, "1.1.1.1:1234")
	if resp.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403, body = %s", resp.Code, resp.Body.String())
	}
}

func TestSubmitReview_RejectsRecentDuplicate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := newTestDB(t)
	if err := db.Model(&model.SysConfig{}).Where("id = ?", 1).Update("allow_anonymous_review", true).Error; err != nil {
		t.Fatalf("enable review: %v", err)
	}
	if err := db.Create(&model.StReview{SiteID: 1, Nickname: "tester", Content: "duplicate review content", Status: "pending"}).Error; err != nil {
		t.Fatalf("seed review: %v", err)
	}

	router := gin.New()
	handler := NewHandler(db, nil)
	router.POST("/api/public/sites/:id/review", handler.SubmitReview)

	resp := performJSONRequest(router, http.MethodPost, "/api/public/sites/1/review", v1.SubmitReviewReq{
		Nickname: "tester",
		Content:  "duplicate review content",
	}, "1.1.1.1:1234")
	if resp.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400, body = %s", resp.Code, resp.Body.String())
	}
}

func TestSubmitSite_RejectsRecentDuplicateNormalizedURL(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := newTestDB(t)
	if err := db.Model(&model.SysConfig{}).Where("id = ?", 1).Update("allow_submission", true).Error; err != nil {
		t.Fatalf("enable submission: %v", err)
	}
	if err := db.Create(&model.StSubmission{URL: "https://example.com/path", Title: "existing", Status: "pending"}).Error; err != nil {
		t.Fatalf("seed submission: %v", err)
	}

	router := gin.New()
	handler := NewHandler(db, nil)
	router.POST("/api/public/submissions", handler.SubmitSite)

	resp := performJSONRequest(router, http.MethodPost, "/api/public/submissions", map[string]any{
		"url":         "HTTPS://EXAMPLE.COM/path",
		"title":       "new",
		"description": "new submission",
	}, "1.1.1.1:1234")
	if resp.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400, body = %s", resp.Code, resp.Body.String())
	}
}

func TestSubmitSite_RejectsWhenSubmissionDisabled(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := newTestDB(t)
	if err := db.Model(&model.SysConfig{}).Where("id = ?", 1).Update("allow_submission", false).Error; err != nil {
		t.Fatalf("disable submission: %v", err)
	}
	router := gin.New()
	handler := NewHandler(db, nil)
	router.POST("/api/public/submissions", handler.SubmitSite)

	resp := performJSONRequest(router, http.MethodPost, "/api/public/submissions", map[string]any{
		"url":         "https://disabled.example.com",
		"title":       "new",
		"description": "submission disabled",
	}, "1.1.1.1:1234")
	if resp.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403, body = %s", resp.Code, resp.Body.String())
	}
}
