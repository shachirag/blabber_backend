package app

import (
	"blabber/app/config"
	"blabber/app/router"
	"blabber/dataAccess/dataSource"
	"errors"

	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func SetupAndRunApp() error {
	// Load environment variables
	err := config.LoadENV()
	if err != nil {
		return err
	}
	// Connect to DB
	err = dataSource.StartMongoDB()
	if err != nil {
		return err
	}
	// Close DB
	defer dataSource.CloseMongoDB()

	err = dataSource.SetupAWSClient()
	if err != nil {
		return err
	}

	// Create App
	app := fiber.New(fiber.Config{
		BodyLimit: 16 * 1024 * 1024,
	})
	// app.Use(limiter.New())

	// middlewares

	app.Use(recover.New())
	app.Use(cors.New(cors.ConfigDefault))
	app.Use(logger.New(logger.Config{
		Format: "[${ip}]:${port} ${status} - ${method} ${path} ${latency}\n",
	}))

	// app.Use(limiter.New(limiter.Config{
	// 	Max:        5,
	// 	Expiration: 2 * time.Minute,
	// 	KeyGenerator: func(c *fiber.Ctx) string {
	// 		return c.IP()
	// 	},
	// }))

	// Setup routes
	router.AuthRouter(app)

	// Setup Swagger
	config.AddSwaggerRoutes(app)

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":5500"
	}

	// Listen at Address
	err = app.Listen(addr)
	if err != nil {
		return errors.New("Error listening on ADDR: " + addr + ": " + err.Error())
	}

	return nil
}
