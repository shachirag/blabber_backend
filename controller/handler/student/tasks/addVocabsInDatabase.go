package tasks

import (
	"blabber/dataAccess/dataSource"
	vocabEntity "blabber/dataAccess/entity/vocabs"
	"context"
	"encoding/json"
	"os"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func AddVocabsInDatabase(c *fiber.Ctx) error {
	// Read the JSON file
	filePath := "definitions.json"
	fileContent, err := os.ReadFile(filePath)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(AddVocabsInDatabaseRes{
			Status:         false,
			DevMessage:     "Internal server error: " + err.Error(),
			DisplayMessage: "There's an issue while fetching the vocabulary file!",
		})
	}

	// Parse JSON content into a map
	var vocabData map[string]map[string]string
	err = json.Unmarshal(fileContent, &vocabData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(AddVocabsInDatabaseRes{
			Status:         false,
			DevMessage:     "Failed to parse JSON: " + err.Error(),
			DisplayMessage: "Failed to parse vocabulary data!",
		})
	}

	// Iterate through topics and save them in the database
	for topic, vocabs := range vocabData {
		var vocabList []vocabEntity.Vocabulary
		for name, description := range vocabs {
			vocabList = append(vocabList, vocabEntity.Vocabulary{
				Name:        name,
				Description: description,
			})
		}

		// Create a vocab entity
		vocabDoc := vocabEntity.VocabEntity{
			ID:         primitive.NewObjectID(),
			Topic:      topic,
			Vocabulary: vocabList,
		}

		// Insert the vocab entity into the database
		_, err := dataSource.GetCollection("vocabulary").InsertOne(context.Background(), vocabDoc)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(AddVocabsInDatabaseRes{
				Status:         false,
				DevMessage:     "Failed to add vocab data: " + err.Error(),
				DisplayMessage: "Failed to save vocabulary for topic: " + topic,
			})
		}
	}

	// Return a success response
	return c.Status(fiber.StatusOK).JSON(AddVocabsInDatabaseRes{
		Status:         true,
		DevMessage:     "Vocabulary data added successfully",
		DisplayMessage: "Vocabulary data added successfully",
	})
}
