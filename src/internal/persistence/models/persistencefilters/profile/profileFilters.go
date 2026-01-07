package profilefilters

import (
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"strings"
)

type ProfileFilters struct {
	Id        *uuid.UUID
	Name      *string
	Gender    *string
	Sexuality *string
	Counties  []string
}

func (f *ProfileFilters) AddFiltersToSql(sb *strings.Builder) pgx.NamedArgs {
	args := pgx.NamedArgs{}

	var conditions []string
	if f.Id != nil {
		conditions = append(conditions, "id != @id")
		args["id"] = *f.Id
	}
	if f.Name != nil {
		conditions = append(conditions, "name = @name")
		args["name"] = *f.Name
	}
	if len(f.Counties) > 0 {
		conditions = append(conditions, "county = ANY(@counties)")
		args["counties"] = f.Counties
	}
	if f.Gender != nil {
		conditions = append(conditions, "gender = @gender")
		args["gender"] = *f.Gender
	}
	if f.Sexuality != nil {
		conditions = append(conditions, "sexuality = @sexuality")
		args["sexuality"] = *f.Sexuality
	}

	if len(conditions) > 0 {
		sb.WriteString(" WHERE ")
		sb.WriteString(strings.Join(conditions, " AND "))
	}

	return args
}
