package profilepicturewriter

import (
    "context"
    "fmt"
    "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/connections/awsConnectionFactory"
    "github.com/aws/aws-sdk-go-v2/aws"
    "github.com/aws/aws-sdk-go-v2/service/s3"
    "mime/multipart"
)

type ProfilePictureWriter struct {
    s3Client *awsConnectionFactory.AwsClient
}

func NewProfilePictureWriter(s3 *awsConnectionFactory.AwsClient) *ProfilePictureWriter {
    return &ProfilePictureWriter{
        s3Client: s3,
    }
}

func (w *ProfilePictureWriter) Upload(key string, photo *multipart.FileHeader, ctx context.Context) error {
    if photo == nil {
        return fmt.Errorf("error cannot uplaod nil photo")
    }

    file, err := photo.Open()
    if err != nil {
        return fmt.Errorf("error opening")
    }
    defer file.Close()

    _, err = w.s3Client.Client.PutObject(ctx, &s3.PutObjectInput{
        Bucket:        w.s3Client.BucketName,
        Key:           &key,
        Body:          file,
        ContentType:   aws.String(photo.Header.Get("Content-Type")),
        ContentLength: aws.Int64(photo.Size),
    })

    return err
}
