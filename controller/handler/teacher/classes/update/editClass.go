package editClass

import (
	"blabber/dataAccess/entity/classEntity"
	classes "blabber/dataAccess/repo/classes"
	"blabber/utility"
	"encoding/json"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Update class
// @Description Update class
// @Tags teacher
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "class ID"
// @Param teacher body EditClassReqModel true "Update class"
// @Param newClassIcon formData file false "new class icon"
// @Produce json
// @Success 200 {object} EditClassResModel
// @Router /api/teacher/update-class/{id} [put]
func UpdateClass(c *fiber.Ctx) error {

	var (
		data EditClassReqModel
	)

	dataStr := c.FormValue("data")
	dataBytes := []byte(dataStr)

	err := json.Unmarshal(dataBytes, &data)
	if err != nil {
		return c.Status(500).JSON(EditClassResModel{
			Status:         false,
			DevMessage:     "Error while parsing body: " + err.Error(),
			DisplayMessage: "Invalid Request",
		})
	}

	classId := c.Params("id")
	if classId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(EditClassResModel{
			Status:         false,
			DevMessage:     "class ID is missing in the request",
			DisplayMessage: "Invalid request!",
		})
	}

	classObjID, err := primitive.ObjectIDFromHex(classId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(EditClassResModel{
			Status:         false,
			DevMessage:     "Invalid class ID format",
			DisplayMessage: "Invalid request!",
		})
	}

	if len(data.Students) == 0 {
		return c.Status(500).JSON(EditClassResModel{
			Status:         false,
			DevMessage:     "Minimum one student to add mandatory",
			DisplayMessage: "Minimum one student to add mandatory",
		})
	}

	formFile, err := c.FormFile("newClassIcon")
	var imageURL string
	if err != nil {
		imageURL = data.OldClassIcon
	} else {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(EditClassResModel{
				Status:         false,
				DevMessage:     "Failed to open image file: " + err.Error(),
				DisplayMessage: "Invalid request!",
			})
		}
		defer file.Close()

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("class/%v-icon-%s", id.Hex(), formFile.Filename)

		imageURL, err = utility.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(EditClassResModel{
				Status:         false,
				DevMessage:     "Failed to upload image to S3: " + err.Error(),
				DisplayMessage: "Invalid request!",
			})
		}
	}

	var students []classEntity.Students
	for _, student := range data.Students {
		studentData := classEntity.Students{
			Id:        student.Id,
			FirstName: student.FirstName,
			LastName:  student.LastName,
			Image:     student.Image,
		}
		students = append(students, studentData)
	}

	filter := bson.M{"_id": classObjID}

	update := bson.M{
		"$set": bson.M{
			"className": data.ClassName,
			"grade":     data.Grade,
			"classIcon": imageURL,
			"students":  students,
			"updatedAt": time.Now().UTC(),
		},
	}

	err = classes.UpdateClassInDB(filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(EditClassResModel{
			Status:         false,
			DevMessage:     "Failed to update class: " + err.Error(),
			DisplayMessage: "fialed to update data",
		})
	}

	return c.Status(fiber.StatusOK).JSON(EditClassResModel{
		Status:         true,
		DevMessage:     "Data Updated Successfully",
		DisplayMessage: "Data Updated Successfully",
	})
}
