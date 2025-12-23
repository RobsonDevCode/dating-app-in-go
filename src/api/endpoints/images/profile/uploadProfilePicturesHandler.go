package profileimagesendpoints

import (
	"fmt"
	"github.com/RobsonDevCode/hinge-but-better/src/api/errorhandling"
	httpextensions "github.com/RobsonDevCode/hinge-but-better/src/api/extensions/http"
	uploadprofilepictureservice "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/services/images/upload"
	"github.com/google/uuid"
	"log/slog"
	"net/http"
)

type UploadProfilePictureHanlder struct {
	uploadProfilePictureService *uploadprofilepictureservice.UploadProfilePictureService
}

func NewUploadProfilePictureHandler(u *uploadprofilepictureservice.UploadProfilePictureService) *UploadProfilePictureHanlder {
	return &UploadProfilePictureHanlder{
		uploadProfilePictureService: u,
	}
}

func (h *UploadProfilePictureHanlder) UploadMany(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		errorhandling.BadRequest(w, fmt.Sprintf("unable to parse id: %s", err.Error()))
		return
	}
	maxBytes := int64(50 << 20)
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	err = r.ParseMultipartForm(maxBytes)
	if err != nil {
		errorhandling.BadRequest(w, fmt.Sprintf("failed to parse form: %s", err.Error()))
		return
	}

	files := r.MultipartForm.File["photos"]
	if len(files) == 0 {
		errorhandling.BadRequest(w, "No photos uplaoded")
		return
	}
	if len(files) > 6 {
		errorhandling.BadRequest(w, "To many photos uploaded, max amount is 6")
		return
	}

	ctx := r.Context()
	slog.Info("uploading photos for id: ", "id", id)

	response, err := h.uploadProfilePictureService.UploadPhotos(id, files, ctx)
	if err != nil {
		slog.Error("error uploading photos", "error", err)
		return
	}

	result := map[string]any{
		"success": response.Success,
	}
	if len(response.Failed) > 0 {
		result["failed"] = response.Failed
		httpextensions.ResponsePartialContent(w, result)
		return
	}

	httpextensions.ResponseCreated(w, result)
}
