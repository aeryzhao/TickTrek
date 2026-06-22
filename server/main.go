package main

import (
	"log"
	"os"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"ticktrek/controllers"
	"ticktrek/models"
)

func main() {
	// Ensure data directory exists
	if _, err := os.Stat("data"); os.IsNotExist(err) {
		os.Mkdir("data", 0755)
	}

	// 初始化数据库
	db, err := gorm.Open(sqlite.Open("data/ticktrek.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// 自动迁移数据库模型
	db.AutoMigrate(&models.Task{})

	// 初始化Gin路由
	r := gin.Default()

	// 配置CORS
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5182"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Requested-With"},
		ExposeHeaders:    []string{"Content-Length", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// 初始化控制器
	taskController := controllers.NewTaskController(db)

	// 设置API路由
	api := r.Group("/api")
	{
		tasks := api.Group("/tasks")
		{
			tasks.GET("/", taskController.GetAllTasks)
			tasks.GET("/:id", taskController.GetTask)
			tasks.POST("/", taskController.CreateTask)
			tasks.PUT("/:id", taskController.UpdateTask)
			tasks.PATCH("/:id/progress", taskController.UpdateTaskProgress)
			tasks.DELETE("/:id", taskController.DeleteTask)
		}
	}

	// 启动服务器
	if err := r.Run(":8082"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
