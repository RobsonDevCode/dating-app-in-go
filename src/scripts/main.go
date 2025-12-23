package main

import (
    "database/sql"
    "encoding/json"
    "fmt"
    "log"
    "log/slog"
    "os"
    _ "github.com/jackc/pgx/v5/stdlib"
)

type Features struct {
    Features []Feature `json:"features"`
}
type Feature struct {
    Properties struct {
        Code string `json:"LAD13CD"`
        Name string `json:"LAD13NM"`
    } `json:"properties"`
    Geometry json.RawMessage `json:"geometry"`
}

func main() {
    slog.Info("Starting...")
    const filename = "../../../lad.json"
    data, err := os.ReadFile(filename)
    if err != nil {
        log.Fatal(err)
        return
    }

    var features Features
    if err := json.Unmarshal(data, &features); err != nil {
        log.Fatalf("Unable to read file: %v", err)
        return
    }

    slog.Info("Successfully unmarshalled json")
    connStr := "postgres://postgres:postgres@localhost:5432/user-profile?sslmode=disable"
    db, err := sql.Open("pgx", connStr)
    if err != nil {
        log.Fatal(err)
        return
    }
    defer db.Close()

    for _, feature := range features.Features {
        slog.Info(fmt.Sprintf("Inserting %s", feature.Properties.Name))
        _, err := db.Exec(`INSERT INTO zones (code, name, boundary)
        VALUES ($1, $2, ST_SetSRID(ST_GeomFromGeoJSON($3), 4326))`,
            feature.Properties.Code,
            feature.Properties.Name,
            string(feature.Geometry),
        )
        if err != nil {
            log.Fatalf("error with sql: %v", err)
            return
        }
    }

    slog.Info("Script complete")
}
