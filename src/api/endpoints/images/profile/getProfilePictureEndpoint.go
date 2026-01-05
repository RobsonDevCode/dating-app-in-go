package profileimagesendpoints

import (
	"fmt"
	"net/http"
)

func GetProfilePictureEndpoints(mux *http.ServeMux, h *GetProfilePicturesHandler, groupName string) {
	mux.HandleFunc(fmt.Sprintf("GET /%s/{id}/{name}", groupName), h.Get)
}
