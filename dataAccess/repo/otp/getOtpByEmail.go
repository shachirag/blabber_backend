package otp

import (
	"blabber/dataAccess/dataSource"
	"blabber/dataAccess/entity/otpEntity"
	"blabber/utility"
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func GetOtpByPhoneNumber(dialCode, phoneNumber string) (*otpEntity.OtpEntity, error) {
	var otpres *otpEntity.OtpEntity
	otpColl := dataSource.GetCollection("otp")
	// Define the filter to find the document with the given phone number
	filter := bson.M{"phone.dialCode": phoneNumber,
		"phone.number": phoneNumber}
	err := otpColl.FindOne(context.Background(), filter).Decode(&otpres)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, utility.ErrNotFound
		}
		return nil, err
	}

	return otpres, err
}
