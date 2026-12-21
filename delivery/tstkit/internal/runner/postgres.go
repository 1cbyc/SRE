package runner

import (
	"context"
	"fmt"

	"github.com/testcontainers/testcontainers-go"
	postgrescontainer "github.com/testcontainers/testcontainers-go/modules/postgres"
)

type PostgreSQLProvisioner struct{}

type PostgreSQLDatabase struct {
	container *postgrescontainer.PostgresContainer
}

func (PostgreSQLProvisioner) Start(ctx context.Context, image string) (Database, error) {
	container, err := postgrescontainer.Run(ctx, image,
		postgrescontainer.WithDatabase("tstkit"),
		postgrescontainer.WithUsername("tstkit"),
		postgrescontainer.WithPassword("tstkit-local-only"),
		postgrescontainer.BasicWaitStrategies(),
	)
	if err != nil {
		return nil, err
	}
	return &PostgreSQLDatabase{container: container}, nil
}

func (database *PostgreSQLDatabase) URL(ctx context.Context) (string, error) {
	connection, err := database.container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return "", fmt.Errorf("connection string: %w", err)
	}
	return connection, nil
}

func (database *PostgreSQLDatabase) Close(ctx context.Context) error {
	return testcontainers.TerminateContainer(database.container, testcontainers.StopContext(ctx))
}
