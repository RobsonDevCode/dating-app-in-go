package profileendpoints

import (
	configuration "github.com/RobsonDevCode/hinge-but-better/src/api/config"
	"github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/connections"
	"github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/connections/awsConnectionFactory"
	"net/http"
)

func AddProfileHandlers(mux *http.ServeMux,
	s3Clinet *awsConnectionFactory.AwsClient,
	profileConnectionFactory *connections.ConnectionFactory,
	config *configuration.Config) {
	groupName := "profile"
	AddGetProfileEndpoints(mux, s3Clinet, profileConnectionFactory, groupName, &config.ApiBaseUrl)
	AddCreatProfileEndpoints(mux, profileConnectionFactory, groupName)
}
