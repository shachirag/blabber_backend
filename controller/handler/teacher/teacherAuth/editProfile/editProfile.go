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
// @Param teacher formData EditProfileReqModel true "Update profile"
// @Param newProfileImage formData file false "newProfileImage"
// @Produce json
// @Success 200 {object} EditProfileResModel
// @Router /api/profile/edit-profile [put]
func EditProfile(c *fiber.Ctx) error {

	var (
		data EditProfileReqModel
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(EditProfileResModel{
			Status:         false,
			DevMessage:     "Failed to parse request body: " + err.Error(),
			DisplayMessage: "Invalid Request",
		})
	}

	abc, _ := json.Marshal(data)
	fmt.Println(string(abc))

	studentData := middleware.GetCustomerMiddlewareData(c)

	formFile, err := c.FormFile("newProfileImage")
	var imageURL string
	if err != nil || formFile == nil {
		imageURL = data.OldImageUrl
	} else {
		file, err := formFile.Open()
		if err != nil || file == nil {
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

	update := bson.M{
		"$set": bson.M{
			"profileImage": imageURL,
			"updatedAt":    time.Now().UTC(),
		},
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
		var updateErr error

		if data.Role == "teacher" {
			updateErr = teacher.UpdateTeacherInDB(sessCtx, filter, update)
			if updateErr != nil {
				return nil, updateErr
			}
		} else if data.Role == "student" {
			updateErr = student.UpdateStudentInDB(sessCtx, filter, update)
			if updateErr != nil {
				return nil, updateErr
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

			if updateErr = task.UpdateTasksInDB(sessCtx, updateStudentFilter, updateStudentUpdate); updateErr != nil && updateErr != mongo.ErrNoDocuments {
				return nil, updateErr
			}

			if updateErr = classes.UpdateClassesInDB(sessCtx, updateStudentFilter, updateStudentUpdate); updateErr != nil && updateErr != mongo.ErrNoDocuments {
				return nil, updateErr
			}
		} else {
			return nil, fmt.Errorf("invalid role")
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
