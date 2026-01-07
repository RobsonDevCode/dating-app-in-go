package profilesmodels

import (
	locationmodel "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/models/location"
	promptsmodel "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/models/prompts"
	"github.com/google/uuid"
	"time"
)

type ProfileModel struct {
	Id              uuid.UUID
	Name            string
	Gender          string
	Sexuality       string
	Age             int
	Location        locationmodel.LocationModel
	Region          string
	ImageUrls       []string
	Range           float32
	Starters        []promptsmodel.Prompt
	Mains           []promptsmodel.Prompt
	Sides           []promptsmodel.Prompt
	GuiltyPleasures []promptsmodel.Prompt
	CreatedAt       time.Time
	UpdatedAt       time.Time
}
