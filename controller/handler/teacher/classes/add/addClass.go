package addClass

import (
	middleware "blabber/app/router/middleware"
	"blabber/dataAccess/entity/classEntity"
	class "blabber/dataAccess/repo/classes"
	"blabber/utility"
	"encoding/json"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Add Classes
// @Tags teacher
// @Description Add Classes
// @Accept  json
// @Produce  json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param teacher body AddClassReqModel true "add class"
// @Param classIcon formData file false "classIcon"
// @Produce json
// @Success 200 {object} AddClassResModel
// @Router /api/teacher/add-class [post]
func AddClass(c *fiber.Ctx) error {

	var (
		data      AddClassReqModel
		classIcon string
	)

	dataStr := c.FormValue("data")
	dataBytes := []byte(dataStr)

	err := json.Unmarshal(dataBytes, &data)
	if err != nil {
		return c.Status(500).JSON(AddClassResModel{
			Status:         false,
			DevMessage:     "Error while parsing body: " + err.Error(),
			DisplayMessage: "Invalid Request",
		})
	}

	if len(data.Students) == 0 {
		return c.Status(500).JSON(AddClassResModel{
			Status:         false,
			DevMessage:     "Minimum one student to add mandatory",
			DisplayMessage: "Minimum one student to add mandatory",
		})
	}

	teacherData := middleware.GetCustomerMiddlewareData(c)

	form, err := c.MultipartForm()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(AddClassResModel{
			Status:         false,
			DevMessage:     "Failed to get multipart form: " + err.Error(),
			DisplayMessage: "Invalid Request",
		})
	}

	classIconFiles := form.File["classIcon"]
	if len(classIconFiles) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(AddClassResModel{
			Status:         false,
			DevMessage:     "SecurityGuard Image is required",
			DisplayMessage: "SecurityGuard Image is required",
		})
	}

	for _, formFile := range classIconFiles {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(AddClassResModel{
				Status:         false,
				DevMessage:     "Failed to upload classIcon to S3: " + err.Error(),
				DisplayMessage: "Failed to upload classIcon",
			})
		}

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("class/%v-icon-%s", id.Hex(), formFile.Filename)

		classIconImage, err := utility.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(AddClassResModel{
				Status:         false,
				DevMessage:     "Failed to upload classIcon to S3: " + err.Error(),
				DisplayMessage: "Failed to upload classIcon",
			})
		}

		classIcon = classIconImage
	}

	var students []classEntity.Students
	for _, student := range data.Students {
		studentData := classEntity.Students{
			Id:        student.Id,
			FirstName: student.FirstName,
			LastName:  student.LastName,
			Image:     student.Image,
		}
		students = append(students, studentData)
	}

	classData := classEntity.Class{
		ID:        primitive.NewObjectID(),
		ClassName: data.ClassName,
		Grade:     data.Grade,
		IsDeleted: false,
		Students:  students,
		TeacherID: teacherData.CustomerId,
		ClassIcon: classIcon,
		UpdatedAt: time.Now().UTC(),
		CreatedAt: time.Now().UTC(),
	}

	err = class.InsertClassData(classData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(AddClassResModel{
			Status:         false,
			DevMessage:     "Failed to add class: " + err.Error(),
			DisplayMessage: "Failed to insert class data",
		})
	}

	response := AddClassResModel{
		Status:         true,
		DevMessage:     "Class added successfully",
		DisplayMessage: "Class added successfully",
	}
	return c.Status(fiber.StatusOK).JSON(response)
}
