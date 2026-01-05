package profileendpoints

import (
    "github.com/RobsonDevCode/hinge-but-better/src/api/errorhandling"
    httpextensions "github.com/RobsonDevCode/hinge-but-better/src/api/extensions/http"
    "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/services/profile/getProfileService"
    "log/slog"
    "net/http"
)

type GetProfileHanlder struct {
    getProfileService *getprofileservice.GetProfileService
}

func NewGetProfileHandler(s *getprofileservice.GetProfileService) *GetProfileHanlder {
    return &GetProfileHanlder{
        getProfileService: s,
    }
}

func (h *GetProfileHanlder) GetProfile(w http.ResponseWriter, r *http.Request) {
    id, err := httpextensions.GetIdFromPath(r)
    if err != nil {
        errorhandling.BadRequest(w, err.Error())
        return
    }

    slog.Info("Getting profile", "user", id)
    ctx := r.Context()
    result, err := h.getProfileService.GetById(*id, ctx)
    if err != nil {
        slog.Error("error getting profile", "error", err)
        errorhandling.InternalServerError(w)
        return
    }
    if result == nil {
        slog.Info("user not found", "user", id)
        http.NotFound(w, r)
        return
    }

    httpextensions.ResponseOk(w, result)
}
