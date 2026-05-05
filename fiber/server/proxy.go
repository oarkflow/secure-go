package server

import (
	"github.com/oarkflow/secure-http/pkg/config"
	"github.com/oarkflow/secure-http/pkg/security"
)

func trustedProxyFromConfig(cfg *config.ServerConfig) security.TrustedProxyConfig {
	if cfg == nil {
		return security.TrustedProxyConfig{}
	}
	return security.TrustedProxyConfig{
		TrustedCIDRs:       append([]string{}, cfg.Proxy.TrustedCIDRs...),
		ForwardedForHeader: cfg.Proxy.ForwardedForHeader,
	}
}
