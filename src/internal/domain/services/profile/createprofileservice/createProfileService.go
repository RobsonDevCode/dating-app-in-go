package createprofileservice

import (
    "context"
    "errors"
    "fmt"
    profiledomainmapper "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/mappers/profile"
    perstistencemapper "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/mappers/profile/perstistence"
    profilesmodels "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/models/profiles"
    profilewriter "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/profile"
    profilereader "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/profile/reader"
    "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/zones"
    "log/slog"
)

type CreateProfileService struct {
    profileWriter *profilewriter.ProfileWriter
    profileReader *profilereader.ProfileReader
    zonesReader   *zonesreader.ZoneReader
}

func NewCreateProfileService(pw *profilewriter.ProfileWriter, pr *profilereader.ProfileReader, zr *zonesreader.ZoneReader) *CreateProfileService {
    return &CreateProfileService{
        profileWriter: pw,
        profileReader: pr,
        zonesReader:   zr,
    }
}

func (c *CreateProfileService) Upsert(request *profilesmodels.ProfileModel, ctx context.Context) (*profilesmodels.ProfileModel, error) {
    exists, err := c.profileReader.Exists(request.Id, ctx)
    if err != nil {
        slog.Error("error checking if user exists", "error", err)
        return nil, err
    }

    var profileRegion string
    if !exists || request.Region == "" {
        r, err := c.zonesReader.GetRegionContainingPoint(request.Location.Longitude, request.Location.Latitude, ctx)
        if err != nil {
            return nil, fmt.Errorf("error getting region for user %s: %w", request.Id, err)
        }
        profileRegion = r.Name
    } else {
        profileRegion = request.Region
    }

    mappedProfile, err := perstistencemapper.MapProfileToPersistence(request, profileRegion)
    if err != nil {
        return nil, errors.Join(fmt.Errorf("error mapping request"), err)
    }

    response, err := c.profileWriter.Upsert(mappedProfile, ctx)
    if err != nil {
        return nil, err
    }

    result, err := profiledomainmapper.MapProfileToDomain(response)
    if err != nil {
        return nil, err
    }

    return result, nil
}
