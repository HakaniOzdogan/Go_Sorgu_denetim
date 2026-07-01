package audit

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Entry, audit_log tablosuna yazılacak tek bir kaydı temsil eder.
type Entry struct {
	UserID       *int // kullanıcı bilinmiyorsa (örn. login başarısız) nil olabilir
	Username     string
	TableName    string
	Operation    string
	QueryText    string
	Success      bool
	ErrorMessage *string
	RowCount     *int
}

// Logger, audit_log tablosuna kayıt yazan servistir.
type Logger struct {
	pool *pgxpool.Pool
}

func NewLogger(pool *pgxpool.Pool) *Logger {
	return &Logger{pool: pool}
}

// Record, bir Entry'yi audit_log tablosuna ekler.
//
// Bilerek bir hata döndürmüyoruz: audit loglama başarısız olsa bile asıl
// isteğin (örn. login) akışını bozmamalı. Hata olursa sadece sunucu logunda
// görünür.
func (l *Logger) Record(ctx context.Context, e Entry) {
	_, err := l.pool.Exec(ctx, `
		INSERT INTO audit_log (user_id, username, table_name, operation, query_text, success, error_message, row_count)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, e.UserID, e.Username, e.TableName, e.Operation, e.QueryText, e.Success, e.ErrorMessage, e.RowCount)

	if err != nil {
		log.Printf("audit log yazılamadı: %v", err)
	}
}
