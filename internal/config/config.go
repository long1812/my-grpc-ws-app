package config

import (
    "os"
    "log"
)

type Config struct {
    GRPCPort string
    WSPort   string
}

func LoadConfig() *Config {
    grpcPort := os.Getenv("GRPC_PORT")
    if grpcPort == "" {
        grpcPort = "50051" // default gRPC port
    }

    wsPort := os.Getenv("WS_PORT")
    if wsPort == "" {
        wsPort = "8080" // default WebSocket port
    }

    return &Config{
        GRPCPort: grpcPort,
        WSPort:   wsPort,
    }
}

func InitLogger() {
    log.SetFlags(log.LstdFlags | log.Lshortfile)
}
