package middleware

import (
	"strings"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

// NewCORS answers browser preflight before auth and stamps CORS headers on every API response.
// The reason credentials are enabled only for explicit origins is because a wildcard with credentials would send the auth cookie to any site.
// The reason an empty allow-list swaps in a never-matching origin is because Fiber treats an empty AllowOrigins as "*", which would reopen the door this config meant to close.
func NewCORS(cfg *config.Config) fiber.Handler {
	origins := cfg.GetWebCORSAllowedOrigins()
	if origins == "" {
		origins = "https://invalid.invalid"
	}
	handler := cors.New(cors.Config{
		AllowOrigins:     sanitizeOrigins(origins),
		AllowMethods:     "GET,POST,PUT,PATCH,DELETE,HEAD,OPTIONS",
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
		ExposeHeaders:    "X-Trace-Id, Retry-After",
		AllowCredentials: allowsCredentials(origins),
	})
	// The reason Vary is stamped here is because shared caches must key on Origin whenever the allow-origin varies by request.
	return func(ctx *fiber.Ctx) error {
		err := handler(ctx)
		ctx.Append("Vary", "Origin")
		return err
	}
}

// The reason a wildcard mixed with explicit origins collapses to explicit-only is because Fiber rejects "*" inside a list.
func sanitizeOrigins(origins string) string {
	parts := strings.Split(origins, ",")
	hasWildcard := false
	explicit := make([]string, 0, len(parts))
	for _, origin := range parts {
		trimmed := strings.TrimSpace(origin)
		if trimmed == "" {
			continue
		}
		if trimmed == "*" {
			hasWildcard = true
			continue
		}
		explicit = append(explicit, trimmed)
	}
	if hasWildcard && len(explicit) > 0 {
		return strings.Join(explicit, ",")
	}
	if len(explicit) == 0 {
		return "*"
	}
	return strings.Join(explicit, ",")
}

// The reason any wildcard in the list disables credentials is because position must not decide whether the auth cookie is exposed.
func allowsCredentials(origins string) bool {
	hasExplicit := false
	for _, origin := range strings.Split(origins, ",") {
		trimmed := strings.TrimSpace(origin)
		if trimmed == "" {
			continue
		}
		if trimmed == "*" {
			return false
		}
		hasExplicit = true
	}
	return hasExplicit
}
