/**
 * @Author: chentong
 * @Date: 2025/02/09 11:03
 */

package site

import (
	"flag"
	"fmt"
	"net/http/httptest"
	"os"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/duke-git/lancet/v2/pointer"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"gorm.io/driver/mysql"
	"gorm.io/gen"
	"gorm.io/gorm"

	v1 "api-nav/api/v1"
	"api-nav/internal/dal/model"
	"api-nav/internal/dal/query"
	"api-nav/internal/dal/repository"
	s "api-nav/internal/service"
	"api-nav/pkg/config"
	"api-nav/pkg/jwt"
	"api-nav/pkg/log"
)

var (
	logger *log.Logger
	j      *jwt.JWT
)

func setupRepository(t *testing.T) (*repository.Repository, sqlmock.Sqlmock) {
	mockDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}

	db, err := gorm.Open(mysql.New(mysql.Config{
		Conn:                      mockDB,
		SkipInitializeWithVersion: true,
	}), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open gorm connection: %v", err)
	}

	query.SetDefault(db)

	return repository.NewRepository(logger, db), mock
}

func setupSQLiteRepository(t *testing.T) (*repository.Repository, *gorm.DB) {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open sqlite connection: %v", err)
	}
	query.SetDefault(db)

	if err := db.AutoMigrate(&model.StSite{}, &model.StSiteTag{}, &model.StSitePayment{}); err != nil {
		t.Fatalf("failed to migrate sqlite schema: %v", err)
	}

	return repository.NewRepository(logger, db), db
}

func TestMain(m *testing.M) {
	err := os.Setenv("APP_CONF", "../../../config/local.yml")
	if err != nil {
		panic(err)
	}

	envConf := flag.String("conf", "config/local.yml", "config path, eg: -conf ./config/local.yml")
	flag.Parse()
	conf := config.NewConfig(*envConf)

	logger = log.NewLog(conf)
	j = jwt.NewJwt(conf)

	code := m.Run()
	os.Exit(code)
}

func TestSiteService_Delete(t *testing.T) {
	req := &v1.SiteDeleteReq{
		ID: 1,
	}

	ctx := &gin.Context{Request: httptest.NewRequest("PUT", "/site/1", nil)}

	repo, _ := setupRepository(t)
	srv := s.NewService(logger, j, repo)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	siteDao := repository.NewMockIStSiteDao(ctrl)
	categoryDao := repository.NewMockIStCategoryDao(ctrl)

	siteFunc := repository.NewMockiCustomGenStSiteFunc(ctrl)
	siteDao.EXPECT().WithContext(gomock.Any()).Return(siteFunc)
	siteDao.EXPECT().WhereByID(gomock.Any()).Return(func(dao gen.Dao) gen.Dao {
		return dao.Where(query.SysUser.ID.Eq(req.ID))
	})
	siteFunc.EXPECT().Delete(gomock.Any()).Return(nil)

	siteService := NewService(srv, siteDao, categoryDao)
	resp, err := siteService.Delete(ctx, req)

	// 断言
	assert.NoError(t, err)
	assert.Equal(t, &v1.SiteDeleteResp{ID: req.ID}, resp)
}

func TestSiteService_BatchCreate(t *testing.T) {
	req := &v1.SiteCreateReq{
		CategoryID: 1,
		Url:        "www.123.com",
		IsUsed:     true,
		FailSwitch: true,
	}

	ctx := &gin.Context{Request: httptest.NewRequest("PUT", "/site/1", nil)}

	repo, _ := setupRepository(t)
	srv := s.NewService(logger, j, repo)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	siteDao := repository.NewMockIStSiteDao(ctrl)
	categoryDao := repository.NewMockIStCategoryDao(ctrl)

	siteFunc := repository.NewMockiCustomGenStSiteFunc(ctrl)
	siteDao.EXPECT().WithContext(gomock.Any()).Return(siteFunc)
	siteFunc.EXPECT().Create(gomock.Any()).Return(nil, nil)

	siteService := NewService(srv, siteDao, categoryDao)
	resp, err := siteService.BatchCreate(ctx, req)

	// 断言
	assert.NoError(t, err)
	assert.Equal(t, &v1.SiteCreateResp{
		SuccessCount: 1,
		FailCount:    0,
		FailURLs:     nil,
	}, resp)
}

