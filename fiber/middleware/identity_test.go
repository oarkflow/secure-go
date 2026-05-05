package middleware

import (
	"testing"

	"github.com/oarkflow/secure-http/pkg/security"
)

func TestResolveClientIPIgnoresForwardedForWithoutTrustedProxy(t *testing.T) {
	got := resolveClientIP("203.0.113.10:443", "198.51.100.25", security.TrustedProxyConfig{})
	if got != "203.0.113.10" {
		t.Fatalf("resolveClientIP() = %q, want remote addr", got)
	}
}

func TestResolveClientIPUsesForwardedForFromTrustedProxy(t *testing.T) {
	got := resolveClientIP("10.0.0.10:443", "198.51.100.25, 10.0.0.10", security.TrustedProxyConfig{
		TrustedCIDRs: []string{"10.0.0.0/8"},
	})
	if got != "198.51.100.25" {
		t.Fatalf("resolveClientIP() = %q, want forwarded client IP", got)
	}
}

func TestResolveClientIPFallsBackWhenForwardedForIsInvalid(t *testing.T) {
	got := resolveClientIP("10.0.0.10:443", "unknown", security.TrustedProxyConfig{
		TrustedCIDRs: []string{"10.0.0.0/8"},
	})
	if got != "10.0.0.10" {
		t.Fatalf("resolveClientIP() = %q, want remote addr", got)
	}
}
