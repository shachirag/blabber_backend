package middleWare

import (
	"fmt"
	"log"
	"net"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

func GetIP() ([]string, error) {
	var ips []string
	// Get list of network interfaces
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}

	// Iterate over interfaces
	for _, iface := range ifaces {
		// Ignore loopback and down interfaces
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}

		// Get all addresses associated with the interface
		addrs, err := iface.Addrs()
		if err != nil {
			return nil, err
		}

		// Iterate over addresses
		for _, addr := range addrs {
			switch v := addr.(type) {
			case *net.IPNet:
				// Process IPv4/IPv6 address
				if v.IP.IsGlobalUnicast() {
					ips = append(ips, v.IP.String()) // Store the IP
				}
			case *net.IPAddr:
				// Process single IP address
				if v.IP.IsGlobalUnicast() {
					ips = append(ips, v.IP.String()) // Store the IP
				}
			}
		}
	}

	if len(ips) == 0 {
		return nil, fmt.Errorf("no valid IP addresses found")
	}

	return ips, nil
}

func RateLimitMiddleware() fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        5,
		Expiration: 2 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string {
			ips, err := GetIP()
			if err != nil || len(ips) == 0 {
				log.Println("Error fetching IP:", err)
				return "" 
			}

			ip := ips[0]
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
