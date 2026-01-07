package zonesreader

import (
    "context"
    "errors"
    "fmt"
    "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/connections"
    "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/models/region"
    "github.com/jackc/pgx/v5"
    "log/slog"
)

type ZoneReader struct {
    connectionFactory *connections.ConnectionFactory
}

func NewZoneReader(c *connections.ConnectionFactory) *ZoneReader {
    return &ZoneReader{
        connectionFactory: c,
    }
}

func (r *ZoneReader) GetRegionContainingPoint(long float64, lat float64, ctx context.Context) (*regioncontracts.Region, error) {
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

func (r *ZoneReader) GetInRange(long float64, lat float64, rangeInMiles float32, ctx context.Context) ([]regioncontracts.Region, error) {
    pool := r.connectionFactory.Connect()

    query := `SELECT code, name
              FROM public.zones WHERE ST_DWithin(
              boundary::geography,
              ST_SetSRID(ST_MakePoint(@lng, @lat), 4326)::geography,
              @rangeInMiles *1609.34);`

    parameters := pgx.NamedArgs{
        "lng":          long,
        "lat":          lat,
        "rangeInMiles": rangeInMiles,
    }

    rows, err := pool.Query(ctx, query, parameters)
    if err != nil {
        slog.Error("postgres error, getting counties in range", "error", err)
        return nil, fmt.Errorf("postgres error, getting counties in %g, %g, using range %g, error: %v",
            long, lat, rangeInMiles, err)
    }

    results, err := pgx.CollectRows(rows, pgx.RowToStructByName[regioncontracts.Region])
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            slog.Info("no regions in range", "long", long, "lat", lat, "range", rangeInMiles)
            return make([]regioncontracts.Region, 0), nil
        }

        return nil, fmt.Errorf("postgres error, reading rows for %g, %g, using range %g, error: %v",
            long, lat, rangeInMiles, err)
    }

    return results, err
}
