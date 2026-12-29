package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
)

// AccessTokenCookieName is the httpOnly cookie that mirrors the JWT access token.
const AccessTokenCookieName = "access_token"

// extractBearerToken returns the token from an Authorization header.
// The reason a bare token without a scheme is accepted is because existing clients send it and must keep working.
func extractBearerToken(headerAuth string) (string, bool) {
	headerAuth = strings.TrimSpace(headerAuth)
	if headerAuth == "" {
		return "", false
	}
	parts := strings.Fields(headerAuth)
	switch {
	case len(parts) == 1:
		return parts[0], true
	case len(parts) == 2 && strings.EqualFold(parts[0], "Bearer"):
		return parts[1], true
	default:
		return "", false
	}
}

func hasAuthorizationHeader(headerAuth string) bool {
	return strings.TrimSpace(headerAuth) != ""
}

// AccessToken returns the token of a request, from the Authorization header or the cookie.
// The reason Bearer wins over the cookie is because existing clients send a fresher explicit token during the migration window.
func AccessToken(ctx *fiber.Ctx) (string, bool) {
	if headerAuth := ctx.Get("Authorization"); hasAuthorizationHeader(headerAuth) {
		return extractBearerToken(headerAuth)
	}
	token := ctx.Cookies(AccessTokenCookieName)
	return token, token != ""
}
