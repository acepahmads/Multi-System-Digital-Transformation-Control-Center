package main

import (
	"log"

	"control-center-backend/config"
	"control-center-backend/internal/api"
	"control-center-backend/internal/api/ws"
	"control-center-backend/internal/database"
)

func main() {
	log.Println("Initializing Multi-System Digital Transformation Control Center Server...")

	// 1. Load Configuration
	cfg := config.LoadConfig()

	// 2. Start WebSocket Hub in background
	go ws.GlobalHub.Run()

	// 3. Initialize Database (MySQL or SQLite fallback)
	db, err := database.InitDB(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// 4. Setup API Router
	router := api.SetupRouter(db)

	// 5. Start HTTP Server
	log.Printf("Control Center API Server listening on port %s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Server startup failed: %v", err)
	}
}
