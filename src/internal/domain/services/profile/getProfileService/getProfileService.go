package getprofileservice

import (
    "context"
    "fmt"
    profiledomainmapper "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/mappers/profile"
    profilesmodels "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/models/profiles"
    profilepicturereader "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/aws/images/reader"
    profilecontract "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/models/profile"
    profilereader "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/profile/reader"
    "github.com/google/uuid"
    "golang.org/x/sync/errgroup"
    "log/slog"
)

type GetProfileService struct {
    profileReader        *profilereader.ProfileReader
    profilePictureReader *profilepicturereader.ProfilePictureReader
    baseApiUrl           *string
}

type Result struct {
    Data any
    Err  error
}

func NewGetProfileService(pr *profilereader.ProfileReader,
    ppr *profilepicturereader.ProfilePictureReader,
    baseApiUrl *string) *GetProfileService {
    return &GetProfileService{
        profileReader:        pr,
        profilePictureReader: ppr,
        baseApiUrl:           baseApiUrl,
    }
}

func (s *GetProfileService) GetById(id uuid.UUID, ctx context.Context) (*profilesmodels.ProfileModel, error) {
    exists, err := s.profileReader.Exists(id, ctx)
    if err != nil {
        slog.Error("error checking if user exists", "user", id, "error", err)
        return nil, err
    }

    if !exists {
        slog.Error("user does not exists", "user", id, "error", err)
        return nil, nil
    }

    var (
        imageNames []string
        profile    *profilecontract.Profile
    )

    group, gCtx := errgroup.WithContext(ctx)

    group.Go(func() error {
        var funcErr error
        imageNames, funcErr = s.profilePictureReader.GetAll(id, gCtx)
        return funcErr
    })
    group.Go(func() error {
        var funcErr error
        profile, funcErr = s.profileReader.GetById(id, gCtx)
        return funcErr
    })

    if err := group.Wait(); err != nil {
        return nil, fmt.Errorf("failed getting profile %s: %w", id, err)
    }

    if profile == nil {
        return nil, nil
    }

    domainProfile, err := profiledomainmapper.MapProfileToDomain(profile)
    if err != nil {
        return nil, fmt.Errorf("failed to map profile to domain for user %s: %v", id, err)
    }

    var imageUrls []string
    for _, name := range imageNames {
        name = fmt.Sprintf("%s/profile-picture/%s", *s.baseApiUrl, name)
        imageUrls = append(imageUrls, name)
    }

    domainProfile.ImageUrls = imageUrls
    return domainProfile, nil
}
