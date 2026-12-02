package routes

import (
	"default/internal/handlers"
	"default/internal/middlewares"
	"net/http"

	"gorm.io/gorm"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine, db *gorm.DB) {
	router.Static("/uploads", "./uploads")

	router.Use(cors.New(cors.Config{
		AllowOrigins:     allowedOrigins(),
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))
	router.OPTIONS("/*path", func(c *gin.Context) {
		c.AbortWithStatus(http.StatusNoContent)
	})

	userHandler := handlers.UsersHandler(db)
	taskHandler := handlers.TasksHandler(db)

	api := router.Group("/api")
	registerPublicRoutes(api, userHandler)
	registerProtectedRoutes(api, userHandler, taskHandler)
}

func allowedOrigins() []string {
	if gin.Mode() == gin.ReleaseMode {
		return []string{"https://rutinku.com"}
	}

	return []string{"http://localhost:5173"}
}

func registerPublicRoutes(api *gin.RouterGroup, userHandler *handlers.UserHandler) {
	api.POST("/register/family", userHandler.RegisterFamily)
	api.POST("/login/admin", userHandler.LoginParent)
	api.POST("/login/child", userHandler.LoginChild)
	api.POST("/logout", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "logout successful"})
	})
}

func registerProtectedRoutes(api *gin.RouterGroup, userHandler *handlers.UserHandler, taskHandler *handlers.TaskHandler) {
	protected := api.Group("")
	protected.Use(middlewares.AuthMiddleware())

	protected.GET("/me", userHandler.Me)
	protected.GET("/users", userHandler.GetUsers)
	protected.POST("/users", userHandler.CreateUser)
	protected.GET("/children", userHandler.GetChildren)
	protected.POST("/children", userHandler.CreateChild)
	protected.PUT("/children/:id/pin", userHandler.UpdateChildPin)
	protected.GET("/family", userHandler.GetFamily)
	protected.PUT("/family", userHandler.UpdateFamily)
	protected.POST("/tasks", taskHandler.CreateTask)
	protected.GET("/rewards/catalog", taskHandler.GetRewardCatalog)
	protected.GET("/tasks/calendar", taskHandler.GetCalendarTasks)
	protected.GET("/tasks/detail/:id", taskHandler.GetChildTaskDetail)
	protected.GET("/tasks/home", taskHandler.GetChildHomeTasks)
	protected.GET("/tasks/today", taskHandler.GetTodayTasks)
	protected.GET("/users/:id", userHandler.GetUserByID)
	protected.DELETE("/users/:id", userHandler.DeleteUser)
}
