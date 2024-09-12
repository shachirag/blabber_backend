package studentsListing

import (
	middleware "blabber/app/router/middleware"
	"blabber/dataAccess/repo/student"
	"math"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary students listing
// @Description students listing
// @Tags teacher
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param page query int false "Page no. to fetch the products for 1"
// @Param perPage query int false "Limit of products to fetch is 15"
// @Param search query string false "search by name"
// @Produce json
// @Success 200 {object} GetStudentsPaginationRes
// @Router /api/teacher/get-students [get]
func FetchStudentsListing(c *fiber.Ctx) error {

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("perPage", "15"))

	searchByName := c.Query("search", "")
	studentData := middleware.GetCustomerMiddlewareData(c)

	students, totalCount, err := student.FetchStudentsFromDB(page, limit, searchByName, studentData.CustomerId)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(GetStudentsPaginationRes{
				Status:         false,
				DevMessage:     "students not found",
				DisplayMessage: "students not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(GetStudentsPaginationRes{
			Status:         false,
			DevMessage:     "Failed to fetch students from MongoDB: " + err.Error(),
			DisplayMessage: "Failed to fetch students",
		})
	}

	response := StudentsPaginationResponse{
		Total:       0,
		PerPage:     limit,
		CurrentPage: page,
		TotalPages:  0,
		Students:    []GetStudentRes{},
	}

	for _, student := range students {
		studentRes := GetStudentRes{
			Id:        student.ID,
			FirstName: student.FirstName,
			LastName:  student.LastName,
			Image:     student.ProfileImage,
		}
		response.Students = append(response.Students, studentRes)
	}

	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

	finalResponse := GetStudentsPaginationRes{
		Status:         true,
		DevMessage:     "Sucessfully fetched data",
		DisplayMessage: "Sucessfully fetched data",
		Data:           response,
	}
	return c.Status(fiber.StatusOK).JSON(finalResponse)
}
