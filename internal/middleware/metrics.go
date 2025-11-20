package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
)

// Global counters
var (
	TotalRequests  int
	TotalErrors    int
	TotalLatencyMS float64
)

func MetricsMiddleware(c *fiber.Ctx) error {
	start := time.Now()

	err := c.Next()

	duration := time.Since(start).Milliseconds()
	TotalRequests++
	TotalLatencyMS += float64(duration)

	if err != nil {
		TotalErrors++
	}

	return err
}

func GetMetrics() map[string]interface{} {
	return map[string]interface{}{
		"total_requests": TotalRequests,
		"total_errors":   TotalErrors,
		"avg_latency_ms": averageLatency(),
	}
}

func averageLatency() float64 {
	if TotalRequests == 0 {
		return 0
	}
	return TotalLatencyMS / float64(TotalRequests)
}
