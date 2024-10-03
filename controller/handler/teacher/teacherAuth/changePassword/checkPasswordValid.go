package changepassword

import (
	middleware "blabber/app/router/middleware"

	"blabber/dataAccess/repo/student"
	"blabber/dataAccess/repo/teacher"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
)

// @Summary Change customer Password
// @Description change customer Password for both student and teacher
// @Tags common apis for student and teacher
// @Accept application/json
//
// @Param Authorization header string true "Authentication header"
// @Param customer body ChangePasswordReqModel true "Change password of customer"
// @Produce json
// @Success 200 {object} ChangePasswordValidResModel
// @Router /api/profile/change-password-valid [get]
func ChangePasswordValidOrNot(c *fiber.Ctx) error {

	var data ChangePasswordValidReqModel

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(ChangePasswordValidResModel{
			Status:           false,
			DevMessage:       "Failed to parse request body: " + err.Error(),
			DisplayMessage:   "Failed to parse request body:",
			PasswordVerified: false,
		})
	}

	customerData := middleware.GetCustomerMiddlewareData(c)

	if data.Role == "student" {
		studentEntity, err := student.GetStudentById(customerData.CustomerId)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(ChangePasswordValidResModel{
				Status:           false,
				DevMessage:       "No student found: " + err.Error(),
				DisplayMessage:   "There's an issue while verifying credentials!",
				PasswordVerified: false,
			})
		}

		passwordVerified := false
		if data.CurrentPassword != "" {
			err = bcrypt.CompareHashAndPassword([]byte(studentEntity.Password), []byte(data.CurrentPassword))
			if err == nil {
				passwordVerified = true
			} else {
				return c.Status(fiber.StatusBadRequest).JSON(ChangePasswordValidResModel{
					Status:           false,
					DevMessage:       "Current password is incorrect",
					DisplayMessage:   "Current password is incorrect",
					PasswordVerified: false,
				})
			}
		}

		return c.Status(fiber.StatusOK).JSON(ChangePasswordValidResModel{
			Status:           true,
			DevMessage:       "Student password updated successfully",
			DisplayMessage:   "Password updated successfully",
			PasswordVerified: passwordVerified,
		})

	} else if data.Role == "teacher" {
		teacherEntity, err := teacher.GetTeacherById(customerData.CustomerId)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(ChangePasswordValidResModel{
				Status:           false,
				DevMessage:       "No teacher found: " + err.Error(),
				DisplayMessage:   "There's an issue while verifying credentials!",
				PasswordVerified: false,
			})
		}

		passwordVerified := false
		if data.CurrentPassword != "" {
			err = bcrypt.CompareHashAndPassword([]byte(teacherEntity.Password), []byte(data.CurrentPassword))
			if err == nil {
				passwordVerified = true
			} else {
				return c.Status(fiber.StatusBadRequest).JSON(ChangePasswordValidResModel{
					Status:           false,
					DevMessage:       "Current password is incorrect",
					DisplayMessage:   "Current password is incorrect",
					PasswordVerified: false,
				})
			}
		}

		return c.Status(fiber.StatusOK).JSON(ChangePasswordValidResModel{
			Status:           true,
			DevMessage:       "Success",
			DisplayMessage:   "Success",
			PasswordVerified: passwordVerified,
		})
	}

	return c.Status(fiber.StatusBadRequest).JSON(ChangePasswordValidResModel{
		Status:           false,
		DevMessage:       "Invalid role provided",
		DisplayMessage:   "Invalid role provided",
		PasswordVerified: false,
	})
}
