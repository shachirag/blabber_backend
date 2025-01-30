package middleWare

import (
	"log"
	"net"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

var blockedEndpoints = struct {
	sync.RWMutex
	endpoints map[string]map[string]time.Time
}{
	endpoints: make(map[string]map[string]time.Time),
}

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
			route := string(c.Request().URI().Path())
			log.Println("Request from IP:", ip+" ==============", route)
			return ip + route
		},
		LimitReached: func(c *fiber.Ctx) error {
			ip := GetIP(c)
			route := string(c.Route().Path)

			blockedEndpoints.Lock()
			if blockedEndpoints.endpoints[route] == nil {
				blockedEndpoints.endpoints[route] = make(map[string]time.Time)
			}
			blockedEndpoints.endpoints[route][ip] = time.Now().Add(30 * time.Second)
			blockedEndpoints.Unlock()

			log.Printf("Rate limit exceeded for IP %s on route %s\n", ip, route)
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"status":         false,
				"devMessage":     "Too many requests. Try again after 2 min.",
				"displayMessage": "Too many requests. Try again after 2 min.",
			})
		},
	})
}

func IsBlocked(c *fiber.Ctx) error {
	ip := GetIP(c)
	route := string(c.Route().Path)

	blockedEndpoints.RLock()
	if blockedIPs, exists := blockedEndpoints.endpoints[route]; exists {
		if unblockTime, blocked := blockedIPs[ip]; blocked {
			if time.Now().Before(unblockTime) {
				blockedEndpoints.RUnlock()
				return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
					"status":         false,
					"devMessage":     "Your IP is temporarily blocked for this endpoint.",
					"displayMessage": "Your IP is temporarily blocked for this endpoint.",
				})
			}
		}
	}
	blockedEndpoints.RUnlock()
	return c.Next()
}
