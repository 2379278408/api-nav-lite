package publicapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	v1 "api-nav/api/v1"
	"api-nav/internal/dal/model"
	"api-nav/pkg/log"
)

type Handler struct {
	db     *gorm.DB
	logger *log.Logger
}

func NewHandler(db *gorm.DB, logger *log.Logger) *Handler {
	return &Handler{db: db, logger: logger}
}

func (h *Handler) SiteList(ctx *gin.Context) {
	var req v1.PublicSiteListReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}

	if req.PageSize > 100 {
		req.PageSize = 100
	}
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 20
	}

	query := h.db.Model(&model.StSite{}).Where("is_used = ?", true).Where("deleted_at IS NULL")

	if req.CategoryID > 0 {
		query = query.Where("category_id = ?", req.CategoryID)
	}
	if req.Search != "" {
		like := "%" + req.Search + "%"
		query = query.Where("title LIKE ? OR description LIKE ?", like, like)
	}
	if req.TagID > 0 {
		query = query.Where("id IN (SELECT site_id FROM st_site_tag WHERE tag_id = ?)", req.TagID)
	}
	if req.ModelID > 0 {
		query = applySupportedModelFilter(query, req.ModelID)
	}

	var total int64
	query.Count(&total)

	orderClause := "sort ASC"
	switch req.SortBy {
	case "rating":
		orderClause = "avg_rating " + safeSortOrder(req.SortOrder)
	case "reviews":
		orderClause = "review_count " + safeSortOrder(req.SortOrder)
	case "newest":
		orderClause = "created_at " + safeSortOrder(req.SortOrder)
	}

	var sites []model.StSite
	query.Order(orderClause).
		Offset((req.Page - 1) * req.PageSize).
		Limit(req.PageSize).
		Find(&sites)

	categoryMap := h.getCategoryMap()
	list := make([]v1.PublicSiteItem, 0, len(sites))
	for _, s := range sites {
		tags := h.getSiteTags(s.ID)
		list = append(list, v1.PublicSiteItem{
			ID:            s.ID,
			Title:         s.Title,
			Icon:          s.Icon,
			URL:           s.URL,
			Description:   s.Description,
			CategoryID:    s.CategoryID,
			CategoryName:  categoryMap[s.CategoryID],
			AvgRating:     math.Round(s.AvgRating*10) / 10,
			RatingCount:   s.RatingCount,
			ReviewCount:   s.ReviewCount,
			IsFeatured:    s.IsFeatured,
			IsRecommended: s.IsRecommended,
			Tags:          tags,
		})
	}

	v1.HandleSuccess(ctx, v1.PublicSiteListResp{
		List: list,
		Pagination: v1.SiteLisPagination{
			Total:        total,
			CurrentPage:  req.Page,
			PerPageCount: req.PageSize,
		},
	})
}

