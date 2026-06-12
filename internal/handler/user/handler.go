/**
 * @Author: chentong
 * @Date: 2024/05/26 上午12:35
 */

package user

import (
	"fmt"
	"net"
	"net/netip"
	"strings"

	"api-nav/internal/handler"
	"api-nav/internal/service/user"
)

type Handler struct {
	*handler.Handler
	userService  user.Service
	requireHTTPS bool
	trustedCIDRs []netip.Prefix
}

func NewHandler(handler *handler.Handler, userService user.Service) *Handler {
	return &Handler{
		Handler:     handler,
		userService: userService,
	}
}

func (h *Handler) ConfigureSecurity(requireHTTPS bool, trustedProxies []string) error {
	h.requireHTTPS = requireHTTPS
	h.trustedCIDRs = h.trustedCIDRs[:0]

	for _, proxy := range trustedProxies {
		proxy = strings.TrimSpace(proxy)
		if proxy == "" {
			continue
		}

		if strings.Contains(proxy, "/") {
			prefix, err := netip.ParsePrefix(proxy)
			if err != nil {
				return fmt.Errorf("parse trusted proxy %q: %w", proxy, err)
			}
			h.trustedCIDRs = append(h.trustedCIDRs, prefix)
			continue
		}

		ip := net.ParseIP(proxy)
		if ip == nil {
			return fmt.Errorf("parse trusted proxy %q: invalid ip", proxy)
		}
		addr, ok := netip.AddrFromSlice(ip)
		if !ok {
			return fmt.Errorf("parse trusted proxy %q: invalid ip", proxy)
		}
		bits := 128
		if addr.Is4() {
			bits = 32
		}
		h.trustedCIDRs = append(h.trustedCIDRs, netip.PrefixFrom(addr.Unmap(), bits))
	}

	return nil
}
