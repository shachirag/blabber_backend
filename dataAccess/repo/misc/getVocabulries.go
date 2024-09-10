package misc

import (
	"blabber/dataAccess/dataSource"
	miscEntity "blabber/dataAccess/entity/misc"
	"context"
	"errors"
	"regexp"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func GetVocabulriesDocument(search string) (*miscEntity.VocabulriesMiscEntity, error) {
	filter := bson.M{
		"_id": "vocabulary",
	}

	collection := dataSource.GetCollection("misc")

	var vocabulriesMisc miscEntity.VocabulriesMiscEntity

	err := collection.FindOne(context.TODO(), filter).Decode(&vocabulriesMisc)
	if err == mongo.ErrNoDocuments {
		return nil, errors.New("vocabulriesMisc document not found")
	} else if err != nil {
		return nil, err
	}

	if search != "" {
		filteredVocabulries := filterVocabulries(vocabulriesMisc.Vocabulries, search)
		vocabulriesMisc.Vocabulries = filteredVocabulries
	}

	return &vocabulriesMisc, nil
}

// filterVocabulries filters the vocabulries array based on the search query using regex
func filterVocabulries(vocabulries []string, search string) []string {
	var result []string

	// Compile the regex with case-insensitive flag
	regex, err := regexp.Compile("(?i)" + regexp.QuoteMeta(search))
	if err != nil {
		return result
	}

	for _, vocab := range vocabulries {
		if regex.MatchString(vocab) {
			result = append(result, vocab)
		}
	}
	return result
}
