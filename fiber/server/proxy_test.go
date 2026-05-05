package server

import (
	"testing"

	"github.com/oarkflow/secure-http/pkg/config"
)

func TestTrustedProxyFromConfigCopiesProxyFields(t *testing.T) {
	cfg := &config.ServerConfig{}
	cfg.Proxy.TrustedCIDRs = []string{"10.0.0.0/8", "127.0.0.1/32"}
	cfg.Proxy.ForwardedForHeader = "X-Real-IP"

	got := trustedProxyFromConfig(cfg)
	if len(got.TrustedCIDRs) != 2 {
		t.Fatalf("TrustedCIDRs length = %d, want 2", len(got.TrustedCIDRs))
	}
	if got.TrustedCIDRs[0] != "10.0.0.0/8" || got.TrustedCIDRs[1] != "127.0.0.1/32" {
		t.Fatalf("TrustedCIDRs = %#v", got.TrustedCIDRs)
	}
	if got.ForwardedForHeader != "X-Real-IP" {
		t.Fatalf("ForwardedForHeader = %q, want X-Real-IP", got.ForwardedForHeader)
	}

	cfg.Proxy.TrustedCIDRs[0] = "mutated"
	if got.TrustedCIDRs[0] != "10.0.0.0/8" {
		t.Fatalf("TrustedCIDRs was not defensively copied: %#v", got.TrustedCIDRs)
	}
}
