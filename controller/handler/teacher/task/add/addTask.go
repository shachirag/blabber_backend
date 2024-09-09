package addTask

import (
	middleware "blabber/app/router/middleware"
	"blabber/dataAccess/dataSource"
	taskentity "blabber/dataAccess/entity/taskEntity"
	classes "blabber/dataAccess/repo/classes"
	task "blabber/dataAccess/repo/task"
	"context"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Add task
// @Tags teacher
// @Description Add Classes
// @Accept  json
// @Produce  json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param teacher body AddTaskReqModel true "add task"
// @Produce json
// @Success 200 {object} AddTaskResModel
// @Router /api/teacher/add-task [post]
func AddTask(c *fiber.Ctx) error {

	var (
		data AddTaskReqModel
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(AddTaskResModel{
			Status:         false,
			DevMessage:     "Failed to parse request body: " + err.Error(),
			DisplayMessage: "Invalid Request",
		})
	}

	teacherData := middleware.GetCustomerMiddlewareData(c)

	var dueDate time.Time
	if data.DueDate != "" {
		dueDate, err = time.Parse(time.DateTime, data.DueDate)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(AddTaskResModel{
				Status:         false,
				DevMessage:     "Failed to parse dueDate date: " + err.Error(),
				DisplayMessage: "Failed to parse dueDate date",
			})
		}
	} else {
		return c.Status(fiber.StatusBadRequest).JSON(AddTaskResModel{
			Status:         false,
			DevMessage:     "dueDate is mandatory",
			DisplayMessage: "dueDate is mandatory",
		})
	}

	classEntity, err := classes.GetClassById(data.ClassId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(AddTaskResModel{
			Status:         false,
			DevMessage:     "No student found: " + err.Error(),
			DisplayMessage: "There's an issue while verifying OTP!",
		})
	}

	var studentsData []taskentity.Students
	for _, student := range classEntity.Students {
		studentsData = append(studentsData, taskentity.Students{
			Id:        student.Id,
			FirstName: student.FirstName,
			LastName:  student.LastName,
			Image:     student.Image,
			Status:    "pending",
		})
	}

	taskData := taskentity.Task{
		ID:         primitive.NewObjectID(),
		TeacherId:  teacherData.CustomerId,
		Attributes: data.Attributes,
		Duration:   data.Duration,
		ClassID:    data.ClassId,
		DueDate:    dueDate,
		IsDeleted:  false,
		Students:   studentsData,
		Vocab:      data.Vocabulary,
		TaskStatus: "active",
		UpdatedAt:  time.Now().UTC(),
		CreatedAt:  time.Now().UTC(),
	}

	session, err := dataSource.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(AddTaskResModel{
			Status:         false,
			DevMessage:     "Failed to start session",
			DisplayMessage: "Failed to start session",
		})
	}
	defer session.EndSession(context.Background())

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {

		err = task.InsertTaskData(sessCtx,taskData)
		if err != nil {
			return nil,err
		}

		return nil, nil
	}

	_, err = session.WithTransaction(context.Background(), callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(AddTaskResModel{
			Status:         false,
			DevMessage:     fmt.Sprintf("Failed to complete task: %v", err),
			DisplayMessage: "Failed to complete task",
		})
	}

	response := AddTaskResModel{
		Status:         true,
		DevMessage:     "Task added successfully",
		DisplayMessage: "Task added successfully",
	}
	return c.Status(fiber.StatusOK).JSON(response)
}
