package coremesh

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
)

type App struct {
	grpcServer *GRPCServer
	port       string
}

func NewApp() (*App, error) {

	// Reading port from env file
	port := os.Getenv("PORT")

	if port == "" {
		port = "50051"
	}

	// Creating gRPC server
	grpcServer, err := NewGRPCServer(":" + port)
	if err != nil {
		return nil, err
	}

	return &App{
		grpcServer: grpcServer,
		port:       port,
	}, nil
}

func (a *App) Run() error {

	// Listen for termination signals
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// Starting gRPC server
	serverErr := make(chan error, 1)

	go func() {
		log.Printf("Coremesh gRPC server listening on :%s", a.port)
		serverErr <- a.grpcServer.Start()
	}()

	// crtl+c to stop the server
	select {
	case <-ctx.Done():
		log.Println("Shutting down server...")
		a.grpcServer.Stop()
		return nil

	case err := <-serverErr:
		return err
	}
}
