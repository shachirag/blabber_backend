package middleWare

import (
	"github.com/gofiber/fiber/v2"
	jwtware "github.com/gofiber/jwt/v3"
	"github.com/golang-jwt/jwt/v4"
)

type JWTErrorResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

func NewAuthMiddleware(secretKey string) fiber.Handler {

	return jwtware.New(jwtware.Config{
		SuccessHandler: func(c *fiber.Ctx) error {
			return c.Next()
		},
		
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			token := c.Get("Authorization")
			if token == "" {
				return c.Status(fiber.StatusUnauthorized).JSON(JWTErrorResDto{
					Status: false,

					Message: `Must pass 'AUTHORIZATION' header, as: 'Bearer {token}'`,
				})
			}

			if err == jwt.ErrTokenExpired {
				return c.Status(fiber.StatusUnauthorized).JSON(JWTErrorResDto{
					Status:  false,
					Message: "Token is expired, login again",
				})
			} else if err == jwt.ErrTokenMalformed {
				return c.Status(fiber.StatusUnauthorized).JSON(JWTErrorResDto{
					Status:  false,
					Message: "Token is malformed, login again",
				})
			} else {
				return c.Status(fiber.StatusUnauthorized).JSON(JWTErrorResDto{
					Status:  false,
					Message: "Error verifying token: " + err.Error(),
				})
			}
		},
		SigningKey:    []byte(secretKey),
		SigningMethod: jwtware.HS256,
	})
}

// func NewAuthMiddleware(secret string) fiber.Handler {
// 	return jwtware.New(jwtware.Config{
// 		SigningKey: []byte(secret),
// 	})
// }

// func JwtGetVendorIdMiddleware(c *fiber.Ctx) (*string, error) {
// 	jwtUser := c.Locals("user").(*jtoken.Token)
// 	claims := jwtUser.Claims.(jtoken.MapClaims)
// 	userId := claims["_id"].(string)
// 	if len(strings.TrimSpace(userId)) == 0 {
// 		return nil, errors.New("Token is not found")
// 	}
// 	return &userId, nil
// }
