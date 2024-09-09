package editProfile

import (
	middleware "blabber/app/router/middleware"
	"blabber/dataAccess/dataSource"
	"blabber/dataAccess/repo/classes"
	"blabber/dataAccess/repo/student"
	"blabber/dataAccess/repo/task"
	"blabber/dataAccess/repo/teacher"
	"blabber/utility"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Update profile
// @Description Update profile
// @Tags common apis for student and teacher
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param teacher body EditProfileReqModel true "Update profile"
// @Param newProfileImage formData file false "newProfileImage"
// @Param role query string true "role"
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

	studentData := middleware.GetCustomerMiddlewareData(c)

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

	filter := bson.M{"_id": studentData.CustomerId}

	var update bson.M
	if data.Role == "teacher" {
		update = bson.M{
			"$set": bson.M{
				"profileImage": imageURL,
				"updatedAt":    time.Now().UTC(),
			},
		}
	} else if data.Role == "student" {
		update = bson.M{
			"$set": bson.M{
				"profileImage": imageURL,
				"updatedAt":    time.Now().UTC(),
			},
		}
	}

	session, err := dataSource.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(EditProfileResModel{
			Status:         false,
			DevMessage:     "Failed to start session",
			DisplayMessage: "Failed to start session",
		})
	}
	defer session.EndSession(context.Background())

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {

		if data.Role == "teacher" {
			err = teacher.UpdateTeacherInDB(sessCtx, filter, update)
			if err != nil {
				return nil, err
			}
		} else if data.Role == "student" {
			err = student.UpdateStudentInDB(sessCtx, filter, update)
			if err != nil {
				return nil, err
			}
		} else {
			return nil, err
		}

		updateStudentFilter := bson.M{
			"students": bson.M{
				"$elemMatch": bson.M{
					"id": studentData.CustomerId,
				},
			},
		}

		updateStudentUpdate := bson.M{
			"$set": bson.M{
				"students.$.image": imageURL,
			},
		}

		err = task.UpdateTasksInDB(sessCtx, updateStudentFilter, updateStudentUpdate)
		if err != nil && err != mongo.ErrNoDocuments {
			return nil, err
		}

		err = classes.UpdateClassesInDB(sessCtx, updateStudentFilter, updateStudentUpdate)
		if err != nil && err != mongo.ErrNoDocuments {
			return nil, err
		}

		return nil, nil
	}

	_, err = session.WithTransaction(context.Background(), callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(EditProfileResModel{
			Status:         false,
			DevMessage:     "Failed to end session" + err.Error(),
			DisplayMessage: "Failed to end session",
		})
	}

	return c.Status(fiber.StatusOK).JSON(EditProfileResModel{
		Status:         true,
		DevMessage:     "Data Updated Successfully",
		DisplayMessage: "Data Updated Successfully",
	})
}
