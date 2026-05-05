package main

import (
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/oarkflow/secure-go/fiber/server"
	"github.com/oarkflow/secure-http/pkg/config"
	"github.com/oarkflow/secure-http/pkg/security"
)

func main() {
	cfg := &config.ServerConfig{
		ListenAddr: ":8443",
		Runtime:    config.RuntimeConfig{Mode: "demo"},
		Auth: config.AuthConfig{
			RequireDevice: true,
			RequireUser:   true,
			JWTSigningKey: "local-development-signing-key-32-bytes",
		},
		Gate: config.GateConfig{
			Headers: security.GateHeaders{},
			Secrets: []config.SecretDefinition{
				{ID: "local", Material: "local-gate-secret-32-bytes-minimum"},
			},
			AllowedOrigins: []string{"http://localhost:5173"},
		},
		Capabilities: []config.CapabilityDefinition{
			{
				Token: "local-capability-token-32-bytes-min",
				Routes: []config.CapabilityRouteDefinition{
					{Path: "/handshake", Methods: []string{"POST"}},
					{Path: "/api/echo", Methods: []string{"POST"}},
				},
			},
		},
		Devices: []config.DeviceDefinition{
			{ID: "local-device", Secret: "local-device-secret-32-bytes-minimum"},
		},
		Users: []config.UserDefinition{
			{ID: "local-user", Token: "local-user-token-32-bytes-minimum", Roles: []string{"user"}},
		},
	}

	srv, err := server.New(server.Options{
		Config: cfg,
		RegisterAPIRoutes: func(api fiber.Router, deps server.Dependencies) {
			api.Post("/echo", func(c fiber.Ctx) error {
				body, _ := c.Locals("decrypted_body").([]byte)
				user, _ := c.Locals("user_context").(*security.UserContext)
				return c.JSON(fiber.Map{
					"received": string(body),
					"user_id":  userID(user),
				})
			})
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	defer srv.Close()

	log.Fatal(srv.Listen(""))
}

func userID(user *security.UserContext) string {
	if user == nil {
		return ""
	}
	return user.ID
}
