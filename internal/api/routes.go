package api

import (
	"go-tasker/internal/dashboard"

	"github.com/gin-gonic/gin"
)

// SetupRoutes configura todas as rotas da API
func SetupRoutes(router *gin.Engine, handlers *Handlers) {
	// Grupo de rotas da API
	api := router.Group("/api/v1")
	{
		// Rotas de tarefas
		tasks := api.Group("/tasks")
		{
			tasks.POST("", handlers.CreateTask)
			tasks.GET("", handlers.GetTasks)
			tasks.GET("/:id", handlers.GetTask)
		}

		// Rotas de métricas e status
		api.GET("/analytics", handlers.GetAnalytics)
		api.GET("/timeline", handlers.GetTimeline)
		api.GET("/status", handlers.GetSystemStatus)
		api.GET("/queue", handlers.GetQueueStatus)
		api.GET("/workers", handlers.GetWorkerPoolStatus)
		api.GET("/health", handlers.HealthCheck)
	}

	// Dashboard web
	dashboardHandler := dashboard.NewDashboardHandler()
	router.GET("/dashboard", dashboardHandler.ServeDashboardGin)
	router.GET("/dashboard-timeline", dashboardHandler.ServeTimelineDashboardGin)

	// Rota raiz
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Go-Tasker API",
			"version": "1.0.0",
			"endpoints": gin.H{
				"tasks":     "/api/v1/tasks",
				"analytics": "/api/v1/analytics",
				"status":    "/api/v1/status",
				"queue":     "/api/v1/queue",
				"workers":   "/api/v1/workers",
				"health":    "/api/v1/health",
				"dashboard": "/dashboard",
				"timeline":  "/dashboard-timeline",
			},
		})
	})
}
