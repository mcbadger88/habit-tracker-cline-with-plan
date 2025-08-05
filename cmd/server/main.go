package main

import (
	"go-habit-tracker/internal/database"
	"go-habit-tracker/internal/handlers"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize database
	if err := database.InitDatabase(); err != nil {
		log.Fatal("Failed to initialize database:", err)
	}

	// Create Gin router
	r := gin.Default()

	// Serve static files
	r.Static("/static", "./web/static")
	r.LoadHTMLGlob("web/templates/*")

	// Create handler
	habitHandler := handlers.NewHabitHandler()

	// Web routes
	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"title": "Habit Tracker",
		})
	})

	// API routes
	api := r.Group("/api")
	{
		// Habit routes
		api.GET("/habits", habitHandler.GetAllHabits)
		api.POST("/habits", habitHandler.CreateHabit)
		api.GET("/habits/:id", habitHandler.GetHabitByID)
		api.PUT("/habits/:id", habitHandler.UpdateHabit)
		api.DELETE("/habits/:id", habitHandler.DeleteHabit)
		api.POST("/habits/:id/complete", habitHandler.CompleteHabit)
		api.DELETE("/habits/:id/complete", habitHandler.UncompleteHabit)
		api.GET("/habits/:id/stats", habitHandler.GetHabitStats)

		// Category routes
		api.GET("/categories", habitHandler.GetAllCategories)

		// Dashboard route
		api.GET("/dashboard", habitHandler.GetDashboard)
	}

	log.Println("Starting server on :8080")
	log.Fatal(r.Run(":8080"))
}
