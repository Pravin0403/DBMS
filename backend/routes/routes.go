package routes

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

type TaskController interface {
	GetTasks(*gin.Context)
	GetTask(*gin.Context)
	CreateTask(*gin.Context)
	UpdateTask(*gin.Context)
	DeleteTask(*gin.Context)
}

type CalendarController interface {
    GetEvents(*gin.Context)
    GetEvent(*gin.Context)
    CreateEvent(*gin.Context)
    UpdateEvent(*gin.Context)
    DeleteEvent(*gin.Context)
    GetEventsInRange(*gin.Context)
}

func SetupRoutes(router *gin.Engine, taskController TaskController, calendarController CalendarController) {
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"http://localhost:3000"}
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization", "X-User-ID"}
	config.AllowCredentials = true

	router.Use(cors.New(config))

	api := router.Group("/api")
	{
		v1 := api.Group("/v1")
		{
			tasks := v1.Group("/tasks")
			{
				tasks.GET("", taskController.GetTasks)
				tasks.GET(":id", taskController.GetTask)
				tasks.POST("", taskController.CreateTask)
				tasks.PUT(":id", taskController.UpdateTask)
				tasks.DELETE(":id", taskController.DeleteTask)
			}

            events := v1.Group("/events")
            {
                events.GET("", calendarController.GetEvents)
                events.GET(":id", calendarController.GetEvent)
                events.GET("range", calendarController.GetEventsInRange)
                events.POST("", calendarController.CreateEvent)
                events.PUT(":id", calendarController.UpdateEvent)
                events.DELETE(":id", calendarController.DeleteEvent)
            }
		}
	}
}
