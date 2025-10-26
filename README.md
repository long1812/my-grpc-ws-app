# My gRPC WebSocket Application

This project is a high-performance application that utilizes gRPC for remote procedure calls and WebSocket for real-time communication. It is built using Go and follows a modular architecture.

## Project Structure

```
my-grpc-ws-app
├── cmd
│   └── server
│       └── main.go          # Entry point of the application
├── proto
│   └── service.proto        # Protocol Buffers definition for gRPC service
├── internal
│   ├── grpc
│   │   └── server.go        # Implementation of the gRPC server
│   ├── ws
│   │   ├── hub.go           # WebSocket hub for managing connections
│   │   └── handler.go       # WebSocket handler functions
│   ├── config
│   │   └── config.go        # Application configuration management
│   └── logger
│       └── logger.go        # Logging functionality
├── scripts
│   └── gen_proto.ps1        # Script to generate Go code from Protocol Buffers
├── go.mod                   # Module definition and dependencies
├── Makefile                 # Build instructions and commands
└── README.md                # Project documentation
```

## Setup Instructions

1. **Install Go**: Ensure you have Go installed on your machine. You can download it from [golang.org](https://golang.org/dl/).

2. **Install Protocol Buffers Compiler**: Download and install the Protocol Buffers compiler (protoc) from [the official site](https://developers.google.com/protocol-buffers/docs/downloads). Ensure that the path to `protoc` is added to your system's PATH environment variable.

3. **Generate Go Code from Protocol Buffers**:
   - Navigate to the `scripts` directory.
   - Run the PowerShell script to generate Go code:
     ```
     .\gen_proto.ps1
     ```

4. **Build the Application**:
   - Use the Makefile to build the application:
     ```
     make build
     ```

5. **Run the Application**:
   - Start the server by running:
     ```
     go run cmd/server/main.go
     ```

## Usage

- The gRPC server will listen for incoming RPC calls, while the WebSocket server will handle real-time communication with clients.
- You can interact with the gRPC service using any gRPC client, and connect to the WebSocket server using a WebSocket client.

## Contributing

Contributions are welcome! Please feel free to submit a pull request or open an issue for any enhancements or bug fixes.

## License

This project is licensed under the MIT License. See the LICENSE file for details.