func (h *Handler) SiteDetail(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}

	site, err := h.findPublicSite(id)
	if err != nil {
		v1.HandleError(ctx, http.StatusNotFound, v1.ErrNotFound, nil)
		return
	}

	h.db.Model(site).UpdateColumn("view_count", gorm.Expr("view_count + 1"))

	categoryMap := h.getCategoryMap()

	var screenshots []string
	if site.Screenshots != "" {
		json.Unmarshal([]byte(site.Screenshots), &screenshots)
	}

	var models []v1.SiteModelInfo
	if site.SupportedModels != "" {
		var modelIDs []int
		json.Unmarshal([]byte(site.SupportedModels), &modelIDs)
		if len(modelIDs) > 0 {
			var dbModels []model.StModel
			h.db.Where("id IN ?", modelIDs).Find(&dbModels)
			for _, m := range dbModels {
				models = append(models, v1.SiteModelInfo{
					ID: m.ID, Name: m.Name, Provider: m.Provider,
				})
			}
		}
	}

	var pricing *v1.SitePricingInfo
	if site.PricingInfo != "" {
		pricing = &v1.SitePricingInfo{}
		json.Unmarshal([]byte(site.PricingInfo), pricing)
	}

	var health *v1.SiteHealthInfo
	if site.HealthStatus != "" {
		health = &v1.SiteHealthInfo{}
		json.Unmarshal([]byte(site.HealthStatus), health)
	}

	var tags []v1.SiteTagInfo
	var siteTags []model.StSiteTag
	h.db.Where("site_id = ?", site.ID).Find(&siteTags)
	if len(siteTags) > 0 {
		tagIDs := make([]int, len(siteTags))
		for i, st := range siteTags {
			tagIDs[i] = st.TagID
		}
		var dbTags []model.StTag
		h.db.Where("id IN ?", tagIDs).Find(&dbTags)
		for _, t := range dbTags {
			tags = append(tags, v1.SiteTagInfo{ID: t.ID, Name: t.Name, Color: t.Color})
		}
	}

	var payments []v1.SitePaymentInfo
	var sitePayments []model.StSitePayment
	h.db.Where("site_id = ?", site.ID).Find(&sitePayments)
	if len(sitePayments) > 0 {
		pmIDs := make([]int, len(sitePayments))
		for i, sp := range sitePayments {
			pmIDs[i] = sp.PaymentMethodID
		}
		var dbPMs []model.StPaymentMethod
		h.db.Where("id IN ?", pmIDs).Find(&dbPMs)
		for _, p := range dbPMs {
			payments = append(payments, v1.SitePaymentInfo{ID: p.ID, Name: p.Name, Icon: p.Icon})
		}
	}

	createdAt := ""
	if site.CreatedAt != nil {
		createdAt = site.CreatedAt.Format(time.DateTime)
	}

	v1.HandleSuccess(ctx, v1.SiteDetailResp{
		ID:              site.ID,
		Title:           site.Title,
		Icon:            site.Icon,
		URL:             site.URL,
		Description:     site.Description,
		Content:         site.Content,
		Screenshots:     screenshots,
		CategoryID:      site.CategoryID,
		CategoryName:    categoryMap[site.CategoryID],
		SupportedModels: models,
		PricingInfo:     pricing,
		HealthStatus:    health,
		Tags:            tags,
		PaymentMethods:  payments,
		AvgRating:       math.Round(site.AvgRating*10) / 10,
		RatingCount:     site.RatingCount,
		ReviewCount:     site.ReviewCount,
		ViewCount:       site.ViewCount + 1,
		IsFeatured:      site.IsFeatured,
		IsRecommended:   site.IsRecommended,
		CreatedAt:       createdAt,
	})
}

func (h *Handler) SubmitRating(ctx *gin.Context) {
	siteID, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	if _, err := h.findPublicSite(siteID); err != nil {
		h.logPublicWrite(ctx, "submit_rating", "site_not_found", zap.Int("site_id", siteID))
		v1.HandleError(ctx, http.StatusNotFound, v1.ErrNotFound, nil)
		return
	}

	var config model.SysConfig
	h.db.First(&config)

	if !config.AllowAnonymousRating {
		h.logPublicWrite(ctx, "submit_rating", "rejected_ratings_disabled", zap.Int("site_id", siteID))
		v1.HandleError(ctx, http.StatusUnauthorized, v1.ErrUnauthorized, nil)
		return
	}

	var req v1.SubmitRatingReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		h.logPublicWrite(ctx, "submit_rating", "bad_request", zap.Int("site_id", siteID))
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}

	if req.Score < 1 || req.Score > 5 {
		h.logPublicWrite(ctx, "submit_rating", "rejected_score_out_of_range", zap.Int("site_id", siteID))
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}

	// Use visitor IP as identifier for anonymous rating dedup
	visitorID := strings.TrimSpace(ctx.ClientIP())
	if visitorID == "" {
		h.logPublicWrite(ctx, "submit_rating", "rejected_missing_client_ip", zap.Int("site_id", siteID))
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}

	now := time.Now()
	if err := h.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "site_id"}, {Name: "visitor_id"}},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"score":      req.Score,
			"updated_at": &now,
		}),
	}).Create(&model.StRating{SiteID: siteID, UserID: 0, VisitorID: visitorID, Score: req.Score, CreatedAt: &now, UpdatedAt: &now}).Error; err != nil {
		v1.HandleError(ctx, http.StatusInternalServerError, v1.ErrInternalServer, nil)
		return
	}

	var avgRating float64
	var ratingCount int64
	if err := h.db.Model(&model.StRating{}).Where("site_id = ?", siteID).Count(&ratingCount).Error; err != nil {
		v1.HandleError(ctx, http.StatusInternalServerError, v1.ErrInternalServer, nil)
		return
	}
	if err := h.db.Model(&model.StRating{}).Where("site_id = ?", siteID).Select("COALESCE(AVG(score), 0)").Scan(&avgRating).Error; err != nil {
		v1.HandleError(ctx, http.StatusInternalServerError, v1.ErrInternalServer, nil)
		return
	}

	if err := h.db.Model(&model.StSite{}).Where("id = ?", siteID).Updates(map[string]interface{}{
		"avg_rating":   avgRating,
		"rating_count": ratingCount,
	}).Error; err != nil {
		v1.HandleError(ctx, http.StatusInternalServerError, v1.ErrInternalServer, nil)
		return
	}

	v1.HandleSuccess(ctx, v1.SubmitRatingResp{
		AvgRating:   math.Round(avgRating*10) / 10,
		RatingCount: int(ratingCount),
	})
	h.logPublicWrite(ctx, "submit_rating", "updated", zap.Int("site_id", siteID), zap.Int("score", req.Score))
}

