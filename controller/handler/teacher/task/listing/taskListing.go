package taskListing

import (
	"blabber/dataAccess/repo/classes"
	"blabber/dataAccess/repo/task"
	"math"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary tasks listing
// @Description tasks listing
// @Tags teacher
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param page query int false "Page no. to fetch the products for 1"
// @Param perPage query int false "Limit of products to fetch is 15"
// @Param classId query string true "classId"
// @Param taskStatus query string true "taskStatus"
// @Produce json
// @Success 200 {object} GetTasksPaginationRes
// @Router /api/teacher/get-tasks [get]
func FetchTasksListing(c *fiber.Ctx) error {

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("perPage", "10"))
	taskStatus := c.Query("taskStatus", "")
	classId := c.Query("classId", "")

	if classId == "" {
		return c.Status(fiber.StatusNotFound).JSON(GetTasksPaginationRes{
			Status:         false,
			DevMessage:     "class Id is mandatory",
			DisplayMessage: "class Id is mandatory",
		})
	}

	classObjID, err := primitive.ObjectIDFromHex(classId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(GetTasksPaginationRes{
			Status:         false,
			DevMessage:     "class Id is mandatory",
			DisplayMessage: "class Id is mandatory",
		})
	}

	tasks, totalCount, err := task.FetchTasksFromDB(page, limit, classObjID, taskStatus)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(GetTasksPaginationRes{
				Status:         false,
				DevMessage:     "tasks not found",
				DisplayMessage: "tasks not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(GetTasksPaginationRes{
			Status:         false,
			DevMessage:     "Failed to fetch tasks from MongoDB: " + err.Error(),
			DisplayMessage: "Failed to fetch tasks",
		})
	}

	classEntity, err := classes.GetClassById(classObjID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(GetTasksPaginationRes{
			Status:         false,
			DevMessage:     "Failed to fetch class details: " + err.Error(),
			DisplayMessage: "Failed to fetch class details",
		})
	}

	studentIDs := make(map[primitive.ObjectID]struct{})
	for _, student := range classEntity.Students {
		studentIDs[student.Id] = struct{}{}
	}

	response := TasksPaginationResponse{
		Total:       0,
		PerPage:     limit,
		CurrentPage: page,
		TotalPages:  0,
		Tasks:       []GetTaskRes{},
	}

	for _, task := range tasks {

		var completedCount int
		totalStudents := int64(0)

		for _, student := range task.Students {
			if _, exists := studentIDs[student.Id]; exists {
				totalStudents++
				if student.Status == "completed" {
					completedCount++
				}
			}
		}

		taskRes := GetTaskRes{
			Id:                    task.ID,
			TaskTopic:             task.TaskTopic,
			TaskIcon:              task.TaskIcon,
			Name:                  task.Name,
			Vocab:                 task.Vocab,
			DueDate:               task.DueDate,
			Duration:              task.Duration,
			TotalStudents:         int64(len(task.Students)),
			CompletedTaskStudents: int64(completedCount),
		}
		response.Tasks = append(response.Tasks, taskRes)
	}

	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

	finalResponse := GetTasksPaginationRes{
		Status:         true,
		DevMessage:     "Sucessfully fetched data",
		DisplayMessage: "Sucessfully fetched data",
		Data:           response,
	}
	return c.Status(fiber.StatusOK).JSON(finalResponse)
}
