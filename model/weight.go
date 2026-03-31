package models

import "time"

type WeightReading struct {
    ID        int       `json:"id"`
    Value     float64   `json:"value"`
    Unit      string    `json:"unit"`
    Timestamp time.Time `json:"timestamp"`
    Source    string    `json:"source"` // "serial" or "tcp"
    RawData   string    `json:"raw_data,omitempty"`
}
