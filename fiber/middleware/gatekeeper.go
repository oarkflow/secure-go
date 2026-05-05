package middleware

import (
	"github.com/gofiber/fiber/v3"
	"github.com/oarkflow/secure-http/pkg/security"
)

// GateMiddleware enforces the pre-routing crypto gate.
type GateMiddleware struct {
	gate         *security.Gatekeeper
	trustedProxy security.TrustedProxyConfig
}

type GateMiddlewareConfig struct {
	TrustedProxy security.TrustedProxyConfig
}

// NewGateMiddleware wires a gatekeeper instance into Fiber.
func NewGateMiddleware(gate *security.Gatekeeper) *GateMiddleware {
	return &GateMiddleware{gate: gate}
}

func NewGateMiddlewareWithConfig(gate *security.Gatekeeper, cfg GateMiddlewareConfig) *GateMiddleware {
	return &GateMiddleware{gate: gate, trustedProxy: cfg.TrustedProxy}
}

// Handle validates gate headers and short-circuits on failure.
func (gm *GateMiddleware) Handle() fiber.Handler {
	return func(c fiber.Ctx) error {
		if gm == nil || gm.gate == nil {
			return respondNotFound(c, "gate_not_configured", "secure gate middleware is not configured")
		}
		headers := normalizeHeaders(c.GetReqHeaders())
		capability, err := gm.gate.Evaluate(security.GateRequest{
			Method:     c.Method(),
			Path:       string(c.Request().URI().Path()),
			Headers:    headers,
			RemoteAddr: clientIP(c, gm.trustedProxy),
		})
		if err != nil {
			return respondNotFound(c, "gate_evaluation_failed", err.Error())
		}
		if capability != nil {
			c.Locals("capability_token", capability.Token)
			c.Locals("capability_meta", capability.Metadata)
		}
		return c.Next()
	}
}

func normalizeHeaders(source map[string][]string) map[string]string {
	if len(source) == 0 {
		return nil
	}
	flattened := make(map[string]string, len(source))
	for key, values := range source {
		if len(values) == 0 {
			continue
		}
		flattened[key] = values[0]
	}
	return flattened
}
