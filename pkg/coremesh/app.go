package coremesh

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/abhi022002/Coremesh/pkg/config"
)

type App struct {
	grpcServer *GRPCServer
	httpServer *HTTPServer
	grpcPort   string
	httpPort   string
}

func NewApp(cfg *config.Config) (*App, error) {
	grpcPort := fmt.Sprintf("%d", cfg.Server.GRPC.Port)
	httpPort := fmt.Sprintf("%d", cfg.Server.HTTP.Port)

	grpcServer, err := NewGRPCServer(":" + grpcPort)
	if err != nil {
		return nil, err
	}

	httpServer, err := NewHTTPServer(":"+httpPort, "localhost:"+grpcPort)
	if err != nil {
		return nil, err
	}

	return &App{
		grpcServer: grpcServer,
		httpServer: httpServer,
		grpcPort:   grpcPort,
		httpPort:   httpPort,
	}, nil
}

func (a *App) Run() error {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	serverErr := make(chan error, 1)

	go func() {
		log.Printf("Coremesh gRPC server listening on :%s", a.grpcPort)
		serverErr <- a.grpcServer.Start()
	}()

	go func() {
		log.Printf("Coremesh HTTP server listening on :%s", a.httpPort)
		a.httpServer.Start()
	}()

	select {
	case <-ctx.Done():
		log.Println("Shutting down servers...")
		a.httpServer.Stop(context.Background())
		a.grpcServer.Stop()
		return nil

	case err := <-serverErr:
		return err
	}
}
