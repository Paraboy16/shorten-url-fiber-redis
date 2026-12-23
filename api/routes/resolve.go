package routes

import (
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/Paraboy16/shorten-url-fiber-redis/database"
	"github.com/Paraboy16/shorten-url-fiber-redis/helpers"
)

// ResolveURL redirects a short link to its destination.
func (h *Handler) ResolveURL(c *fiber.Ctx) error {
	short := c.Params("short")
	if !helpers.IsShortCode(short) {
		return database.ErrNotFound
	}
	url, err := h.store.Visit(c.UserContext(), short)
	if err != nil {
		return err
	}
	// Not a 301: browsers cache those for good, so repeat clicks would go
	// uncounted and expired links would keep working.
	c.Set(fiber.HeaderCacheControl, "no-store")
	return c.Redirect(url, fiber.StatusFound)
}

type statsResponse struct {
	Short     string    `json:"short"`
	ShortURL  string    `json:"short_url"`
	URL       string    `json:"url"`
	Clicks    int64     `json:"clicks"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

// LinkStats returns a link's details and click count.
func (h *Handler) LinkStats(c *fiber.Ctx) error {
	short := c.Params("short")
	if !helpers.IsShortCode(short) {
		return database.ErrNotFound
	}
	link, err := h.store.GetLink(c.UserContext(), short)
	if err != nil {
		return err
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return c.JSON(statsResponse{
		Short:     short,
		ShortURL:  h.cfg.BaseURL + "/" + short,
		URL:       link.URL,
		Clicks:    link.Clicks,
		CreatedAt: link.CreatedAt,
		ExpiresAt: link.ExpiresAt,
	})
}
