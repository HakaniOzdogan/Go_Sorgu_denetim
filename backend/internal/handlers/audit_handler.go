package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AuditHandler struct {
	pool *pgxpool.Pool
}

func NewAuditHandler(pool *pgxpool.Pool) *AuditHandler {
	return &AuditHandler{pool: pool}
}

type auditLogRow struct {
	ID           int64     `json:"id"`
	Username     string    `json:"username"`
	TableName    string    `json:"table_name"`
	Operation    string    `json:"operation"`
	QueryText    string    `json:"query_text"`
	Success      bool      `json:"success"`
	ErrorMessage *string   `json:"error_message"`
	RowCount     *int      `json:"row_count"`
	CreatedAt    time.Time `json:"created_at"`
}

// List, GET /audit isteğini karşılar. Opsiyonel query parametreleriyle
// (username, table, operation) filtreleme yapılabilir; sonuçlar en
// yeniden en eskiye sıralanır ve en fazla 100 kayıt döner.
func (h *AuditHandler) List(c *gin.Context) {
	username := c.Query("username")
	tableName := c.Query("table")
	operation := c.Query("operation")

	rows, err := h.pool.Query(c.Request.Context(), `
		SELECT id, username, table_name, operation, query_text, success, error_message, row_count, created_at
		FROM audit_log
		WHERE ($1 = '' OR username = $1)
		  AND ($2 = '' OR table_name = $2)
		  AND ($3 = '' OR operation = $3)
		ORDER BY created_at DESC
		LIMIT 100
	`, username, tableName, operation)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "audit logları okunamadı"})
		return
	}
	defer rows.Close()

	logs := []auditLogRow{}
	for rows.Next() {
		var row auditLogRow
		if err := rows.Scan(
			&row.ID, &row.Username, &row.TableName, &row.Operation,
			&row.QueryText, &row.Success, &row.ErrorMessage, &row.RowCount, &row.CreatedAt,
		); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "audit logları okunamadı"})
			return
		}
		logs = append(logs, row)
	}

	c.JSON(http.StatusOK, gin.H{"logs": logs})
}
