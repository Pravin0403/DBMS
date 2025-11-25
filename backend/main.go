package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	"task-manager/config"
	"task-manager/controllers"
	"task-manager/models"
	"task-manager/routes"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func main() {
	config.LoadConfig()

	db, err := sql.Open("postgres", config.GetDBConnectionString())
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("Failed to ping database:", err)
	}
	fmt.Println("✅ Connected to PostgreSQL")

	taskRepo := models.NewTaskRepository(db)
	taskController := controllers.NewTaskController(taskRepo)

	eventRepo := models.NewCalendarEventRepository(db)
	eventController := controllers.NewCalendarController(eventRepo)

	router := gin.Default()
	routes.SetupRoutes(router, taskController, eventController)

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "OK",
			"message": "Server is running",
		})
	})

	fmt.Printf("🚀 Server starting on port %s\n", config.AppConfig.Port)
	if err := http.ListenAndServe(":"+config.AppConfig.Port, router); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
