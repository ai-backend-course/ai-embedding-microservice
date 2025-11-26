package main

import (
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"ai-embedding-microservice/internal/handlers"
	"ai-embedding-microservice/internal/middleware"
)

func main() {
	// Pretty log output
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	// Load env
	if err := godotenv.Load(); err != nil {
		log.Warn().Msg("No .env found — using system env vars")
	}

	app := fiber.New()

	// CORS enabled
	app.Use(cors.New(cors.Config{
		AllowOrigins: "https://ai-backend-course.github.io",
		AllowMethods: "GET,POST,OPTIONS",
	}))

	// Middleware
	app.Use(middleware.MetricsMiddleware)
	app.Use(middleware.Logger)
	app.Use(middleware.RateLimit())

	// Routes
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	app.Post("/embed", middleware.ValidateJSONFields("text"), handlers.Embed)

	app.Get("/metrics", func(c *fiber.Ctx) error {
		return c.JSON(middleware.GetMetrics())
	})

	// Port
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Info().Str("port", port).Msg("🚀 Embedding microservice running")

	if err := app.Listen(":" + port); err != nil {
		log.Fatal().Err(err).Msg("❌ Failed to start server")
	}
}
