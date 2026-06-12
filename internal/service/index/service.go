/**
 * @Author: chentong
 * @Date: 2024/05/26 上午1:48
 */

package index

import (
	"context"

	"github.com/gin-gonic/gin"

	v1 "api-nav/api/v1"
	"api-nav/internal/dal/repository"
	s "api-nav/internal/service"
)

var _ Service = (*service)(nil)

type Service interface {
	i()

	// Index 首页
	Index(ctx context.Context) (*v1.IndexResp, error)
	// About 关于我
	About(ctx *gin.Context) (*v1.AboutResp, error)
}

type service struct {
	*s.Service
	siteRepo     repository.IStSiteDao
	categoryRepo repository.IStCategoryDao
	configRepo   repository.ISysConfigDao
}

func NewService(
	s *s.Service,
	siteRepo repository.IStSiteDao,
	categoryRepo repository.IStCategoryDao,
	configRepo repository.ISysConfigDao,
) Service {
	return &service{
		Service:      s,
		siteRepo:     siteRepo,
		categoryRepo: categoryRepo,
		configRepo:   configRepo,
	}
}

func (s *service) i() {}
