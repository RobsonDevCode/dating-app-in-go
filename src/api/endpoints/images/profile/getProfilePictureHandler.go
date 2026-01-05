package profileimagesendpoints

import (
	"fmt"
	"github.com/RobsonDevCode/hinge-but-better/src/api/errorhandling"
	httpextensions "github.com/RobsonDevCode/hinge-but-better/src/api/extensions/http"
	profileimagereaderservice "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/services/images/readerService"
	"github.com/google/uuid"
	"log/slog"
	"net/http"
)

type GetProfilePicturesHandler struct {
	profileImageReaderService *profileimagereaderservice.ProfileImageReaderService
}

func NewGetProfilePictureHandler(profileImageReaderService *profileimagereaderservice.ProfileImageReaderService) *GetProfilePicturesHandler {
	return &GetProfilePicturesHandler{
		profileImageReaderService: profileImageReaderService,
	}
}

func (h *GetProfilePicturesHandler) Get(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		errorhandling.BadRequest(w, fmt.Sprintf("unable to parse id: %s", err.Error()))
		return
	}

	imageName := r.PathValue("name")
	if imageName == "" {
		errorhandling.BadRequest(w, fmt.Sprint("name cannot be null"))
	}

	ctx := r.Context()
	slog.Info("getting image for user", "image", imageName, "user", id)
	image, err := h.profileImageReaderService.GetImage(id, imageName, ctx)
	if err != nil {
		slog.Error("error getting image", "error", err)
		errorhandling.InternalServerError(w)
		return
	}

	if image == nil {
		http.NotFound(w, r)
		return
	}

	httpextensions.ResponseStream(w, image.Stream, image.Type, image.ContentLength)
}
