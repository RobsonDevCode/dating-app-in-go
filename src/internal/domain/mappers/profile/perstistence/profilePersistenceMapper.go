package perstistencemapper

import (
	"encoding/json"
	profilesmodels "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/models/profiles"
	"github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/models/profile"
	"time"
)

func MapProfileToPersistence(request *profilesmodels.ProfileModel, region string) (*profilecontract.Profile, error) {
	starters, err := json.Marshal(request.Starters)
	if err != nil {
		return nil, err
	}

	mains, err := json.Marshal(request.Mains)
	if err != nil {
		return nil, err
	}

	sides, err := json.Marshal(request.Sides)
	if err != nil {
		return nil, err
	}

	guiltyPleasures, err := json.Marshal(request.GuiltyPleasures)

	return &profilecontract.Profile{
		Id:              request.Id,
		Name:            request.Name,
		Age:             request.Age,
		Gender:          request.Gender,
		Sexuality:       request.Sexuality,
		Longitude:       request.Location.Longitude,
		Latitude:        request.Location.Latitude,
		County:          region,
		Starters:        starters,
		Mains:           mains,
		Sides:           sides,
		GuiltyPleasures: guiltyPleasures,
		CreatedAt:       time.Now().UTC(),
		UpdatedAt:       time.Now().UTC(),
	}, nil
}
