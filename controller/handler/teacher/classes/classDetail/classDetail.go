package classDetail

import (
	"blabber/dataAccess/repo/classes"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Fetch class detail
// @Description Fetch class detail
// @Tags teacher
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param classId query string true "classId"
// @Produce json
// @Success 200 {object} GetClassDetailRes
// @Router /api/teacher/class-detail [get]
func FetchClassDetail(c *fiber.Ctx) error {

	classId := c.Query("classId")
	if classId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(GetClassDetailRes{
			Status:         false,
			DevMessage:     "classId is missing in the request",
			DisplayMessage: "classId is mandatory",
		})
	}

	classObjID, err := primitive.ObjectIDFromHex(classId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(GetClassDetailRes{
			Status:         false,
			DevMessage:     "Invalid classID format",
			DisplayMessage: "Invalid request!",
		})
	}

	classEntity, err := classes.GetClassById(classObjID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(GetClassDetailRes{
			Status:         false,
			DevMessage:     "No class found: " + err.Error(),
			DisplayMessage: "No class found",
		})
	}

	if classEntity == nil {
		return c.Status(fiber.StatusBadRequest).JSON(GetClassDetailRes{
			Status:         false,
			DevMessage:     "class comes nil: " + err.Error(),
			DisplayMessage: "No class found",
		})
	}

	classDetailResponse := convertTaskEntityToResponse(*classEntity)

	return c.Status(fiber.StatusOK).JSON(GetClassDetailRes{
		Status:         true,
		DevMessage:     "Data Fetched Successfully",
		DisplayMessage: "Data Fetched Successfully",
		Data:           classDetailResponse,
	})
}
