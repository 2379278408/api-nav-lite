//go:build wireinject
// +build wireinject

package wire

import (
	"github.com/google/wire"
	"github.com/spf13/viper"

	"api-nav/internal/dal/repository"
	"api-nav/internal/handler"
	categoryHandler "api-nav/internal/handler/category"
	configHandler "api-nav/internal/handler/config"
	dashboardHandler "api-nav/internal/handler/dashboard"
	indexHandler "api-nav/internal/handler/index"
	siteHandler "api-nav/internal/handler/site"
	userHandler "api-nav/internal/handler/user"
	"api-nav/internal/server"
	"api-nav/internal/service"
	categoryService "api-nav/internal/service/category"
	configService "api-nav/internal/service/config"
	dashboardService "api-nav/internal/service/dashboard"
	indexService "api-nav/internal/service/index"
	siteService "api-nav/internal/service/site"
	userService "api-nav/internal/service/user"
	"api-nav/pkg/app"
	"api-nav/pkg/jwt"
	"api-nav/pkg/log"
	"api-nav/pkg/server/http"
)

var repositorySet = wire.NewSet(
	repository.NewDB,
	repository.NewRepository,
	repository.NewSysUserDao,
	repository.NewStCategoryDao,
	repository.NewStSiteDao,
	repository.NewSysUserMenuDao,
	repository.NewSysConfigDao,
	repository.NewSysMenuDao,
)

var handlerSet = wire.NewSet(
	handler.NewHandler,
	userHandler.NewHandler,
	indexHandler.NewHandler,
	siteHandler.NewHandler,
	categoryHandler.NewHandler,
	dashboardHandler.NewHandler,
	configHandler.NewHandler,
)

var serviceSet = wire.NewSet(
	service.NewService,
	userService.NewService,
	indexService.NewService,
	siteService.NewService,
	categoryService.NewService,
	configService.NewService,
	dashboardService.NewService,
)

var serverSet = wire.NewSet(
	server.NewHTTPServer,
)

// build App
func newApp(httpServer *http.Server) *app.App {
	return app.NewApp(
		app.WithServer(httpServer),
		app.WithName("api-nav"),
	)
}

func NewWire(*viper.Viper, *log.Logger) (*app.App, func(), error) {
	panic(wire.Build(
		serverSet,
		serviceSet,
		handlerSet,
		repositorySet,
		jwt.NewJwt,
		http.NewGinDefaultServer,
		newApp,
	))
}
