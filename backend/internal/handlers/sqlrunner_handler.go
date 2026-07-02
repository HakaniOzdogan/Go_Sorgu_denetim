package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"sorgu-denetim-backend/internal/audit"
	"sorgu-denetim-backend/internal/middleware"
	"sorgu-denetim-backend/internal/sqlrunner"
)

// queryTimeout, tek bir SQL Runner sorgusunun çalışabileceği maksimum süre.
// Kullanıcı yanlışlıkla çok büyük/yavaş bir sorgu yazsa bile sunucuyu kilitlememesi için.
const queryTimeout = 5 * time.Second

// maxRows, SELECT sonuçlarında Vue'ya dönecek maksimum satır sayısı.
const maxRows = 200

// SQLRunnerHandler kullanıcının serbestçe yazdığı SQL'i çalıştırır. Bu özellik
// GORM'un model-merkezli yaklaşımına uymuyor: sabit bir struct/model olmadığı
// için burada GORM'un Raw/Exec "kaçış kapısı" metodları kullanılıyor, gerçek
// ORM faydası (struct mapping, ilişkiler) devreye girmiyor.
type SQLRunnerHandler struct {
	db       *gorm.DB
	auditLog *audit.Logger
}

func NewSQLRunnerHandler(db *gorm.DB, auditLog *audit.Logger) *SQLRunnerHandler {
	return &SQLRunnerHandler{db: db, auditLog: auditLog}
}

type runQueryRequest struct {
	Query string `json:"query" binding:"required"`
}

// Execute, POST /sql-runner isteğini karşılar: sorguyu doğrular, çalıştırır,
// sonucu döner ve her denemeyi (başarılı/başarısız) audit_log'a yazar.
func (h *SQLRunnerHandler) Execute(c *gin.Context) {
	var req runQueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "query alanı zorunludur"})
		return
	}

	claims, ok := middleware.CurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "kimlik doğrulanamadı"})
		return
	}

	validated, err := sqlrunner.Validate(req.Query, claims.Role)
	if err != nil {
		errMsg := err.Error()
		h.auditLog.Record(c.Request.Context(), audit.Entry{
			UserID:       &claims.UserID,
			Username:     claims.Username,
			Operation:    "REJECTED",
			QueryText:    req.Query,
			Success:      false,
			ErrorMessage: &errMsg,
		})
		c.JSON(http.StatusForbidden, gin.H{"error": errMsg})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), queryTimeout)
	defer cancel()

	if validated.Operation == "SELECT" {
		h.runSelect(ctx, c, claims.UserID, claims.Username, req.Query, validated)
		return
	}
	h.runWrite(ctx, c, claims.UserID, claims.Username, req.Query, validated)
}

func (h *SQLRunnerHandler) runSelect(ctx context.Context, c *gin.Context, userID int, username, rawQuery string, v sqlrunner.ValidatedQuery) {
	rows, err := h.db.WithContext(ctx).Raw(rawQuery).Rows()
	if err != nil {
		h.logResult(ctx, userID, username, rawQuery, v, false, &err, nil)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		h.logResult(ctx, userID, username, rawQuery, v, false, &err, nil)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	results := []map[string]any{}
	for rows.Next() && len(results) < maxRows {
		values := make([]any, len(columns))
		pointers := make([]any, len(columns))
		for i := range values {
			pointers[i] = &values[i]
		}
		if err := rows.Scan(pointers...); err != nil {
			h.logResult(ctx, userID, username, rawQuery, v, false, &err, nil)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		row := make(map[string]any, len(columns))
		for i, col := range columns {
			row[col] = values[i]
		}
		results = append(results, row)
	}

	rowCount := len(results)
	h.logResult(ctx, userID, username, rawQuery, v, true, nil, &rowCount)

	c.JSON(http.StatusOK, gin.H{
		"columns":   columns,
		"rows":      results,
		"row_count": rowCount,
	})
}

func (h *SQLRunnerHandler) runWrite(ctx context.Context, c *gin.Context, userID int, username, rawQuery string, v sqlrunner.ValidatedQuery) {
	result := h.db.WithContext(ctx).Exec(rawQuery)
	if result.Error != nil {
		h.logResult(ctx, userID, username, rawQuery, v, false, &result.Error, nil)
		c.JSON(http.StatusBadRequest, gin.H{"error": result.Error.Error()})
		return
	}

	rowCount := int(result.RowsAffected)
	h.logResult(ctx, userID, username, rawQuery, v, true, nil, &rowCount)

	c.JSON(http.StatusOK, gin.H{"row_count": rowCount})
}

func (h *SQLRunnerHandler) logResult(ctx context.Context, userID int, username, rawQuery string, v sqlrunner.ValidatedQuery, success bool, execErr *error, rowCount *int) {
	var errMsg *string
	if execErr != nil {
		msg := (*execErr).Error()
		errMsg = &msg
	}
	h.auditLog.Record(ctx, audit.Entry{
		UserID:       &userID,
		Username:     username,
		TableName:    v.TableName,
		Operation:    v.Operation,
		QueryText:    rawQuery,
		Success:      success,
		ErrorMessage: errMsg,
		RowCount:     rowCount,
	})
}
