package tasks

import (
	middleware "blabber/app/router/middleware"
	"blabber/dataAccess/dataSource"
	complaintEntity "blabber/dataAccess/entity/complaintEntity"
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Add complaint
// @Tags student
// @Description Add complaint
// @Accept  json
// @Produce  json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param student body AddComplaintReq true "add complaint"
// @Produce json
// @Success 200 {object} AddComplaintRes
// @Router /api/student/add-complaint [post]
func AddComplaint(c *fiber.Ctx) error {

	var (
		data AddComplaintReq
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(AddComplaintRes{
			Status:         false,
			DevMessage:     "Failed to parse request body: " + err.Error(),
			DisplayMessage: "Invalid Request",
		})
	}

	studentData := middleware.GetCustomerMiddlewareData(c)

	complaintEntityDoc := complaintEntity.ComplaintEntity{
		ID:        primitive.NewObjectID(),
		Complaint: data.Complaint,
		TaskId:    data.TaskId,
		UserId:    studentData.CustomerId,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	_, err = dataSource.GetCollection("complaint").InsertOne(context.Background(), complaintEntityDoc)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(AddComplaintRes{
			Status:         false,
			DevMessage:     "Failed to add complaint: " + err.Error(),
			DisplayMessage: "Failed to add complaint",
		})
	}

	return c.Status(fiber.StatusOK).JSON(AddComplaintRes{
		Status:         true,
		DevMessage:     "Complaint added successfully",
		DisplayMessage: "Complaint added successfully",
	})
}
