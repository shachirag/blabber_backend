package otp

import (
	"context"
	"errors"
	"blabber/dataAccess/dataSource"
	"blabber/dataAccess/entity/otpEntity"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func UpInsertOtp(otpDetails otpEntity.OtpEntity) error {
	otpColl := dataSource.GetCollection("otp")

	// Create the OTP document
	filter := bson.M{
		"phone.dialCode": otpDetails.Phone.DialCode,
		"phone.number":otpDetails.Phone.Number,
	}
	update := bson.M{
		"$set": otpDetails,
	}
	upsert := true
	// Perform the insert operation
	_, err := otpColl.UpdateOne(context.Background(), filter, update, &options.UpdateOptions{Upsert: &upsert})
	if err != nil {
		return errors.New("failed to insert OTP: " + err.Error())
	}

	return nil
}
