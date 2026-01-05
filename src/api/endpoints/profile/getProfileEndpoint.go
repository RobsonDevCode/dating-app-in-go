package profileendpoints

import (
    "fmt"
    "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/services/profile/getProfileService"
    profilepicturereader "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/aws/images/reader"
    "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/connections"
    "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/connections/awsConnectionFactory"
    profilereader "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/profile/reader"
    "net/http"
)

func GetProfileEndpoints(mux *http.ServeMux, h *GetProfileHanlder, groupName string) {
    mux.HandleFunc(fmt.Sprintf("GET /%s/{id}", groupName), h.GetProfile)
}

func AddGetProfileEndpoints(mux *http.ServeMux,
    s3Clinet *awsConnectionFactory.AwsClient,
    profileConnectionFactory *connections.ConnectionFactory,
    groupName string,
    apiBaseUrl *string) {
    profileReader := profilereader.NewProfileReader(profileConnectionFactory)
    profilePictureReader := profilepicturereader.NewProfilePictureReader(s3Clinet)
    getProfileService := getprofileservice.NewGetProfileHanlder(profileReader, profilePictureReader, apiBaseUrl)
    handler := NewGetProfileHandler(getProfileService)

    GetProfileEndpoints(mux, handler, groupName)
}
