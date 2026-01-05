package profileimagesendpoints

import (
	"fmt"
	"net/http"
)

func UploadProfilePicturesEndpoint(mux *http.ServeMux, h *UploadProfilePictureHanlder, groupName string) {
	mux.HandleFunc(fmt.Sprintf("POST /%s/{id}", groupName), h.UploadMany)
}
