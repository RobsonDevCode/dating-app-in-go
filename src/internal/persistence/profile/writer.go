package profilewriter

import (
	"context"
	"github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/connections"
	profilecontract "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/models/profile"
	"github.com/jackc/pgx/v5"
)

type ProfileWriter struct {
	connectionFactory *connections.ConnectionFactory
}

func NewProfileWriter(c *connections.ConnectionFactory) *ProfileWriter {
	return &ProfileWriter{
		connectionFactory: c,
	}
}

func (w *ProfileWriter) Upsert(profileToCreate *profilecontract.Profile, ctx context.Context) (*profilecontract.Profile, error) {
	pool := w.connectionFactory.Connect()

	query := `INSERT INTO public.profiles (id, name, age,
              gender, sexuality,
	          location, county, starters,
	          mains, sides, guilty_pleasures,
	          created_at, updated_at)
	          VALUES(@id, @name, @age,
              @gender, @sexuality,
              ST_SetSRID(ST_MakePoint(@long, @lat), 4326),
			  @county, @starters,
	          @mains, @sides, @guilty_pleasures,
	          @created_at, @updated_at)
	          ON CONFLICT (id) DO UPDATE SET
              name = EXCLUDED.name,
              age = EXCLUDED.age,
			  gender = EXCLUDED.gender,
			  sexuality = EXCLUDED.sexuality,
              location = EXCLUDED.location,
              county = EXCLUDED.county,
              starters = EXCLUDED.starters,
              mains = EXCLUDED.mains,
              sides = EXCLUDED.sides,
              guilty_pleasures = EXCLUDED.guilty_pleasures,
              updated_at = NOW()

			RETURNING id, name, age, gender, sexuality,
			ST_X(location) as longitude, ST_Y(location) as latitude,
			county, starters, mains, sides, guilty_pleasures,
			created_at, updated_at;`

	paramters := pgx.NamedArgs{
		"id":               profileToCreate.Id,
		"name":             profileToCreate.Name,
		"age":              profileToCreate.Age,
		"gender":           profileToCreate.Gender,
		"sexuality":        profileToCreate.Sexuality,
		"long":             profileToCreate.Longitude,
		"lat":              profileToCreate.Latitude,
		"county":           profileToCreate.County,
		"starters":         profileToCreate.Starters,
		"mains":            profileToCreate.Mains,
		"sides":            profileToCreate.Sides,
		"guilty_pleasures": profileToCreate.GuiltyPleasures,
		"created_at":       profileToCreate.CreatedAt,
		"updated_at":       profileToCreate.UpdatedAt,
	}

	rows, err := pool.Query(ctx, query, paramters)
	if err != nil {
		return nil, err
	}

	result, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[profilecontract.Profile])
	if err != nil {
		return nil, err
	}

	return &result, nil
}
