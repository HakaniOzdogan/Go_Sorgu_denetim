package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"sorgu-denetim-backend/internal/audit"
	"sorgu-denetim-backend/internal/auth"
	"sorgu-denetim-backend/internal/models"
)

// AuthHandler, login ile ilgili endpoint'leri barındırır.
// db ve jwtSecret'a ihtiyaç duyduğu için bunları struct alanı olarak tutar
// (dependency injection) — böylece global değişkenlere ihtiyaç kalmaz.
type AuthHandler struct {
	db        *gorm.DB
	jwtSecret string
	auditLog  *audit.Logger
}

func NewAuthHandler(db *gorm.DB, jwtSecret string, auditLog *audit.Logger) *AuthHandler {
	return &AuthHandler{db: db, jwtSecret: jwtSecret, auditLog: auditLog}
}

type loginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type loginResponse struct {
	Token    string `json:"token"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

// Login, POST /login isteğini karşılar: kullanıcı adı/şifre doğrulanır,
// başarılıysa bir JWT üretilip döner.
func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "kullanıcı adı ve şifre zorunludur"})
		return
	}

	var user models.User
	err := h.db.WithContext(c.Request.Context()).
		Where("username = ?", req.Username).
		First(&user).Error

	if err != nil {
		errMsg := "kullanıcı bulunamadı"
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			errMsg = err.Error()
		}
		h.auditLog.Record(c.Request.Context(), audit.Entry{
			Username:     req.Username,
			TableName:    "users",
			Operation:    "LOGIN",
			QueryText:    "SELECT ... FROM users WHERE username = ?",
			Success:      false,
			ErrorMessage: &errMsg,
		})
		c.JSON(http.StatusUnauthorized, gin.H{"error": "kullanıcı adı veya şifre hatalı"})
		return
	}

	if err := auth.CheckPassword(req.Password, user.PasswordHash); err != nil {
		errMsg := "şifre hatalı"
		h.auditLog.Record(c.Request.Context(), audit.Entry{
			UserID:       &user.ID,
			Username:     user.Username,
			TableName:    "users",
			Operation:    "LOGIN",
			QueryText:    "SELECT ... FROM users WHERE username = ?",
			Success:      false,
			ErrorMessage: &errMsg,
		})
		c.JSON(http.StatusUnauthorized, gin.H{"error": "kullanıcı adı veya şifre hatalı"})
		return
	}

	token, err := auth.GenerateToken(h.jwtSecret, user.ID, user.Username, user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "token üretilemedi"})
		return
	}

	h.auditLog.Record(c.Request.Context(), audit.Entry{
		UserID:    &user.ID,
		Username:  user.Username,
		TableName: "users",
		Operation: "LOGIN",
		QueryText: "SELECT ... FROM users WHERE username = ?",
		Success:   true,
	})

	c.JSON(http.StatusOK, loginResponse{
		Token:    token,
		Username: user.Username,
		Role:     user.Role,
	})
}
