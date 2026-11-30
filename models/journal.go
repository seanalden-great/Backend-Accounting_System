// models/journal.go
package models

import (
	"time"
)

type Journal struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Date        time.Time      `gorm:"type:date;not null;index" json:"date"`
	ReferenceNo string         `gorm:"type:varchar(100);index" json:"reference_no"`
	Description string         `gorm:"type:text;not null" json:"description"`
	Entries     []JournalEntry `gorm:"foreignKey:JournalID" json:"entries,omitempty"`
}

type JournalEntry struct {
	ID           uint    `gorm:"primaryKey" json:"id"`
	JournalID    uint    `gorm:"not null;index" json:"journal_id"`
	AccountCode  string  `gorm:"type:varchar(20);not null;index" json:"account_code"`
	Debit        float64 `gorm:"type:decimal(15,2);default:0" json:"debit"`
	Credit       float64 `gorm:"type:decimal(15,2);default:0" json:"credit"`
	IsReconciled bool    `gorm:"default:false;index" json:"is_reconciled"`

	Journal *Journal `gorm:"foreignKey:JournalID" json:"journal,omitempty"`
	Account Account  `gorm:"foreignKey:AccountCode;references:Code" json:"account"`
}