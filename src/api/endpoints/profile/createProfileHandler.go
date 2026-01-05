package profileendpoints

import (
	"fmt"
	"github.com/RobsonDevCode/hinge-but-better/src/api/contracts/profile"
	"github.com/RobsonDevCode/hinge-but-better/src/api/errorhandling"
	httpextensions "github.com/RobsonDevCode/hinge-but-better/src/api/extensions/http"
	profiledomainmapper "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/mappers/profile"
    createProfileService "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/services/profile/createProfileService"
	"io"
	"log/slog"
	"net/http"
	"strings"
)

type CreateProfileHandler struct {
	createProfileService *createProfileService.CreateProfileService
}

func NewCreateProfileHandler(c *createProfileService.CreateProfileService) *CreateProfileHandler {
	return &CreateProfileHandler{
		createProfileService: c,
	}
}

func (h *CreateProfileHandler) Create(w http.ResponseWriter, r *http.Request) {
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			errorhandling.InternalServerError(w)
			return
		}
	}(r.Body)

	ctx := r.Context()
	var request profile.CreateProfileRequest
	if err := httpextensions.DecodeJsonBody(w, r, &request); err != nil {
		errorhandling.BadRequest(w, err.Error())
		return
	}

	slog.Info("Creating profile",
		"id", request.Id,
		"name", request.Name,
		"age", request.Age,
		"region", request.County,
		"location", request.Location,
		"starters", request.Starters,
		"mains", request.Mains,
		"sides", request.Sides,
		"guiltyPleasures", request.GuiltyPleasures,
	)

	validationErrors := request.ValidateRequest()
	if len(validationErrors) > 0 {
		errors := strings.Join(validationErrors, " | ")
		errorhandling.BadRequest(w, errors)
		return
	}

	mappedRequest := profiledomainmapper.MapCreateProfileToDomain(&request)
	response, err := h.createProfileService.Upsert(mappedRequest, ctx)
	if err != nil {
		slog.Error(fmt.Sprintf("Error upserting: %v", err))
		errorhandling.InternalServerError(w)
		return
	}

	httpextensions.ResponseCreated(w, response)
	slog.Info("Create profile for user", "id", request.Id)
}
