package handlers

import (
	"blabber/dataAccess/dataSource"
	"blabber/dataAccess/entity/studentEntity"
	teacherEntity "blabber/dataAccess/entity/teacher"
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/xuri/excelize/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var ctx = context.Background()

type AddExcelRes struct {
	Status         bool   `json:"status"`
	DevMessage     string `json:"devMessage"`
	DisplayMessage string `json:"displayMessage"`
}

func AddTeacherStudentsFromExcelData(c *fiber.Ctx) error {
	sheetName := c.Query("class")
	if sheetName == "" {
		return c.Status(400).JSON(AddExcelRes{
			Status:         false,
			DevMessage:     "Sheet name (class) is missing in query",
			DisplayMessage: "Please provide the class name as a query parameter.",
		})
	}

	form, err := c.MultipartForm()
	if err != nil {
		return c.Status(500).JSON(AddExcelRes{
			Status:         false,
			DevMessage:     "Failed to parse form data: " + err.Error(),
			DisplayMessage: "Failed to process the form data.",
		})
	}

	files := form.File["file"]
	if len(files) == 0 {
		return c.Status(400).JSON(AddExcelRes{
			Status:         false,
			DevMessage:     "No file uploaded",
			DisplayMessage: "Please upload a valid Excel file.",
		})
	}

	filePath := fmt.Sprintf("%s/uploaded_excel.xlsx", os.TempDir())

	if err := c.SaveFile(files[0], filePath); err != nil {
		return c.Status(500).JSON(AddExcelRes{
			Status:         false,
			DevMessage:     "Failed to save file: " + err.Error(),
			DisplayMessage: "Unable to save the uploaded file.",
		})
	}

	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(AddExcelRes{
			Status:         false,
			DevMessage:     "Failed to open Excel file: " + err.Error(),
			DisplayMessage: "Unable to open the uploaded Excel file.",
		})
	}
	defer f.Close()

	rows, err := f.GetRows(sheetName)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(AddExcelRes{
			Status:         false,
			DevMessage:     "Failed to read rows from sheet: " + err.Error(),
			DisplayMessage: "Unable to read data from the specified sheet.",
		})
	}

	if len(rows) < 3 {
		return c.Status(fiber.StatusBadRequest).JSON(AddExcelRes{
			Status:         false,
			DevMessage:     "Sheet does not have enough data.",
			DisplayMessage: "The uploaded sheet lacks sufficient data.",
		})
	}

	teacherRow := rows[1]
	if len(teacherRow) < 3 {
		return c.Status(fiber.StatusBadRequest).JSON(AddExcelRes{
			Status:         false,
			DevMessage:     "Teacher row does not have enough columns.",
			DisplayMessage: "Teacher data is incomplete in the uploaded sheet.",
		})
	}

	fullName := teacherRow[0]
	names := strings.SplitN(fullName, " ", 2)
	firstName := names[0]
	lastName := ""
	if len(names) > 1 {
		lastName = names[1]
	}

	var existingTeacher teacherEntity.Teacher
	err = dataSource.GetCollection("teacher").FindOne(ctx, bson.M{"phone.number": teacherRow[1]}).Decode(&existingTeacher)
	if err == nil {
		return c.Status(400).JSON(AddExcelRes{
			Status:         false,
			DevMessage:     "Teacher with the same phone number already exists.",
			DisplayMessage: "Teacher with the same phone number already exists.",
		})
	}

	teacher := teacherEntity.Teacher{
		ID:           primitive.NewObjectID(),
		FirstName:    firstName,
		LastName:     lastName,
		Email:        teacherRow[2],
		Academy:      "General High School",
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
		ProfileImage: "",
		Grade:        teacherRow[3],
		Phone: teacherEntity.Phone{
			DialCode: "+972",
			Number:   teacherRow[1],
		},
	}

	_, err = dataSource.GetCollection("teacher").InsertOne(ctx, teacher)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(AddExcelRes{
			Status:         false,
			DevMessage:     "Failed to insert teacher: " + err.Error(),
			DisplayMessage: "Unable to save teacher data.",
		})
	}

	var students []interface{}

	for idx, row := range rows[3:] {
		if len(row) < 3 {
			continue
		}

		fullName := row[0]
		names := strings.SplitN(fullName, " ", 2)
		firstName := names[0]
		lastName := ""
		if len(names) > 1 {
			lastName = names[1]
		}

		var existingStudent studentEntity.Student
		err = dataSource.GetCollection("student").FindOne(ctx, bson.M{"phone.number": row[1]}).Decode(&existingStudent)
		if err == nil {
			return c.Status(400).JSON(AddExcelRes{
				Status:         false,
				DevMessage:     fmt.Sprintf("Student with phone number %s already exists (row %d).", row[1], idx+4),
				DisplayMessage: fmt.Sprintf("Student with phone number %s already exists (row %d).", row[1], idx+4),
			})
		}

		student := studentEntity.Student{
			ID:           primitive.NewObjectID(),
			FirstName:    firstName,
			LastName:     lastName,
			Phone:        studentEntity.Phone{DialCode: "+972", Number: row[1]},
			Email:        row[2],
			TeacherId:    teacher.ID,
			Grade:        teacher.Grade,
			ProfileImage: "",
			CreatedAt:    time.Now().UTC(),
			UpdatedAt:    time.Now().UTC(),
		}

		students = append(students, student)
	}

	if len(students) > 0 {
		_, err := dataSource.GetCollection("student").InsertMany(ctx, students)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(AddExcelRes{
				Status:         false,
				DevMessage:     "Failed to insert students: " + err.Error(),
				DisplayMessage: "Unable to save student data.",
			})
		}
	}

	return c.Status(fiber.StatusOK).JSON(AddExcelRes{
		Status:         true,
		DevMessage:     "Teacher and students added successfully",
		DisplayMessage: "Teacher and associated students have been added successfully.",
	})
}

