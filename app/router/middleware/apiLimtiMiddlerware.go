package middleWare

// import (
// 	"fmt"
// 	"net"
// 	"sync"
// 	"time"

// 	"github.com/gofiber/fiber/v2"
// 	"golang.org/x/time/rate"
// )

// type client struct {
// 	limiter   *rate.Limiter
// 	lastCheck time.Time
// }

// func RateLimitMiddleware() fiber.Handler {
// 	var (
// 		clients = make(map[string]*client)
// 		mu      sync.Mutex
// 	)

// 	go func() {
// 		for {
// 			time.Sleep(time.Minute)
// 			mu.Lock()
// 			for ip, client := range clients {
// 				if time.Since(client.lastCheck) > 2*time.Minute {
// 					delete(clients, ip)
// 				}
// 			}
// 			mu.Unlock()
// 		}
// 	}()

// 	return func(c *fiber.Ctx) error {
// 		ip, _, err := net.SplitHostPort(c.Context().RemoteAddr().String())
// 		if err != nil {
// 			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
// 				"error": "Failed to get client IP",
// 			})
// 		}

// 		fmt.Println("ip is -------", ip)

// 		mu.Lock()
// 		defer mu.Unlock()

// 		if _, found := clients[ip]; !found {
// 			clients[ip] = &client{
// 				limiter: rate.NewLimiter(5.0/120.0, 5),
// 			}
// 		}

// 		clients[ip].lastCheck = time.Now()

// 		if !clients[ip].limiter.Allow() {
// 			// mu.Unlock()
// 			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
// 				"error": "Rate limit exceeded, please try again later.",
// 			})
// 		}

// 		return c.Next()
// 	}
// }
