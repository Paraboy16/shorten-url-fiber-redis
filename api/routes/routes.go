// Package routes holds the HTTP handlers.
package routes

import (
	"errors"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"github.com/Paraboy16/shorten-url-fiber-redis/config"
	"github.com/Paraboy16/shorten-url-fiber-redis/database"
)

type Handler struct {
	cfg   config.Config
	store *database.Store
}

// NewApp builds the Fiber app with all middleware and routes.
func NewApp(cfg config.Config, store *database.Store) *fiber.App {
	fiberCfg := fiber.Config{
		AppName:               "shorten-url",
		BodyLimit:             16 * 1024,
		DisableStartupMessage: true,
		ErrorHandler:          handleError,
	}
	// Behind nginx every request comes from the proxy's address, so the real
	// client IP is read from a header, but only if a trusted proxy set it.
	if len(cfg.TrustedProxies) > 0 {
		fiberCfg.EnableTrustedProxyCheck = true
		fiberCfg.TrustedProxies = cfg.TrustedProxies
		fiberCfg.ProxyHeader = "X-Real-IP"
	}

	app := fiber.New(fiberCfg)
	app.Use(logger.New())
	app.Use(recover.New())

	h := &Handler{cfg: cfg, store: store}
	app.Get("/health", h.Health)
	app.Post("/api/v1", h.ShortenURL)
	app.Get("/api/v1/:short", h.LinkStats)
	app.Get("/:short", h.ResolveURL)
	return app
}

// Health reports whether the API can reach Redis.
func (h *Handler) Health(c *fiber.Ctx) error {
	if err := h.store.Ping(c.UserContext()); err != nil {
		log.Printf("health check: %v", err)
		return fiber.NewError(fiber.StatusServiceUnavailable, "database unavailable")
	}
	return c.JSON(fiber.Map{"status": "ok"})
}

// handleError turns every error a handler returns into a JSON response.
// Unexpected errors are logged and hidden from the client.
func handleError(c *fiber.Ctx, err error) error {
	status, message := fiber.StatusInternalServerError, "something went wrong, try again later"

	var fiberErr *fiber.Error
	switch {
	case errors.As(err, &fiberErr):
		status, message = fiberErr.Code, fiberErr.Message
	case errors.Is(err, database.ErrNotFound):
		status, message = fiber.StatusNotFound, database.ErrNotFound.Error()
	default:
		log.Printf("%s %s: %v", c.Method(), c.Path(), err)
	}
	return c.Status(status).JSON(fiber.Map{"error": message})
}
