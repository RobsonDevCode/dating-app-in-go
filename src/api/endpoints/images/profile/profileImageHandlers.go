package profileimagesendpoints

import (
    profileimagereaderservice "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/services/images/readerService"
    uploadprofilepictureservice "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/services/images/uploadService"
    profilepicturereader "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/aws/images/reader"
    profilereader "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/profile/reader"
    "net/http"
)

func AddProfileImageHandlers(mux *http.ServeMux,
    profileReader *profilereader.ProfileReader,
    profilePictureReader *profilepicturereader.ProfilePictureReader,
    uploadProfilePictureService *uploadprofilepictureservice.UploadProfilePictureService) {
    groupName := "profile-picture"
    uploadHandler := NewUploadProfilePictureHandler(uploadProfilePictureService)
    UploadProfilePicturesEndpoint(mux, uploadHandler, groupName)

    profileImageReaderService := profileimagereaderservice.NewProfileImageReaderService(profileReader, profilePictureReader)
    getProfilePictureHandler := NewGetProfilePictureHandler(profileImageReaderService)
    GetProfilePictureEndpoints(mux, getProfilePictureHandler, groupName)
}
