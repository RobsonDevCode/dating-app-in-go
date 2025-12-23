package regionreader

import (
    "context"
    "errors"
    "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/connections"
    "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/models/region"
    "github.com/jackc/pgx/v5"
    "log/slog"
)

type RegionReader struct {
    connectionFactory *connections.ConnectionFactory
}

func NewRegionReader(c *connections.ConnectionFactory) *RegionReader {
    return &RegionReader{
        connectionFactory: c,
    }
}

func (r *RegionReader) GetRegionContainingPoint(long float64, lat float64, ctx context.Context) (*regioncontracts.Region, error) {
    pool := r.connectionFactory.Connect()

    query := `SELECT code, name
			  FROM public.zones
              WHERE ST_CONTAINS(boundary, ST_SetSRID(ST_MakePoint($1, $2), 4326));`

    row, err := pool.Query(ctx, query, long, lat)
    if err != nil {
        return nil, err
    }

    result, err := pgx.CollectOneRow(row, pgx.RowToStructByName[regioncontracts.Region])
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            slog.Info("no region found for:", "long", long, "lat", lat)
            return nil, nil
        }
        return nil, err
    }

    return &result, err
}
