package utility

import (
	"errors"

	"github.com/gofiber/fiber/v2"
)

func BodyParser(c *fiber.Ctx, request interface{}) error {
	err := c.BodyParser(&request)
	if err != nil {
		return err
	}
	return nil
}

var ErrNotFound = errors.New(" not found!")
