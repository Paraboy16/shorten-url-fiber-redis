package routes

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/Paraboy16/shorten-url-fiber-redis/database"
	"github.com/Paraboy16/shorten-url-fiber-redis/helpers"
)

const (
	defaultExpiryHours = 24
	maxExpiryHours     = 24 * 365
	maxCodeAttempts    = 5
)

type request struct {
	URL         string `json:"url"`
	CustomShort string `json:"short"`
	Expiry      int    `json:"expiry"` // hours
}

type response struct {
	URL            string    `json:"url"`
	Short          string    `json:"short"`
	ShortURL       string    `json:"short_url"`
	Expiry         int       `json:"expiry"` // hours
	ExpiresAt      time.Time `json:"expires_at"`
	XRateRemaining int       `json:"rate_limit"`
	XRateLimitRest int       `json:"rate_limit_reset"` // minutes
}

// ShortenURL creates a short link.
func (h *Handler) ShortenURL(c *fiber.Ctx) error {
	var body request
	if err := c.BodyParser(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "cannot parse JSON")
	}

	url, err := helpers.NormalizeURL(body.URL, h.cfg.Host)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	if body.CustomShort != "" {
		if !helpers.IsShortCode(body.CustomShort) {
			return fiber.NewError(fiber.StatusBadRequest, "alias must be 3 to 32 letters, numbers, - or _")
		}
		if helpers.IsReserved(body.CustomShort) {
			return fiber.NewError(fiber.StatusConflict, "that alias is already taken")
		}
	}
	if body.Expiry == 0 {
		body.Expiry = defaultExpiryHours
	}
	if body.Expiry < 0 || body.Expiry > maxExpiryHours {
		return fiber.NewError(fiber.StatusBadRequest, fmt.Sprintf("expiry must be 1 to %d hours", maxExpiryHours))
	}

	quota, err := h.store.TakeQuota(c.UserContext(), c.IP(), h.cfg.Quota, h.cfg.QuotaWindow)
	if err != nil {
		return err
	}
	resetMinutes := int(math.Ceil(quota.ResetIn.Minutes()))
	if !quota.Allowed {
		c.Set(fiber.HeaderRetryAfter, strconv.Itoa(int(quota.ResetIn.Seconds())))
		return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
			"error":            "rate limit exceeded",
			"rate_limit_reset": resetMinutes,
		})
	}

	ttl := time.Duration(body.Expiry) * time.Hour
	short, err := h.createLink(c.UserContext(), body.CustomShort, url, ttl)
	if errors.Is(err, database.ErrTaken) {
		return fiber.NewError(fiber.StatusConflict, "that alias is already taken")
	}
	if err != nil {
		return err
	}

	return c.Status(fiber.StatusCreated).JSON(response{
		URL:            url,
		Short:          short,
		ShortURL:       h.cfg.BaseURL + "/" + short,
		Expiry:         body.Expiry,
		ExpiresAt:      time.Now().Add(ttl).UTC().Truncate(time.Second),
		XRateRemaining: quota.Remaining,
		XRateLimitRest: resetMinutes,
	})
}

// createLink saves the URL under the alias, or under a random code if there is none.
func (h *Handler) createLink(ctx context.Context, alias, url string, ttl time.Duration) (string, error) {
	if alias != "" {
		return alias, h.store.CreateLink(ctx, alias, url, ttl)
	}
	for range maxCodeAttempts {
		code, err := helpers.NewShortCode()
		if err != nil {
			return "", err
		}
		err = h.store.CreateLink(ctx, code, url, ttl)
		if errors.Is(err, database.ErrTaken) {
			continue
		}
		return code, err
	}
	return "", fmt.Errorf("no free short code after %d attempts", maxCodeAttempts)
}
