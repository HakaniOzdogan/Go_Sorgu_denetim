package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"sorgu-denetim-backend/internal/config"
	"sorgu-denetim-backend/internal/db"
	"sorgu-denetim-backend/internal/handlers"
)

func main() {
	cfg := config.Load()

	pool, err := db.NewPool(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("veritabanına bağlanılamadı: %v", err)
	}
	defer pool.Close()
	log.Println("Veritabanına bağlantı başarılı")

	router := gin.Default()

	authHandler := handlers.NewAuthHandler(pool, cfg.JWTSecret)
	router.POST("/login", authHandler.Login)

	router.GET("/health", func(c *gin.Context) {
		if err := pool.Ping(c.Request.Context()); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status": "error",
				"error":  err.Error(),
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "database": "connected"})
	})

	addr := ":" + cfg.ServerPort
	log.Printf("Sunucu %s portunda başlıyor\n", addr)
	if err := router.Run(addr); err != nil {
		log.Fatalf("sunucu başlatılamadı: %v", err)
	}
}
