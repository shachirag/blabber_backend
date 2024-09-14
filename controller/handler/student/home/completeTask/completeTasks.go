package completeTask

import (
	middleware "blabber/app/router/middleware"
	"blabber/dataAccess/dataSource"
	"blabber/dataAccess/repo/streak"
	"blabber/dataAccess/repo/task"
	"context"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Update task
// @Description Update task
// @Tags students
// @Accept json
//
// @Param Authorization header string true "Authentication header"
//
// @Param taskId query string true "taskId"
// @Produce json
// @Success 200 {object} CompleteTaskResDto
// @Router /api/student/complete-task [put]
func UpdateStudentTaskStatus(c *fiber.Ctx) error {
	studentData := middleware.GetCustomerMiddlewareData(c)

	taskId := c.Query("taskId", "")
	if taskId == "" {
		return c.Status(fiber.StatusNotFound).JSON(CompleteTaskResDto{
			Status:         false,
			DevMessage:     "Task Id is mandatory",
			DisplayMessage: "Task Id is mandatory",
		})
	}

	taskObjID, err := primitive.ObjectIDFromHex(taskId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(CompleteTaskResDto{
			Status:         false,
			DevMessage:     "Failed to convert taskId",
			DisplayMessage: "Failed to convert taskId",
		})
	}

	filter := bson.M{
		"_id": taskObjID,
		"students": bson.M{
			"$elemMatch": bson.M{
				"id": studentData.CustomerId,
			},
		},
	}

	taskEntity, err := task.GetTaskById(taskObjID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(CompleteTaskResDto{
			Status:         false,
			DevMessage:     "No task found: " + err.Error(),
			DisplayMessage: "No task found",
		})
	}

	update := bson.M{
		"$set": bson.M{
			"students.$[elem].status":               "completed",
			"students.$[elem].completedAt":          time.Now().UTC(),
			"students.$[elem].taskDetail.taskTopic": taskEntity.TaskTopic,
			"students.$[elem].taskDetail.taskIcon":  taskEntity.TaskIcon,
			"students.$[elem].taskDetail.dueDate":   taskEntity.DueDate,
			"students.$[elem].taskDetail.duration":  taskEntity.Duration,
			"students.$[elem].taskDetail.name":      taskEntity.Name,
			"students.$[elem].taskDetail.vocab":     taskEntity.Vocab,
		},
	}

	arrayFilters := []bson.M{
		{"elem.id": studentData.CustomerId},
	}

	session, err := dataSource.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(CompleteTaskResDto{
			Status:         false,
			DevMessage:     "Failed to start session",
			DisplayMessage: "Failed to start session",
		})
	}
	defer session.EndSession(context.Background())

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = task.UpdateTaskInDBWithFilters(sessCtx, filter, update, arrayFilters)
		if err != nil {
			return nil, fmt.Errorf("failed to update task: %w", err)
		}

		taskData, err := task.GetTaskById(taskObjID)
		if err != nil {
			return nil, fmt.Errorf("failed to retrieve task: %w", err)
		}

		allCompleted := true
		for _, student := range taskData.Students {
			if student.Status != "completed" {
				allCompleted = false
				break
			}
		}

		if allCompleted {
			err = task.UpdateTaskInDB(sessCtx, bson.M{"_id": taskObjID}, bson.M{
				"$set": bson.M{
					"taskStatus": "ended",
					"updatedAt":  time.Now().UTC(),
				},
			})
			if err != nil {
				return nil, fmt.Errorf("failed to update task status to ended: %w", err)
			}
		}

		streakFilter := bson.M{
			"studentId": studentData.CustomerId,
		}

		streakData, err := streak.GetStreakById(sessCtx, studentData.CustomerId)
		if err != nil {
			return nil, fmt.Errorf("failed to retrieve streak data: %w", err)
		}

		currentTime := time.Now().UTC()
		currentStreak := streakData.CurrentStreak
		bestStreak := streakData.BestStreak

		timeSinceLastTask := currentTime.Sub(streakData.UpdatedAt)

		if timeSinceLastTask > 24*time.Hour {
			currentStreak = 0
		}

		currentStreak += 1

		if currentStreak > bestStreak {
			bestStreak = currentStreak
		}

		streakUpdate := bson.M{
			"$set": bson.M{
				"currentStreak": currentStreak,
				"bestStreak":    bestStreak,
				"updatedAt":     currentTime,
			},
		}

		err = streak.UpdateStreakInDB(sessCtx, streakFilter, streakUpdate)
		if err != nil {
			return nil, fmt.Errorf("failed to update streak: %w", err)
		}

		return nil, nil
	}

	_, err = session.WithTransaction(context.Background(), callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(CompleteTaskResDto{
			Status:         false,
			DevMessage:     fmt.Sprintf("Failed to complete task: %v", err),
			DisplayMessage: "Failed to complete task",
		})
	}

	return c.Status(fiber.StatusOK).JSON(CompleteTaskResDto{
		Status:         true,
		DevMessage:     "Status Updated Successfully",
		DisplayMessage: "Status Updated Successfully",
	})
}
