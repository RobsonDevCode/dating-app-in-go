package awsConnectionFactory

import (
	"context"
	configuration "github.com/RobsonDevCode/hinge-but-better/src/api/config"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"log/slog"
)

type AwsClient struct {
	Client     *s3.Client
	BucketName *string
}

func NewProfileS3Bucket(config *configuration.Config) (*AwsClient, error) {
	cfg, err := awsconfig.LoadDefaultConfig(context.Background(),
		awsconfig.WithRegion(config.AWS.Region),
		awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			config.AWS.AccessKey, config.AWS.SecretKey, "")))
	if err != nil {
		slog.Error("error adding aws", "error", err)
		return nil, err
	}

	client := s3.NewFromConfig(cfg)

	return &AwsClient{
		Client:     client,
		BucketName: &config.AWS.ProfileImageBucketName,
	}, nil
}