func (h *Handler) SubmitReview(ctx *gin.Context) {
	siteID, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	if _, err := h.findPublicSite(siteID); err != nil {
		v1.HandleError(ctx, http.StatusNotFound, v1.ErrNotFound, nil)
		return
	}

	var config model.SysConfig
	h.db.First(&config)

	if !config.AllowAnonymousReview {
		h.logPublicWrite(ctx, "submit_review", "rejected_reviews_disabled")
		v1.HandleError(ctx, http.StatusUnauthorized, v1.ErrUnauthorized, nil)
		return
	}

	var req v1.SubmitReviewReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		h.logPublicWrite(ctx, "submit_review", "bad_request")
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	req.Nickname = strings.TrimSpace(req.Nickname)
	req.Content = strings.TrimSpace(req.Content)
	if utf8.RuneCountInString(req.Content) < 10 {
		h.logPublicWrite(ctx, "submit_review", "rejected_content_too_short", zap.Int("site_id", siteID))
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	if h.hasRecentDuplicateReview(siteID, req.Nickname, req.Content, 10*time.Minute) {
		h.logPublicWrite(ctx, "submit_review", "rejected_duplicate", zap.Int("site_id", siteID))
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}

	now := time.Now()
	review := model.StReview{
		SiteID:    siteID,
		UserID:    0,
		Nickname:  req.Nickname,
		Content:   req.Content,
		Status:    "pending",
		CreatedAt: &now,
		UpdatedAt: &now,
	}

	if err := h.db.Create(&review).Error; err != nil {
		v1.HandleError(ctx, http.StatusInternalServerError, v1.ErrInternalServer, nil)
		return
	}
	h.logPublicWrite(ctx, "submit_review", "created", zap.Int("site_id", siteID), zap.Int("review_id", review.ID))

	v1.HandleSuccess(ctx, v1.SubmitReviewResp{
		ID:      review.ID,
		Status:  "pending",
		Message: "Review submitted. It will be visible after approval.",
	})
}

func (h *Handler) ReviewList(ctx *gin.Context) {
	siteID, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	if _, err := h.findPublicSite(siteID); err != nil {
		h.logPublicWrite(ctx, "list_reviews", "site_not_found", zap.Int("site_id", siteID))
		v1.HandleError(ctx, http.StatusNotFound, v1.ErrNotFound, nil)
		return
	}

	var req v1.ReviewListReq
	ctx.ShouldBindQuery(&req)
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 10
	}
	if req.PageSize > 50 {
		req.PageSize = 50
	}

	query := h.db.Model(&model.StReview{}).Where("site_id = ? AND status = ?", siteID, "approved")

	var total int64
	query.Count(&total)

	var reviews []model.StReview
	query.Order("created_at DESC").
		Offset((req.Page - 1) * req.PageSize).
		Limit(req.PageSize).
		Find(&reviews)

	list := make([]v1.ReviewItem, 0, len(reviews))
	for _, r := range reviews {
		createdAt := ""
		if r.CreatedAt != nil {
			createdAt = r.CreatedAt.Format(time.DateTime)
		}
		nickname := r.Nickname
		if nickname == "" {
			nickname = "Anonymous"
		}
		list = append(list, v1.ReviewItem{
			ID:        r.ID,
			Nickname:  nickname,
			Content:   r.Content,
			CreatedAt: createdAt,
		})
	}

	v1.HandleSuccess(ctx, v1.ReviewListResp{
		List: list,
		Pagination: v1.SiteLisPagination{
			Total:        total,
			CurrentPage:  req.Page,
			PerPageCount: req.PageSize,
		},
	})
}

