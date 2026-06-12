/**
 * @Author: chentong
 * @Date: 2024/11/12 13:26
 */

package user

import (
	"github.com/gin-gonic/gin"

	v1 "api-nav/api/v1"
)

func (h *Handler) Logout(ctx *gin.Context) {
	ctx.SetCookie("_login_token_", "", -1, "/", "", true, true)
	ctx.SetCookie("_login_token_", "", -1, "/", "", false, true)
	v1.HandleSuccess(ctx, nil)
}
