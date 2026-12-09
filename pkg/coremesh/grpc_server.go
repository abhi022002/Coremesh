package coremesh

import (
	"net"

	"github.com/abhi022002/Coremesh/pkg/service"
	coremeshv1 "github.com/abhi022002/Coremesh/proto/gen/coremesh/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type GRPCServer struct {
	server   *grpc.Server
	listener net.Listener
}

func NewGRPCServer(address string) (*GRPCServer, error) {

	// TCP listener
	lis, err := net.Listen("tcp", address)
	if err != nil {
		return nil, err
	}

	// gRPC server
	s := grpc.NewServer()

	// Register SchemaService implementation
	coremeshv1.RegisterSchemaServiceServer(s, service.NewVaultService())

	// reflection for Postman
	reflection.Register(s)

	return &GRPCServer{server: s, listener: lis}, nil
}

// Starting the gRPC server
func (g *GRPCServer) Start() error {
	return g.server.Serve(g.listener)
}

// Gracefully stop the server
func (g *GRPCServer) Stop() {
	g.server.GracefulStop()
}
