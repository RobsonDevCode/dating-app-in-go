package endpoints

import (
    configuration "github.com/RobsonDevCode/hinge-but-better/src/api/config"
    profileimagesendpoints "github.com/RobsonDevCode/hinge-but-better/src/api/endpoints/images/profile"
    profileendpoints "github.com/RobsonDevCode/hinge-but-better/src/api/endpoints/profile"
    uploadprofilepictureservice "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/services/images/uploadService"
    getprofileservice "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/services/profile/getProfileService"
    getprofilesservice "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/services/profile/getProfilesService"
    profilepicturereader "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/aws/images/reader"
    profilepicturewriter "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/aws/images/writer"
    "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/connections"
    "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/connections/awsConnectionFactory"
    profilewriter "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/profile"
    profilereader "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/profile/reader"
    zonereader "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/zones"
    "net/http"
)

func AddEndpoints(mux *http.ServeMux,
    s3Client *awsConnectionFactory.AwsClient,
    profileConnectionFactory *connections.ConnectionFactory,
    config *configuration.Config) {

    profileImageWriter := profilepicturewriter.NewProfilePictureWriter(s3Client)
    profileReader := profilereader.NewProfileReader(profileConnectionFactory)
    profileWriter := profilewriter.NewProfileWriter(profileConnectionFactory)
    profilePictureReader := profilepicturereader.NewProfilePictureReader(s3Client)
    getProfileService := getprofileservice.NewGetProfileService(profileReader, profilePictureReader, &config.ApiBaseUrl)
    zoneReader := zonereader.NewZoneReader(profileConnectionFactory)
    getProfilesService := getprofilesservice.NewGetProfilesService(profileReader, zoneReader)
    uploadProfilePictureService := uploadprofilepictureservice.NewUploadProfilePictuService(profileImageWriter, profileReader)

    profileendpoints.AddProfileHandlers(mux, profileReader, profileWriter,
        getProfileService, getProfilesService, zoneReader)
    profileimagesendpoints.AddProfileImageHandlers(mux, profileReader, profilePictureReader, uploadProfilePictureService)
}
