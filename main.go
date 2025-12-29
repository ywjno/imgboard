package main

import (
	"embed"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ywjno/imgboard/config"
	"github.com/ywjno/imgboard/handlers"
	"github.com/ywjno/imgboard/scanner"
)

//go:embed static/*
var staticFiles embed.FS

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	log.Printf("ImgBoard starting...")
	log.Printf("Scanning directory: %s", cfg.RootPath)
	log.Printf("Server port: %s", cfg.Port)

	// Create scanner
	imgScanner := scanner.NewScanner(cfg.RootPath)

	// Create handlers
	albumHandler := handlers.NewAlbumHandler(imgScanner)
	imageHandler := handlers.NewImageHandler(cfg.RootPath)
	configHandler := handlers.NewConfigHandler(cfg)

	// Set Gin mode
	if cfg.Debug {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	// Create Gin router
	router := gin.Default()

	// Serve embedded static files
	router.GET("/", func(c *gin.Context) {
		data, err := staticFiles.ReadFile("static/index.html")
		if err != nil {
			c.String(http.StatusInternalServerError, "Error loading page")
			return
		}
		c.Data(http.StatusOK, "text/html; charset=utf-8", data)
	})

	// API routes
	api := router.Group("/api")
	{
		api.GET("/config", configHandler.GetConfig)
		api.GET("/albums", albumHandler.GetAlbums)
		api.GET("/albums/*path", albumHandler.GetAlbumImages)
	}

	// Image serving route
	router.GET("/images/*filepath", imageHandler.ServeImage)

	// Start server
	log.Printf("Starting imgboard server on http://localhost%s", cfg.Port)
	if err := router.Run(cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
