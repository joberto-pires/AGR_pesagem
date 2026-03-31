package reader

import (
	models "AGR_pesagem/model"
	"bufio"
	"fmt"
	"net"
	"strings"
	"time"
)

type TCPReader struct {
    conn     net.Conn
    config   TCPConfig
    name     string
    reader   *bufio.Reader
}

type TCPConfig struct {
    Address  string `json:"address"`
    Port     int    `json:"port"`
    Timeout  int    `json:"timeout_seconds"`
}

func NewTCPReader(config TCPConfig) *TCPReader {
    return &TCPReader{
        config: config,
        name:   fmt.Sprintf("TCP-%s:%d", config.Address, config.Port),
    }
}

func (t *TCPReader) Connect() error {
    address := fmt.Sprintf("%s:%d", t.config.Address, t.config.Port)
    conn, err := net.DialTimeout("tcp", address, time.Duration(t.config.Timeout)*time.Second)
    if err != nil {
        return fmt.Errorf("failed to connect to TCP scale: %v", err)
    }
    
    t.conn = conn
    t.reader = bufio.NewReader(conn)
    return nil
}

func (t *TCPReader) Read() (*models.WeightReading, error) {
    if t.conn == nil {
        return nil, fmt.Errorf("not connected")
    }
    
    // Read until newline
    line, err := t.reader.ReadString('\n')
    if err != nil {
        return nil, fmt.Errorf("failed to read from TCP connection: %v", err)
    }
    
    // Parse the weight data (reuse the same parser)
    weight, unit, err := parseWeightData(line)
    if err != nil {
        return nil, err
    }
    
    return &models.WeightReading{
        Value:     weight,
        Unit:      unit,
        Timestamp: time.Now(),
        Source:    t.name,
        RawData:   strings.TrimSpace(line),
    }, nil
}

func (t *TCPReader) Close() error {
    if t.conn != nil {
        return t.conn.Close()
    }
    return nil
}

func (t *TCPReader) GetName() string {
    return t.name
}
