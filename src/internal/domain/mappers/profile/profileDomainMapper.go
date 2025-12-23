package profiledomainmapper

import (
	"encoding/json"
	"github.com/RobsonDevCode/hinge-but-better/src/api/contracts/location"
	"github.com/RobsonDevCode/hinge-but-better/src/api/contracts/profile"
	locationmodel "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/models/location"
	profilesmodels "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/models/profiles"
	promptsmodel "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/models/prompts"
	profilecontract "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/models/profile"
)

func MapCreateProfileToDomain(request *profile.CreateProfileRequest) *profilesmodels.ProfileModel {
	return &profilesmodels.ProfileModel{
		Id:              request.Id,
		Name:            request.Name,
		Age:             request.Age,
		Gender:          request.Gender,
		Sexuality:       request.Sexuality,
		Location:        *MapLocationToDomain(request.Location),
		Starters:        MapPromptToDomain(request.Starters),
		Mains:           MapPromptToDomain(request.Mains),
		Sides:           MapPromptToDomain(request.Sides),
		GuiltyPleasures: MapPromptToDomain(request.GuiltyPleasures),
	}
}

func MapProfileToDomain(p *profilecontract.Profile) (*profilesmodels.ProfileModel, error) {
	starters, err := MapPromptsFromJson(p.Starters)
	if err != nil {
		return nil, err
	}

	mains, err := MapPromptsFromJson(p.Mains)
	if err != nil {
		return nil, err
	}

	sides, err := MapPromptsFromJson(p.Sides)
	if err != nil {
		return nil, err
	}

	guiltyPleasures, err := MapPromptsFromJson(p.GuiltyPleasures)
	if err != nil {
		return nil, err
	}

	return &profilesmodels.ProfileModel{
		Id:        p.Id,
		Name:      p.Name,
		Gender:    p.Gender,
		Sexuality: p.Sexuality,
		Age:       p.Age,
		Location: locationmodel.LocationModel{
			Longitude: p.Longitude,
			Latitude:  p.Latitude,
		},
		Region:          p.County,
		Starters:        starters,
		Mains:           mains,
		Sides:           sides,
		GuiltyPleasures: guiltyPleasures,
		CreatedAt:       p.CreatedAt,
		UpdatedAt:       p.UpdatedAt,
	}, nil
}
func MapLocationToDomain(l location.Location) *locationmodel.LocationModel {
	return &locationmodel.LocationModel{
		Longitude: l.Longitude,
		Latitude:  l.Latitude,
	}
}

func MapPromptToDomain(prompts profile.Prompts) []promptsmodel.Prompt {
	p := make([]promptsmodel.Prompt, 0)
	for _, prompt := range prompts {
		p = append(p, promptsmodel.Prompt{
			Title:  prompt.Title,
			Answer: prompt.Answer,
		})
	}
	return p
}

func MapPromptsFromJson(message json.RawMessage) ([]promptsmodel.Prompt, error) {
	var prompts []promptsmodel.Prompt
	if err := json.Unmarshal(message, &prompts); err != nil {
		return nil, err
	}

	return prompts, nil
}
