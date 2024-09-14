package taskDetail

import (
	"blabber/dataAccess/repo/classes"
	"blabber/dataAccess/repo/task"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Fetch task detail
// @Description Fetch task detail
// @Tags teacher
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param taskId query string true "taskId"
// @Produce json
// @Success 200 {object} GetTasksDetailRes
// @Router /api/teacher/task-detail [get]
func FetchTaskDetail(c *fiber.Ctx) error {

	taskId := c.Query("taskId")
	if taskId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(GetTasksDetailRes{
			Status:         false,
			DevMessage:     "taskId is missing in the request",
			DisplayMessage: "taskId is mandatory",
		})
	}

	taskObjID, err := primitive.ObjectIDFromHex(taskId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(GetTasksDetailRes{
			Status:         false,
			DevMessage:     "Invalid task ID format",
			DisplayMessage: "Invalid request!",
		})
	}

	taskEntity, err := task.GetTaskById(taskObjID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(GetTasksDetailRes{
			Status:         false,
			DevMessage:     "No task found: " + err.Error(),
			DisplayMessage: "No task found",
		})
	}

	if taskEntity == nil {
		return c.Status(fiber.StatusBadRequest).JSON(GetTasksDetailRes{
			Status:         false,
			DevMessage:     "Task comes nil: " + err.Error(),
			DisplayMessage: "No task found",
		})
	}

	classEntity, err := classes.GetClassById(taskEntity.ClassID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(GetTasksDetailRes{
			Status:         false,
			DevMessage:     "Class not found: " + err.Error(),
			DisplayMessage: "Class not found",
		})
	}

	classStudentIDs := make(map[primitive.ObjectID]struct{})
	for _, student := range classEntity.Students {
		classStudentIDs[student.Id] = struct{}{}
	}

	// Initialize the completion status and completed count
	var completionStatusList []CompletetionStatus
	completedCount := 0

	// Filter students who are in both the task and the class
	for _, student := range taskEntity.Students {
		if _, exists := classStudentIDs[student.Id]; exists {
			if student.Status == "completed" {
				completedCount++
			}
			completionStatus := CompletetionStatus{
				ID:        student.Id,
				FirstName: student.FirstName,
				LastName:  student.LastName,
				Image:     student.Image,
				Status:    student.Status,
			}
			completionStatusList = append(completionStatusList, completionStatus)
		}
	}

	taskDetailResponse := convertTaskEntityToResponse(*taskEntity)
	taskDetailResponse.TotalStudents = int64(len(classEntity.Students))
	taskDetailResponse.CompletedTaskStudents = int64(completedCount)
	taskDetailResponse.CompletetionStatus = completionStatusList
	taskDetailResponse.ClassAssignTo = classEntity.ClassName
	taskDetailResponse.ClassIcon = classEntity.ClassIcon

	return c.Status(fiber.StatusOK).JSON(GetTasksDetailRes{
		Status:         true,
		DevMessage:     "Data Fetched Successfully",
		DisplayMessage: "Data Fetched Successfully",
		Data:           taskDetailResponse,
	})
}
