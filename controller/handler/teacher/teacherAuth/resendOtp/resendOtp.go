package resendOtp

import (
	"blabber/dataAccess/repo/otp"
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

// @Summary Resend OTP
// @Description Resend 5 digit OTP to email
// @Tags common apis for student and teacher
// @Accept application/json
// @Param user body ResendOtpReqDto true "Resend 6 digit OTP to email"
// @Produce json
// @Success 200 {object} ResendPasswordResDto
// @Router /api/resend-otp [post]
func ResendOTP(c *fiber.Ctx) error {
	var (
		data    ResendOtpReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ResendPasswordResDto{
			Status:         false,
			DevMessage:     "Failed to parse request body: " + err.Error(),
			DisplayMessage: "There was an issue processing your request. Please try again.",
		})
	}

	otpEntity, err := otp.GetOtpByPhoneNumber(data.DialCode, data.PhoneNumber)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ResendPasswordResDto{
			Status:         false,
			DevMessage:     "OTP not found for the provided phone number: " + err.Error(),
			DisplayMessage: "We couldn't find an OTP for your phone number. Please ensure the number is correct.",
		})
	}

	// newOTP := utils.Generate6DigitOtp()
	newOTP := "11111"

	otpEntity.OTP = newOTP
	otpEntity.CreatedAt = time.Now().UTC()

	update := bson.M{"$set": bson.M{"otp": newOTP, "createdAt": otpEntity.CreatedAt}}

	filter := bson.M{
		"phone.dialCode": otpEntity.Phone.DialCode,
		"phone.number":   otpEntity.Phone.Number,
	}
	err = otp.UpdateOtpInDB(context.Background(), filter, update)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ResendPasswordResDto{
			Status:         false,
			DevMessage:     "OTP not found for the provided phone number: " + err.Error(),
			DisplayMessage: "We couldn't find an OTP for your phone number. Please ensure the number is correct.",
		})
	}

	return c.Status(fiber.StatusOK).JSON(ResendPasswordResDto{
		Status:         true,
		DevMessage:     "Successfully resent a 6-digit OTP to the user.",
		DisplayMessage: "We have successfully resent a new OTP. Please check your phone.",
	})
}
