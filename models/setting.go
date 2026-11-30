// // models/setting.go
// package models

// type CompanySetting struct {
// 	ID      uint    `gorm:"primaryKey" json:"id"`
// 	Name    string  `gorm:"type:varchar(100);not null;default:'PT Berlianmandiri Perkasa'" json:"name"`
// 	Address string  `gorm:"type:text" json:"address"`
// 	Phone   string  `gorm:"type:varchar(20)" json:"phone"`
// 	Email   string  `gorm:"type:varchar(100)" json:"email"`
// 	TaxRate float64 `gorm:"type:decimal(5,2);default:11.0" json:"tax_rate"` // Persentase PPN default
// }

// models/setting.go
package models

import (
	"encoding/json"

	"gorm.io/gorm"
)

type CompanySetting struct {
	ID              uint    `gorm:"primaryKey" json:"id"`
	Name            string  `gorm:"type:varchar(100);not null;default:'PT Mekatata Perkasa Makmur'" json:"name"`
	Address         string  `gorm:"type:text" json:"address"`
	Phone           string  `gorm:"type:varchar(20)" json:"phone"`
	Email           string  `gorm:"type:varchar(100)" json:"email"`
	TaxRate         float64 `gorm:"type:decimal(5,2);default:11.0" json:"tax_rate"`
	RolePermissions string  `gorm:"type:text" json:"role_permissions"`
}

func (CompanySetting) TableName() string {
	return "company_settings"
}

// ParseRolePermissions mengonversi JSON role_permissions (baik format lama 1D maupun baru 2D)
// menjadi format seragam: map[role]map[menu][]action ("C","R","U","D").
func ParseRolePermissions(raw string) map[string]map[string][]string {
	result := make(map[string]map[string][]string)
	if raw == "" {
		return result
	}

	var generic map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &generic); err != nil {
		return result
	}

	for role, val := range generic {
		// Coba format baru 2D: { "Dashboard": ["C","R","U","D"] }
		var map2D map[string][]string
		if err := json.Unmarshal(val, &map2D); err == nil {
			result[role] = map2D
			continue
		}

		// Fallback format lama 1D: ["Dashboard", "Biaya"] -> otomatis C,R,U,D
		var list1D []string
		if err := json.Unmarshal(val, &list1D); err == nil {
			converted := make(map[string][]string, len(list1D))
			for _, menu := range list1D {
				converted[menu] = []string{"C", "R", "U", "D"}
			}
			result[role] = converted
		}
	}

	return result
}

func isAdminOrDirektur(role string) bool {
	return role == "Admin" || role == "Direktur"
}

// HasAccess mengecek izin baca ("R") suatu menu untuk role tertentu (setara CompanySetting::hasAccess)
func HasAccess(db *gorm.DB, userRole, menuName string) bool {
	if userRole == "" {
		userRole = "Staff"
	}

	var setting CompanySetting
	if err := db.First(&setting, 1).Error; err != nil || setting.RolePermissions == "" {
		return isAdminOrDirektur(userRole)
	}

	perms := ParseRolePermissions(setting.RolePermissions)
	if len(perms) == 0 {
		return isAdminOrDirektur(userRole)
	}

	menuActions, ok := perms[userRole][menuName]
	if !ok {
		return false
	}
	for _, a := range menuActions {
		if a == "R" {
			return true
		}
	}
	return false
}

// CanAction mengecek izin aksi ("C", "R", "U", "D") pada suatu menu (setara CompanySetting::canAction)
func CanAction(db *gorm.DB, userRole, actionLetter, menuName string) bool {
	if userRole == "" {
		userRole = "Staff"
	}

	var setting CompanySetting
	if err := db.First(&setting, 1).Error; err != nil || setting.RolePermissions == "" {
		return isAdminOrDirektur(userRole)
	}

	perms := ParseRolePermissions(setting.RolePermissions)
	if len(perms) == 0 {
		return isAdminOrDirektur(userRole)
	}

	menuActions, ok := perms[userRole][menuName]
	if !ok {
		return false
	}
	for _, a := range menuActions {
		if a == actionLetter {
			return true
		}
	}
	return false
}