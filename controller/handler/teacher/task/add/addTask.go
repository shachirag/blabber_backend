package addTask

import (
	middleware "blabber/app/router/middleware"
	"blabber/dataAccess/dataSource"
	"blabber/dataAccess/entity/streakEntity"
	taskentity "blabber/dataAccess/entity/taskEntity"
	classes "blabber/dataAccess/repo/classes"
	"blabber/dataAccess/repo/streak"
	task "blabber/dataAccess/repo/task"
	"context"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Add task
// @Tags teacher
// @Description Add Classes
// @Accept  json
// @Produce  json
//
// @Param Authorization header string true "Authentication header"
//
// @Param teacher body AddTaskReqModel true "add task"
// @Produce json
// @Success 200 {object} AddTaskResModel
// @Router /api/teacher/add-task [post]
func AddTask(c *fiber.Ctx) error {
	var data AddTaskReqModel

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
			DevMessage:     "Class not found: " + err.Error(),
			DisplayMessage: "Class not found",
		})
	}

	existingTaskFilter := bson.M{
		"name":       data.TaskName,
		"classId":    data.ClassId,
		"taskStatus": "active",
	}

	existingTask, err := task.GetTaskByFilter(existingTaskFilter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(AddTaskResModel{
			Status:         false,
			DevMessage:     fmt.Sprintf("Failed to check existing tasks: %v", err),
			DisplayMessage: "Failed to check existing tasks",
		})
	}

	if existingTask != nil {
		return c.Status(fiber.StatusBadRequest).JSON(AddTaskResModel{
			Status:         false,
			DevMessage:     "This group already has an existing task with this name",
			DisplayMessage: "This group already has an existing task with this name",
		})
	}

	var studentsData []taskentity.Students
	var streakData []streakEntity.Streak
	studentIDs := make([]primitive.ObjectID, len(classEntity.Students))

	for i, student := range classEntity.Students {
		studentsData = append(studentsData, taskentity.Students{
			Id:        student.Id,
			FirstName: student.FirstName,
			LastName:  student.LastName,
			Image:     student.Image,
			Status:    "pending",
		})

		studentIDs[i] = student.Id
		streakData = append(streakData, streakEntity.Streak{
			Id:            primitive.NewObjectID(),
			StudentId:     student.Id,
			CurrentStreak: 0,
			BestStreak:    0,
			CreatedAt:     time.Now().UTC(),
			UpdatedAt:     time.Now().UTC(),
		})
	}

	taskData := taskentity.Task{
		ID:         primitive.NewObjectID(),
		TeacherId:  teacherData.CustomerId,
		TaskTopic:  data.TaskTopic,
		TaskIcon:   data.TaskIcon,
		Duration:   data.Duration,
		Name:       data.TaskName,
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
		err = task.InsertTaskData(sessCtx, taskData)
		if err != nil {
			return nil, err
		}

		filter := bson.M{"studentId": bson.M{"$in": studentIDs}}
		existingStreaks, err := streak.GetStreaks(sessCtx, filter)
		if err != nil {
			return nil, fmt.Errorf("failed to retrieve existing streaks: %w", err)
		}

		existingStudentIDs := make(map[primitive.ObjectID]struct{})
		for _, s := range existingStreaks {
			existingStudentIDs[s.StudentId] = struct{}{}
		}

		var newStreakData []streakEntity.Streak
		for _, sd := range streakData {
			if _, exists := existingStudentIDs[sd.StudentId]; !exists {
				newStreakData = append(newStreakData, sd)
			}
		}

		if len(newStreakData) > 0 {
			_, err := streak.InsertManyStreakData(sessCtx, newStreakData)
			if err != nil {
				return nil, fmt.Errorf("failed to insert streaks: %w", err)
			}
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
