package addimagepassword

import (
	"blabber/dataAccess/repo/student"
	"blabber/dataAccess/repo/teacher"
	"blabber/utility"
	"context"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

// @Summary Update profile
// @Description Update profile
// @Tags common apis for student and teacher
// @Accept json
// @Param teacher formData AddImagePassordReqDto true "Update profile"
// @Param newProfileImage formData file false "newProfileImage"
// @Produce json
// @Success 200 {object} AddImagePassordResDto
// @Router /api/add-image-password [post]
func AddImagePassword(c *fiber.Ctx) error {
	var (
		data         AddImagePassordReqDto
		profileImage string
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(AddImagePassordResDto{
			Status:         false,
			DevMessage:     "Failed to parse request body: " + err.Error(),
			DisplayMessage: "Invalid Request",
		})
	}

	form, err := c.MultipartForm()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(AddImagePassordResDto{
			Status:         false,
			DevMessage:     "Failed to open file: " + err.Error(),
			DisplayMessage: "Invalid Request",
		})
	}

	profileFiles := form.File["newProfileImage"]
	if len(profileFiles) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(AddImagePassordResDto{
			Status:         false,
			DevMessage:     "Image is required: " + err.Error(),
			DisplayMessage: "Image is required",
		})
	}

	for _, formFile := range profileFiles {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(AddImagePassordResDto{
				Status:         false,
				DevMessage:     "failed to upload image to s3: " + err.Error(),
				DisplayMessage: "failed to upload image",
			})
		}

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("profile/%v-pic-%s", id.Hex(), formFile.Filename)

		profileImageImageUrl, err := utility.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(AddImagePassordResDto{
				Status:         false,
				DevMessage:     "failed to upload image to s3: " + err.Error(),
				DisplayMessage: "failed to upload image",
			})
		}

		profileImage = profileImageImageUrl
	}

	hashedNewPassword, err := bcrypt.GenerateFromPassword([]byte(data.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(AddImagePassordResDto{
			Status:         false,
			DevMessage:     "Failed to hash the new password",
			DisplayMessage: "Failed to hash the new password",
		})
	}

	filter := bson.M{"_id": data.Id}

	update := bson.M{
		"$set": bson.M{
			"profileImage": profileImage,
			"password":     string(hashedNewPassword),
			"updatedAt":    time.Now().UTC(),
		},
	}

	var updateErr error
	if data.Role == "teacher" {
		updateErr = teacher.UpdateTeacherInDB(context.Background(), filter, update)
		if updateErr != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(AddImagePassordResDto{
				Status:         false,
				DevMessage:     "Failed to update teacher profile: " + updateErr.Error(),
				DisplayMessage: "There was an issue updating the profile.",
			})
		}
	} else if data.Role == "student" {
		updateErr = student.UpdateStudentInDB(context.Background(), filter, update)
		if updateErr != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(AddImagePassordResDto{
				Status:         false,
				DevMessage:     "Failed to update student profile: " + updateErr.Error(),
				DisplayMessage: "There was an issue updating the profile.",
			})
		}
	} else {
		return c.Status(fiber.StatusBadRequest).JSON(AddImagePassordResDto{
			Status:         false,
			DevMessage:     "Invalid role provided: " + data.Role,
			DisplayMessage: "Invalid role provided.",
		})
	}

	return c.Status(fiber.StatusOK).JSON(AddImagePassordResDto{
		Status:         true,
		DevMessage:     "Profile updated successfully",
		DisplayMessage: "Profile updated successfully",
	})
}
