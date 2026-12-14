package main

import (
	"log"

	"github.com/abhi022002/Coremesh/pkg/config"
	"github.com/abhi022002/Coremesh/pkg/coremesh"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	app, err := coremesh.NewApp(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize Coremesh: %v", err)
	}

	if err := app.Run(); err != nil {
		log.Fatalf("Coremesh stopped: %v", err)
	}
}
