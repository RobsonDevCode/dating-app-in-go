package connections

import (
	"context"
	"errors"
	"fmt"
	"github.com/RobsonDevCode/hinge-but-better/src/api/config"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ConnectionFactory struct {
	connectionString string
	Pool             *pgxpool.Pool
}

func NewProfileConnection(config *configuration.Config) *ConnectionFactory {
	return &ConnectionFactory{
		connectionString: config.Postgres.ProfileConnectionstring,
	}
}

func (f *ConnectionFactory) NewPool() error {
	if f.Pool != nil {
		return nil
	}

	poolConfig, err := pgxpool.ParseConfig(f.connectionString)
	if err != nil {
		return errors.Join(fmt.Errorf("error parsing connection string"), err)
	}

	poolConfig.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol

	pool, err := pgxpool.NewWithConfig(context.Background(), poolConfig)
	if err != nil {
		return errors.Join(fmt.Errorf("error opening connection to the profiles database"), err)
	}

	f.Pool = pool
	return nil
}

func (f *ConnectionFactory) Connect() *pgxpool.Pool {
	return f.Pool
}

func (f *ConnectionFactory) Ping() error {
	return f.Pool.Ping(context.Background())
}
