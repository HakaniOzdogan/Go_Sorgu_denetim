package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"sorgu-denetim-backend/internal/audit"
	"sorgu-denetim-backend/internal/auth"
	"sorgu-denetim-backend/internal/models"
)

// AuthHandler, login ile ilgili endpoint'leri barındırır.
// pool ve jwtSecret'a ihtiyaç duyduğu için bunları struct alanı olarak tutar
// (dependency injection) — böylece global değişkenlere ihtiyaç kalmaz.
type AuthHandler struct {
	pool      *pgxpool.Pool
	jwtSecret string
	auditLog  *audit.Logger
}

func NewAuthHandler(pool *pgxpool.Pool, jwtSecret string, auditLog *audit.Logger) *AuthHandler {
	return &AuthHandler{pool: pool, jwtSecret: jwtSecret, auditLog: auditLog}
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
	err := h.pool.QueryRow(
		c.Request.Context(),
		"SELECT id, username, password_hash, role FROM users WHERE username = $1",
		req.Username,
	).Scan(&user.ID, &user.Username, &user.PasswordHash, &user.Role)

	if err != nil {
		errMsg := "kullanıcı bulunamadı"
		h.auditLog.Record(c.Request.Context(), audit.Entry{
			Username:     req.Username,
			TableName:    "users",
			Operation:    "LOGIN",
			QueryText:    "SELECT ... FROM users WHERE username = $1",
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
			QueryText:    "SELECT ... FROM users WHERE username = $1",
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
		QueryText: "SELECT ... FROM users WHERE username = $1",
		Success:   true,
	})

	c.JSON(http.StatusOK, loginResponse{
		Token:    token,
		Username: user.Username,
		Role:     user.Role,
	})
}
