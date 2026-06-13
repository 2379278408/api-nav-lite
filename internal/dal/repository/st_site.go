package repository

import (
	"context"

	"gorm.io/gen"
	"gorm.io/gen/field"

	"api-nav/internal/dal/model"
	"api-nav/internal/dal/query"
	"api-nav/pkg/gormx"
)

var _ iCustomGenStSiteFunc = (*customStSiteDao)(nil)

type (
	// IStSiteDao not edit interface name
	IStSiteDao interface {
		iWhereStSiteFunc
		WithContext(ctx context.Context) iCustomGenStSiteFunc

		// TODO Custom WhereFunc ....
		// ...
		LikeInByTitleOrDescOrURL(search string) func(dao gen.Dao) gen.Dao
	}

	// not edit interface name
	iCustomGenStSiteFunc interface {
		iGenStSiteFunc

		// TODO Custom DaoFunc ....
		// ...

		FindSiteCategoryWithPage(page, pageSize int, result any, orderColumns []field.Expr, whereFunc ...func(dao gen.Dao) gen.Dao) (count int64, err error)
	}

	// not edit interface name
	customStSiteDao struct {
		stSiteDao
	}
)

type (
	SiteCategory struct {
		model.StSite
		CategoryTitle string `gorm:"column:category_title"`
	}
)

func NewStSiteDao() IStSiteDao {
	return &customStSiteDao{
		stSiteDao{
			stSiteDo: query.StSite.WithContext(context.Background()),
		},
	}
}

func (d *customStSiteDao) WithContext(ctx context.Context) iCustomGenStSiteFunc {
	d.stSiteDo = d.stSiteDo.WithContext(ctx)
	return d
}

func (d *customStSiteDao) LikeInByTitleOrDescOrURL(search string) func(dao gen.Dao) gen.Dao {
	return func(dao gen.Dao) gen.Dao {
		return dao.Where(
			d.stSiteDo.
				Where(
					query.StSite.Title.Like(gormx.LikeInner(search)),
				).
				Or(
					query.StSite.Description.Like(gormx.LikeInner(search)),
				).
				Or(
					query.StSite.URL.Like(gormx.LikeInner(search)),
				),
		)
	}
}

func (d *customStSiteDao) FindSiteCategoryWithPage(page, pageSize int, result any, orderColumns []field.Expr, whereFunc ...func(dao gen.Dao) gen.Dao) (count int64, err error) {
	return d.stSiteDo.
		Select(
			field.NewAsterisk(query.StSite.TableName()),
			query.StCategory.Title.As("category_title"),
		).
		LeftJoin(
			query.StCategory,
			query.StCategory.ID.EqCol(query.StSite.CategoryID),
		).
		Order(
			orderColumns...,
		).
		Scopes(whereFunc...).
		ScanByPage(result, (page-1)*pageSize, pageSize)
}
