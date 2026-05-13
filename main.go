package main

import (
	"log"

	"vehicle-dispatch/config"
	"vehicle-dispatch/router"
)

func main() {
	cfg := config.Load()

	if err := config.InitDB(cfg); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	r := router.SetupRouter()

	log.Printf("Server starting on port %s", cfg.ServerPort)
	if err := r.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
