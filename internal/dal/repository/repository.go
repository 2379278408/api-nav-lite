package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Pacific73/gorm-cache/cache"
	"github.com/Pacific73/gorm-cache/config"
	"github.com/glebarez/sqlite"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gen/field"
	"gorm.io/gorm"

	"api-nav/internal/dal/model"
	"api-nav/internal/dal/query"
	"api-nav/pkg/gormx"
	"api-nav/pkg/log"
	"api-nav/pkg/security"
	"api-nav/pkg/zapgorm2"
)

type Repository struct {
	logger *log.Logger
	db     *gorm.DB
}

func NewRepository(logger *log.Logger, db *gorm.DB) *Repository {
	return &Repository{
		logger: logger,
		db:     db,
	}
}

func NewDB(conf *viper.Viper, l *log.Logger) *gorm.DB {
	var (
		db        *gorm.DB
		err       error
		dialector gorm.Dialector
	)

	dsn := conf.GetString("data.db.user.dsn")
	switch conf.GetString("data.db.user.driver") {
	case gormx.MYSQL:
		dialector = mysql.Open(dsn)
	case gormx.POSTGRES:
		dialector = postgres.Open(dsn)
	case gormx.SQLITE:
		dialector = sqlite.Open(dsn)
	default:
		panic("unknown db driver")
	}
	l.Info("db driver", zap.String("driver", dialector.Name()))

	db, err = gorm.Open(dialector, &gorm.Config{
		QueryFields:    true,
		TranslateError: true, // 方言转换错误
		Logger:         zapgorm2.New(l.Logger),
	})
	if err != nil {
		panic(err)
	}

	cachePlugin, _ := cache.NewGorm2Cache(&config.CacheConfig{
		CacheLevel:           config.CacheLevelAll,
		CacheStorage:         config.CacheStorageMemory,
		InvalidateWhenUpdate: true,  // when you create/update/delete objects, invalidate cache
		CacheTTL:             30000, // 30 s
		CacheSize:            10000, // max items
	})
	if err := db.Use(cachePlugin); err != nil {
		panic(err)
	}

	// Connection Pool config
	sqlDB, err := db.DB()
	if err != nil {
		panic(err)
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// set gorm-gen
	query.SetDefault(db)

	// 迁移和初始化操作
	if err := autoMigrateAndInitialize(db); err != nil {
		panic(err)
	}

	return db.Debug()
}

func autoMigrateAndInitialize(db *gorm.DB) error {
	ctx := context.Background()

	if err := migrateSchema(db); err != nil {
		return err
	}
	if err := rebuildRatingUniqueIndex(db); err != nil {
		return fmt.Errorf("rebuild rating index: %w", err)
	}
	if err := initDefaultUser(ctx); err != nil {
		return err
	}
	if err := ensureDefaultMenus(ctx, db); err != nil {
		return err
	}
	if err := ensureDefaultUserMenus(ctx, db); err != nil {
		return err
	}
	if err := initDefaultSiteConfig(ctx); err != nil {
		return err
	}

	fmt.Println("success initialize")
	return nil
}

func migrateSchema(db *gorm.DB) error {
	err := db.AutoMigrate(
		&model.SysConfig{},
		&model.SysUser{},
		&model.SysUserMenu{},
		&model.SysMenu{},
		&model.StCategory{},
		&model.StSite{},
		&model.StModel{},
		&model.StTag{},
		&model.StSiteTag{},
		&model.StPaymentMethod{},
		&model.StSitePayment{},
		&model.StRating{},
		&model.StReview{},
		&model.StSubmission{},
		&model.StAd{},
	)
	if err != nil {
		return fmt.Errorf("auto migrate: %w", err)
	}
	return nil
}

func initDefaultUser(ctx context.Context) error {
	defaultPassword, err := security.HashPassword(DefaultUPassword)
	if err != nil {
		return fmt.Errorf("hash default password: %w", err)
	}

	_, err = query.SysUser.WithContext(ctx).
		Where(
			query.SysUser.ID.Eq(1),
		).
		Attrs(
			field.Attrs(&model.SysUser{
				Username: DefaultUname,
				Password: defaultPassword,
				Role:     "admin",
				Status:   "active",
			}),
		).
		FirstOrCreate()
	if err != nil {
		return fmt.Errorf("init default user: %w", err)
	}
	return nil
}

func initDefaultSiteConfig(ctx context.Context) error {
	_, err := query.SysConfig.WithContext(ctx).
		Where(
			query.SysConfig.ID.Eq(1),
		).
		Attrs(
			field.Attrs(&model.SysConfig{
				AboutSite:     DefaultAboutSite,
				AboutAuthor:   DefaultAuthor,
				SiteTitle:     DefaultSiteTitle,
				SiteKeyword:   DefaultSiteKeyword,
				SiteDesc:      DefaultSiteDesc,
				SiteFavicon:   DefaultFaviconBase64,
				SiteLogo:      DefaultLogoBase64,
				SiteCopyright: DefaultSiteCopyright,
			}),
		).
		FirstOrCreate()
	if err != nil {
		return fmt.Errorf("init site config: %w", err)
	}
	return nil
}

func ensureDefaultMenus(ctx context.Context, db *gorm.DB) error {
	for _, menu := range DefaultSysMenuAdmin {
		if err := db.WithContext(ctx).
			Where("id = ?", menu.ID).
			Attrs(menu).
			FirstOrCreate(&model.SysMenu{}).Error; err != nil {
			return fmt.Errorf("ensure default menu %d: %w", menu.ID, err)
		}
	}
	return nil
}

func ensureDefaultUserMenus(ctx context.Context, db *gorm.DB) error {
	for _, userMenu := range DefaultSysUserMenuAdmin {
		if err := db.WithContext(ctx).
			Where("user_id = ? AND menu_id = ?", userMenu.UserID, userMenu.MenuID).
			Attrs(userMenu).
			FirstOrCreate(&model.SysUserMenu{}).Error; err != nil {
			return fmt.Errorf("ensure default user menu %d-%d: %w", userMenu.UserID, userMenu.MenuID, err)
		}
	}
	return nil
}

func rebuildRatingUniqueIndex(db *gorm.DB) error {
	var duplicates []struct {
		SiteID    int
		VisitorID string
	}
	affectedSites := make(map[int]struct{})

	if err := db.Model(&model.StRating{}).
		Select("site_id, visitor_id").
		Where("visitor_id <> ''").
		Group("site_id, visitor_id").
		Having("COUNT(*) > 1").
		Scan(&duplicates).Error; err != nil {
		return err
	}

	for _, duplicate := range duplicates {
		var ratings []model.StRating
		if err := db.Where("site_id = ? AND visitor_id = ?", duplicate.SiteID, duplicate.VisitorID).
			Order("updated_at DESC, created_at DESC, id DESC").
			Find(&ratings).Error; err != nil {
			return err
		}
		if len(ratings) < 2 {
			continue
		}
		affectedSites[duplicate.SiteID] = struct{}{}

		keep := ratings[0]

		if err := db.Transaction(func(tx *gorm.DB) error {
			ids := make([]int, 0, len(ratings)-1)
			for _, stale := range ratings[1:] {
				if stale.ID == keep.ID {
					continue
				}
				ids = append(ids, stale.ID)
			}
			if len(ids) == 0 {
				return nil
			}
			return tx.Where("id IN ?", ids).Delete(&model.StRating{}).Error
		}); err != nil {
			return err
		}
	}

	if db.Migrator().HasIndex(&model.StRating{}, "idx_site_visitor") {
		if err := db.Migrator().DropIndex(&model.StRating{}, "idx_site_visitor"); err != nil {
			return err
		}
	}
	if err := db.Migrator().CreateIndex(&model.StRating{}, "idx_site_visitor"); err != nil {
		return err
	}
	if !db.Migrator().HasIndex(&model.StRating{}, "idx_site_visitor") {
		return errors.New("idx_site_visitor not created")
	}

	for siteID := range affectedSites {
		var (
			avgRating   float64
			ratingCount int64
		)
		if err := db.Model(&model.StRating{}).Where("site_id = ?", siteID).Count(&ratingCount).Error; err != nil {
			return err
		}
		if err := db.Model(&model.StRating{}).Where("site_id = ?", siteID).Select("COALESCE(AVG(score), 0)").Scan(&avgRating).Error; err != nil {
			return err
		}
		if err := db.Model(&model.StSite{}).Where("id = ?", siteID).Updates(map[string]interface{}{
			"avg_rating":   avgRating,
			"rating_count": ratingCount,
		}).Error; err != nil {
			return err
		}
	}

	return nil
}