func TestSiteService_Export(t *testing.T) {
	req := &v1.SiteExportReq{
		Search:     "api-nav",
		CategoryID: 1,
	}
	ctx := &gin.Context{Request: httptest.NewRequest("PUT", "/site/1", nil)}

	repo, _ := setupRepository(t)
	srv := s.NewService(logger, j, repo)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	siteDao := repository.NewMockIStSiteDao(ctrl)
	categoryDao := repository.NewMockIStCategoryDao(ctrl)

	siteFunc := repository.NewMockiCustomGenStSiteFunc(ctrl)
	siteDao.EXPECT().WithContext(gomock.Any()).Return(siteFunc)
	siteDao.EXPECT().WhereByCategoryID(gomock.Any()).Return(func(dao gen.Dao) gen.Dao {
		return dao
	})
	siteDao.EXPECT().LikeInByTitleOrDescOrURL(gomock.Any()).Return(func(dao gen.Dao) gen.Dao {
		return dao
	})

	var siteCategories []repository.SiteCategory
	siteFunc.EXPECT().FindSiteCategoryWithPage(gomock.Any(), gomock.Any(), &siteCategories, gomock.Any(), gomock.Any()).Return(int64(1), nil)

	siteService := NewService(srv, siteDao, categoryDao)
	_, err := siteService.Export(ctx, req)
	assert.NoError(t, err)
}

func TestSiteService_List(t *testing.T) {
	req := &v1.SiteListReq{
		Page:       1,
		PageSize:   1,
		Search:     "api-nav",
		CategoryID: 1,
	}
	ctx := &gin.Context{}

	repo, _ := setupRepository(t)
	srv := s.NewService(logger, j, repo)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	siteDao := repository.NewMockIStSiteDao(ctrl)
	categoryDao := repository.NewMockIStCategoryDao(ctrl)

	siteFunc := repository.NewMockiCustomGenStSiteFunc(ctrl)
	siteDao.EXPECT().WithContext(gomock.Any()).Return(siteFunc)
	siteDao.EXPECT().WhereByCategoryID(gomock.Any()).Return(func(dao gen.Dao) gen.Dao {
		return dao
	})
	siteDao.EXPECT().LikeInByTitleOrDescOrURL(gomock.Any()).Return(func(dao gen.Dao) gen.Dao {
		return dao
	})
	var siteCategories []repository.SiteCategory
	siteFunc.EXPECT().FindSiteCategoryWithPage(gomock.Any(), gomock.Any(), &siteCategories, gomock.Any(), gomock.Any()).Return(int64(1), nil)

	siteService := NewService(srv, siteDao, categoryDao)
	_, err := siteService.List(ctx, req)
	assert.NoError(t, err)
}

func TestSiteService_Sync(t *testing.T) {
	req := &v1.SiteSyncReq{
		ID: 1,
	}
	site := &model.StSite{
		ID:          1,
		CategoryID:  1,
		Title:       "site",
		Icon:        "https://www.baidu.com",
		Description: "site",
		URL:         "https://www.baidu.com",
		IsUsed:      false,
		CreatedAt:   nil,
		UpdatedAt:   nil,
		DeletedAt:   nil,
		Sort:        1,
	}
	ctx := &gin.Context{}

	repo, _ := setupRepository(t)
	srv := s.NewService(logger, j, repo)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	siteDao := repository.NewMockIStSiteDao(ctrl)
	categoryDao := repository.NewMockIStCategoryDao(ctrl)

	siteFunc := repository.NewMockiCustomGenStSiteFunc(ctrl)
	siteDao.EXPECT().WithContext(gomock.Any()).Return(siteFunc)
	siteDao.EXPECT().WhereByID(gomock.Any()).Return(func(dao gen.Dao) gen.Dao {
		return dao
	})

	siteFunc.EXPECT().FindOne(gomock.Any()).Return(site, nil)

	siteDao.EXPECT().WithContext(gomock.Any()).Return(siteFunc)
	siteDao.EXPECT().WhereByID(gomock.Any()).Return(func(dao gen.Dao) gen.Dao {
		return dao
	})
	siteFunc.EXPECT().Update(gomock.Any(), gomock.Any()).Return(int64(1), nil)

	siteService := NewService(srv, siteDao, categoryDao)
	_, err := siteService.Sync(ctx, req)
	assert.NoError(t, err)
}

func TestSiteService_Update(t *testing.T) {
	gin.SetMode(gin.TestMode)
	req := &v1.SiteUpdateReq{
		Id:          1,
		Title:       "site",
		Url:         "https://site.example",
		CategoryId:  1,
		Description: "site",
		IsUsed:      pointer.Of(true),
		Sort:        pointer.Of(1),
	}

	ctx := &gin.Context{Request: httptest.NewRequest("PUT", "/site/1", nil)}

	repo, db := setupSQLiteRepository(t)
	srv := s.NewService(logger, j, repo)
	assert.NoError(t, db.Create(&model.StSite{ID: req.Id, Title: "old", URL: "https://old.example", SupportedModels: "[]"}).Error)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	siteDao := repository.NewMockIStSiteDao(ctrl)
	categoryDao := repository.NewMockIStCategoryDao(ctrl)

	siteService := NewService(srv, siteDao, categoryDao)
	_, err := siteService.Update(ctx, req)
	assert.NoError(t, err)

	var site model.StSite
	assert.NoError(t, db.First(&site, req.Id).Error)
	assert.Equal(t, req.Title, site.Title)
	assert.Equal(t, req.Url, site.URL)
	assert.Equal(t, req.Description, site.Description)
	assert.Equal(t, req.CategoryId, site.CategoryID)
	assert.Equal(t, *req.IsUsed, site.IsUsed)
	assert.Equal(t, *req.Sort, site.Sort)
}

