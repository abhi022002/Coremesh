package main

import (
	"log"

	"github.com/abhi022002/Coremesh/pkg/coremesh"
)

func main() {
	app, err := coremesh.NewApp()
	if err != nil {
		log.Fatalf("Failed to initialize Coremesh: %v", err)
	}

	if err := app.Run(); err != nil {
		log.Fatalf("Coremesh stopped: %v", err)
	}
}
