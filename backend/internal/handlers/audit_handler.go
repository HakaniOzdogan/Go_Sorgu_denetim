package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"sorgu-denetim-backend/internal/models"
)

type AuditHandler struct {
	db *gorm.DB
}

func NewAuditHandler(db *gorm.DB) *AuditHandler {
	return &AuditHandler{db: db}
}

// List, GET /audit isteğini karşılar. Opsiyonel query parametreleriyle
// (username, table, operation) filtreleme yapılabilir; sonuçlar en
// yeniden en eskiye sıralanır ve en fazla 100 kayıt döner.
func (h *AuditHandler) List(c *gin.Context) {
	username := c.Query("username")
	tableName := c.Query("table")
	operation := c.Query("operation")

	query := h.db.WithContext(c.Request.Context()).Model(&models.AuditLog{})
	if username != "" {
		query = query.Where("username = ?", username)
	}
	if tableName != "" {
		query = query.Where("table_name = ?", tableName)
	}
	if operation != "" {
		query = query.Where("operation = ?", operation)
	}

	logs := []models.AuditLog{}
	if err := query.Order("created_at DESC").Limit(100).Find(&logs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "audit logları okunamadı"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"logs": logs})
}
