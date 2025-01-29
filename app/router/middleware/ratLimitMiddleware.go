package middleWare

import (
	"log"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

func getUserIP(c *fiber.Ctx) string {

	xForwardedFor := c.Get("X-Forwarded-For")
	if xForwardedFor != "" {

		ips := strings.Split(xForwardedFor, ",")
		return strings.TrimSpace(ips[0])
	}

	return c.IP()
}

func RateLimitMiddleware() fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        5,
		Expiration: 2 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string {
			ip := getUserIP(c)
			log.Println("Request from IP:", ip)
			return ip
		},
		LimitReached: func(c *fiber.Ctx) error {
			ip := c.IP()
			log.Println("Rate limit exceeded for IP:", ip)
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "Too many requests from this IP. Please try again after 2 minutes.",
			})
		},
	})
}
