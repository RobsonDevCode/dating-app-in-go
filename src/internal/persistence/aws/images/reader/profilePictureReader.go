package profilepicturereader

import (
	"context"
	"errors"
	"github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/connections/awsConnectionFactory"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/google/uuid"
	"log/slog"
	"path/filepath"
	"strings"
)

type ProfilePictureReader struct {
	clientFactory *awsConnectionFactory.AwsClient
}

func NewProfilePictureReader(c *awsConnectionFactory.AwsClient) *ProfilePictureReader {
	return &ProfilePictureReader{
		clientFactory: c,
	}
}

func (r *ProfilePictureReader) GetByKey(key string, ctx context.Context) (*s3.GetObjectOutput, error) {
	result, err := r.clientFactory.Client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: r.clientFactory.BucketName,
		Key:    &key,
	})

	if err != nil {
		var notFound *types.NoSuchKey
		if errors.As(err, &notFound) {
			slog.Error("Key not found", "key", err)
			return nil, nil
		}
		slog.Error("error geting image from s3 buckey", "key", key)
		return nil, err
	}

	return result, nil
}

func (r *ProfilePictureReader) GetAll(id uuid.UUID, ctx context.Context) ([]string, error) {
	var _, imageNames []string
	for {
		output, err := r.clientFactory.Client.ListObjectsV2(ctx, &s3.ListObjectsV2Input{
			Bucket: r.clientFactory.BucketName,
			Prefix: aws.String(id.String()),
		})
		if err != nil {
			return nil, err
		}

		for _, image := range output.Contents {
			trimmedName := strings.TrimSuffix(*image.Key, filepath.Ext(*image.Key))
			imageNames = append(imageNames, trimmedName)
		}

		if !aws.ToBool(output.IsTruncated) {
			break
		}
	}

	return imageNames, nil
}
