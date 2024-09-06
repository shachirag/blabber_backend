package editProfile

import (
	middleware "blabber/app/router/middleware"
	"blabber/dataAccess/repo/student"
	"blabber/dataAccess/repo/teacher"
	"blabber/utility"
	"encoding/json"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Update profile
// @Description Update profile
// @Tags teacher
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param teacher body EditProfileReqModel true "Update profile"
// @Param newProfileImage formData file false "newProfileImage"
// @Produce json
// @Success 200 {object} EditProfileResModel
// @Router /api/teacher/update-task/{id} [put]
func EditProfile(c *fiber.Ctx) error {

	var (
		data EditProfileReqModel
	)

	dataStr := c.FormValue("data")
	dataBytes := []byte(dataStr)

	err := json.Unmarshal(dataBytes, &data)
	if err != nil {
		return c.Status(500).JSON(EditProfileResModel{
			Status:         false,
			DevMessage:     "Error while parsing body: " + err.Error(),
			DisplayMessage: "Invalid Request",
		})
	}

	teacherData := middleware.GetCustomerMiddlewareData(c)

	formFile, err := c.FormFile("newProfileImage")
	var imageURL string
	if err != nil {
		imageURL = data.OldImageUrl
	} else {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(EditProfileResModel{
				Status:         false,
				DevMessage:     "Failed to open image file: " + err.Error(),
				DisplayMessage: "Invalid request!",
			})
		}
		defer file.Close()

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("profile/%v-pic-%s", id.Hex(), formFile.Filename)

		imageURL, err = utility.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(EditProfileResModel{
				Status:         false,
				DevMessage:     "Failed to upload image to S3: " + err.Error(),
				DisplayMessage: "Invalid request!",
			})
		}
	}

	filter := bson.M{"_id": teacherData.CustomerId}

	var update bson.M
	if data.Role == "teacher" {
		update = bson.M{
			"$set": bson.M{
				"firstName":      data.FirstName,
				"lastName":       data.LastName,
				"profileImage":   imageURL,
				"phone.dialCode": data.DialCode,
				"phone.number":   data.PhoneNumber,
				"academy":        data.Academy,
				"updatedAt":      time.Now().UTC(),
			},
		}
	} else if data.Role == "student" {
		update = bson.M{
			"$set": bson.M{
				"firstName":      data.FirstName,
				"lastName":       data.LastName,
				"profileImage":   imageURL,
				"phone.dialCode": data.DialCode,
				"phone.number":   data.PhoneNumber,
				"updatedAt":      time.Now().UTC(),
			},
		}
	}

	if data.Role == "teacher" {
		err = teacher.UpdateTeacherInDB(filter, update)
	} else if data.Role == "student" {
		err = student.UpdateStudentInDB(filter, update)
	} else {
		return c.Status(fiber.StatusBadRequest).JSON(EditProfileResModel{
			Status:         false,
			DevMessage:     "Invalid role",
			DisplayMessage: "Invalid role specified",
		})
	}
	return c.Status(fiber.StatusOK).JSON(EditProfileResModel{
		Status:         true,
		DevMessage:     "Data Updated Successfully",
		DisplayMessage: "Data Updated Successfully",
	})
}
