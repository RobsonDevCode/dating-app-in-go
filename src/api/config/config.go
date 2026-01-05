package configuration

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"gopkg.in/yaml.v3"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

const filepath = "config/config.yaml"

type Config struct {
	Postgres   Postgres `yaml:"postgres"`
	AWS        AWS      `yaml:"aws"`
	ApiBaseUrl string   `yaml:"apiBaseUrl"`
}

type Postgres struct {
	ProfileConnectionstring string `yaml:"connectionstring"`
}

type AWS struct {
	Profile                string `yaml:"profile"`
	Region                 string `yaml:"region"`
	ProfileImageBucketName string `yaml:"profileImageBucketName"`
	AccessKey              string `yaml:"accessKey"`
	SecretKey              string `yaml:"secretKey"`
}

func Load() (*Config, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, err
	}

	var config Config
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return nil, err
	}

	if err := config.validateConfiguration(); err != nil {
		return nil, err
	}

	return &config, nil
}

func (c *Config) AddAWS() (*s3.Client, error) {
	cfg, err := awsconfig.LoadDefaultConfig(context.Background(),
		awsconfig.WithRegion(c.AWS.Region))
	if err != nil {
		slog.Error("error adding aws", "error", err)
		return nil, err
	}

	client := s3.NewFromConfig(cfg)
	return client, nil
}

func (c *Config) validateConfiguration() error {
	if c.Postgres.ProfileConnectionstring == "" {
		return fmt.Errorf("profile connection string cannot be empty when configuring")
	}

	if c.AWS.Profile == "" {
		return fmt.Errorf("AWS profile cannot be empty when configuring")
	}

	if c.AWS.Region == "" {
		return fmt.Errorf("AWS region cannot be empty when configuring")
	}

	if c.AWS.ProfileImageBucketName == "" {
		return fmt.Errorf("AWS profileImageBucketName cannot be empty when configuring")
	}

	if c.AWS.AccessKey == "" {
		return fmt.Errorf("AWS access key cannot be empty when configuring")
	}

	if c.AWS.SecretKey == "" {
		return fmt.Errorf("AWS secret key cannot be empty when configuing")
	}

	return nil
}
