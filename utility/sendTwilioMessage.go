package utility

import (
	"errors"
	"fmt"

	"os"

	"github.com/twilio/twilio-go"

	verify "github.com/twilio/twilio-go/rest/verify/v2"
)

func StringIsEmpty(s string) bool {
	return s == ""
}

func SendSmsTWilio(phone string) error {

	serviceID, hasServiceId := os.LookupEnv("Twilio_service_ID")
	if !hasServiceId || StringIsEmpty(serviceID) {
		return errors.New("set Twilio_service_ID environment variable")
	}
	// message_data, _ := os.LookupEnv("MESSAGE_ENV")

	// if message_data != "true" {
	// 	fmt.Println("Skipping SMS sending as MESSAGE_ENV is not 'true'")
	// 	return nil
	// }

	client := twilio.NewRestClient()

	params := &verify.CreateVerificationParams{}
	// params.SetFrom("+972529264648")
	params.SetTo(phone)
	params.SetChannel("sms")

	resp, err := client.VerifyV2.CreateVerification(serviceID, params)
	if err != nil {
		fmt.Println("Error sending SMS:", err)
		return err
	}

	if resp.Status != nil {
		fmt.Println(*resp.Status)
	} else {
		fmt.Println(resp.Status)
	}

	return nil
}

func VerifyOtpTwilio(otp string, phone string) (string, error) {
    serviceID, hasServiceId := os.LookupEnv("Twilio_service_ID")
    if !hasServiceId || StringIsEmpty(serviceID) {
        return "", errors.New("set Twilio_service_ID environment variable")
    }

    client := twilio.NewRestClient()

    params := &verify.CreateVerificationCheckParams{}
    params.SetTo(phone)
    params.SetCode(otp)

    resp, err := client.VerifyV2.CreateVerificationCheck(serviceID, params)
    if err != nil {
        return "", errors.New("OTP mismatch, please try again: " + err.Error())
    }

    if resp == nil {
        return "", errors.New("received a nil response from Twilio")
    }

    if resp.Status != nil && *resp.Status == "approved" {
        fmt.Println("OTP verification successful")
        return *resp.Status, nil
    }

    return "", errors.New("OTP verification failed, status: " + *resp.Status)
}


// func SendTwilioMessage(phone string, date string, time string, businessName string) (string, error) {
// 	serviceID, hasServiceId := os.LookupEnv("Twilio_service_ID")
// 	if !hasServiceId || StringIsEmpty(serviceID) {
// 		return "", errors.New("Set Twilio_service_ID environment variable")
// 	}
// 	client := twilio.NewRestClient()

// 	// messageBody := fmt.Sprintf("Hi there, your appointment is scheduled on %s at time %s, venue %s.", date, time, businessName)
// 	messageBody := fmt.Sprintf("Hi there, your appointment is scheduled on %s at time %s, venue %s.", date, time, businessName)
// 	fmt.Println("message body ----- ", messageBody)
// 	params := &api.CreateMessageParams{}
// 	params.SetFrom("+972524278042")
// 	params.SetBody(messageBody)
// 	params.SetTo(phone)

// 	resp, err := client.Api.CreateMessage(params)
// 	if err != nil {
// 		fmt.Println(err.Error())
// 	} else {
// 		if resp.Sid != nil {
// 			fmt.Println(*resp.Sid)
// 		} else {
// 			fmt.Println(resp.Sid)
// 		}
// 	}
// 	return "", nil
// }

