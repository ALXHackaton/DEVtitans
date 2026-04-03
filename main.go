package main

import (
	"kuriftu/api/handlers"
	"kuriftu/config"
	"kuriftu/repository"
	"kuriftu/services"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize config
	cfg := config.NewConfig()

	// Connect to DB (SQLite database file)
	err := cfg.ConnectDB("./kuriftu.db")
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer cfg.CloseDB()

	// Create tables
	repo := repository.NewRepository(cfg.DB)
	err = repo.CreateTables()
	if err != nil {
		log.Fatal("Failed to create tables:", err)
	}

	// Initialize services
	complaintService := services.NewComplaintService(repo)

	// Initialize handlers
	h := handlers.NewHandler(complaintService, repo)

	// Initialize Gin
	r := gin.Default()

	// Routes
	r.POST("/complaints", h.SubmitComplaint)
	r.GET("/rooms", h.GetRooms)
	r.GET("/rooms/:id", h.GetRoom)
	r.GET("/metrics/:room_id", h.GetRoomMetrics)

	// Start server
	log.Println("Server starting on :8080")
	r.Run(":8080")
}