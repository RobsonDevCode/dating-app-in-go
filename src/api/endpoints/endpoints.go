package endpoints

import (
    configuration "github.com/RobsonDevCode/hinge-but-better/src/api/config"
    profileimagesendpoints "github.com/RobsonDevCode/hinge-but-better/src/api/endpoints/images/profile"
    profileendpoints "github.com/RobsonDevCode/hinge-but-better/src/api/endpoints/profile"
    "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/connections"
    "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/connections/awsConnectionFactory"
    "net/http"
)

func AddEndpoints(mux *http.ServeMux,
    s3Client *awsConnectionFactory.AwsClient,
    profileConnectionFactory *connections.ConnectionFactory,
    config *configuration.Config) {
    profileendpoints.AddProfileHandlers(mux, s3Client, profileConnectionFactory, config)
    profileimagesendpoints.AddProfileImageHandlers(mux, s3Client, profileConnectionFactory)
}
