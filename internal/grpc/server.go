package grpc

import (
	"context"
	"log"
	"net"

	pb "github.com/long1812/my-grpc-ws-app/proto" // Import the generated protobuf package
	"google.golang.org/grpc"
)

// server is used to implement the gRPC service defined in service.proto.
type server struct {
	pb.UnimplementedMyServiceServer // Embed the unimplemented server for forward compatibility
}

// NewServer creates a new gRPC server instance.
func NewServer() *grpc.Server {
	s := grpc.NewServer()
	pb.RegisterMyServiceServer(s, &server{}) // Register the service with the gRPC server
	return s
}

// Example RPC method implementation
func (s *server) ExampleMethod(ctx context.Context, req *pb.ExampleRequest) (*pb.ExampleResponse, error) {
	log.Printf("Received request: %v", req)
	// Implement your business logic here
	return &pb.ExampleResponse{Message: "Hello " + req.Name}, nil
}

// StartGRPCServer starts the gRPC server on the specified address.
func StartGRPCServer(address string) error {
	lis, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	log.Printf("gRPC server listening on %s", address)
	return grpc.Serve(lis, NewServer())
}
