package profileendpoints

import (
    "fmt"
    "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/services/profile/createProfileService"
    profilewriter "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/profile"
    profilereader "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/profile/reader"
    zonereader "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/zones"
    "net/http"
)

func CreateProfileEndpoint(mux *http.ServeMux, h *CreateProfileHandler, groupName string) {
    mux.HandleFunc(fmt.Sprintf("POST /%s", groupName), h.Create)
}

func AddCreatProfileEndpoints(mux *http.ServeMux, profileWriter *profilewriter.ProfileWriter,
    profileReader *profilereader.ProfileReader,
    zoneReader *zonereader.ZoneReader,
    groupName string) {
    profileCreationService := createprofileservice.NewCreateProfileService(profileWriter, profileReader, zoneReader)
    handler := NewCreateProfileHandler(profileCreationService)

    CreateProfileEndpoint(mux, handler, groupName)
}
