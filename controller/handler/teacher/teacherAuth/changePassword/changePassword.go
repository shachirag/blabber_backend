package changepassword

import (
	middleware "blabber/app/router/middleware"
	"context"

	"blabber/dataAccess/repo/student"
	"blabber/dataAccess/repo/teacher"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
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
// @Success 200 {object} ChangePasswordResModel
// @Router /api/profile/change-password [put]
func ChangePassword(c *fiber.Ctx) error {

	var (
		data        ChangePasswordReqModel
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(ChangePasswordResModel{
			Status:         false,
			DevMessage:     "Failed to parse request body: " + err.Error(),
			DisplayMessage: "Failed to parse request body:",
		})
	}

	customerData := middleware.GetCustomerMiddlewareData(c)

	if data.Role == "student" {
		studentEntity, err := student.GetStudentById(customerData.CustomerId)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(ChangePasswordResModel{
				Status:         false,
				DevMessage:     "No student found: " + err.Error(),
				DisplayMessage: "There's an issue while verifying credentials!",
			})
		}

		if data.CurrentPassword != "" {
			err = bcrypt.CompareHashAndPassword([]byte(studentEntity.Password), []byte(data.CurrentPassword))
			if err != nil {
				return c.Status(fiber.StatusBadRequest).JSON(ChangePasswordResModel{
					Status:         false,
					DevMessage:     "Current password is incorrect",
					DisplayMessage: "Current password is incorrect",
				})
			}
		}

		hashedNewPassword, err := bcrypt.GenerateFromPassword([]byte(data.NewPassword), bcrypt.DefaultCost)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(ChangePasswordResModel{
				Status:         false,
				DevMessage:     "Failed to hash the new password",
				DisplayMessage: "Failed to hash the new password",
			})
		}

		update := bson.M{
			"$set": bson.M{
				"password": string(hashedNewPassword),
			},
		}

		filter := bson.M{"_id": studentEntity.ID}
		err = student.UpdateStudentInDB(context.Background(), filter, update)
		if err != nil {
			return c.Status(fiber.StatusNotFound).JSON(ChangePasswordResModel{
				Status:         false,
				DevMessage:     "Student not found",
				DisplayMessage: "Student not found",
			})
		}

		return c.Status(fiber.StatusOK).JSON(ChangePasswordResModel{
			Status:         true,
			DevMessage:     "Student password updated successfully",
			DisplayMessage: "Password updated successfully",
		})

	} else if data.Role == "teacher" {
		teacherEntity, err := teacher.GetTeacherById(customerData.CustomerId)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(ChangePasswordResModel{
				Status:         false,
				DevMessage:     "No teacher found: " + err.Error(),
				DisplayMessage: "There's an issue while verifying credentials!",
			})
		}

		if data.CurrentPassword != "" {
			err = bcrypt.CompareHashAndPassword([]byte(teacherEntity.Password), []byte(data.CurrentPassword))
			if err != nil {
				return c.Status(fiber.StatusBadRequest).JSON(ChangePasswordResModel{
					Status:         false,
					DevMessage:     "Current password is incorrect",
					DisplayMessage: "Current password is incorrect",
				})
			}
		}

		hashedNewPassword, err := bcrypt.GenerateFromPassword([]byte(data.NewPassword), bcrypt.DefaultCost)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(ChangePasswordResModel{
				Status:         false,
				DevMessage:     "Failed to hash the new password",
				DisplayMessage: "Failed to hash the new password",
			})
		}

		update := bson.M{
			"$set": bson.M{
				"password": string(hashedNewPassword),
			},
		}

		filter := bson.M{"_id": teacherEntity.ID}
		err = teacher.UpdateTeacherInDB(context.Background(), filter, update)
		if err != nil {
			return c.Status(fiber.StatusNotFound).JSON(ChangePasswordResModel{
				Status:         false,
				DevMessage:     "teacher not found",
				DisplayMessage: "teacher not found",
			})
		}

		return c.Status(fiber.StatusOK).JSON(ChangePasswordResModel{
			Status:         true,
			DevMessage:     "Teacher password updated successfully",
			DisplayMessage: "Password updated successfully",
		})
	}

	return c.Status(fiber.StatusBadRequest).JSON(ChangePasswordResModel{
		Status:         false,
		DevMessage:     "Invalid role provided",
		DisplayMessage: "Invalid role provided",
	})
}
