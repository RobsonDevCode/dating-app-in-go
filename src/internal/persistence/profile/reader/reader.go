package profilereader

import (
    "context"
    "errors"
    "fmt"
    "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/connections"
    "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/models/persistencefilters"
    profilefilters "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/models/persistencefilters/profile"
    profilecontract "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/models/profile"
    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "log/slog"
    "strings"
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

func (r *ProfileReader) GetById(id uuid.UUID, ctx context.Context) (*profilecontract.Profile, error) {
    pool := r.connectionFactory.Connect()
    query := `SELECT id, name, age, gender, sexuality,
                     ST_X(location) as longitude, ST_Y(location) as latitude,
                     county, starters, mains, sides, guilty_pleasures, range,
                     created_at, updated_at
                     FROM public.profiles WHERE id = $1`

    row, err := pool.Query(ctx, query, id)
    if err != nil {
        return nil, fmt.Errorf("error getting profile by id for user %s error: %v", id, err)
    }

    result, err := pgx.CollectOneRow(row, pgx.RowToStructByName[profilecontract.Profile])
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            slog.Error("user not found", "user", id)
            return nil, nil
        }
        return nil, fmt.Errorf("error reading row while getting profile for user %s error: %v", id, err)
    }

    return &result, nil
}

func (r *ProfileReader) GetAll(profileFilters *profilefilters.ProfileFilters, pagingFilter persistencefilters.PagingFilter, ctx context.Context) ([]profilecontract.Profile, int, error) {
    pool := r.connectionFactory.Connect()

    var filterSb strings.Builder
    var parameters pgx.NamedArgs
    if profileFilters != nil {
        parameters = profileFilters.AddFiltersToSql(&filterSb)
    }
    filterClause := filterSb.String()

    dataQuery := `SELECT id, name, age, gender, sexuality,
                    ST_X(location) as longitude, ST_Y(location) as latitude,
                    county, starters, mains, sides, guilty_pleasures, range,
                    created_at, updated_at
                    FROM public.profiles` + filterClause + ` LIMIT @size OFFSET @page`

    if parameters == nil {
        parameters = pgx.NamedArgs{}
    }
    parameters["page"] = (pagingFilter.Page - 1) * pagingFilter.Size
    parameters["size"] = pagingFilter.Size

    countQuery := `SELECT COUNT(*) as count FROM public.profiles` + filterClause

    batch := &pgx.Batch{}
    batch.Queue(dataQuery, parameters)
    batch.Queue(countQuery, parameters)

    br := pool.SendBatch(ctx, batch)
    defer br.Close()

    rows, err := br.Query()
    if err != nil {
        return nil, 0, fmt.Errorf("error querying profiles: %w", err)
    }
    results, err := pgx.CollectRows(rows, pgx.RowToStructByName[profilecontract.Profile])
    if err != nil {
        return nil, 0, fmt.Errorf("error reading rows: %w", err)
    }

    var totalCount int
    err = br.QueryRow().Scan(&totalCount)
    if err != nil {
        return nil, 0, fmt.Errorf("error getting count: %w", err)
    }

    return results, totalCount, nil
}
