package middleware

import "github.com/gofiber/fiber/v3"

func respondNotFound(c fiber.Ctx, details ...string) error {
	if c == nil {
		return nil
	}
	code := "secure_transport_not_found"
	detail := "secure transport request rejected"
	if len(details) > 0 && details[0] != "" {
		code = details[0]
	}
	if len(details) > 1 && details[1] != "" {
		detail = details[1]
	}
	return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
		"error":  "secure_transport_rejected",
		"code":   code,
		"detail": detail,
	})
}

func respondOpaqueAuthFailure(c fiber.Ctx, details ...string) error {
	return respondNotFound(c, details...)
}
