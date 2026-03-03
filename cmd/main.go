package main

import (
	"test-service/config"
	// "test-service/pkg/log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func init() {
	// Load env từ gốc
	godotenv.Load()
	// // Khởi tạo Logger TRƯỚC để DB có lỗi gì thì log ra luôn
	// log.InitLogger()
	config.ConnectDB()
}

func main() {

	router := gin.New()

	// router.Use(log.GinLogger(), gin.Recovery())

	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	router.GET("/user/:user_id", func(c *gin.Context) {
		user_id := c.Param("user_id")
		c.JSON(200, gin.H{
			"data":   "userInfo",
			"userId": user_id,
		})
	})

	router.GET("/products", func(c *gin.Context) {
		price := c.Query("price")
		color := c.Query("color")
		c.JSON(200, gin.H{
			"data":  "thong tin san pham",
			"price": price,
			"color": color,
		})
	})

	router.Run()
}
