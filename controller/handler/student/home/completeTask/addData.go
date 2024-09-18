package completeTask

import (
	"blabber/dataAccess/dataSource"
	"blabber/dataAccess/entity/studentEntity"
	"context"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/xuri/excelize/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func AddData(c *fiber.Ctx) error {
	filePath := "General High School.xlsx"

	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to open Excel file: " + err.Error(),
		})
	}
	defer f.Close()

	rows, err := f.GetRows(f.GetSheetName(0))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to read Excel rows: " + err.Error(),
		})
	}

	teacherObjId, _ := primitive.ObjectIDFromHex("66e90e491a7395784c1b1e05")

	for _, row := range rows[3:] {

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

		student := studentEntity.Student{
			ID:           primitive.NewObjectID(),
			FirstName:    firstName,
			LastName:     lastName,
			Phone:        studentEntity.Phone{DialCode: "+972", Number: row[1]},
			Email:        row[2],
			TeacherId:    teacherObjId,
			ProfileImage: "",
			CreatedAt:    time.Now().UTC(),
			UpdatedAt:    time.Now().UTC(),
		}

		_, err := dataSource.GetCollection("studentss").InsertOne(context.TODO(), student)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  false,
				"message": "Failed to insert student: " + err.Error(),
			})
		}
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":         true,
		"devMessage":     "Data added successfully",
		"displayMessage": "Students have been successfully added from Excel",
	})
}
