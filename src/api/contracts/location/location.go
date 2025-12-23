package location

type Location struct {
	Longitude float64 `json:"longitude"`
	Latitude  float64 `json:"latitude"`
}

func (l *Location) Validate() []string {
	validationErrors := make([]string, 0)

	if l.Latitude < -90 || l.Longitude > 90 {
		validationErrors = append(validationErrors, "latitude must be between -90 and 90")
	}

	if l.Longitude < -180 || l.Longitude > 180 {
		validationErrors = append(validationErrors, "longitude must be between -180 and 180")
	}

	return validationErrors
}