// func SendTwilioMessageOne(phone string, date string, time string, businessName string, appointmentLink string) (string, error) {
// 	serviceID, hasServiceId := os.LookupEnv("Twilio_service_ID")
// 	if !hasServiceId || StringIsEmpty(serviceID) {
// 		return "", errors.New("Set Twilio_service_ID environment variable")
// 	}
// 	client := twilio.NewRestClient()
// 	// fmt.Println("8888888", phone)
// 	messageBody := fmt.Sprintf("Hi there, your appointment is with in an hour %s at time %s, venue %s.\nConfirm your appointment here: %s", date, time, businessName, appointmentLink)
// 	// fmt.Println("-=-=-=-=", messageBody)
// 	params := &api.CreateMessageParams{}
// 	params.SetFrom("+972529264648")
// 	params.SetBody(messageBody)
// 	params.SetTo(phone)

// 	resp, err := client.Api.CreateMessage(params)
// 	if err != nil {
// 		fmt.Println(err.Error())
// 	} else {
// 		if resp.Sid != nil {
// 			fmt.Println(*resp.Sid)
// 		} else {
// 			fmt.Println(resp.Sid)
// 		}
// 	}
// 	return "", nil
// }

// func SendDeleteTwilioMessage(phone string, date string, time string, businessName string) (string, error) {
// 	serviceID, hasServiceId := os.LookupEnv("Twilio_service_ID")
// 	if !hasServiceId || StringIsEmpty(serviceID) {
// 		return "", errors.New("Set Twilio_service_ID environment variable")
// 	}
// 	client := twilio.NewRestClient()

// 	messageBody := fmt.Sprintf("Hi there, appointment on %s at %s has been canceled by %s.", date, time, businessName)

// 	params := &api.CreateMessageParams{}
// 	params.SetFrom("+972529264648")
// 	params.SetBody(messageBody)
// 	params.SetTo(phone)

// 	resp, err := client.Api.CreateMessage(params)
// 	if err != nil {
// 		fmt.Println(err.Error())
// 	} else {
// 		if resp.Sid != nil {
// 			fmt.Println(*resp.Sid)
// 		} else {
// 			fmt.Println(resp.Sid)
// 		}
// 	}
// 	return "", nil
// }

// func SendTwilioMessageBusiness(phone string, date string, time string, customerName string) (string, error) {
// 	serviceID, hasServiceId := os.LookupEnv("Twilio_service_ID")
// 	if !hasServiceId || StringIsEmpty(serviceID) {
// 		return "", errors.New("Set Twilio_service_ID environment variable")
// 	}
// 	client := twilio.NewRestClient()

// 	messageBody := fmt.Sprintf("Hi there, %s booked an appointment on.%s at %s.", customerName, date, time)

// 	params := &api.CreateMessageParams{}
// 	params.SetFrom("+972529264648")
// 	params.SetBody(messageBody)
// 	params.SetTo(phone)

// 	resp, err := client.Api.CreateMessage(params)
// 	if err != nil {
// 		fmt.Println(err.Error())
// 	} else {
// 		if resp.Sid != nil {
// 			fmt.Println(*resp.Sid)
// 		} else {
// 			fmt.Println(resp.Sid)
// 		}
// 	}
// 	return "", nil
// }

// func SendCancelAppointment(phone string, date string, time string, businessName string) (string, error) {
// 	serviceID, hasServiceId := os.LookupEnv("Twilio_service_ID")
// 	if !hasServiceId || StringIsEmpty(serviceID) {
// 		return "", errors.New("Set Twilio_service_ID environment variable")
// 	}
// 	client := twilio.NewRestClient()

// 	messageBody := fmt.Sprintf("Hi there, we apologize to inform you that your appointment has been canceled for date %s at %s, with %s.", date, time, businessName)

// 	params := &api.CreateMessageParams{}
// 	params.SetFrom("+972529264648")
// 	params.SetBody(messageBody)
// 	params.SetTo(phone)

// 	resp, err := client.Api.CreateMessage(params)
// 	if err != nil {
// 		fmt.Println(err.Error())
// 	} else {
// 		if resp.Sid != nil {
// 			fmt.Println(*resp.Sid)
// 		} else {
// 			fmt.Println(resp.Sid)
// 		}
// 	}
// 	return "", nil
// }
