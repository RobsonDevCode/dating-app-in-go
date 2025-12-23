package profile

import "fmt"

type Prompt struct {
	Title  string `json:"title"`
	Answer string `json:"answer"`
}

type Prompts []Prompt

func (p Prompts) ValidateMany() []string {
	var validationErrors []string
	for i, prompt := range p {
		for _, err := range prompt.Validate() {
			validationErrors = append(validationErrors, fmt.Sprintf("prompt[%d]: %s", i, err))
		}
	}

	return validationErrors
}

func (p *Prompt) Validate() []string {
	validationErrors := make([]string, 0)

	if len(p.Title) <= 1 || len(p.Title) >= 50 {
		validationErrors = append(validationErrors, "prompt title must be between 1 and 50 chars")
	}

	if len(p.Answer) <= 1 || len(p.Answer) >= 150 {
		validationErrors = append(validationErrors, "prompt answer must be between 1 and 150")
	}

	return validationErrors
}
