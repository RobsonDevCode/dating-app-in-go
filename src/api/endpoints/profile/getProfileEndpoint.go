package profileendpoints

import (
    "fmt"
    "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/services/profile/getProfileService"
    getprofilesservice "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/services/profile/getProfilesService"
    "net/http"
)

func GetProfileEndpoints(mux *http.ServeMux, h *GetProfileHanlder, groupName string) {
    mux.HandleFunc(fmt.Sprintf("GET /%s/{id}", groupName), h.GetProfile)
}

func GetProfilesEndpoint(mux *http.ServeMux, h *GetProfilesHanlder, groupName string) {
    mux.HandleFunc(fmt.Sprintf("GET /%s", groupName), h.GetAll)
}

func AddGetProfileEndpoints(mux *http.ServeMux,
    getProfileService *getprofileservice.GetProfileService,
    getProfilesService *getprofilesservice.GetProfilesService,
    groupName string) {
    getProfileHandler := NewGetProfileHandler(getProfileService)
    GetProfileEndpoints(mux, getProfileHandler, groupName)

    getProfilesHandler := NewGetProfilesHandler(getProfilesService)
    GetProfilesEndpoint(mux, getProfilesHandler, groupName)
}
