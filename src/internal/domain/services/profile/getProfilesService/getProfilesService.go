package getprofilesservice

import (
    "context"
    "fmt"
    profilefilterpersistencemapper "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/mappers/filter"
    profiledomainmapper "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/mappers/profile"
    "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/models/filters"
    profilesmodels "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/models/profiles"
    "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/models/persistencefilters"
    profilereader "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/profile/reader"
    zonesreader "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/zones"
    "log/slog"
)

type GetProfilesService struct {
    profileReader *profilereader.ProfileReader
    zoneReader    *zonesreader.ZoneReader
}

func NewGetProfilesService(profileReader *profilereader.ProfileReader, zoneReader *zonesreader.ZoneReader) *GetProfilesService {
    return &GetProfilesService{
        profileReader: profileReader,
        zoneReader:    zoneReader,
    }
}

func (s *GetProfilesService) GetAll(filter filters.ProfileFilterModel,
    pageFilter filters.PaginationModel, ctx context.Context) ([]profilesmodels.ProfileModel, int, error) {
    pagination := persistencefilters.PagingFilter{
        Page: pageFilter.Page,
        Size: pageFilter.Size,
    }

    var profiles []profilesmodels.ProfileModel
    mappedFilter := profilefilterpersistencemapper.MapProfileFilterToPersistence(&filter, nil)
    if filter.Id == nil {
        resposne, totalCount, err := s.profileReader.GetAll(mappedFilter, pagination, ctx)
        if err != nil {
            return nil, 0, fmt.Errorf("error getting all on profiles service: %v", err)
        }
        profiles, err = profiledomainmapper.MapProfilesToDomain(resposne)
        return profiles, totalCount, nil
    }

    user, err := s.profileReader.GetById(*filter.Id, ctx)
    if err != nil {
        return nil, 0, fmt.Errorf("error getting user %s: %v", *filter.Id, err)
    }
    if user == nil {
        slog.Warn("user does not exist", "user", *filter.Id)
        return make([]profilesmodels.ProfileModel, 0), 0, nil
    }

    if filter.Range != nil {
        user.Range = *filter.Range
    }

    zones, err := s.zoneReader.GetInRange(user.Longitude, user.Latitude, user.Range, ctx)
    if err != nil {
        return nil, 0, fmt.Errorf("error getting counties in range of user %s, error: %v", filter.Id, err)
    }

    var counties []string
    for _, zone := range zones {
        counties = append(counties, zone.Name)
    }
    mappedFilter.Counties = counties

    response, totalCount, err := s.profileReader.GetAll(mappedFilter, pagination, ctx)
    if err != nil {
        slog.Error("error getting profiles with filtes", "filters", mappedFilter)
        return nil, 0, fmt.Errorf("error getting profiles with filters, %v error: %v", mappedFilter, err)
    }

    profiles, err = profiledomainmapper.MapProfilesToDomain(response)
    return profiles, totalCount, nil
}
