package storage

import (
	models "AGR_pesagem/model"
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

type Database struct {
    db *sql.DB
}

func NewDatabase(dbPath string) (*Database, error) {
    db, err := sql.Open("sqlite3", dbPath)
    if err != nil {
        return nil, fmt.Errorf("failed to open database: %v", err)
    }
    
    // Create table if not exists
    createTableSQL := `
    CREATE TABLE IF NOT EXISTS weight_readings (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        value REAL NOT NULL,
        unit TEXT NOT NULL,
        timestamp DATETIME NOT NULL,
        source TEXT NOT NULL,
        raw_data TEXT
    );`
    
    _, err = db.Exec(createTableSQL)
    if err != nil {
        return nil, fmt.Errorf("failed to create table: %v", err)
    }
    
    return &Database{db: db}, nil
}

func (d *Database) SaveReading(reading *models.WeightReading) error {
    insertSQL := `
    INSERT INTO weight_readings (value, unit, timestamp, source, raw_data)
    VALUES (?, ?, ?, ?, ?)`
    
    _, err := d.db.Exec(insertSQL, 
        reading.Value, 
        reading.Unit, 
        reading.Timestamp, 
        reading.Source, 
        reading.RawData)
    
    if err != nil {
        return fmt.Errorf("failed to save reading: %v", err)
    }
    
    return nil
}

func (d *Database) GetRecentReadings(limit int) ([]models.WeightReading, error) {
    query := `
    SELECT id, value, unit, timestamp, source, raw_data
    FROM weight_readings
    ORDER BY timestamp DESC
    LIMIT ?`
    
    rows, err := d.db.Query(query, limit)
    if err != nil {
        return nil, fmt.Errorf("failed to query readings: %v", err)
    }
    defer rows.Close()
    
    var readings []models.WeightReading
    for rows.Next() {
        var r models.WeightReading
        err := rows.Scan(&r.ID, &r.Value, &r.Unit, &r.Timestamp, &r.Source, &r.RawData)
        if err != nil {
            return nil, fmt.Errorf("failed to scan row: %v", err)
        }
        readings = append(readings, r)
    }
    
    return readings, nil
}

func (d *Database) Close() error {
    return d.db.Close()
}
