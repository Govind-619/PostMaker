package main

import (
	"log"
	"net/http"
	"postmaker/handlers"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Initialize Gin router
	r := gin.Default()
	godotenv.Load()

	// Enable CORS for web interface
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Serve static files
	r.Static("/static", "./static")
	r.LoadHTMLGlob("templates/*")

	// Initialize handlers
	scraper := handlers.NewScraper()
	formatter := handlers.NewFormatter()
	watermark := handlers.NewWatermark()

	// Routes
	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"title": "PostMaker - LinkedIn Content Creator",
		})
	})

	// API routes
	api := r.Group("/api/v1")
	{
		// Scraping endpoints
		api.POST("/scrape", scraper.ScrapeWebPage)

		// Formatting endpoints
		api.POST("/format", formatter.FormatForLinkedIn)

		api.POST("/openai-linkedin", handlers.GenerateLinkedInPostFromURL)

		// Watermark endpoints
		api.POST("/watermark", watermark.AddWatermark)
		api.GET("/watermark/styles", watermark.GetWatermarkStyles)
	}

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"service": "PostMaker",
			"version": "1.0.0",
		})
	})

	// Start server
	log.Println("🚀 PostMaker server starting on :8080")
	log.Println("📱 Web interface: http://localhost:8080")
	log.Println("🔧 API endpoints: http://localhost:8080/api/v1/")

	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
