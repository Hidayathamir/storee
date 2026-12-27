package response

import (
	"errors"
	"net/http"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/gofiber/fiber/v2"
)

type WebResponse[T any] struct {
	Data         T             `json:"data"`
	Paging       *PageMetadata `json:"paging"`
	ErrorMessage string        `json:"error_message"`
	ErrorDetail  string        `json:"error_detail"`
}

type PageMetadata struct {
	Page      int   `json:"page"`
	Size      int   `json:"size"`
	TotalItem int64 `json:"total_item"`
	TotalPage int64 `json:"total_page"`
}

func Data(ctx *fiber.Ctx, status int, data any) error {
	res := WebResponse[any]{}
	res.Data = data
	return ctx.Status(status).JSON(res)
}

func DataPaging(ctx *fiber.Ctx, status int, data any, paging *PageMetadata) error {
	res := WebResponse[any]{}
	res.Data = data
	res.Paging = paging
	return ctx.Status(status).JSON(res)
}

// NewErrorHandler hides internal error chains (SQL, file paths, call sites)
// from clients; detailed errors stay in server logs unless explicitly enabled via config.
// The reason error_detail stays empty for clients is because call-site chains leak repo layout and driver text.
func NewErrorHandler(cfg *config.Config) func(*fiber.Ctx, error) error {
	return func(ctx *fiber.Ctx, err error) error {
		if err == nil {
			return ctx.Status(http.StatusInternalServerError).SendString("something wrong")
		}

		var fiberErr *fiber.Error
		if errors.As(err, &fiberErr) {
			status := fiberErr.Code
			if status < http.StatusBadRequest || status > 599 {
				status = http.StatusInternalServerError
			}
			message := http.StatusText(status)
			if message == "" {
				message = "request failed"
			}
			res := WebResponse[any]{ErrorMessage: message}
			if cfg.GetWebExposeErrorDetail() {
				res.ErrorDetail = fiberErr.Message
			}
			return ctx.Status(status).JSON(res)
		}

		httpErr := errkit.GetHTTPError(err)
		if httpErr.RetryAfter > 0 {
			ctx.Set("Retry-After", itoa(httpErr.RetryAfter))
		} else if httpErr.HTTPCode == http.StatusTooManyRequests && ctx.GetRespHeader("Retry-After") == "" {
			// The reason a missing tag falls back to a small delay is because clients still need a backoff hint on a 429.
			ctx.Set("Retry-After", "60")
		}

		res := WebResponse[any]{}
		res.ErrorMessage = clientMessage(err)
		if cfg != nil && cfg.GetWebExposeErrorDetail() {
			res.ErrorDetail = err.Error()
		}

		return ctx.Status(httpErr.HTTPCode).JSON(res)
	}
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var b [20]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

// clientMessage returns the tagged client message, falling back to safe defaults by status.
// The reason untagged 4xx errors map to generic text is because raw driver messages must never reach the wire.
func clientMessage(err error) string {
	tagged := errkit.GetHTTPError(err)
	if tagged.Message != "" && tagged.Message != "internal server error" {
		return tagged.Message
	}
	switch tagged.HTTPCode {
	case http.StatusUnauthorized:
		return "unauthorized"
	case http.StatusNotFound:
		return "not found"
	case http.StatusTooManyRequests:
		return "too many requests"
	default:
		if tagged.HTTPCode >= 400 && tagged.HTTPCode < 500 {
			return http.StatusText(tagged.HTTPCode)
		}
		return "internal server error"
	}
}
