package profileendpoints

import (
    "fmt"
    "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/services/profile/createProfileService"
    "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/connections"
    profilewriter "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/profile"
    profilereader "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/profile/reader"
    regionreader "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/region"
    "net/http"
)

func CreateProfileEndpoint(mux *http.ServeMux, h *CreateProfileHandler, groupName string) {
    mux.HandleFunc(fmt.Sprintf("POST /%s", groupName), h.Create)
}

func AddCreatProfileEndpoints(mux *http.ServeMux, profileConnectionFactory *connections.ConnectionFactory, groupName string) {
    profileWriter := profilewriter.NewProfileWriter(profileConnectionFactory)
    profileReader := profilereader.NewProfileReader(profileConnectionFactory)
    regionReader := regionreader.NewRegionReader(profileConnectionFactory)

    profileCreationService := createprofileservice.NewCreateProfileService(profileWriter, profileReader, regionReader)
    handler := NewCreateProfileHandler(profileCreationService)

    CreateProfileEndpoint(mux, handler, groupName)
}
