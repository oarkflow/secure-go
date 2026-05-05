package middleware

import (
	"net"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/oarkflow/secure-http/pkg/security"
)

func clientIP(c fiber.Ctx, proxy security.TrustedProxyConfig) string {
	return ClientIP(c, proxy)
}

func ClientIP(c fiber.Ctx, proxy security.TrustedProxyConfig) string {
	if c == nil {
		return ""
	}
	headerName := strings.TrimSpace(proxy.ForwardedForHeader)
	if headerName == "" {
		headerName = "X-Forwarded-For"
	}
	return resolveClientIP(c.RequestCtx().RemoteAddr().String(), c.Get(headerName), proxy)
}

func clientFingerprint(c fiber.Ctx, proxy security.TrustedProxyConfig) string {
	return ClientFingerprint(c, proxy)
}

func ClientFingerprint(c fiber.Ctx, proxy security.TrustedProxyConfig) string {
	if c == nil {
		return ""
	}
	return security.ComputeSessionFingerprint(clientIP(c, proxy), string(c.RequestCtx().UserAgent()))
}

func resolveClientIP(remoteAddr, forwardedFor string, cfg security.TrustedProxyConfig) string {
	remoteIP := normalizeRemoteIP(remoteAddr)
	if remoteIP == "" {
		return ""
	}
	if !isTrustedProxy(remoteIP, cfg.TrustedCIDRs) {
		return remoteIP
	}
	for _, part := range strings.Split(forwardedFor, ",") {
		candidate := strings.TrimSpace(part)
		if parsed := net.ParseIP(candidate); parsed != nil {
			return parsed.String()
		}
	}
	return remoteIP
}

func normalizeRemoteIP(remoteAddr string) string {
	trimmed := strings.TrimSpace(remoteAddr)
	if trimmed == "" {
		return ""
	}
	if host, _, err := net.SplitHostPort(trimmed); err == nil {
		trimmed = host
	}
	trimmed = strings.Trim(trimmed, "[]")
	if parsed := net.ParseIP(trimmed); parsed != nil {
		return parsed.String()
	}
	return trimmed
}

func isTrustedProxy(ip string, cidrs []string) bool {
	if len(cidrs) == 0 {
		return false
	}
	parsed := net.ParseIP(strings.TrimSpace(ip))
	if parsed == nil {
		return false
	}
	for _, raw := range cidrs {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		if candidate := net.ParseIP(raw); candidate != nil && candidate.Equal(parsed) {
			return true
		}
		_, network, err := net.ParseCIDR(raw)
		if err == nil && network.Contains(parsed) {
			return true
		}
	}
	return false
}
