package profileimagesendpoints

import (
	uploadprofilepictureservice "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/services/images/upload"
	profilepicturewriter "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/aws/images/writer"
	"github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/connections"
	"github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/connections/awsConnectionFactory"
	profilereader "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/profile/reader"
	"net/http"
)

func UploadProfilePicturesEndpoint(mux *http.ServeMux, h *UploadProfilePictureHanlder) {
	mux.HandleFunc("POST /profile-picture/{id}", h.UploadMany)
}

func AddHandler(mux *http.ServeMux, s3Client *awsConnectionFactory.AwsClient, connectionFactory *connections.ConnectionFactory) {
	profileImageWriter := profilepicturewriter.NewProfilePictureWriter(s3Client)
	profileReader := profilereader.NewProfileReader(connectionFactory)

	uploadProfilePictureService := uploadprofilepictureservice.NewUploadProfilePictuService(profileImageWriter, profileReader)
	handler := NewUploadProfilePictureHandler(uploadProfilePictureService)
	UploadProfilePicturesEndpoint(mux, handler)
}
