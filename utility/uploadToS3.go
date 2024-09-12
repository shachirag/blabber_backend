package utility

import (
	"blabber/dataAccess/dataSource"
	"context"
	"fmt"
	"os"

	"mime/multipart"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func UploadToS3(fName string, file multipart.File) (string, error) {
	fmt.Println("File name:", fName)
	fmt.Println("File:", file)

	s3BucketName := os.Getenv("S3_BUCKET_NAME")
	uploader := dataSource.GetS3Uploader()

	u, err := uploader.Upload(context.Background(), &s3.PutObjectInput{
		Bucket: aws.String(s3BucketName),
		Key:    aws.String(fName),
		Body:   file,
		ACL:    "public-read",
	})

	if err != nil {
		fmt.Println("S3 Upload Error:", err)
		return "", err
	}

	return u.Location, nil
}
