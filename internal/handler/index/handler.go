/**
 * @Author: chentong
 * @Date: 2024/05/26 上午1:46
 */

package index

import (
	"api-nav/internal/handler"
	"api-nav/internal/service/index"
)

type Handler struct {
	*handler.Handler
	indexService index.Service
}

func NewHandler(handler *handler.Handler, indexService index.Service) *Handler {
	return &Handler{Handler: handler, indexService: indexService}
}
