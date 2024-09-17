package completeTask

// import (
// 	"blabber/dataAccess/dataSource"
// 	"blabber/dataAccess/entity/studentEntity"
// 	"context"
// 	"time"

// 	"github.com/gofiber/fiber/v2"
// 	"github.com/xuri/excelize/v2"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// )

// func AddData(c *fiber.Ctx) error {
// 	filePath := "Mekif Vav School.xlsx"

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

// 	teacherObjId, _ := primitive.ObjectIDFromHex("66e90e571a7395784c1b1e09")

// 	for _, row := range rows[3:] { 
		
// 		if len(row) < 3 {
// 			continue
// 		}

// 		student := studentEntity.Student{
// 			ID:           primitive.NewObjectID(),
// 			FirstName:    row[0],                     
// 			Phone:        studentEntity.Phone{DialCode: "+972", Number: row[1]}, 
// 			Email:        row[2],                      
// 			TeacherId:    teacherObjId,             
// 			ProfileImage: "",
// 			CreatedAt:    time.Now().UTC(),
// 			UpdatedAt:    time.Now().UTC(),
// 		}

// 		_, err := dataSource.GetCollection("students").InsertOne(context.TODO(), student)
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
