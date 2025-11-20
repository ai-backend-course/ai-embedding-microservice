package middleware

import "github.com/gofiber/fiber/v2"

// ValidateJSONFields ensures required fields eexist in the JSON body.
func ValidateJSONFields(fields ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		body := make(map[string]interface{})

		// Check if body is valid JSON
		if err := c.BodyParser(&body); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "invalid JSON format",
			})
		}

		// Check that required fields exist
		for _, field := range fields {
			val, ok := body[field]
			if !ok || val == "" {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
					"error": "missing or empty field: " + field,
				})
			}
		}

		return c.Next()
	}
}
