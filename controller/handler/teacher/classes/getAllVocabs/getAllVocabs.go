package getallvocabs

import (
	"blabber/dataAccess/dataSource"
	vocabEntity "blabber/dataAccess/entity/vocabs"
	"context"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

var ctx = context.Background()

// @Summary Fetch vocabs
// @Description Fetch vocabs
// @Tags teacher
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Produce json
// @Success 200 {object} GetVocabsResModel
// @Router /api/teacher/get-vocabs [get]
func FetchVocabs(c *fiber.Ctx) error {
	vocabsColl := dataSource.GetCollection("vocabulary")

	filter := bson.M{}

	cursor, err := vocabsColl.Find(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(GetVocabsResModel{
			Status:         false,
			DevMessage:     "Failed to fetch vocabs data: " + err.Error(),
			DisplayMessage: "Failed to fetch vocabs data",
		})
	}
	defer cursor.Close(ctx)

	var vocabsData []VocabsData

	for cursor.Next(ctx) {
		var vocabData vocabEntity.VocabEntity
		if err := cursor.Decode(&vocabData); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(GetVocabsResModel{
				Status:         false,
				DevMessage:     "Failed to decode vocabs data: " + err.Error(),
				DisplayMessage: "Failed to decode vocabs data",
			})
		}

		var vocabs []Vocabs
		for _, vocab := range vocabData.Vocabulary {
			vocabs = append(vocabs, Vocabs{
				Name:        vocab.Name,
				Description: vocab.Description,
			})
		}

		vocabsData = append(vocabsData, VocabsData{
			Topic:  vocabData.Topic,
			Image:  vocabData.Image,
			Vocabs: vocabs,
		})
	}

	if len(vocabsData) == 0 {
		return c.Status(fiber.StatusOK).JSON(GetVocabsResModel{
			Status:         false,
			DevMessage:     "No vocabs data found.",
			DisplayMessage: "No vocabs data found.",
		})
	}

	return c.Status(fiber.StatusOK).JSON(GetVocabsResModel{
		Status:         true,
		DevMessage:     "Successfully fetched vocabs",
		DisplayMessage: "Successfully fetched vocabs",
		Data:           vocabsData,
	})
}
