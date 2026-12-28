// // models/expense.go
// package models

// import (
// 	"time"
// )

// type Expense struct {
// 	ID          uint      `gorm:"primaryKey" json:"id"`
// 	Date        time.Time `gorm:"type:date;not null" json:"date"`
// 	ReferenceNo string    `gorm:"type:varchar(50)" json:"reference_no"`
// 	ContactID   *uint     `json:"contact_id"` // Opsional, bisa ada supplier atau tidak
// 	AccountCode string    `gorm:"type:varchar(20);not null" json:"account_code"` // Akun Beban (cth: 611-Gaji)
// 	PaymentCode string    `gorm:"type:varchar(20);not null" json:"payment_code"` // Akun Kas/Bank (cth: 111-Kas)
// 	Amount      float64   `gorm:"type:decimal(15,2);not null" json:"amount"`
// 	Description string    `gorm:"type:text" json:"description"`

// 	Contact     *Contact  `gorm:"foreignKey:ContactID" json:"contact,omitempty"`
// 	Account     Account   `gorm:"foreignKey:AccountCode;references:Code" json:"account"`
// 	PaymentAcc  Account   `gorm:"foreignKey:PaymentCode;references:Code" json:"payment_account"`
// }

// // models/expense.go
// package models

// import (
// 	"time"
// )

// type Expense struct {
// 	ID          uint      `gorm:"primaryKey" json:"id"`
// 	Date        time.Time `gorm:"type:date;not null" json:"date"`
// 	ReferenceNo string    `gorm:"type:varchar(50)" json:"reference_no"`
// 	KbdNo       *string   `gorm:"type:varchar(50);index" json:"kbd_no"`
// 	ContactID   *uint     `json:"contact_id"`
// 	AccountCode string    `gorm:"type:varchar(20);not null" json:"account_code"`
// 	PaymentCode string    `gorm:"type:varchar(20);not null" json:"payment_code"`
// 	Amount      float64   `gorm:"type:decimal(15,2);not null" json:"amount"`
// 	PpnAmount   float64   `gorm:"type:decimal(15,2);default:0" json:"ppn_amount"`
// 	PphAmount   float64   `gorm:"type:decimal(15,2);default:0" json:"pph_amount"`
// 	Description string    `gorm:"type:text" json:"description"`

// 	Contact    *Contact `gorm:"foreignKey:ContactID" json:"contact,omitempty"`
// 	Account    Account  `gorm:"foreignKey:AccountCode;references:Code" json:"account"`
// 	PaymentAcc Account  `gorm:"foreignKey:PaymentCode;references:Code" json:"payment_account"`
// }

// package models

// import (
// 	"time"
// )

// type Expense struct {
// 	ID          uint      `gorm:"primaryKey" json:"id"`
// 	Date        time.Time `gorm:"type:date;not null" json:"date"`
// 	ReferenceNo string    `gorm:"type:varchar(50)" json:"reference_no"`
// 	KbdNo       *string   `gorm:"type:varchar(50);index" json:"kbd_no"`
// 	ContactID   *uint     `json:"contact_id"`
// 	AccountCode string    `gorm:"type:varchar(20);not null" json:"account_code"`
// 	PaymentCode string    `gorm:"type:varchar(20);not null" json:"payment_code"`
// 	Amount      float64   `gorm:"type:decimal(15,2);not null" json:"amount"`
// 	PpnAmount   float64   `gorm:"type:decimal(15,2);default:0" json:"ppn_amount"`
// 	PphAmount   float64   `gorm:"type:decimal(15,2);default:0" json:"pph_amount"`
// 	Description string    `gorm:"type:text;not null" json:"description"`

// 	Contact    *Contact `gorm:"foreignKey:ContactID" json:"contact,omitempty"`
// 	Account    Account  `gorm:"foreignKey:AccountCode;references:Code" json:"account"`
// 	PaymentAcc Account  `gorm:"foreignKey:PaymentCode;references:Code" json:"payment_account"`
// }

// models/expense.go
package models

import (
	"time"
)

type Expense struct {
	ID                 uint       `gorm:"primaryKey" json:"id"`
	Date               time.Time  `gorm:"type:date;not null" json:"date"`
	ReferenceNo        string     `gorm:"type:varchar(50)" json:"reference_no"`
	KbdNo              *string    `gorm:"type:varchar(50);index" json:"kbd_no"`
	KbdType            string     `gorm:"type:varchar(30);default:'regular'" json:"kbd_type"`
	ReimbursementTitle *string    `gorm:"type:varchar(150)" json:"reimbursement_title"`
	SectionOrder       int        `gorm:"default:0" json:"section_order"`
	ContactID          *uint      `json:"contact_id"`
	AccountCode        string     `gorm:"type:varchar(50);not null" json:"account_code"`
	PaymentCode        *string    `gorm:"type:varchar(50)" json:"payment_code"`
	Status             string     `gorm:"type:varchar(30);default:'Belum Dibayar'" json:"status"`
	PaidAt             *time.Time `gorm:"type:date" json:"paid_at"`
	PaymentProof       *string    `gorm:"type:varchar(255)" json:"payment_proof"`
	Amount             float64    `gorm:"type:decimal(15,2);not null" json:"amount"`
	PpnAmount          float64    `gorm:"type:decimal(15,2);default:0" json:"ppn_amount"`
	PpnAccountCode     *string    `gorm:"type:varchar(50)" json:"ppn_account_code"`
	PphAmount          float64    `gorm:"type:decimal(15,2);default:0" json:"pph_amount"`
	PphAccountCode     *string    `gorm:"type:varchar(50)" json:"pph_account_code"`
	Description        string     `gorm:"type:text;not null" json:"description"`

	Contact    *Contact `gorm:"foreignKey:ContactID;references:ID" json:"contact,omitempty"`
	Account    Account  `gorm:"foreignKey:AccountCode;references:Code" json:"account"`
	PaymentAcc *Account `gorm:"foreignKey:PaymentCode;references:Code" json:"payment_account,omitempty"`
	PpnAccount *Account `gorm:"foreignKey:PpnAccountCode;references:Code" json:"ppn_account,omitempty"`
	PphAccount *Account `gorm:"foreignKey:PphAccountCode;references:Code" json:"pph_account,omitempty"`
}