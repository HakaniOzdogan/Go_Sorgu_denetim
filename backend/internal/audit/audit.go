package audit

import (
	"context"
	"log"

	"gorm.io/gorm"

	"sorgu-denetim-backend/internal/models"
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
	db *gorm.DB
}

func NewLogger(db *gorm.DB) *Logger {
	return &Logger{db: db}
}

// Record, bir Entry'yi audit_log tablosuna ekler.
//
// Bilerek bir hata döndürmüyoruz: audit loglama başarısız olsa bile asıl
// isteğin (örn. login) akışını bozmamalı. Hata olursa sadece sunucu logunda
// görünür.
func (l *Logger) Record(ctx context.Context, e Entry) {
	row := models.AuditLog{
		UserID:       e.UserID,
		Username:     e.Username,
		TargetTable:  e.TableName,
		Operation:    e.Operation,
		QueryText:    e.QueryText,
		Success:      e.Success,
		ErrorMessage: e.ErrorMessage,
		RowCount:     e.RowCount,
	}

	if err := l.db.WithContext(ctx).Create(&row).Error; err != nil {
		log.Printf("audit log yazılamadı: %v", err)
	}
}
