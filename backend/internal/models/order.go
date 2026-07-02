package models

import "time"

// Order, "orders" tablosundaki bir satırı temsil eden GORM modelidir.
//
// Product alanı CRUD'da kullanılmıyor; sadece AutoMigrate'in orijinal şemadaki
// "product_id REFERENCES products(id) ON DELETE CASCADE" ilişkisini kurabilmesi
// için tanımlandı. Product ve Order tabloları da SQL Runner üzerinden ham SQL
// ile işleniyor (bkz. internal/sqlrunner).
type Order struct {
	ID          int       `gorm:"column:id;primaryKey" json:"id"`
	ProductID   int       `gorm:"column:product_id" json:"product_id"`
	Product     Product   `gorm:"foreignKey:ProductID;references:ID;constraint:OnDelete:CASCADE" json:"-"`
	Quantity    int       `gorm:"column:quantity;not null" json:"quantity"`
	OrderStatus string    `gorm:"column:order_status;size:20;not null;default:pending" json:"order_status"`
	CreatedAt   time.Time `gorm:"column:created_at;not null;autoCreateTime" json:"created_at"`
}

func (Order) TableName() string {
	return "orders"
}
