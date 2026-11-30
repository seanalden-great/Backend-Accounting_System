// // models/user.go
// package models

// import (
// 	"time"
// )

// type User struct {
// 	ID          uint      `gorm:"primaryKey" json:"id"`
// 	Username    string    `gorm:"type:varchar(50);unique;not null" json:"username"`
// 	Password    string    `gorm:"type:varchar(255);not null" json:"-"` // JSON di-ignore demi keamanan
// 	FullName    string    `gorm:"type:varchar(100)" json:"full_name"`
// 	Role        string    `gorm:"type:enum('Admin','Manager','Staff');default:'Staff'" json:"role"`
// 	Permissions string    `gorm:"type:text" json:"permissions"` // Menyimpan modul yg diizinkan (misal: "sales,purchase,inventory")
// 	CreatedAt   time.Time `json:"created_at"`
// }

// models/user.go
package models

import "time"

type User struct {
	ID                 uint      `gorm:"primaryKey" json:"id"`
	Name               string    `gorm:"type:varchar(255)" json:"name"`
	FullName           string    `gorm:"type:varchar(255)" json:"full_name"`
	Username           string    `gorm:"type:varchar(255);uniqueIndex;not null" json:"username"`
	Email              *string   `gorm:"type:varchar(255);uniqueIndex" json:"email"`
	Phone              string    `gorm:"type:varchar(50)" json:"phone"`
	Password           string    `gorm:"type:varchar(255);not null" json:"-"`
	Role               string    `gorm:"type:varchar(50);default:'Staff'" json:"role"`
	Permissions        string    `gorm:"type:text" json:"permissions"`
	EmailNotifications bool      `gorm:"default:true" json:"email_notifications"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type LoginActivity struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	IPAddress string    `gorm:"type:varchar(45)" json:"ip_address"`
	UserAgent string    `gorm:"type:text" json:"user_agent"`
	CreatedAt time.Time `json:"created_at"`
}