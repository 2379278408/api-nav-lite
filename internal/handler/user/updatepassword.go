/**
 * @Author: chentong
 * @Date: 2024/11/11 18:38
 */

package user

import (
	"net/http"

	"github.com/gin-gonic/gin"

	v1 "api-nav/api/v1"
)

func (h *Handler) UpdatePassword(ctx *gin.Context) {
	if !h.isSecureRequest(ctx) {
		v1.HandleError(ctx, http.StatusForbidden, v1.ErrForbidden, nil)
		return
	}

	var req v1.UpdatePasswordReq
	if err := ctx.ShouldBind(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}

	resp, err := h.userService.UpdatePassword(ctx, &req)
	if err != nil {
		v1.HandleError(ctx, http.StatusInternalServerError, err, nil)
		return
	}

	v1.HandleSuccess(ctx, resp)
}
