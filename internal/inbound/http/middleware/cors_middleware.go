package middleware

import (
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

// NewCORS answers browser preflight before auth and stamps CORS headers on every API response.
// The reason credentials stay off is because auth uses a Bearer header, not cookies, so the explicit "*" shipment carries no cookie risk.
// The reason an empty allow-list swaps in a never-matching origin is because Fiber treats an empty AllowOrigins as "*", which would reopen the door this config meant to close.
func NewCORS(cfg *config.Config) fiber.Handler {
	origins := cfg.GetWebCORSAllowedOrigins()
	if origins == "" {
		origins = "https://invalid.invalid"
	}
	return cors.New(cors.Config{
		AllowOrigins:     origins,
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
		ExposeHeaders:    "X-Trace-Id",
		AllowCredentials: false,
	})
}
