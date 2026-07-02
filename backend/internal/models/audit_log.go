package models

import "time"

// AuditLog, "audit_log" tablosundaki bir satırı temsil eden GORM modelidir.
// Hem audit.Logger tarafından yazma (Create) hem de audit handler tarafından
// okuma (Find) için kullanılır.
//
// Alan adı "TargetTable": GORM'un TableName() metodu ile çakışmaması için
// şema sütunu olan "table_name" farklı bir Go alan adına eşlendi.
type AuditLog struct {
	ID           int64     `gorm:"column:id;primaryKey" json:"id"`
	UserID       *int      `gorm:"column:user_id" json:"-"`
	User         *User     `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:SET NULL" json:"-"`
	Username     string    `gorm:"column:username;size:50;not null;index:idx_audit_log_username" json:"username"`
	TargetTable  string    `gorm:"column:table_name;size:100;index:idx_audit_log_table_name" json:"table_name"`
	Operation    string    `gorm:"column:operation;size:20;not null" json:"operation"`
	QueryText    string    `gorm:"column:query_text;not null" json:"query_text"`
	Success      bool      `gorm:"column:success;not null" json:"success"`
	ErrorMessage *string   `gorm:"column:error_message" json:"error_message"`
	RowCount     *int      `gorm:"column:row_count" json:"row_count"`
	CreatedAt    time.Time `gorm:"column:created_at;not null;autoCreateTime;index:idx_audit_log_created_at" json:"created_at"`
}

func (AuditLog) TableName() string {
	return "audit_log"
}
