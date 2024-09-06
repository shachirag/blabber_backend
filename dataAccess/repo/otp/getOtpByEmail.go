package otp

import (
	"blabber/dataAccess/dataSource"
	"blabber/dataAccess/entity/otpEntity"
	"context"

	"go.mongodb.org/mongo-driver/bson"
)

func GetOtpByPhoneNumber(dialCode, phoneNumber string) (*otpEntity.OtpEntity, error) {
	var otpres *otpEntity.OtpEntity
	otpColl := dataSource.GetCollection("otp")

	filter := bson.M{
		"phone.dialCode": dialCode,
		"phone.number":   phoneNumber,
	}

	err := otpColl.FindOne(context.Background(), filter).Decode(&otpres)
	if err != nil {
		return nil, err
	}

	return otpres, err
}
