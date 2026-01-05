package profileimagereaderservice

import (
    "context"
    "fmt"
    "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/models/image"
    profilepicturereader "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/aws/images/reader"
    profilereader "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/profile/reader"
    "github.com/google/uuid"
    "log/slog"
)

type ProfileImageReaderService struct {
    profileReader      *profilereader.ProfileReader
    profileImageReader *profilepicturereader.ProfilePictureReader
}

func NewProfileImageReaderService(pr *profilereader.ProfileReader, pi *profilepicturereader.ProfilePictureReader) *ProfileImageReaderService {
    return &ProfileImageReaderService{
        profileReader:      pr,
        profileImageReader: pi,
    }
}

func (s *ProfileImageReaderService) GetImage(id uuid.UUID, name string, ctx context.Context) (*image.ImageModel, error) {
    exists, err := s.profileReader.Exists(id, ctx)
    if err != nil {
        return nil, fmt.Errorf("error checking user exists: %v", err)
    }

    if !exists {
        return nil, fmt.Errorf("user not found")
    }

    key := fmt.Sprintf("%s/%s", id, name)
    imageOutput, err := s.profileImageReader.GetByKey(key, ctx)
    if err != nil {
        slog.Error("error getting image by key", "error", err)
        return nil, fmt.Errorf("error getting image by key: %v", err)
    }

    if imageOutput == nil {
        return nil, nil
    }

    return &image.ImageModel{
        Stream:        imageOutput.Body,
        Type:          imageOutput.ContentType,
        ContentLength: imageOutput.ContentLength,
    }, nil
}
