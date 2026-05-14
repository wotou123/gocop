package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gocop/config"
	"gocop/middleware"
	"gocop/models"
	"gocop/routes"
)

func init() {
	godotenv.Load()
}

func main() {
	// 初始化数据库
	db, err := config.InitDB()
	if err != nil {
		log.Fatal("failed to connect to database:", err)
	}

	// 自动迁移
	db.AutoMigrate(&models.User{})

	// 初始化 Gin
	router := gin.Default()

	// 应用中间件
	router.Use(middleware.CORSMiddleware())

	// 健康检查路由
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// 设置路由
	routes.SetupAuthRoutes(router)

	// 运行服务器
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Server running on port %s\n", port)
	router.Run(":" + port)
}