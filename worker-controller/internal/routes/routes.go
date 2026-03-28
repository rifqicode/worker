package routes

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
	"worker-controller/datasource"
	"worker-controller/docs"
	"worker-controller/internal/auth"
	"worker-controller/internal/common"
	"worker-controller/internal/config"
	"worker-controller/internal/job"
	"worker-controller/internal/middleware"
	"worker-controller/internal/user"
	"worker-controller/pkg/kafka"

	"github.com/gin-gonic/gin"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/mem"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"
)

func SetupRoutes(db *gorm.DB, publisher kafka.Publisher, cfg *config.Config) *gin.Engine {
	router := gin.New()

	docs.SwaggerInfo.BasePath = "/api/v1"

	router.Use(middleware.RequestIDMiddleware())
	router.Use(middleware.LoggerMiddleware())
	router.Use(middleware.RecoveryMiddleware())
	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.ErrorHandlerMiddleware())
	router.Use(middleware.TimeoutMiddleware(30 * time.Second))

	txManager := common.NewTxManager(db)
	userRepo := user.NewRepository(db)
	userService := user.NewService(userRepo)
	authRepo := auth.NewRepository(db)
	authService := auth.NewService(userService, authRepo)
	jobRepo := job.NewRepository(db)
	jobService := job.NewService(jobRepo, txManager, publisher, cfg)

	authHandler := auth.NewHandler(authService, userService)
	userHandler := user.NewHandler(userService)
	jobHandler := job.NewHandler(jobService)

	// tx manager

	router.GET("/health", healthCheck)
	router.GET("/health/db", databaseHealthCheck)
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	v1 := router.Group("/api/v1")
	{
		setupTestingRoutes(v1)
		setupAuthRoutes(v1, authHandler, authService)
		setupUserRoutes(v1, userHandler, authService)
		setupJobRoutes(v1, jobHandler, authService)
	}

	return router
}

func healthCheck(c *gin.Context) {
	percent, err := cpu.Percent(1*time.Second, false)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":    "ERROR",
			"message":   "Failed to get CPU usage",
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		})
		return
	}
	v, err := mem.VirtualMemory()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":    "ERROR",
			"message":   "Failed to get memory usage",
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		})
		return
	}

	d, err := disk.Usage("/")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":    "ERROR",
			"message":   "Failed to get disk usage",
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":     "OK",
		"message":    "Server is running",
		"timestamp":  time.Now().UTC().Format(time.RFC3339),
		"version":    "0.1.0",
		"cpu_usage":  percent[0],
		"mem_usage":  v.UsedPercent,
		"disk_usage": d.UsedPercent,
	})
}

func databaseHealthCheck(c *gin.Context) {
	if datasource.CheckDB() {
		c.JSON(http.StatusOK, gin.H{
			"status":    "OK",
			"message":   "Database is healthy",
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		})
		return
	}

	c.JSON(http.StatusServiceUnavailable, gin.H{
		"status":    "ERROR",
		"message":   "Database is unhealthy",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}

func setupAuthRoutes(rg *gin.RouterGroup, authHandler *auth.Handler, authService auth.Service) {
	auth := rg.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
		auth.POST("/refresh", authHandler.RefreshToken)
		auth.POST("/logout", authHandler.Logout)
		auth.GET("/me", middleware.AuthMiddleware(authService), authHandler.Me)
	}
}

func setupUserRoutes(rg *gin.RouterGroup, userHandler *user.Handler, authService auth.Service) {
	users := rg.Group("/users")
	users.Use(middleware.AuthMiddleware(authService))
	{
		users.POST("", userHandler.CreateUser)
		users.GET("", userHandler.GetAllUsers)
		users.GET("/:id", userHandler.GetUser)
		users.PUT("/:id", userHandler.UpdateUser)
		users.DELETE("/:id", userHandler.DeleteUser)
	}
}

func setupJobRoutes(rg *gin.RouterGroup, jobHandler *job.Handler, authService auth.Service) {
	jobs := rg.Group("/jobs")
	jobs.Use(middleware.AuthMiddleware(authService))
	{
		jobs.POST("", jobHandler.CreateJob)
		jobs.GET("", jobHandler.GetAllJobs)
		jobs.GET("/:id", jobHandler.GetJob)
		jobs.POST("/:id/retry", jobHandler.RetryJob)
		jobs.GET("/queues", jobHandler.GetAllQueues)
		jobs.GET("/queues/summary", jobHandler.GetQueueSummaryByFilter)
		jobs.GET("/queues/:id", jobHandler.GetQueue)
		jobs.POST("/queues/retry", jobHandler.RetryQueue)
		jobs.POST("/queues/:id/retry", jobHandler.RetryQueueByID)
	}
}

func setupTestingRoutes(rg *gin.RouterGroup) {
	rg.GET("/dummy/datasource", dummyDatasourceHandler)
}

func dummyDatasourceHandler(c *gin.Context) {
	records := make([]json.RawMessage, 0, 10)
	for i := 1; i <= 10; i++ {
		payload := map[string]any{
			"order_id": fmt.Sprintf("A-%03d", i),
			"email":    fmt.Sprintf("user%02d@example.com", i),
			"amount":   i * 1000,
			"source":   "worker-controller-dummy",
		}

		raw, err := json.Marshal(payload)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   "failed to build dummy datasource payload",
			})
			return
		}

		records = append(records, raw)
	}

	c.JSON(http.StatusOK, job.DataSourceResult{
		Success: true,
		Data:    records,
	})
}
