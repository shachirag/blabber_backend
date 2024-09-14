package editClass

import (
	"blabber/dataAccess/dataSource"
	"blabber/dataAccess/entity/classEntity"
	classes "blabber/dataAccess/repo/classes"
	"blabber/dataAccess/repo/student"
	task "blabber/dataAccess/repo/task"
	"context"
	"errors"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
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

	session, err := dataSource.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(EditClassResModel{
			Status:         false,
			DevMessage:     "Failed to start session",
			DisplayMessage: "Failed to start session",
		})
	}
	defer session.EndSession(context.Background())

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = classes.UpdateClassInDB(sessCtx, filter, update)
		if err != nil {
			return nil, errors.New("failed to update data")
		}

		tasks, err := task.GetTasksByClassId(classObjID)
		if err != nil {
			return nil, errors.New("failed to fetch tasks for the class")
		}

		for _, t := range tasks {
			var taskStudentIDs []primitive.ObjectID
			for _, studentID := range data.Students {
				objID, err := primitive.ObjectIDFromHex(studentID)
				if err == nil {
					taskStudentIDs = append(taskStudentIDs, objID)
				}
			}

			for _, student := range t.Students {
				if student.Status == "pending" && !contains(taskStudentIDs, student.Id) {
					err = task.RemoveStudentFromTask(sessCtx, t.ID, student.Id)
					if err != nil {
						return nil, errors.New("failed to remove student from task")
					}
				}
			}

			err = task.AddStudentsToTask(sessCtx, t.ID, taskStudentIDs)
			if err != nil {
				return nil, errors.New("failed to add new students to the task")
			}
		}

		return nil, nil
	}

	_, err = session.WithTransaction(context.Background(), callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(EditClassResModel{
			Status:         false,
			DevMessage:     "Failed to edit task",
			DisplayMessage: "Failed to complete task",
		})
	}

	return c.Status(fiber.StatusOK).JSON(EditClassResModel{
		Status:         true,
		DevMessage:     "Data Updated Successfully",
		DisplayMessage: "Data Updated Successfully",
	})
}

func contains(slice []primitive.ObjectID, id primitive.ObjectID) bool {
	for _, item := range slice {
		if item == id {
			return true
		}
	}
	return false
}
