// // models/inventory.go
// package models

// import (
// 	"time"
// )

// type StockAdjustment struct {
// 	ID         uint      `gorm:"primaryKey" json:"id"`
// 	Date       time.Time `gorm:"type:date;not null" json:"date"`
// 	ProductSKU string    `gorm:"type:varchar(50);not null;index" json:"product_sku"`
// 	Type       string    `gorm:"type:enum('Penambahan','Pengurangan');not null" json:"type"`
// 	Quantity   int       `gorm:"not null" json:"quantity"`
// 	Reason     string    `gorm:"type:text" json:"reason"`
// 	TotalValue float64   `gorm:"type:decimal(15,2)" json:"total_value"`

// 	Product    Product   `gorm:"foreignKey:ProductSKU;references:SKU" json:"product"`
// }

// models/inventory.go
package models

import (
	"time"
)

type Warehouse struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	Code     string `gorm:"type:varchar(50);uniqueIndex;not null" json:"code"`
	Name     string `gorm:"type:varchar(100);not null" json:"name"`
	Location string `gorm:"type:text" json:"location"`
}

type ProductStock struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	WarehouseID uint   `gorm:"not null;uniqueIndex:idx_warehouse_product" json:"warehouse_id"`
	ProductSKU  string `gorm:"type:varchar(50);not null;uniqueIndex:idx_warehouse_product" json:"product_sku"`
	Quantity    int    `gorm:"not null;default:0" json:"quantity"`

	Warehouse Warehouse `gorm:"foreignKey:WarehouseID" json:"warehouse,omitempty"`
	Product   Product   `gorm:"foreignKey:ProductSKU;references:SKU" json:"product,omitempty"`
}

type StockAdjustment struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Date        time.Time `gorm:"type:date;not null" json:"date"`
	WarehouseID uint      `gorm:"not null;index" json:"warehouse_id"`
	ProductSKU  string    `gorm:"type:varchar(50);not null;index" json:"product_sku"`
	Type        string    `gorm:"type:enum('Penambahan','Pengurangan');not null" json:"type"`
	Quantity    int       `gorm:"not null" json:"quantity"`
	Reason      string    `gorm:"type:varchar(255);not null" json:"reason"`
	TotalValue  float64   `gorm:"type:decimal(15,2);default:0" json:"total_value"`
	CreatedAt   time.Time `json:"created_at"`

	Warehouse Warehouse `gorm:"foreignKey:WarehouseID" json:"warehouse"`
	Product   Product   `gorm:"foreignKey:ProductSKU;references:SKU" json:"product"`
}