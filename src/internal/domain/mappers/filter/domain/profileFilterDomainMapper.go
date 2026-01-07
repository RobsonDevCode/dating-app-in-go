package profilefilterdomainmapper

import (
    "github.com/RobsonDevCode/hinge-but-better/src/api/contracts/filters"
    domainFilter "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/models/filters"
)

func MapProfileFilterToDomain(filter filters.ProfileFilter) domainFilter.ProfileFilterModel {
    return domainFilter.ProfileFilterModel{
        Id:        filter.Id,
        Name:      filter.Name,
        Range:     filter.Range,
        Gender:    filter.Gender,
        Sexuality: filter.Sexuality,
    }
}
