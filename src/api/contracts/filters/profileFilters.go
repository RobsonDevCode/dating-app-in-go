package filters

import (
	"github.com/RobsonDevCode/hinge-but-better/src/api/contracts/profile"
	"github.com/google/uuid"
	"log/slog"
	"net/url"
	"strconv"
)

type ProfileFilter struct {
	Id        *uuid.UUID
	Name      *string
	Range     *float32
	Gender    *string
	Sexuality *string
}

func ParseProfileFilters(query *url.Values) (*ProfileFilter, []string) {
	slog.Info("Paring profile")
	var validationErros []string
	result := &ProfileFilter{
		Id:        nil,
		Name:      nil,
		Range:     nil,
		Gender:    nil,
		Sexuality: nil,
	}

	idStr := query.Get("id")
	if idStr != "" {
		id, err := uuid.Parse(idStr)
		if err != nil {
			slog.Error("invalid id", "error", err)
			validationErros = append(validationErros, "id invalid, must be a valid uuid")
		}
		result.Id = &id
	}

	rangeString := query.Get("range")
	if rangeString != "" {
		rangeTemp, err := strconv.ParseFloat(rangeString, 32)
		if err != nil {
			slog.Error("error parsing range", "error", err)
			validationErros = append(validationErros, "invalid type, range must be a decimal number")
		}
		rangeInMiles := float32(rangeTemp)

		if rangeTemp > 250.00 || rangeTemp < 0 {
			validationErros = append(validationErros, "error range paramter be between 1 and 250")
		}
		result.Range = &rangeInMiles
	}

	if result.Id == nil && result.Range != nil {
		validationErros = append(validationErros, "id cannot be null if range is given")
	}

	name := query.Get("name")
	if name != "" {
		result.Name = &name
	}

	gender := query.Get("gender")
	if gender != "" {
		result.Gender = &gender
	}

	sexuality := query.Get("sexuality")
	if sexuality != "" && profile.IsSupportedSexuality(sexuality) {
		result.Sexuality = &sexuality
	}

	return result, validationErros
}
