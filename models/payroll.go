// models/payroll.go
package models

import (
	"time"
)

type Employee struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	NIK         string    `gorm:"type:varchar(50);uniqueIndex;not null" json:"nik"`
	Name        string    `gorm:"type:varchar(150);not null" json:"name"`
	Position    string    `gorm:"type:varchar(100);not null" json:"position"`
	BasicSalary float64   `gorm:"type:decimal(15,2);not null;default:0" json:"basic_salary"`
	HasBpjs     bool      `gorm:"not null;default:true" json:"has_bpjs"`
	BankAccount string    `gorm:"type:varchar(100)" json:"bank_account"`
	AbsentDays  int       `gorm:"not null;default:0" json:"absent_days"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Payroll struct {
	ID             uint            `gorm:"primaryKey" json:"id"`
	PeriodMonth    int             `gorm:"not null;uniqueIndex:idx_payroll_period" json:"period_month"`
	PeriodYear     int             `gorm:"not null;uniqueIndex:idx_payroll_period" json:"period_year"`
	TotalGross     float64         `gorm:"type:decimal(15,2);default:0" json:"total_gross"`
	TotalDeduction float64         `gorm:"type:decimal(15,2);default:0" json:"total_deduction"`
	TotalNet       float64         `gorm:"type:decimal(15,2);default:0" json:"total_net"`
	Status         string          `gorm:"type:varchar(50);default:'Dibayar'" json:"status"`
	JournalID      *uint           `gorm:"index" json:"journal_id"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
	Details        []PayrollDetail `gorm:"foreignKey:PayrollID" json:"details,omitempty"`
}

type PayrollDetail struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	PayrollID        uint      `gorm:"not null;index" json:"payroll_id"`
	EmployeeID       uint      `gorm:"not null;index" json:"employee_id"`
	BasicSalary      float64   `gorm:"type:decimal(15,2);default:0" json:"basic_salary"`
	Allowance        float64   `gorm:"type:decimal(15,2);default:0" json:"allowance"`
	BpjsDeduction    float64   `gorm:"type:decimal(15,2);default:0" json:"bpjs_deduction"`
	AbsenceDeduction float64   `gorm:"type:decimal(15,2);default:0" json:"absence_deduction"`
	TaxDeduction     float64   `gorm:"type:decimal(15,2);default:0" json:"tax_deduction"`
	NetSalary        float64   `gorm:"type:decimal(15,2);default:0" json:"net_salary"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`

	Employee Employee `gorm:"foreignKey:EmployeeID" json:"employee"`
}