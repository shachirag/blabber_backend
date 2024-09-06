package middleWare

import (
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CustomerMiddlwareDto struct {
	CustomerId  primitive.ObjectID `json:"customerId"`
	Email       string             `json:"email"`
	DialCode    string             `json:"dialCode"`
	PhoneNumber string             `json:"phoneNumber"`
	Role        string             `json:"role"`
}

type ResponseDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

func SetCustomerMiddlewareData(c *fiber.Ctx) (*CustomerMiddlwareDto, error) {
	customer := c.Locals("user").(*jwt.Token)
	claims := customer.Claims.(jwt.MapClaims)

	cId := claims["_id"].(string)
	userId, err := primitive.ObjectIDFromHex(cId)
	if err != nil {
		return nil, err
	}

	role := claims["role"].(string)
	email := claims["email"].(string)
	dailCode := claims["dialCode"].(string)
	phoneNumber := claims["phoneNumber"].(string)

	customerMiddlwareDto := CustomerMiddlwareDto{
		CustomerId:  userId,
		Email:       email,
		Role:        role,
		PhoneNumber: phoneNumber,
		DialCode:    dailCode,
	}
	c.Locals("CustomerMiddlwareDto", customerMiddlwareDto)
	return &customerMiddlwareDto, nil
}

func GetCustomerMiddlewareData(c *fiber.Ctx) CustomerMiddlwareDto {
	return c.Locals("CustomerMiddlwareDto").(CustomerMiddlwareDto)
}

func CustomerData(c *fiber.Ctx) error {
	_, err := SetCustomerMiddlewareData(c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(ResponseDto{
			Status:  false,
			Message: "Failed to set customer middleware data: " + err.Error(),
		})
	}

	return c.Next()
}
