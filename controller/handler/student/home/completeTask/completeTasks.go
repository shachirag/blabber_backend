package completeTask

import (
	middleware "blabber/app/router/middleware"
	"blabber/dataAccess/dataSource"
	taskEntity "blabber/dataAccess/entity/taskEntity"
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
		return c.Status(fiber.StatusBadRequest).JSON(CompleteTaskResDto{
			Status:         false,
			DevMessage:     "Task Id is mandatory",
			DisplayMessage: "Task Id is mandatory",
		})
	}

	taskObjID, err := primitive.ObjectIDFromHex(taskId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(CompleteTaskResDto{
			Status:         false,
			DevMessage:     "Invalid Task ID format",
			DisplayMessage: "Invalid Task ID",
		})
	}

	filter := bson.M{
		"_id": taskObjID,
		"students": bson.M{
			"$elemMatch": bson.M{"id": studentData.CustomerId},
		},
	}

	session, err := dataSource.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(CompleteTaskResDto{
			Status:         false,
			DevMessage:     "Failed to start database session",
			DisplayMessage: "Server error",
		})
	}
	defer session.EndSession(context.Background())

	_, err = session.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		// Retrieve task data
		taskData, err := task.GetTaskById(taskObjID)
		if err != nil {
			return nil, fmt.Errorf("task not found: %w", err)
		}

		// Update task status for the student
		update := bson.M{
			"$set": bson.M{
				"students.$[elem].status":      "completed",
				"students.$[elem].completedAt": time.Now().UTC(),
				"students.$[elem].taskDetail": bson.M{
					"taskTopic": taskData.TaskTopic,
					"taskIcon":  taskData.TaskIcon,
					"dueDate":   taskData.DueDate,
					"duration":  taskData.Duration,
					"name":      taskData.Name,
					"vocab":     taskData.Vocab,
				},
			},
		}
		arrayFilters := []bson.M{{"elem.id": studentData.CustomerId}}
		if err := task.UpdateTaskInDBWithFilters(sessCtx, filter, update, arrayFilters); err != nil {
			return nil, fmt.Errorf("failed to update task for student: %w", err)
		}

		// Check if all students have completed the task
		taskColl := dataSource.GetCollection("task")
		var taskNewData taskEntity.Task
		if err := taskColl.FindOne(sessCtx, bson.M{"_id": taskObjID}).Decode(&taskNewData); err != nil {
			return nil, fmt.Errorf("failed to fetch task data: %w", err)
		}

		allCompleted := true
		for _, student := range taskNewData.Students {
			if student.Status != "completed" {
				allCompleted = false
				break
			}
		}

		if allCompleted {
			if err := task.UpdateTaskInDB(sessCtx, bson.M{"_id": taskObjID}, bson.M{
				"$set": bson.M{"taskStatus": "ended", "updatedAt": time.Now().UTC()},
			}); err != nil {
				return nil, fmt.Errorf("failed to end task: %w", err)
			}
		}

		// Update streak information
		streakData, err := streak.GetStreakById(sessCtx, studentData.CustomerId)
		if err != nil {
			return nil, fmt.Errorf("failed to retrieve streak data: %w", err)
		}

		currentStreak, bestStreak := streakData.CurrentStreak, streakData.BestStreak
		if time.Since(streakData.UpdatedAt) > 24*time.Hour {
			currentStreak = 0
		}
		currentStreak++
		if currentStreak > bestStreak {
			bestStreak = currentStreak
		}

		streakUpdate := bson.M{"$set": bson.M{
			"currentStreak": currentStreak,
			"bestStreak":    bestStreak,
			"updatedAt":     time.Now().UTC(),
		}}
		if err := streak.UpdateStreakInDB(sessCtx, bson.M{"studentId": studentData.CustomerId}, streakUpdate); err != nil {
			return nil, fmt.Errorf("failed to update streak: %w", err)
		}

		return nil, nil
	})

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(CompleteTaskResDto{
			Status:         false,
			DevMessage:     fmt.Sprintf("Failed to complete task: %v", err),
			DisplayMessage: "Failed to complete task",
		})
	}

	return c.Status(fiber.StatusOK).JSON(CompleteTaskResDto{
		Status:         true,
		DevMessage:     "Task status updated successfully",
		DisplayMessage: "Task status updated successfully",
	})
}