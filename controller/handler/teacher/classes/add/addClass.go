package addClass

import (
	middleware "blabber/app/router/middleware"
	"blabber/dataAccess/entity/classEntity"
	class "blabber/dataAccess/repo/classes"
	student "blabber/dataAccess/repo/student"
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
// @Param teacher formData AddClassReqModel true "add class"
// @Param classIcon formData file false "classIcon"
// @Produce json
// @Success 200 {object} AddClassResModel
// @Router /api/teacher/add-class [post]
func AddClass(c *fiber.Ctx) error {

	var (
		data      AddClassReqModel
		// classIcon string
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(AddClassResModel{
			Status:         false,
			DevMessage:     "Failed to parse request body: " + err.Error(),
			DisplayMessage: "Invalid Request",
		})
	}

	var studentIDs []primitive.ObjectID
	for _, studentID := range data.Students {
		objID, err := primitive.ObjectIDFromHex(studentID)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(AddClassResModel{
				Status:         false,
				DevMessage:     "Invalid student ID: " + err.Error(),
				DisplayMessage: "Invalid student ID",
			})
		}
		studentIDs = append(studentIDs, objID)
	}

	if len(data.Students) == 0 {
		return c.Status(500).JSON(AddClassResModel{
			Status:         false,
			DevMessage:     "Minimum one student to add mandatory",
			DisplayMessage: "Minimum one student to add mandatory",
		})
	}

	teacherData := middleware.GetCustomerMiddlewareData(c)

	// form, err := c.MultipartForm()
	// if err != nil {
	// 	return c.Status(fiber.StatusInternalServerError).JSON(AddClassResModel{
	// 		Status:         false,
	// 		DevMessage:     "Failed to get multipart form: " + err.Error(),
	// 		DisplayMessage: "Invalid Request",
	// 	})
	// }

	// classIconFiles := form.File["classIcon"]
	// if len(classIconFiles) == 0 {
	// 	return c.Status(fiber.StatusBadRequest).JSON(AddClassResModel{
	// 		Status:         false,
	// 		DevMessage:     "classIcon Image is required",
	// 		DisplayMessage: "classIcon Image is required",
	// 	})
	// }

	// for _, formFile := range classIconFiles {
	// 	file, err := formFile.Open()
	// 	if err != nil {
	// 		return c.Status(fiber.StatusBadRequest).JSON(AddClassResModel{
	// 			Status:         false,
	// 			DevMessage:     "Failed to upload classIcon to S3: " + err.Error(),
	// 			DisplayMessage: "Failed to upload classIcon",
	// 		})
	// 	}

	// 	id := primitive.NewObjectID()
	// 	fileName := fmt.Sprintf("class/%v-icon-%s", id.Hex(), formFile.Filename)

	// 	classIconImage, err := utility.UploadToS3(fileName, file)
	// 	if err != nil {
	// 		return c.Status(fiber.StatusInternalServerError).JSON(AddClassResModel{
	// 			Status:         false,
	// 			DevMessage:     "Failed to upload classIcon to S3: " + err.Error(),
	// 			DisplayMessage: "Failed to upload classIcon",
	// 		})
	// 	}

	// 	classIcon = classIconImage
	// }

	studentsData, err := student.GetStudentsByIds(studentIDs)
	if err != nil || len(studentsData) == 0 {
		return c.Status(500).JSON(AddClassResModel{
			Status:         false,
			DevMessage:     "Failed to fetch students data: " + err.Error(),
			DisplayMessage: "Failed to fetch students data",
		})
	}

	var students []classEntity.Students
	for _, studentData := range studentsData {
		student := classEntity.Students{
			Id:        studentData.ID,
			FirstName: studentData.FirstName,
			LastName:  studentData.LastName,
			Image:     studentData.ProfileImage,
		}
		students = append(students, student)
	}

	classData := classEntity.Class{
		ID:        primitive.NewObjectID(),
		ClassName: data.ClassName,
		Grade:     data.Grade,
		IsDeleted: false,
		Students:  students,
		TeacherID: teacherData.CustomerId,
		ClassIcon: "https://cdn-icons-png.flaticon.com/512/5003/5003987.png",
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
