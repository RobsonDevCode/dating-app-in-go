package profile

import (
	"github.com/RobsonDevCode/hinge-but-better/src/api/contracts/location"
	"github.com/google/uuid"
	"strings"
)

type CreateProfileRequest struct {
	Id              uuid.UUID         `json:"id"`
	Name            string            `json:"name"`
	Gender          string            `json:"gender"`
	Sexuality       string            `json:"sexuality"`
	Age             int               `json:"age"`
	County          *string           `json:"county"`
	Location        location.Location `json:"location"`
	Starters        Prompts           `json:"starters"`
	Mains           Prompts           `json:"mains"`
	Sides           Prompts           `json:"sides"`
	GuiltyPleasures Prompts           `json:"guiltyPleasures"`
}

const (
	Male   = "male"
	Female = "female"
)

func (r *CreateProfileRequest) ValidateRequest() []string {
	validationErrors := make([]string, 0)

	if r.Id == uuid.Nil {
		validationErrors = append(validationErrors, "id cannot be empty")
	}

	if r.Name == "" {
		validationErrors = append(validationErrors, "name cannot be empty")
	}

	nameLength := len(r.Name)
	if nameLength <= 1 || nameLength >= 100 {
		validationErrors = append(validationErrors, "name characters should be between 1 and 100")
	}

	genderToLower := strings.ToLower(r.Gender)
	if genderToLower != Male && genderToLower != Female {
		validationErrors = append(validationErrors, "gender must be either male or female")
	}

	if !IsSupportedSexuality(r.Sexuality) {
		validationErrors = append(validationErrors, "preference must be hetrosexual, bisexual, gay, lesbian")
	}

	if r.Age > 150 || r.Age < 18 {
		validationErrors = append(validationErrors, "age is invalid, age must be between 18 and 150")
	}

	locationValidationErrors := r.Location.Validate()
	if len(locationValidationErrors) > 0 {
		validationErrors = append(validationErrors, locationValidationErrors...)
	}

	starterValidationErrors := r.Starters.ValidateMany()
	if len(starterValidationErrors) > 0 {
		validationErrors = append(validationErrors, starterValidationErrors...)
	}

	mainValiationErrors := r.Mains.ValidateMany()
	if len(mainValiationErrors) > 0 {
		validationErrors = append(validationErrors, mainValiationErrors...)
	}

	sidesValidationErrors := r.Sides.ValidateMany()
	if len(sidesValidationErrors) > 0 {
		sidesValidationErrors = append(validationErrors, sidesValidationErrors...)
	}

	gpValidationErrors := r.GuiltyPleasures.ValidateMany()
	if len(gpValidationErrors) > 0 {
		gpValidationErrors = append(validationErrors, gpValidationErrors...)
	}

	return validationErrors
}

func IsSupportedSexuality(sexuailty string) bool {
	switch sexuailty {
	case "hetrosexual", "bisexual", "gay", "lesbian":
		return true
	default:
		return false
	}
}
