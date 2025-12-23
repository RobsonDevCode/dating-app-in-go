package main

import (
	"github.com/RobsonDevCode/hinge-but-better/src/api/config"
	profileimagesendpoints "github.com/RobsonDevCode/hinge-but-better/src/api/endpoints/images/profile"
	"github.com/RobsonDevCode/hinge-but-better/src/api/endpoints/openapi"
	profileendpoints "github.com/RobsonDevCode/hinge-but-better/src/api/endpoints/profile"
	"github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/connections"
	"github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/connections/awsConnectionFactory"
	"log/slog"
	"net/http"
)

func main() {
	slog.Info("Starting api...")
	c, err := configuration.Load()
	if err != nil {
		slog.Error("error starting api", "error", err)
		return
	}

	mux := http.NewServeMux()
	if err := openapi.AddOpenApi(mux); err != nil {
		slog.Error("failed to add openapi", "error", err)
	}

	profileConnectionFactory, err := addPostgres(c)
	if err != nil {
		slog.Error("error adding postgres", "error", err)
		return
	}

	s3Client, err := awsConnectionFactory.NewProfileS3Bucket(c)
	if err != nil {
		slog.Error("error creating profile s3 bucket", "error", err)
		return
	}

	profileendpoints.AddHandler(mux, profileConnectionFactory)
	profileimagesendpoints.AddHandler(mux, s3Client, profileConnectionFactory)

	slog.Info("Listing on port :8080")

	err = http.ListenAndServe(":8080", mux)
	if err != nil {
		slog.Error("failed to listen and serve", "error", err)
		return
	}
}

func addPostgres(config *configuration.Config) (*connections.ConnectionFactory, error) {
	profileConnectionFactory := connections.NewProfileConnection(config)
	err := profileConnectionFactory.NewPool()
	if err != nil {
		slog.Error("failed to open connection pool", "error", err)
		return nil, err
	}

	err = profileConnectionFactory.Ping()
	if err != nil {
		slog.Error("Failed to ping database", "error", err)
		return nil, err
	}

	return profileConnectionFactory, nil
}
