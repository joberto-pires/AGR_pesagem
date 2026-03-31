package main

import (
	"AGR_pesagem/reader"
	"AGR_pesagem/storage"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type Config struct {
    ScaleType string          `json:"scale_type"` // "serial" or "tcp"
    Serial    reader.SerialConfig `json:"serial"`
    TCP       reader.TCPConfig    `json:"tcp"`
    Database  struct {
        Path string `json:"path"`
    } `json:"database"`
    ReadInterval int `json:"read_interval_seconds"`
}

func loadConfig(filename string) (*Config, error) {
    file, err := os.Open(filename)
    if err != nil {
        return nil, err
    }
    defer file.Close()
    
    var config Config
    decoder := json.NewDecoder(file)
    err = decoder.Decode(&config)
    if err != nil {
        return nil, err
    }
    
    return &config, nil
}

func main() {
    fmt.Println("Weight Scale Reader Application")
    fmt.Println("================================")
    
    // Load configuration
    config, err := loadConfig("config.json")
    if err != nil {
        fmt.Printf("Error loading config: %v\n", err)
        fmt.Println("Creating default config.json...")
        createDefaultConfig()
        return
    }
    
    // Initialize database
    db, err := storage.NewDatabase(config.Database.Path)
    if err != nil {
        fmt.Printf("Error initializing database: %v\n", err)
        return
    }
    defer db.Close()
    
    // Create scale reader based on configuration
    var scaleReader reader.ScaleReader
    
    switch config.ScaleType {
    case "serial":
        scaleReader = reader.NewSerialReader(config.Serial)
    case "tcp":
        scaleReader = reader.NewTCPReader(config.TCP)
    default:
        fmt.Printf("Unknown scale type: %s\n", config.ScaleType)
        return
    }
    
    // Connect to scale
    fmt.Printf("Connecting to %s scale...\n", config.ScaleType)
    err = scaleReader.Connect()
    if err != nil {
        fmt.Printf("Error connecting to scale: %v\n", err)
        return
    }
    defer scaleReader.Close()
    
    fmt.Printf("Connected to %s\n", scaleReader.GetName())
    
    // Setup signal handling for graceful shutdown
    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
    
    // Create ticker for reading interval
    ticker := time.NewTicker(time.Duration(config.ReadInterval) * time.Second)
    defer ticker.Stop()
    
    fmt.Printf("Reading weight every %d seconds...\n", config.ReadInterval)
    fmt.Println("Press Ctrl+C to stop")
    fmt.Println()
    
    // Main reading loop
    for {
        select {
        case <-ticker.C:
            reading, err := scaleReader.Read()
            if err != nil {
                fmt.Printf("Error reading weight: %v\n", err)
                continue
            }
            
            // Display the reading
            fmt.Printf("[%s] Weight: %.3f %s (Source: %s)\n", 
                reading.Timestamp.Format("15:04:05"),
                reading.Value, 
                reading.Unit, 
                reading.Source)
            
            // Save to database
            err = db.SaveReading(reading)
            if err != nil {
                fmt.Printf("Error saving to database: %v\n", err)
            }
            
        case <-sigChan:
            fmt.Println("\nShutting down...")
            return
        }
    }
}

func createDefaultConfig() {
    defaultConfig := Config{
        ScaleType: "serial",
        Serial: reader.SerialConfig{
            PortName: "COM3", // Change this for your system
            BaudRate: 9600,
            DataBits: 8,
            StopBits: 1,
            Parity:   "none",
            Timeout:  5,
        },
        TCP: reader.TCPConfig{
            Address: "192.168.1.100",
            Port:    4000,
            Timeout: 5,
        },
        Database: struct {
            Path string `json:"path"`
        }{
            Path: "weight_readings.db",
        },
        ReadInterval: 1,
    }
    
    file, err := os.Create("config.json")
    if err != nil {
        fmt.Printf("Error creating config file: %v\n", err)
        return
    }
    defer file.Close()
    
    encoder := json.NewEncoder(file)
    encoder.SetIndent("", "  ")
    err = encoder.Encode(defaultConfig)
    if err != nil {
        fmt.Printf("Error writing config file: %v\n", err)
        return
    }
    
    fmt.Println("Created config.json. Please edit it with your scale settings.")
}

