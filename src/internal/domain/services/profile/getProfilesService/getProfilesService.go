package getprofilesservice

import (
    "context"
    profilesmodels "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/models/profiles"
    profilereader "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/profile/reader"
    "github.com/google/uuid"
)

type GetProfileService struct {
    pr *profilereader.ProfileReader
}

func Get(id *uuid.UUID,, ctx context.Context) ([]profilesmodels.ProfileModel, error) {
    if id == nil {

    }

    return nil, nil
}
