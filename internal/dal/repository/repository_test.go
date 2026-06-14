package repository

import (
	"fmt"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"api-nav/internal/dal/model"
	"api-nav/internal/dal/query"
)

func TestRebuildRatingUniqueIndex_PreservesLatestScore(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}

	if err := db.AutoMigrate(&model.StSite{}, &model.StRating{}); err != nil {
		t.Fatalf("migrate sqlite: %v", err)
	}
	if err := db.Migrator().DropIndex(&model.StRating{}, "idx_site_visitor"); err != nil {
		t.Fatalf("drop index: %v", err)
	}

	if err := db.Create(&model.StSite{ID: 1, Title: "Site", URL: "https://example.com", IsUsed: true}).Error; err != nil {
		t.Fatalf("seed site: %v", err)
	}

	olderCreatedAt := time.Unix(100, 0)
	olderUpdatedAt := time.Unix(100, 0)
	newerCreatedAt := time.Unix(200, 0)
	newerUpdatedAt := time.Unix(200, 0)
	peerCreatedAt := time.Unix(300, 0)
	peerUpdatedAt := time.Unix(300, 0)

	ratings := []model.StRating{
		{SiteID: 1, VisitorID: "visitor-1", Score: 5, CreatedAt: &olderCreatedAt, UpdatedAt: &olderUpdatedAt},
		{SiteID: 1, VisitorID: "visitor-1", Score: 1, CreatedAt: &newerCreatedAt, UpdatedAt: &newerUpdatedAt},
		{SiteID: 1, VisitorID: "visitor-2", Score: 4, CreatedAt: &peerCreatedAt, UpdatedAt: &peerUpdatedAt},
	}
	if err := db.Create(&ratings).Error; err != nil {
		t.Fatalf("seed ratings: %v", err)
	}

	if err := rebuildRatingUniqueIndex(db); err != nil {
		t.Fatalf("rebuild index: %v", err)
	}

	if !db.Migrator().HasIndex(&model.StRating{}, "idx_site_visitor") {
		t.Fatal("idx_site_visitor not created")
	}

	var deduped []model.StRating
	if err := db.Order("visitor_id ASC").Find(&deduped).Error; err != nil {
		t.Fatalf("query ratings: %v", err)
	}
	if len(deduped) != 2 {
		t.Fatalf("rating count = %d, want 2", len(deduped))
	}
	if deduped[0].VisitorID != "visitor-1" || deduped[0].Score != 1 {
		t.Fatalf("visitor-1 rating = %+v, want latest score 1", deduped[0])
	}

	var site model.StSite
	if err := db.First(&site, 1).Error; err != nil {
		t.Fatalf("query site: %v", err)
	}
	if site.RatingCount != 2 {
		t.Fatalf("site rating_count = %d, want 2", site.RatingCount)
	}
	if site.AvgRating != 2.5 {
		t.Fatalf("site avg_rating = %v, want 2.5", site.AvgRating)
	}
}

func TestAutoMigrateAndInitialize_PreservesExistingMenus(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	query.SetDefault(db)

	if err := db.AutoMigrate(&model.SysUser{}, &model.SysMenu{}, &model.SysUserMenu{}, &model.SysConfig{}); err != nil {
		t.Fatalf("migrate sqlite: %v", err)
	}
	customMenu := model.SysMenu{ID: 99, Pid: 0, Name: "Custom", Link: "/admin/custom", Sort: 999, IsUsed: true}
	if err := db.Create(&customMenu).Error; err != nil {
		t.Fatalf("seed custom menu: %v", err)
	}
	customRelation := model.SysUserMenu{UserID: 2, MenuID: 99}
	if err := db.Create(&customRelation).Error; err != nil {
		t.Fatalf("seed custom relation: %v", err)
	}

	if err := autoMigrateAndInitialize(db); err != nil {
		t.Fatalf("autoMigrateAndInitialize: %v", err)
	}

	var menuCount int64
	if err := db.Model(&model.SysMenu{}).Where("id = ?", customMenu.ID).Count(&menuCount).Error; err != nil {
		t.Fatalf("count custom menu: %v", err)
	}
	if menuCount != 1 {
		t.Fatalf("custom menu count = %d, want 1", menuCount)
	}

	var relationCount int64
	if err := db.Model(&model.SysUserMenu{}).Where("user_id = ? AND menu_id = ?", customRelation.UserID, customRelation.MenuID).Count(&relationCount).Error; err != nil {
		t.Fatalf("count custom relation: %v", err)
	}
	if relationCount != 1 {
		t.Fatalf("custom relation count = %d, want 1", relationCount)
	}

	var defaultMenuCount int64
	if err := db.Model(&model.SysMenu{}).Where("id = ?", DefaultSysMenuAdmin[0].ID).Count(&defaultMenuCount).Error; err != nil {
		t.Fatalf("count default menu: %v", err)
	}
	if defaultMenuCount != 1 {
		t.Fatalf("default menu count = %d, want 1", defaultMenuCount)
	}
}