// import (
// 	"blabber/dataAccess/dataSource"
// 	"blabber/dataAccess/entity/studentEntity"
// 	"context"
// 	"strings"
// 	"time"

// 	"github.com/gofiber/fiber/v2"
// 	"github.com/xuri/excelize/v2"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// )

// func AddData(c *fiber.Ctx) error {
// 	filePath := "General High School.xlsx"

// 	f, err := excelize.OpenFile(filePath)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
// 			"status":  false,
// 			"message": "Failed to open Excel file: " + err.Error(),
// 		})
// 	}
// 	defer f.Close()

// 	rows, err := f.GetRows(f.GetSheetName(0))
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
// 			"status":  false,
// 			"message": "Failed to read Excel rows: " + err.Error(),
// 		})
// 	}

// 	teacherObjId, _ := primitive.ObjectIDFromHex("66e90e491a7395784c1b1e05")

// 	for _, row := range rows[3:] {

// 		if len(row) < 3 {
// 			continue
// 		}

// 		fullName := row[0]
// 		names := strings.SplitN(fullName, " ", 2)
// 		firstName := names[0]
// 		lastName := ""
// 		if len(names) > 1 {
// 			lastName = names[1]
// 		}

// 		student := studentEntity.Student{
// 			ID:           primitive.NewObjectID(),
// 			FirstName:    firstName,
// 			LastName:     lastName,
// 			Phone:        studentEntity.Phone{DialCode: "+972", Number: row[1]},
// 			Email:        row[2],
// 			TeacherId:    teacherObjId,
// 			ProfileImage: "",
// 			CreatedAt:    time.Now().UTC(),
// 			UpdatedAt:    time.Now().UTC(),
// 		}

// 		_, err := dataSource.GetCollection("studentss").InsertOne(ctx, student)
// 		if err != nil {
// 			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
// 				"status":  false,
// 				"message": "Failed to insert student: " + err.Error(),
// 			})
// 		}
// 	}

// 	return c.Status(fiber.StatusOK).JSON(fiber.Map{
// 		"status":         true,
// 		"devMessage":     "Data added successfully",
// 		"displayMessage": "Students have been successfully added from Excel",
// 	})
// }
