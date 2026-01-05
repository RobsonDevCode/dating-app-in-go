package profileimagesendpoints

import (
    profileimagereaderservice "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/services/images/readerService"
    uploadprofilepictureservice "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/services/images/uploadService"
    profilepicturereader "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/aws/images/reader"
    profilepicturewriter "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/aws/images/writer"
    "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/connections"
    "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/connections/awsConnectionFactory"
    profilereader "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/profile/reader"
    "net/http"
)

func AddProfileImageHandlers(mux *http.ServeMux, s3Client *awsConnectionFactory.AwsClient, connectionFactory *connections.ConnectionFactory) {
    groupName := "profile-picture"
    profileImageWriter := profilepicturewriter.NewProfilePictureWriter(s3Client)
    profileReader := profilereader.NewProfileReader(connectionFactory)
    profilePictureReader := profilepicturereader.NewProfilePictureReader(s3Client)

    uploadProfilePictureService := uploadprofilepictureservice.NewUploadProfilePictuService(profileImageWriter, profileReader)
    uploadHandler := NewUploadProfilePictureHandler(uploadProfilePictureService)
    UploadProfilePicturesEndpoint(mux, uploadHandler, groupName)

    profileImageReaderService := profileimagereaderservice.NewProfileImageReaderService(profileReader, profilePictureReader)
    getProfilePictureHandler := NewGetProfilePictureHandler(profileImageReaderService)
    GetProfilePictureEndpoints(mux, getProfilePictureHandler, groupName)
}
