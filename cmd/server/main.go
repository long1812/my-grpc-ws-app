package main

import (
    "log"
    "net"
    "net/http"

    "github.com/long1812/my-grpc-ws-app/proto"
    "github.com/long1812/my-grpc-ws-app/internal/grpc"
    "github.com/long1812/my-grpc-ws-app/internal/ws"
)

func main() {
    // Initialize gRPC server
    grpcServer := grpc.NewServer()
    grpcService := grpc.NewMyService() // Replace with actual service initialization
    grpc.RegisterMyServiceServer(grpcServer, grpcService) // Replace with actual service registration

    // Start gRPC server
    go func() {
        lis, err := net.Listen("tcp", ":50051")
        if err != nil {
            log.Fatalf("failed to listen: %v", err)
        }
        log.Println("gRPC server listening on :50051")
        if err := grpcServer.Serve(lis); err != nil {
            log.Fatalf("failed to serve gRPC: %v", err)
        }
    }()

    // Initialize WebSocket server
    hub := ws.NewHub()
    go hub.Run()

    http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
        ws.HandleWebSocket(hub, w, r)
    })

    // Start WebSocket server
    log.Println("WebSocket server listening on :8080")
    if err := http.ListenAndServe(":8080", nil); err != nil {
        log.Fatalf("failed to serve WebSocket: %v", err)
    }
}