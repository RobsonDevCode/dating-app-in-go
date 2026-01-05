package profileendpoints

import (
	"fmt"
	"github.com/RobsonDevCode/hinge-but-better/src/api/errorhandling"
	"github.com/google/uuid"
	"log/slog"
	"net/http"
)

type GetProfilesHanlder struct {
}

func GetProfilesHandler() *GetProfilesHanlder {
	return &GetProfilesHanlder{}
}

func (h *GetProfilesHanlder) GetProfiles(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	idStr := query.Get("id")

	if idStr == "" {
		//TODO get all logic with no match algorithm
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		slog.Error("error parsing id", "id", id)
		errorhandling.BadRequest(w, fmt.Sprintf("id %s in the incorrect format, id must be a uuid", idStr))
		return
	}

}
