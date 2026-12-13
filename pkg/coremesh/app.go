package coremesh

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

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
		if err := a.httpServer.Start(); err != nil && err != http.ErrServerClosed {
			serverErr <- fmt.Errorf("HTTP server error: %v", err)
		}
	}()

	select {
	case <-ctx.Done():
		log.Println("Shutting down servers...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := a.httpServer.Stop(shutdownCtx); err != nil {
			log.Printf("HTTP shutdown error: %v", err)
		}

		a.grpcServer.Stop()
		return nil

	case err := <-serverErr:
		return err
	}
}
