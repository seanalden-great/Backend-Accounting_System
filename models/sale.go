// // models/sale.go
// package models

// import (
// 	"time"
// )

// type Sale struct {
// 	ID          uint      `gorm:"primaryKey" json:"id"`
// 	Date        time.Time `gorm:"type:date;not null" json:"date"`
// 	DueDate     time.Time `gorm:"type:date" json:"due_date"`
// 	ReferenceNo string    `gorm:"type:varchar(50);uniqueIndex" json:"reference_no"`
// 	ContactID   uint      `gorm:"not null;index" json:"contact_id"` // Relasi ke Customer
// 	Status      string    `gorm:"type:enum('Pesanan','Pengiriman','Tagihan','Lunas');default:'Pesanan'" json:"status"`
// 	Total       float64   `gorm:"type:decimal(15,2);default:0" json:"total"`
// 	Notes       string    `gorm:"type:text" json:"notes"`
	
// 	// === TAMBAHKAN 2 BARIS INI UNTUK MENYIMPAN BANK PENERIMA DANA ===
// 	PaymentAccountCode *string    `gorm:"type:varchar(20)" json:"payment_account_code"`
// 	PaymentAccount     *Account   `gorm:"foreignKey:PaymentAccountCode;references:Code" json:"payment_account"`

// 	Contact     Contact    `gorm:"foreignKey:ContactID" json:"contact"`
// 	Items       []SaleItem `gorm:"foreignKey:SaleID;constraint:OnDelete:CASCADE;" json:"items"`
// }

// type SaleItem struct {
// 	ID         uint    `gorm:"primaryKey" json:"id"`
// 	SaleID     uint    `gorm:"not null;index" json:"sale_id"`
// 	ProductSKU string  `gorm:"type:varchar(50);not null;index" json:"product_sku"`
// 	Quantity   int     `gorm:"type:int;not null;default:1" json:"quantity"`
// 	Price      float64 `gorm:"type:decimal(15,2);not null" json:"price"` // Harga Jual
// 	SubTotal   float64 `gorm:"type:decimal(15,2);not null" json:"sub_total"`

// 	Product    Product `gorm:"foreignKey:ProductSKU;references:SKU" json:"product"`
// }

// // models/sale.go
// package models

// import (
// 	"time"
// )

// type Sale struct {
// 	ID                 uint       `gorm:"primaryKey" json:"id"`
// 	Date               time.Time  `gorm:"type:date;not null" json:"date"`
// 	DueDate            time.Time  `gorm:"type:date" json:"due_date"`
// 	ReferenceNo        string     `gorm:"type:varchar(50);uniqueIndex" json:"reference_no"`
// 	ContactID          uint       `gorm:"not null;index" json:"contact_id"`
// 	Status             string     `gorm:"type:varchar(30);default:'Menunggu Persetujuan'" json:"status"`
// 	Total              float64    `gorm:"type:decimal(15,2);default:0" json:"total"`
// 	TotalTax           float64    `gorm:"type:decimal(15,2);default:0" json:"total_tax"`
// 	Notes              string     `gorm:"type:text" json:"notes"`
// 	PaymentAccountCode *string    `gorm:"type:varchar(20)" json:"payment_account_code"`
// 	PaymentAccount     *Account   `gorm:"foreignKey:PaymentAccountCode;references:Code" json:"payment_account"`
// 	Contact            Contact    `gorm:"foreignKey:ContactID" json:"contact"`
// 	Items              []SaleItem `gorm:"foreignKey:SaleID;constraint:OnDelete:CASCADE;" json:"items"`
// }

// type SaleItem struct {
// 	ID         uint    `gorm:"primaryKey" json:"id"`
// 	SaleID     uint    `gorm:"not null;index" json:"sale_id"`
// 	ProductSKU string  `gorm:"type:varchar(50);not null;index" json:"product_sku"`
// 	Quantity   int     `gorm:"type:int;not null;default:1" json:"quantity"`
// 	Price      float64 `gorm:"type:decimal(15,2);not null" json:"price"`
// 	TaxRate    int     `gorm:"type:int;default:0" json:"tax_rate"`
// 	TaxAmount  float64 `gorm:"type:decimal(15,2);default:0" json:"tax_amount"`
// 	SubTotal   float64 `gorm:"type:decimal(15,2);not null" json:"sub_total"`
// 	Product    Product `gorm:"foreignKey:ProductSKU;references:SKU" json:"product"`
// }

// models/sale.go
package models

import (
	"time"
)

type Sale struct {
	ID                 uint       `gorm:"primaryKey" json:"id"`
	Date               time.Time  `gorm:"type:date;not null" json:"date"`
	DueDate            time.Time  `gorm:"type:date" json:"due_date"`
	ReferenceNo        string     `gorm:"type:varchar(50);uniqueIndex" json:"reference_no"`
	ContactID          uint       `gorm:"not null;index" json:"contact_id"`
	Status             string     `gorm:"type:varchar(30);default:'Menunggu Persetujuan'" json:"status"`
	PaymentStatus      string     `gorm:"type:varchar(30);default:'Belum Dibayar'" json:"payment_status"`
	DeliveryStatus     string     `gorm:"type:varchar(30);default:'Belum Dikirim'" json:"delivery_status"`
	Total              float64    `gorm:"type:decimal(15,2);default:0" json:"total"`
	TotalTax           float64    `gorm:"type:decimal(15,2);default:0" json:"total_tax"`
	TotalDiscount      float64    `gorm:"type:decimal(15,2);default:0" json:"total_discount"`
	PaidAmount         float64    `gorm:"type:decimal(15,2);default:0" json:"paid_amount"`
	Notes              string     `gorm:"type:text" json:"notes"`
	PaymentAccountCode *string    `gorm:"type:varchar(50)" json:"payment_account_code"`
	PaymentAccount     *Account   `gorm:"foreignKey:PaymentAccountCode;references:Code" json:"payment_account"`
	Contact            Contact    `gorm:"foreignKey:ContactID" json:"contact"`
	Items              []SaleItem `gorm:"foreignKey:SaleID;constraint:OnDelete:CASCADE;" json:"items"`
}

type SaleItem struct {
	ID           uint    `gorm:"primaryKey" json:"id"`
	SaleID       uint    `gorm:"not null;index" json:"sale_id"`
	ProductSKU   string  `gorm:"type:varchar(50);not null;index" json:"product_sku"`
	Quantity     int     `gorm:"type:int;not null;default:1" json:"quantity"`
	DeliveredQty int     `gorm:"type:int;not null;default:0" json:"delivered_qty"`
	Price        float64 `gorm:"type:decimal(15,2);not null" json:"price"`
	Discount     float64 `gorm:"type:decimal(15,2);default:0" json:"discount"`
	TaxRate      int     `gorm:"type:int;default:0" json:"tax_rate"`
	TaxAmount    float64 `gorm:"type:decimal(15,2);default:0" json:"tax_amount"`
	SubTotal     float64 `gorm:"type:decimal(15,2);not null" json:"sub_total"`
	Product      Product `gorm:"foreignKey:ProductSKU;references:SKU" json:"product"`
}