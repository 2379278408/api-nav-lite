package main

import (
	"context"
	"flag"
	"fmt"

	"go.uber.org/zap"

	"api-nav/cmd/server/wire"
	"api-nav/pkg/config"
	"api-nav/pkg/log"
)

// @title          api-nav API
// @version         1.0.0
// @description     API service provider navigation platform.
// @contact.name   API Support
// @contact.email  support@example.com
// @license.name  Apache 2.0
// @host      localhost:8000
// @securityDefinitions.apiKey Bearer
// @in header
// @name Authorization
func main() {
	envConf := flag.String("conf", "config/local.yml", "config path, eg: -conf ./config/local.yml")
	flag.Parse()

	conf := config.NewConfig(*envConf)
	logger := log.NewLog(conf)

	app, cleanup, err := wire.NewWire(conf, logger)
	defer cleanup()
	if err != nil {
		panic(err)
	}

	logger.Info(fmt.Sprintf("load conf file: %s", *envConf))
	logger.Info("server start", zap.String("host", fmt.Sprintf("http://%s:%d", conf.GetString("http.host"), conf.GetInt("http.port"))))
	logger.Info("docs addr", zap.String("addr", fmt.Sprintf("http://%s:%d/swagger/index.html", conf.GetString("http.host"), conf.GetInt("http.port"))))

	if err = app.Run(context.Background()); err != nil {
		panic(err)
	}
}