func TestSiteService_Update_DoesNotResetSortWhenOmitted(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctx := &gin.Context{Request: httptest.NewRequest("PUT", "/site/1", nil)}

	repo, db := setupSQLiteRepository(t)
	srv := s.NewService(logger, j, repo)
	assert.NoError(t, db.Create(&model.StSite{ID: 1, Title: "site", URL: "https://example.com", Sort: 9}).Error)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	siteDao := repository.NewMockIStSiteDao(ctrl)
	categoryDao := repository.NewMockIStCategoryDao(ctrl)

	req := &v1.SiteUpdateReq{Id: 1, IsUsed: pointer.Of(true)}

	siteService := NewService(srv, siteDao, categoryDao)
	_, err := siteService.Update(ctx, req)
	assert.NoError(t, err)

	var site model.StSite
	assert.NoError(t, db.First(&site, req.Id).Error)
	assert.Equal(t, 9, site.Sort)
	assert.True(t, site.IsUsed)
}

func TestSiteService_Update_ClearsAssociationsWhenExplicitlyEmpty(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctx := &gin.Context{Request: httptest.NewRequest("PUT", "/site/1", nil)}

	repo, db := setupSQLiteRepository(t)
	srv := s.NewService(logger, j, repo)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	siteDao := repository.NewMockIStSiteDao(ctrl)
	categoryDao := repository.NewMockIStCategoryDao(ctrl)

	empty := ""
	req := &v1.SiteUpdateReq{
		Id:               1,
		TagIDs:           &empty,
		ModelIDs:         &empty,
		PaymentMethodIDs: &empty,
	}

	assert.NoError(t, db.Create(&model.StSite{ID: req.Id, Title: "site", URL: "https://example.com"}).Error)
	assert.NoError(t, db.Create(&model.StSiteTag{SiteID: req.Id, TagID: 1}).Error)
	assert.NoError(t, db.Create(&model.StSitePayment{SiteID: req.Id, PaymentMethodID: 1}).Error)

	siteService := NewService(srv, siteDao, categoryDao)
	_, err := siteService.Update(ctx, req)
	assert.NoError(t, err)

	var site model.StSite
	assert.NoError(t, db.First(&site, req.Id).Error)
	assert.Equal(t, "[]", site.SupportedModels)

	var tagCount int64
	assert.NoError(t, db.Model(&model.StSiteTag{}).Where("site_id = ?", req.Id).Count(&tagCount).Error)
	assert.Zero(t, tagCount)

	var paymentCount int64
	assert.NoError(t, db.Model(&model.StSitePayment{}).Where("site_id = ?", req.Id).Count(&paymentCount).Error)
	assert.Zero(t, paymentCount)
}

func TestSiteService_Update_RollsBackAssociationsOnFailure(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctx := &gin.Context{Request: httptest.NewRequest("PUT", "/site/1", nil)}

	repo, db := setupSQLiteRepository(t)
	srv := s.NewService(logger, j, repo)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	siteDao := repository.NewMockIStSiteDao(ctrl)
	categoryDao := repository.NewMockIStCategoryDao(ctrl)

	tagIDs := "2"
	paymentMethodIDs := "9"
	req := &v1.SiteUpdateReq{
		Id:               1,
		Title:            "updated",
		TagIDs:           &tagIDs,
		PaymentMethodIDs: &paymentMethodIDs,
	}

	assert.NoError(t, db.Create(&model.StSite{ID: req.Id, Title: "original", URL: "https://example.com", SupportedModels: "[]"}).Error)
	assert.NoError(t, db.Create(&model.StSiteTag{SiteID: req.Id, TagID: 1}).Error)
	assert.NoError(t, db.Create(&model.StSitePayment{SiteID: req.Id, PaymentMethodID: 1}).Error)
	assert.NoError(t, db.Exec(`CREATE TRIGGER fail_site_payment_insert BEFORE INSERT ON st_site_payment BEGIN SELECT RAISE(ABORT, 'blocked'); END;`).Error)

	siteService := NewService(srv, siteDao, categoryDao)
	_, err := siteService.Update(ctx, req)
	assert.Error(t, err)

	var site model.StSite
	assert.NoError(t, db.First(&site, req.Id).Error)
	assert.Equal(t, "original", site.Title)

	var tags []model.StSiteTag
	assert.NoError(t, db.Where("site_id = ?", req.Id).Find(&tags).Error)
	assert.Len(t, tags, 1)
	assert.Equal(t, 1, tags[0].TagID)

	var payments []model.StSitePayment
	assert.NoError(t, db.Where("site_id = ?", req.Id).Find(&payments).Error)
	assert.Len(t, payments, 1)
	assert.Equal(t, 1, payments[0].PaymentMethodID)
}
