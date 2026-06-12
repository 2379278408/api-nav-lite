/**
 * @Author: chentong
 * @Date: 2025/01/17 下午7:32
 */

package config

import (
	"api-nav/internal/handler"
	"api-nav/internal/service/config"
)

type Handler struct {
	*handler.Handler
	configService config.Service
}

func NewHandler(handler *handler.Handler, configService config.Service) *Handler {
	return &Handler{
		Handler:       handler,
		configService: configService,
	}
}
