package publicapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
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

	if err := db.AutoMigrate(&model.SysConfig{}, &model.StSite{}, &model.StRating{}); err != nil {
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
