package main

import (
	"testing"

	httpserver "github.com/oarkflow/secure-go/fiber/server"
	"github.com/oarkflow/secure-http/pkg/config"
)

func TestLoadDevConfig(t *testing.T) {
	cfg, err := config.LoadServerConfig("config.dev.json")
	if err != nil {
		t.Fatalf("LoadServerConfig(config.dev.json) error = %v", err)
	}
	if cfg.IsStrictMode() {
		t.Fatalf("dev config should not run in strict mode")
	}
}

func TestLoadProductionConfigWithEnv(t *testing.T) {
	t.Setenv("SECURE_HTTP_JWT_SIGNING_KEY", "0123456789abcdef0123456789abcdef")
	t.Setenv("SECURE_HTTP_GATE_SECRET", "base64:MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
	t.Setenv("SECURE_HTTP_CAPABILITY_TOKEN", "capability_0123456789abcdef0123456789abcdef")
	t.Setenv("SECURE_HTTP_SEED_DEVICE_SECRET", "devicekey_0123456789abcdef0123456789abc")
	t.Setenv("SECURE_HTTP_ALICE_USER_TOKEN", "alice_token_0123456789abcdef0123456789abc")
	t.Setenv("SECURE_HTTP_BOB_USER_TOKEN", "bob_token_0123456789abcdef0123456789abcde")

	cfg, err := config.LoadServerConfig("config.production.json")
	if err != nil {
		t.Fatalf("LoadServerConfig(config.production.json) error = %v", err)
	}
	if !cfg.IsStrictMode() {
		t.Fatalf("production config should run in strict mode")
	}
	if !cfg.Proxy.TrustForwardedHost {
		t.Fatalf("production config should enable trusted forwarded host support")
	}

	runtime, err := httpserver.NewRuntime(httpserver.RuntimeOptions{Config: cfg})
	if err != nil {
		t.Fatalf("NewRuntime(production config) error = %v", err)
	}
	defer runtime.Close()
}
