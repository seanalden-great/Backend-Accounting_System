// // controllers/setting_controller.go
// package controllers

// import (
// 	"net/http"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"

// 	"accounting-be/models"
// )

// type SettingController struct {
// 	DB *gorm.DB
// }

// // GET /api/settings
// func (sc *SettingController) GetSettings(c *gin.Context) {
// 	var setting models.CompanySetting
// 	// Selalu ambil record ID 1. Jika tidak ada, buatkan otomatis.
// 	if err := sc.DB.First(&setting, 1).Error; err != nil {
// 		setting = models.CompanySetting{
// 			ID: 1, Name: "PT Berlianmandiri Perkasa", TaxRate: 11.0,
// 		}
// 		sc.DB.Create(&setting)
// 	}
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "data": setting})
// }

// // PUT /api/settings
// func (sc *SettingController) UpdateSettings(c *gin.Context) {
// 	var input models.CompanySetting
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid"})
// 		return
// 	}

// 	var setting models.CompanySetting
// 	if err := sc.DB.First(&setting, 1).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Data pengaturan tidak ditemukan"})
// 		return
// 	}

// 	// Update spesifik field
// 	setting.Name = input.Name
// 	setting.Address = input.Address
// 	setting.Phone = input.Phone
// 	setting.Email = input.Email
// 	setting.TaxRate = input.TaxRate

// 	if err := sc.DB.Save(&setting).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan pengaturan"})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Profil Perusahaan berhasil diperbarui!"})
// }

// controllers/setting_controller.go
package controllers

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"accounting-be/models"
)

type SettingController struct {
	DB *gorm.DB
}

var defaultRoles = []string{
	"Admin",
	"Direktur",
	"HEAD/SPV",
	"Purchasing",
	"Gudang",
	"Developer",
}

var defaultMenus = []string{
	"Dashboard",
	"Persetujuan",
	"Penjualan",
	"Pembelian",
	"Biaya",
	"Produk",
	"Inventori",
	"Aset Tetap",
	"Kas & Bank",
	"Akun CoA",
	"Kontak",
	"Laporan Keuangan",
	"Pengaturan",
	"Penggajian",
}

type UpdateSettingInput struct {
	Name    string  `json:"name" binding:"required,max=100"`
	Address string  `json:"address"`
	Phone   string  `json:"phone" binding:"max=20"`
	Email   string  `json:"email" binding:"omitempty,email,max=100"`
	TaxRate float64 `json:"tax_rate" binding:"gte=0"`
}

type UpdateRolePermissionsInput struct {
	Permissions map[string]map[string][]string `json:"permissions"`
}

type UpdateUserRoleInput struct {
	Role string `json:"role" binding:"required"`
}

type ManagedUserRow struct {
	ID       uint   `json:"id"`
	Name     string `json:"name"`
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Role     string `json:"role"`
}

func (sc *SettingController) getOrCreateSetting() (models.CompanySetting, error) {
	var setting models.CompanySetting
	err := sc.DB.First(&setting, 1).Error
	if err != nil {
		setting = models.CompanySetting{
			ID:      1,
			Name:    "PT Mekatata Perkasa Makmur",
			TaxRate: 11.0,
		}
		if createErr := sc.DB.Create(&setting).Error; createErr != nil {
			return setting, createErr
		}
	}
	return setting, nil
}

// Ambil ID user yang sedang login dari Gin context (kompatibel dengan berbagai middleware JWT)
func getCurrentUserID(c *gin.Context) uint {
	for _, key := range []string{"user_id", "userID", "id"} {
		val, exists := c.Get(key)
		if !exists || val == nil {
			continue
		}
		switch v := val.(type) {
		case uint:
			return v
		case int:
			if v > 0 {
				return uint(v)
			}
		case int64:
			if v > 0 {
				return uint(v)
			}
		case float64:
			if v > 0 {
				return uint(v)
			}
		case string:
			if parsed, err := strconv.ParseUint(v, 10, 64); err == nil {
				return uint(parsed)
			}
		}
	}
	return 0
}

func (sc *SettingController) resolveUserNameColumn() string {
	if sc.DB.Migrator().HasColumn("users", "full_name") {
		return "full_name"
	}
	return "name"
}

// =========================================================================
// 1. PROFIL PERUSAHAAN & STATISTIK SISTEM (GET /api/settings)
// =========================================================================
func (sc *SettingController) GetSettings(c *gin.Context) {
	setting, err := sc.getOrCreateSetting()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memuat pengaturan perusahaan"})
		return
	}

	var totalUsers int64
	var adminCount int64
	sc.DB.Table("users").Count(&totalUsers)
	sc.DB.Table("users").Where("role IN ?", []string{"Admin", "Direktur"}).Count(&adminCount)
	staffCount := totalUsers - adminCount

	// Hitung ukuran database MySQL/MariaDB aktif (MB)
	var dbSize interface{} = "N/A"
	var sizeRow struct {
		Size *float64 `gorm:"column:size"`
	}
	if err := sc.DB.Raw(
		"SELECT COALESCE(SUM(data_length + index_length) / 1024 / 1024, 0) AS size FROM information_schema.tables WHERE table_schema = DATABASE()",
	).Scan(&sizeRow).Error; err == nil && sizeRow.Size != nil {
		dbSize = math.Round(*sizeRow.Size*100) / 100
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   setting,
		"stats": gin.H{
			"total_users": totalUsers,
			"admin_count": adminCount,
			"staff_count": staffCount,
			"db_size":     dbSize,
		},
	})
}

