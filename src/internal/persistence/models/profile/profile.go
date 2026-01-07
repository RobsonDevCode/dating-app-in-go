package profilecontract

import (
    "encoding/json"
    "github.com/google/uuid"
    "time"
)

type Profile struct {
    Id              uuid.UUID       `db:"id"`
    Name            string          `db:"name"`
    Age             int             `db:"age"`
    Gender          string          `db:"gender"`
    Sexuality       string          `db:"sexuality"`
    Longitude       float64         `db:"longitude"`
    Latitude        float64         `db:"latitude"`
    County          string          `db:"county"`
    Range           float32         `db:"range"`
    Starters        json.RawMessage `db:"starters"`
    Mains           json.RawMessage `db:"mains"`
    Sides           json.RawMessage `db:"sides"`
    GuiltyPleasures json.RawMessage `db:"guilty_pleasures"`
    CreatedAt       time.Time       `db:"created_at"`
    UpdatedAt       time.Time       `db:"updated_at"`
}
