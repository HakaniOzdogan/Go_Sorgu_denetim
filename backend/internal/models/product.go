package models

import "time"

// Product, "products" tablosundaki bir satırı temsil eden GORM modelidir.
//
// Bu model doğrudan CRUD için kullanılmıyor: SQL Runner özelliği bu tabloya
// kullanıcının serbestçe yazdığı ham SQL ile erişiyor (bkz. internal/sqlrunner).
// Model sadece AutoMigrate'in şemayı oluşturabilmesi için burada.
type Product struct {
	ID        int       `gorm:"column:id;primaryKey" json:"id"`
	Name      string    `gorm:"column:name;size:100;not null" json:"name"`
	Price     float64   `gorm:"column:price;type:numeric(10,2);not null" json:"price"`
	Stock     int       `gorm:"column:stock;not null;default:0" json:"stock"`
	CreatedAt time.Time `gorm:"column:created_at;not null;autoCreateTime" json:"created_at"`
}

func (Product) TableName() string {
	return "products"
}
