package provider

import (
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/gofiber/fiber/v2"
)

func NewFiber(cfg *config.Config) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:      cfg.GetAppName(),
		ErrorHandler: response.NewErrorHandler(cfg),
		Prefork:      cfg.GetWebPrefork(),
		BodyLimit:    15 * 1024 * 1024, // The reason 15MB
	})

	return app
}