// =========================================================================
// 2. UPDATE PROFIL PERUSAHAAN (PUT /api/settings)
// =========================================================================
func (sc *SettingController) UpdateSettings(c *gin.Context) {
	var input UpdateSettingInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	setting, err := sc.getOrCreateSetting()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Data pengaturan tidak ditemukan"})
		return
	}

	setting.Name = strings.TrimSpace(input.Name)
	setting.Address = strings.TrimSpace(input.Address)
	setting.Phone = strings.TrimSpace(input.Phone)
	setting.Email = strings.TrimSpace(input.Email)
	setting.TaxRate = input.TaxRate

	if err := sc.DB.Save(&setting).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan pengaturan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Profil Perusahaan berhasil diperbarui!",
		"data":    setting,
	})
}

// =========================================================================
// 3. MANAJEMEN MATRIKS HAK AKSES ROLE / RBAC
//    GET /api/settings/roles & PUT /api/settings/roles
// =========================================================================
func (sc *SettingController) GetRolePermissions(c *gin.Context) {
	setting, err := sc.getOrCreateSetting()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memuat matriks hak akses"})
		return
	}

	permissions := models.ParseRolePermissions(setting.RolePermissions)

	c.JSON(http.StatusOK, gin.H{
		"status":      "success",
		"roles":       defaultRoles,
		"menus":       defaultMenus,
		"permissions": permissions,
	})
}

func (sc *SettingController) UpdateRolePermissions(c *gin.Context) {
	var input UpdateRolePermissionsInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format matriks hak akses tidak valid"})
		return
	}

	setting, err := sc.getOrCreateSetting()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Data pengaturan tidak ditemukan"})
		return
	}

	perms := input.Permissions
	if perms == nil {
		perms = make(map[string]map[string][]string)
	}

	encoded, err := json.Marshal(perms)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memproses format JSON hak akses"})
		return
	}

	setting.RolePermissions = string(encoded)
	if err := sc.DB.Save(&setting).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan matriks hak akses"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":      "success",
		"message":     "Matriks Hak Akses (Role) berhasil diperbarui dan diterapkan!",
		"permissions": perms,
	})
}

// =========================================================================
// 4. MANAJEMEN PENGGUNA TERDAFTAR (USER MANAGEMENT)
//    GET /api/settings/users
//    PUT /api/settings/users/:id
//    DELETE /api/settings/users/:id
// =========================================================================
func (sc *SettingController) GetUsers(c *gin.Context) {
	nameCol := sc.resolveUserNameColumn()

	users := make([]ManagedUserRow, 0)
	query := fmt.Sprintf("id, %s AS name, %s AS full_name, email, COALESCE(role, 'Staff') AS role", nameCol, nameCol)
	if err := sc.DB.Table("users").
		Select(query).
		Order(nameCol + " ASC").
		Scan(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil daftar pengguna: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"users":  users,
		"roles":  defaultRoles,
	})
}

func (sc *SettingController) UpdateUserRole(c *gin.Context) {
	idParam := c.Param("id")
	targetID, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil || targetID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID pengguna tidak valid"})
		return
	}

	var input UpdateUserRoleInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Jabatan (Role) wajib dipilih"})
		return
	}

	newRole := strings.TrimSpace(input.Role)
	nameCol := sc.resolveUserNameColumn()

	var target ManagedUserRow
	selectExpr := fmt.Sprintf("id, %s AS name, %s AS full_name, email, COALESCE(role, 'Staff') AS role", nameCol, nameCol)
	if err := sc.DB.Table("users").Select(selectExpr).Where("id = ?", targetID).Take(&target).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Pengguna tidak ditemukan"})
		return
	}

	// Pengaman Anti-Lockout: cegah eksekutif menurunkan jabatannya sendiri
	currentUserID := getCurrentUserID(c)
	if currentUserID != 0 && currentUserID == uint(targetID) && newRole != "Admin" && newRole != "Direktur" {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Akses Ditolak: Anda tidak diizinkan menurunkan jabatan akun Anda sendiri (Anti-Lockout).",
		})
		return
	}

	if err := sc.DB.Table("users").Where("id = ?", targetID).Update("role", newRole).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui jabatan pengguna: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": fmt.Sprintf("Hak akses untuk %s berhasil diperbarui menjadi %s!", target.Name, newRole),
	})
}

func (sc *SettingController) DeleteUser(c *gin.Context) {
	idParam := c.Param("id")
	targetID, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil || targetID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID pengguna tidak valid"})
		return
	}

	// Pengaman: tidak boleh menghapus akun yang sedang dipakai login
	currentUserID := getCurrentUserID(c)
	if currentUserID != 0 && currentUserID == uint(targetID) {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Akses Ditolak: Anda tidak dapat menghapus akun Anda sendiri.",
		})
		return
	}

	var count int64
	sc.DB.Table("users").Where("id = ?", targetID).Count(&count)
	if count == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Pengguna tidak ditemukan"})
		return
	}

	// if err := sc.DB.Table("users").Where("id = ?", targetID).Delete(nil).Error; err != nil {
	if err := sc.DB.Delete(&models.User{}, targetID).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menghapus akun pengguna. Akun mungkin masih terkait dengan data transaksi."})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Akun pengguna berhasil dihapus permanen dari sistem ERP.",
	})
}