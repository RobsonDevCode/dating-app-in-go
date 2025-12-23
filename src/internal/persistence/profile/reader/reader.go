package profilereader

import (
    "context"
    "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/connections"
    "github.com/google/uuid"
)

type ProfileReader struct {
    connectionFactory *connections.ConnectionFactory
}

func NewProfileReader(c *connections.ConnectionFactory) *ProfileReader {
    return &ProfileReader{
        connectionFactory: c,
    }
}

func (r *ProfileReader) Exists(id uuid.UUID, ctx context.Context) (bool, error) {
    pool := r.connectionFactory.Connect()

    query := `SELECT COUNT(id) FROM public.profiles WHERE id = $1`

    var count int
    err := pool.QueryRow(ctx, query, id).Scan(&count)
    if err != nil {
        return false, err
    }

    if count == 1 {
        return true, nil
    }

    return false, nil
}
