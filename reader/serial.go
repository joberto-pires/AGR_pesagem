package reader

import (
	models "AGR_pesagem/model"
	"bufio"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/tarm/serial"
)

type SerialReader struct {
    port     *serial.Port
    config   SerialConfig
    name     string
    reader   *bufio.Reader
}

type SerialConfig struct {
    PortName   string `json:"port_name"`
    BaudRate   int    `json:"baud_rate"`
    DataBits   int    `json:"data_bits"`
    StopBits   int    `json:"stop_bits"`
    Parity     string `json:"parity"`
    Timeout    int    `json:"timeout_seconds"`
}

func NewSerialReader(config SerialConfig) *SerialReader {
    return &SerialReader{
        config: config,
        name:   fmt.Sprintf("Serial-%s", config.PortName),
    }
}

func (s *SerialReader) Connect() error {
    parity := serial.ParityNone
    switch s.config.Parity {
    case "odd":
        parity = serial.ParityOdd
    case "even":
        parity = serial.ParityEven
    }
    
    stopBits := serial.Stop1
    if s.config.StopBits == 2 {
        stopBits = serial.Stop2
    }
    
    config := &serial.Config{
        Name:        s.config.PortName,
        Baud:        s.config.BaudRate,
        ReadTimeout: time.Duration(s.config.Timeout) * time.Second,
        Size:        byte(s.config.DataBits),
        Parity:      parity,
        StopBits:    stopBits,
    }
    
    port, err := serial.OpenPort(config)
    if err != nil {
        return fmt.Errorf("failed to open serial port: %v", err)
    }
    
    s.port = port
    s.reader = bufio.NewReader(port)
    return nil
}

func (s *SerialReader) Read() (*models.WeightReading, error) {
    if s.port == nil {
        return nil, fmt.Errorf("not connected")
    }
    
    // Read until newline (common for most scales)
    line, err := s.reader.ReadString('\n')
    if err != nil {
        return nil, fmt.Errorf("failed to read from serial: %v", err)
    }
    
    // Parse the weight data
    weight, unit, err := parseWeightData(line)
    if err != nil {
        return nil, err
    }
    
    return &models.WeightReading{
        Value:     weight,
        Unit:      unit,
        Timestamp: time.Now(),
        Source:    s.name,
        RawData:   strings.TrimSpace(line),
    }, nil
}

func (s *SerialReader) Close() error {
    if s.port != nil {
        return s.port.Close()
    }
    return nil
}

func (s *SerialReader) GetName() string {
    return s.name
}

// parseWeightData attempts to extract weight and unit from raw data
func parseWeightData(data string) (float64, string, error) {
    // Remove whitespace and newlines
    data = strings.TrimSpace(data)
    
    // Common weight units
    units := []string{"kg", "g", "lb", "oz", "t"}
    
    // Try to find unit in the string
    var unit string
    //var numberStr string
    
    for _, u := range units {
        if strings.Contains(strings.ToLower(data), u) {
            unit = u
            // Extract the number part
            parts := strings.Fields(data)
            for _, part := range parts {
                // Try to convert to float
                if val, err := strconv.ParseFloat(part, 64); err == nil {
                    return val, unit, nil
                }
            }
        }
    }
    
    // If no unit found, try to parse entire string as number
    if val, err := strconv.ParseFloat(data, 64); err == nil {
        return val, "unknown", nil
    }
    
    return 0, "", fmt.Errorf("could not parse weight from: %s", data)
}