func (h *Handler) ModelList(ctx *gin.Context) {
	var models []model.StModel
	h.db.Where("is_used = ?", true).Order("sort ASC").Find(&models)

	list := make([]v1.ModelItem, 0, len(models))
	for _, m := range models {
		list = append(list, v1.ModelItem{
			ID: m.ID, Name: m.Name, Provider: m.Provider, Icon: m.Icon,
		})
	}
	v1.HandleSuccess(ctx, v1.ModelListResp{List: list})
}

func (h *Handler) TagList(ctx *gin.Context) {
	var tags []model.StTag
	h.db.Where("is_used = ?", true).Order("sort ASC").Find(&tags)

	list := make([]v1.SiteTagInfo, 0, len(tags))
	for _, t := range tags {
		list = append(list, v1.SiteTagInfo{ID: t.ID, Name: t.Name, Color: t.Color})
	}
	v1.HandleSuccess(ctx, map[string]interface{}{"list": list})
}

func (h *Handler) SubmitSite(ctx *gin.Context) {
	var config model.SysConfig
	h.db.First(&config)
	if !config.AllowSubmission {
		h.logPublicWrite(ctx, "submit_site", "rejected_submissions_disabled")
		v1.HandleError(ctx, http.StatusForbidden, v1.ErrBadRequest, nil)
		return
	}

	var req struct {
		URL         string `json:"url" binding:"required,max=2048"`
		Title       string `json:"title" binding:"max=255"`
		Description string `json:"description" binding:"max=4000"`
		CategoryID  int    `json:"category_id"`
		Contact     string `json:"contact" binding:"max=255"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		h.logPublicWrite(ctx, "submit_site", "bad_request")
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	req.URL = strings.TrimSpace(req.URL)
	req.Title = strings.TrimSpace(req.Title)
	req.Description = strings.TrimSpace(req.Description)
	req.Contact = strings.TrimSpace(req.Contact)
	normalizedURL, err := normalizePublicURL(req.URL)
	if err != nil {
		h.logPublicWrite(ctx, "submit_site", "rejected_invalid_url")
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	req.URL = normalizedURL
	if h.hasRecentDuplicateSubmission(req.URL, 24*time.Hour) {
		h.logPublicWrite(ctx, "submit_site", "rejected_duplicate", zap.String("url", req.URL))
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}

	now := time.Now()
	sub := model.StSubmission{
		UserID:      0,
		URL:         req.URL,
		Title:       req.Title,
		Description: req.Description,
		CategoryID:  req.CategoryID,
		Contact:     req.Contact,
		Status:      "pending",
		CreatedAt:   &now,
		UpdatedAt:   &now,
	}

	if err := h.db.Create(&sub).Error; err != nil {
		v1.HandleError(ctx, http.StatusInternalServerError, v1.ErrInternalServer, nil)
		return
	}
	h.logPublicWrite(ctx, "submit_site", "created", zap.Int("submission_id", sub.ID), zap.String("url", req.URL))

	v1.HandleSuccess(ctx, map[string]interface{}{"id": sub.ID, "status": "pending"})
}

func (h *Handler) GetSiteConfig(ctx *gin.Context) {
	var config model.SysConfig
	h.db.First(&config)
	v1.HandleSuccess(ctx, map[string]interface{}{
		"site_lang":              config.SiteLang,
		"allow_anonymous_rating": config.AllowAnonymousRating,
		"allow_anonymous_review": config.AllowAnonymousReview,
		"allow_submission":       config.AllowSubmission,
		"site_copyright":         config.SiteCopyright,
	})
}

// helpers

func (h *Handler) getCategoryMap() map[int]string {
	var cats []model.StCategory
	h.db.Find(&cats)
	m := make(map[int]string)
	for _, c := range cats {
		m[c.ID] = c.Title
	}
	return m
}

func (h *Handler) getSiteTags(siteID int) []string {
	var siteTags []model.StSiteTag
	h.db.Where("site_id = ?", siteID).Find(&siteTags)
	if len(siteTags) == 0 {
		return []string{}
	}
	tagIDs := make([]int, len(siteTags))
	for i, st := range siteTags {
		tagIDs[i] = st.TagID
	}
	var tags []model.StTag
	h.db.Where("id IN ?", tagIDs).Find(&tags)
	names := make([]string, len(tags))
	for i, t := range tags {
		names[i] = t.Name
	}
	return names
}

func (h *Handler) AdList(ctx *gin.Context) {
	slot := ctx.Query("slot")
	if slot == "" {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}

	now := time.Now()
	var ads []model.StAd
	h.db.Model(&model.StAd{}).
		Where("slot = ? AND is_used = ? AND deleted_at IS NULL", slot, true).
		Where("(start_at IS NULL OR start_at <= ?) AND (end_at IS NULL OR end_at >= ?)", now, now).
		Order("sort ASC, id DESC").
		Find(&ads)

	type adResp struct {
		ID          int    `json:"id"`
		Name        string `json:"name"`
		ContentType string `json:"content_type"`
		Content     string `json:"content"`
		ImageURL    string `json:"image_url"`
		LinkURL     string `json:"link_url"`
	}

	list := make([]adResp, 0, len(ads))
	for _, a := range ads {
		list = append(list, adResp{
			ID:          a.ID,
			Name:        a.Name,
			ContentType: a.ContentType,
			Content:     a.Content,
			ImageURL:    a.ImageURL,
			LinkURL:     a.LinkURL,
		})
	}

	v1.HandleSuccess(ctx, map[string]interface{}{"list": list})
}

func safeSortOrder(order string) string {
	if order == "desc" || order == "DESC" {
		return "DESC"
	}
	return "ASC"
}

func applySupportedModelFilter(query *gorm.DB, modelID int) *gorm.DB {
	if query == nil || modelID <= 0 {
		return query
	}
	modelToken := strconv.Itoa(modelID)
	exact := fmt.Sprintf("[%s]", modelToken)
	prefix := fmt.Sprintf("[%s,%%", modelToken)
	middle := fmt.Sprintf("%%,%s,%%", modelToken)
	suffix := fmt.Sprintf("%%,%s]", modelToken)
	return query.Where(
		"supported_models = ? OR supported_models LIKE ? OR supported_models LIKE ? OR supported_models LIKE ?",
		exact,
		prefix,
		middle,
		suffix,
	)
}

func (h *Handler) findPublicSite(id int) (*model.StSite, error) {
	var site model.StSite
	if err := h.db.Where("id = ? AND is_used = ? AND deleted_at IS NULL", id, true).First(&site).Error; err != nil {
		return nil, err
	}
	return &site, nil
}

func normalizePublicURL(raw string) (string, error) {
	parsed, err := url.ParseRequestURI(raw)
	if err != nil {
		return "", err
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", errors.New("unsupported scheme")
	}
	if strings.TrimSpace(parsed.Host) == "" {
		return "", errors.New("missing host")
	}
	parsed.Scheme = strings.ToLower(parsed.Scheme)
	parsed.Host = strings.ToLower(parsed.Host)
	parsed.Fragment = ""
	return parsed.String(), nil
}

func (h *Handler) hasRecentDuplicateReview(siteID int, nickname, content string, window time.Duration) bool {
	var existing model.StReview
	err := h.db.Where("site_id = ? AND nickname = ? AND content = ? AND deleted_at IS NULL AND created_at >= ?", siteID, nickname, content, time.Now().Add(-window)).First(&existing).Error
	return err == nil
}

func (h *Handler) hasRecentDuplicateSubmission(rawURL string, window time.Duration) bool {
	var existing model.StSubmission
	err := h.db.Where("url = ? AND deleted_at IS NULL AND created_at >= ? AND status IN ?", rawURL, time.Now().Add(-window), []string{"pending", "approved"}).First(&existing).Error
	return err == nil
}

func (h *Handler) logPublicWrite(ctx *gin.Context, action, outcome string, fields ...zap.Field) {
	if h == nil || h.logger == nil || ctx == nil || ctx.Request == nil {
		return
	}
	baseFields := []zap.Field{
		zap.String("action", action),
		zap.String("outcome", outcome),
		zap.String("client_ip", ctx.ClientIP()),
		zap.String("path", ctx.FullPath()),
	}
	baseFields = append(baseFields, fields...)
	h.logger.Info("public write audit", baseFields...)
}
