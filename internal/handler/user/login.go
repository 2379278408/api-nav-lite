/**
 * @Author: chentong
 * @Date: 2024/05/26 上午12:36
 */

package user

import (
	"net"
	"net/http"
	"net/netip"
	"strings"

	"github.com/gin-gonic/gin"

	v1 "api-nav/api/v1"
)

func (h *Handler) isSecureRequest(ctx *gin.Context) bool {
	if !h.requireHTTPS {
		return true
	}
	if ctx == nil || ctx.Request == nil {
		return false
	}
	if ctx.Request.TLS != nil || strings.EqualFold(ctx.Request.URL.Scheme, "https") {
		return true
	}
	if !h.requestFromTrustedProxy(ctx.Request.RemoteAddr) {
		return false
	}
	if strings.EqualFold(ctx.GetHeader("X-Forwarded-Proto"), "https") {
		return true
	}
	forwarded := strings.ToLower(ctx.GetHeader("Forwarded"))
	return strings.Contains(forwarded, "proto=https")
}

func (h *Handler) isCookieSecure(ctx *gin.Context) bool {
	if ctx == nil || ctx.Request == nil {
		return false
	}
	if ctx.Request.TLS != nil || strings.EqualFold(ctx.Request.URL.Scheme, "https") {
		return true
	}
	if !h.requestFromTrustedProxy(ctx.Request.RemoteAddr) {
		return false
	}
	if strings.EqualFold(ctx.GetHeader("X-Forwarded-Proto"), "https") {
		return true
	}
	forwarded := strings.ToLower(ctx.GetHeader("Forwarded"))
	return strings.Contains(forwarded, "proto=https")
}

func (h *Handler) requestFromTrustedProxy(remoteAddr string) bool {
	if len(h.trustedCIDRs) == 0 {
		return false
	}
	host := remoteAddr
	if parsedHost, _, err := net.SplitHostPort(remoteAddr); err == nil {
		host = parsedHost
	}
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return false
	}
	addr = addr.Unmap()
	for _, prefix := range h.trustedCIDRs {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}

func (h *Handler) Login(ctx *gin.Context) {
	if !h.isSecureRequest(ctx) {
		v1.HandleError(ctx, http.StatusForbidden, v1.ErrForbidden, nil)
		return
	}

	var req v1.LoginReq
	if err := ctx.Bind(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}

	resp, err := h.userService.Login(ctx, &req)
	if err != nil {
		v1.HandleError(ctx, http.StatusInternalServerError, err, nil)
		return
	}

	ctx.SetCookie("_login_token_", resp.Token, 24*60*60, "/", "", h.isCookieSecure(ctx), true)

	v1.HandleSuccess(ctx, resp)
}
