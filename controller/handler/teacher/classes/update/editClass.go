package editClass

import (
	"blabber/dataAccess/entity/classEntity"
	classes "blabber/dataAccess/repo/classes"
	"blabber/dataAccess/repo/student"
	"blabber/dataAccess/repo/task"
	"context"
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
// @Param teacher formData EditClassReqModel true "Update class"
// @Param newClassIcon formData file false "new class icon"
// @Produce json
// @Success 200 {object} EditClassResModel
// @Router /api/teacher/update-class/{id} [put]
func UpdateClass(c *fiber.Ctx) error {

	var (
		data EditClassReqModel
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(EditClassResModel{
			Status:         false,
			DevMessage:     "Failed to parse request body: " + err.Error(),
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

	err = task.CheckActivTaskByClassId(classObjID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(EditClassResModel{
			Status:         false,
			DevMessage:     "Cannot edit class with active tasks: " + err.Error(),
			DisplayMessage: "You cannot edit this class because there are active tasks.",
		})
	}

	var studentIDs []primitive.ObjectID
	for _, studentID := range data.Students {
		objID, err := primitive.ObjectIDFromHex(studentID)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(EditClassResModel{
				Status:         false,
				DevMessage:     "Invalid student ID: " + err.Error(),
				DisplayMessage: "Invalid student ID",
			})
		}
		studentIDs = append(studentIDs, objID)
	}

	if len(data.Students) == 0 {
		return c.Status(500).JSON(EditClassResModel{
			Status:         false,
			DevMessage:     "Minimum one student to add mandatory",
			DisplayMessage: "Minimum one student to add mandatory",
		})
	}

	// formFile, err := c.FormFile("newClassIcon")
	// var imageURL string
	// if err != nil {
	// 	imageURL = data.OldClassIcon
	// } else {
	// 	file, err := formFile.Open()
	// 	if err != nil {
	// 		return c.Status(fiber.StatusInternalServerError).JSON(EditClassResModel{
	// 			Status:         false,
	// 			DevMessage:     "Failed to open image file: " + err.Error(),
	// 			DisplayMessage: "Invalid request!",
	// 		})
	// 	}
	// 	defer file.Close()

	// 	id := primitive.NewObjectID()
	// 	fileName := fmt.Sprintf("class/%v-icon-%s", id.Hex(), formFile.Filename)

	// 	imageURL, err = utility.UploadToS3(fileName, file)
	// 	if err != nil {
	// 		return c.Status(fiber.StatusInternalServerError).JSON(EditClassResModel{
	// 			Status:         false,
	// 			DevMessage:     "Failed to upload image to S3: " + err.Error(),
	// 			DisplayMessage: "Invalid request!",
	// 		})
	// 	}
	// }

	studentsData, err := student.GetStudentsByIds(studentIDs)
	if err != nil || len(studentsData) == 0 {
		return c.Status(500).JSON(EditClassResModel{
			Status:         false,
			DevMessage:     "Failed to fetch students data: " + err.Error(),
			DisplayMessage: "Failed to fetch students data",
		})
	}

	var students []classEntity.Students
	for _, studentData := range studentsData {
		student := classEntity.Students{
			Id:        studentData.ID,
			FirstName: studentData.FirstName,
			LastName:  studentData.LastName,
			Image:     studentData.ProfileImage,
		}
		students = append(students, student)
	}

	filter := bson.M{"_id": classObjID}

	update := bson.M{
		"$set": bson.M{
			"className": data.ClassName,
			"grade":     data.Grade,
			"classIcon": data.ClassIconUrl,
			"students":  students,
			"updatedAt": time.Now().UTC(),
		},
	}

	err = classes.UpdateClassInDB(context.Background(), filter, update)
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
