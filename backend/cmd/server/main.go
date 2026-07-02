package main

import (
	"log"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"sorgu-denetim-backend/internal/audit"
	"sorgu-denetim-backend/internal/config"
	"sorgu-denetim-backend/internal/db"
	"sorgu-denetim-backend/internal/handlers"
	"sorgu-denetim-backend/internal/middleware"
	"sorgu-denetim-backend/internal/models"
)

func main() {
	cfg := config.Load()

	gormDB, err := db.NewGormDB(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("veritabanına bağlanılamadı: %v", err)
	}
	if sqlDB, err := gormDB.DB(); err == nil {
		defer sqlDB.Close()
	}
	log.Println("Veritabanına bağlantı başarılı")

	// Şema, elle yazılmış SQL migration'ları yerine GORM AutoMigrate ile
	// struct tag'lerinden türetiliyor (bkz. internal/models).
	if err := gormDB.AutoMigrate(
		&models.User{},
		&models.Product{},
		&models.AuditLog{},
		&models.Order{},
	); err != nil {
		log.Fatalf("otomatik migration başarısız: %v", err)
	}
	log.Println("Otomatik migration tamamlandı")

	router := gin.Default()

	// Vite dev sunucusu (5173) farklı bir origin olduğu için, frontend'in
	// backend'e istek atabilmesi (CORS) burada açıkça izin veriliyor.
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	auditLogger := audit.NewLogger(gormDB)

	authHandler := handlers.NewAuthHandler(gormDB, cfg.JWTSecret, auditLogger)
	router.POST("/login", authHandler.Login)

	auditHandler := handlers.NewAuditHandler(gormDB)
	router.GET("/audit",
		middleware.RequireAuth(cfg.JWTSecret),
		middleware.RequireRole("admin"),
		auditHandler.List,
	)

	sqlRunnerHandler := handlers.NewSQLRunnerHandler(gormDB, auditLogger)
	router.POST("/sql-runner",
		middleware.RequireAuth(cfg.JWTSecret),
		sqlRunnerHandler.Execute,
	)

	router.GET("/health", func(c *gin.Context) {
		sqlDB, err := gormDB.DB()
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "error", "error": err.Error()})
			return
		}
		if err := sqlDB.PingContext(c.Request.Context()); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "error", "error": err.Error()})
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
