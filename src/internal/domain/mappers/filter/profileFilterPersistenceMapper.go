package profilefilterpersistencemapper

import (
    "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/models/filters"
    profilefilters "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/models/persistencefilters/profile"
)

func MapProfileFilterToPersistence(filter *filters.ProfileFilterModel, counties []string) *profilefilters.ProfileFilters {
    return &profilefilters.ProfileFilters{
        Id:        filter.Id,
        Name:      filter.Name,
        Gender:    filter.Gender,
        Sexuality: filter.Sexuality,
        Counties:  counties,
    }
}
