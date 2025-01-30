package middleWare

import (
	"log"
	"net"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

func GetIP(c *fiber.Ctx) string {
	r := c.Request()

	if ipProxy := r.Header.Peek("X-Forwarded-For"); len(ipProxy) > 0 {
		return string(ipProxy)
	}
	return c.IP()
	ip, _, _ := net.SplitHostPort(c.Context().RemoteAddr().String())
	return ip
}

func RateLimitMiddleware() fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        5,
		Expiration: 2 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string {
			ip := GetIP(c)
			log.Println("Request from IP:", ip)
			return ip
		},
		LimitReached: func(c *fiber.Ctx) error {
			ip := c.IP()
			log.Println("Rate limit exceeded for IP:", ip)
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"status":         false,
				"devMessage":     "Too many requests from this IP. Please try again after 2 minutes.",
				"displayMessage": "Too many requests from this IP. Please try again after 2 minutes.",
			})
		},
	})
}
