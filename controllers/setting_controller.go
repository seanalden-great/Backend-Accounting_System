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

// // controllers/setting_controller.go
// package controllers

// import (
// 	"encoding/json"
// 	"fmt"
// 	"math"
// 	"net/http"
// 	"strconv"
// 	"strings"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"

// 	"accounting-be/models"
// )

// type SettingController struct {
// 	DB *gorm.DB
// }

// var defaultRoles = []string{
// 	"Admin",
// 	"Direktur",
// 	"HEAD/SPV",
// 	"Purchasing",
// 	"Gudang",
// 	"Developer",
// }

// var defaultMenus = []string{
// 	"Dashboard",
// 	"Persetujuan",
// 	"Penjualan",
// 	"Pembelian",
// 	"Biaya",
// 	"Produk",
// 	"Inventori",
// 	"Aset Tetap",
// 	"Kas & Bank",
// 	"Akun CoA",
// 	"Kontak",
// 	"Laporan Keuangan",
// 	"Pengaturan",
// 	"Penggajian",
// }

// type UpdateSettingInput struct {
// 	Name    string  `json:"name" binding:"required,max=100"`
// 	Address string  `json:"address"`
// 	Phone   string  `json:"phone" binding:"max=20"`
// 	Email   string  `json:"email" binding:"omitempty,email,max=100"`
// 	TaxRate float64 `json:"tax_rate" binding:"gte=0"`
// }

// type UpdateRolePermissionsInput struct {
// 	Permissions map[string]map[string][]string `json:"permissions"`
// }

// type UpdateUserRoleInput struct {
// 	Role string `json:"role" binding:"required"`
// }

// type ManagedUserRow struct {
// 	ID       uint   `json:"id"`
// 	Name     string `json:"name"`
// 	FullName string `json:"full_name"`
// 	Email    string `json:"email"`
// 	Role     string `json:"role"`
// }

// func (sc *SettingController) getOrCreateSetting() (models.CompanySetting, error) {
// 	var setting models.CompanySetting
// 	err := sc.DB.First(&setting, 1).Error
// 	if err != nil {
// 		setting = models.CompanySetting{
// 			ID:      1,
// 			Name:    "PT Mekatata Perkasa Makmur",
// 			TaxRate: 11.0,
// 		}
// 		if createErr := sc.DB.Create(&setting).Error; createErr != nil {
// 			return setting, createErr
// 		}
// 	}
// 	return setting, nil
// }

// // Ambil ID user yang sedang login dari Gin context (kompatibel dengan berbagai middleware JWT)
// func getCurrentUserID(c *gin.Context) uint {
// 	for _, key := range []string{"user_id", "userID", "id"} {
// 		val, exists := c.Get(key)
// 		if !exists || val == nil {
// 			continue
// 		}
// 		switch v := val.(type) {
// 		case uint:
// 			return v
// 		case int:
// 			if v > 0 {
// 				return uint(v)
// 			}
// 		case int64:
// 			if v > 0 {
// 				return uint(v)
// 			}
// 		case float64:
// 			if v > 0 {
// 				return uint(v)
// 			}
// 		case string:
// 			if parsed, err := strconv.ParseUint(v, 10, 64); err == nil {
// 				return uint(parsed)
// 			}
// 		}
// 	}
// 	return 0
// }

// func (sc *SettingController) resolveUserNameColumn() string {
// 	if sc.DB.Migrator().HasColumn("users", "full_name") {
// 		return "full_name"
// 	}
// 	return "name"
// }

// // =========================================================================
// // 1. PROFIL PERUSAHAAN & STATISTIK SISTEM (GET /api/settings)
// // =========================================================================
// func (sc *SettingController) GetSettings(c *gin.Context) {
// 	setting, err := sc.getOrCreateSetting()
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memuat pengaturan perusahaan"})
// 		return
// 	}

// 	var totalUsers int64
// 	var adminCount int64
// 	sc.DB.Table("users").Count(&totalUsers)
// 	sc.DB.Table("users").Where("role IN ?", []string{"Admin", "Direktur"}).Count(&adminCount)
// 	staffCount := totalUsers - adminCount

// 	// Hitung ukuran database MySQL/MariaDB aktif (MB)
// 	var dbSize interface{} = "N/A"
// 	var sizeRow struct {
// 		Size *float64 `gorm:"column:size"`
// 	}
// 	if err := sc.DB.Raw(
// 		"SELECT COALESCE(SUM(data_length + index_length) / 1024 / 1024, 0) AS size FROM information_schema.tables WHERE table_schema = DATABASE()",
// 	).Scan(&sizeRow).Error; err == nil && sizeRow.Size != nil {
// 		dbSize = math.Round(*sizeRow.Size*100) / 100
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data":   setting,
// 		"stats": gin.H{
// 			"total_users": totalUsers,
// 			"admin_count": adminCount,
// 			"staff_count": staffCount,
// 			"db_size":     dbSize,
// 		},
// 	})
// }

// // =========================================================================
// // 2. UPDATE PROFIL PERUSAHAAN (PUT /api/settings)
// // =========================================================================
// func (sc *SettingController) UpdateSettings(c *gin.Context) {
// 	var input UpdateSettingInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
// 		return
// 	}

// 	setting, err := sc.getOrCreateSetting()
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Data pengaturan tidak ditemukan"})
// 		return
// 	}

// 	setting.Name = strings.TrimSpace(input.Name)
// 	setting.Address = strings.TrimSpace(input.Address)
// 	setting.Phone = strings.TrimSpace(input.Phone)
// 	setting.Email = strings.TrimSpace(input.Email)
// 	setting.TaxRate = input.TaxRate

// 	if err := sc.DB.Save(&setting).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan pengaturan"})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "Profil Perusahaan berhasil diperbarui!",
// 		"data":    setting,
// 	})
// }

// // =========================================================================
// // 3. MANAJEMEN MATRIKS HAK AKSES ROLE / RBAC
// //    GET /api/settings/roles & PUT /api/settings/roles
// // =========================================================================
// func (sc *SettingController) GetRolePermissions(c *gin.Context) {
// 	setting, err := sc.getOrCreateSetting()
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memuat matriks hak akses"})
// 		return
// 	}

// 	permissions := models.ParseRolePermissions(setting.RolePermissions)

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":      "success",
// 		"roles":       defaultRoles,
// 		"menus":       defaultMenus,
// 		"permissions": permissions,
// 	})
// }

// func (sc *SettingController) UpdateRolePermissions(c *gin.Context) {
// 	var input UpdateRolePermissionsInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format matriks hak akses tidak valid"})
// 		return
// 	}

// 	setting, err := sc.getOrCreateSetting()
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Data pengaturan tidak ditemukan"})
// 		return
// 	}

// 	perms := input.Permissions
// 	if perms == nil {
// 		perms = make(map[string]map[string][]string)
// 	}

// 	encoded, err := json.Marshal(perms)
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memproses format JSON hak akses"})
// 		return
// 	}

// 	setting.RolePermissions = string(encoded)
// 	if err := sc.DB.Save(&setting).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan matriks hak akses"})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":      "success",
// 		"message":     "Matriks Hak Akses (Role) berhasil diperbarui dan diterapkan!",
// 		"permissions": perms,
// 	})
// }

// // =========================================================================
// // 4. MANAJEMEN PENGGUNA TERDAFTAR (USER MANAGEMENT)
// //    GET /api/settings/users
// //    PUT /api/settings/users/:id
// //    DELETE /api/settings/users/:id
// // =========================================================================
// func (sc *SettingController) GetUsers(c *gin.Context) {
// 	nameCol := sc.resolveUserNameColumn()

// 	users := make([]ManagedUserRow, 0)
// 	query := fmt.Sprintf("id, %s AS name, %s AS full_name, email, COALESCE(role, 'Staff') AS role", nameCol, nameCol)
// 	if err := sc.DB.Table("users").
// 		Select(query).
// 		Order(nameCol + " ASC").
// 		Scan(&users).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil daftar pengguna: " + err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"users":  users,
// 		"roles":  defaultRoles,
// 	})
// }

// func (sc *SettingController) UpdateUserRole(c *gin.Context) {
// 	idParam := c.Param("id")
// 	targetID, err := strconv.ParseUint(idParam, 10, 64)
// 	if err != nil || targetID == 0 {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "ID pengguna tidak valid"})
// 		return
// 	}

// 	var input UpdateUserRoleInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Jabatan (Role) wajib dipilih"})
// 		return
// 	}

// 	newRole := strings.TrimSpace(input.Role)
// 	nameCol := sc.resolveUserNameColumn()

// 	var target ManagedUserRow
// 	selectExpr := fmt.Sprintf("id, %s AS name, %s AS full_name, email, COALESCE(role, 'Staff') AS role", nameCol, nameCol)
// 	if err := sc.DB.Table("users").Select(selectExpr).Where("id = ?", targetID).Take(&target).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Pengguna tidak ditemukan"})
// 		return
// 	}

// 	// Pengaman Anti-Lockout: cegah eksekutif menurunkan jabatannya sendiri
// 	currentUserID := getCurrentUserID(c)
// 	if currentUserID != 0 && currentUserID == uint(targetID) && newRole != "Admin" && newRole != "Direktur" {
// 		c.JSON(http.StatusForbidden, gin.H{
// 			"error": "Akses Ditolak: Anda tidak diizinkan menurunkan jabatan akun Anda sendiri (Anti-Lockout).",
// 		})
// 		return
// 	}

// 	if err := sc.DB.Table("users").Where("id = ?", targetID).Update("role", newRole).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui jabatan pengguna: " + err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": fmt.Sprintf("Hak akses untuk %s berhasil diperbarui menjadi %s!", target.Name, newRole),
// 	})
// }

// func (sc *SettingController) DeleteUser(c *gin.Context) {
// 	idParam := c.Param("id")
// 	targetID, err := strconv.ParseUint(idParam, 10, 64)
// 	if err != nil || targetID == 0 {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "ID pengguna tidak valid"})
// 		return
// 	}

// 	// Pengaman: tidak boleh menghapus akun yang sedang dipakai login
// 	currentUserID := getCurrentUserID(c)
// 	if currentUserID != 0 && currentUserID == uint(targetID) {
// 		c.JSON(http.StatusForbidden, gin.H{
// 			"error": "Akses Ditolak: Anda tidak dapat menghapus akun Anda sendiri.",
// 		})
// 		return
// 	}

// 	var count int64
// 	sc.DB.Table("users").Where("id = ?", targetID).Count(&count)
// 	if count == 0 {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Pengguna tidak ditemukan"})
// 		return
// 	}

// 	// if err := sc.DB.Table("users").Where("id = ?", targetID).Delete(nil).Error; err != nil {
// 	if err := sc.DB.Delete(&models.User{}, targetID).Error; err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menghapus akun pengguna. Akun mungkin masih terkait dengan data transaksi."})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "Akun pengguna berhasil dihapus permanen dari sistem ERP.",
// 	})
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
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"accounting-be/models"
)

type SettingController struct {
	DB *gorm.DB

	cacheMu        sync.RWMutex
	indexCache     gin.H
	indexExpiresAt time.Time
	dbSizeCache    interface{}
	dbSizeExpires  time.Time
	rolesCache     gin.H
	rolesExpiresAt time.Time
	usersCache     gin.H
	usersExpiresAt time.Time
}

var (
	settingActions = []string{"C", "R", "U", "D"}
	defaultRoles   = []string{
		"Admin",
		"Direktur",
		"HEAD/SPV",
		"Purchasing",
		"Gudang",
		"Developer",
	}
	defaultMenus = []string{
		"Dashboard",
		"Persetujuan",
		"Workspace",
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
		"Penggajian",
		"Pengaturan",
		"FAQ",
	}
)

type moduleMetaInfo struct {
	Group          string   `json:"group"`
	AllowedActions []string `json:"allowed_actions"`
	Description    string   `json:"description"`
}

var settingModuleMeta = map[string]moduleMetaInfo{
	"Dashboard": {
		Group:          "Utama & Kolaborasi",
		AllowedActions: []string{"R"},
		Description:    "Ringkasan KPI, grafik arus kas, dan notifikasi ERP",
	},
	"Persetujuan": {
		Group:          "Utama & Kolaborasi",
		AllowedActions: []string{"R", "U"},
		Description:    "Lihat antrean (R) serta Setujui / Tolak SO & PO (U)",
	},
	"Workspace": {
		Group:          "Utama & Kolaborasi",
		AllowedActions: []string{"C", "R", "U", "D"},
		Description:    "Board Kanban, kartu, upload file (*.*), link URL & Activity Log",
	},
	"Penjualan": {
		Group:          "Transaksi & Operasional",
		AllowedActions: []string{"C", "R", "U", "D"},
		Description:    "SO, Surat Jalan, Invoice, pembayaran multi-bank, edit & hapus",
	},
	"Pembelian": {
		Group:          "Transaksi & Operasional",
		AllowedActions: []string{"C", "R", "U", "D"},
		Description:    "PO/RFQ, penerimaan & batal terima gudang, tagihan, edit & hapus",
	},
	"Biaya": {
		Group:          "Transaksi & Operasional",
		AllowedActions: []string{"C", "R", "U", "D"},
		Description:    "Pengajuan KBD, pelunasan langsung Kas/Bank, edit & hapus biaya",
	},
	"Produk": {
		Group:          "Gudang & Master Data",
		AllowedActions: []string{"C", "R", "U", "D"},
		Description:    "Master produk, kategori, kartu stok & ekspor laporan stok",
	},
	"Inventori": {
		Group:          "Gudang & Master Data",
		AllowedActions: []string{"C", "R", "U", "D"},
		Description:    "Barang masuk/keluar (satuan Sak/Kg, supir, plat) & stock opname",
	},
	"Kontak": {
		Group:          "Gudang & Master Data",
		AllowedActions: []string{"C", "R", "U", "D"},
		Description:    "Master Customer, Supplier, NIK/NPWP & quick-add kontak",
	},
	"Kas & Bank": {
		Group:          "Keuangan & Akuntansi",
		AllowedActions: []string{"C", "R", "U", "D"},
		Description:    "Mutasi bank, jurnal memorial, duplikat, edit/hapus jurnal & rekonsiliasi",
	},
	"Akun CoA": {
		Group:          "Keuangan & Akuntansi",
		AllowedActions: []string{"C", "R", "U", "D"},
		Description:    "Daftar akun CoA, tambah akun & ubah kode akun tersinkronisasi",
	},
	"Aset Tetap": {
		Group:          "Keuangan & Akuntansi",
		AllowedActions: []string{"C", "R", "U", "D"},
		Description:    "Registrasi aset tetap, penyusutan bulanan & penghapusan aset",
	},
	"Laporan Keuangan": {
		Group:          "Keuangan & Akuntansi",
		AllowedActions: []string{"R"},
		Description:    "Laba Rugi, Neraca, Arus Kas, Buku Besar & cetak/ekspor",
	},
	"Penggajian": {
		Group:          "SDM & Sistem",
		AllowedActions: []string{"C", "R", "U", "D"},
		Description:    "Data karyawan, potongan absensi, slip & jurnal penggajian",
	},
	"Pengaturan": {
		Group:          "SDM & Sistem",
		AllowedActions: []string{"C", "R", "U", "D"},
		Description:    "Profil perusahaan, manajemen user & Matriks Hak Akses (RBAC)",
	},
	"FAQ": {
		Group:          "SDM & Sistem",
		AllowedActions: []string{"C", "R", "U", "D"},
		Description:    "Panduan penggunaan sistem ERP & pengelolaan daftar FAQ",
	},
}

type UpdateSettingInput struct {
	Name    string  `json:"name" binding:"required,max=100"`
	Address string  `json:"address"`
	Phone   string  `json:"phone" binding:"omitempty,max=20"`
	Email   string  `json:"email" binding:"omitempty,email,max=100"`
	TaxRate float64 `json:"tax_rate" binding:"gte=0"`
}

type UpdateRolePermissionsInput struct {
	Permissions map[string]interface{} `json:"permissions"`
}

type UpdateUserRoleInput struct {
	Role string `json:"role" binding:"required,max=50"`
}

type ManagedUserRow struct {
	ID       uint    `json:"id" gorm:"column:id"`
	Name     string  `json:"name" gorm:"column:name"`
	FullName *string `json:"full_name" gorm:"column:full_name"`
	Username *string `json:"username" gorm:"column:username"`
	Email    *string `json:"email" gorm:"column:email"`
	Role     string  `json:"role" gorm:"column:role"`
}

func isValidRole(role string) bool {
	for _, r := range defaultRoles {
		if r == role {
			return true
		}
	}
	return false
}

func isValidMenu(menu string) bool {
	for _, m := range defaultMenus {
		if m == menu {
			return true
		}
	}
	return false
}

func getDefaultPermissions() map[string]interface{} {
	fullAll := make(map[string]interface{}, len(defaultMenus))
	for _, menu := range defaultMenus {
		if meta, ok := settingModuleMeta[menu]; ok {
			fullAll[menu] = meta.AllowedActions
		} else {
			fullAll[menu] = settingActions
		}
	}

	return map[string]interface{}{
		"Developer": fullAll,
		"Direktur":  fullAll,
		"Admin": map[string]interface{}{
			"Dashboard":        []string{"R"},
			"Persetujuan":      []string{"R", "U"},
			"Workspace":        []string{"C", "R", "U", "D"},
			"Penjualan":        []string{"C", "R", "U", "D"},
			"Pembelian":        []string{"C", "R", "U", "D"},
			"Biaya":            []string{"C", "R", "U", "D"},
			"Produk":           []string{"C", "R", "U", "D"},
			"Inventori":        []string{"C", "R", "U", "D"},
			"Aset Tetap":       []string{"C", "R", "U", "D"},
			"Kas & Bank":       []string{"C", "R", "U", "D"},
			"Akun CoA":         []string{"C", "R", "U", "D"},
			"Kontak":           []string{"C", "R", "U", "D"},
			"Laporan Keuangan": []string{"R"},
			"Penggajian":       []string{"C", "R", "U", "D"},
			"Pengaturan":       []string{"C", "R", "U", "D"},
			"FAQ":              []string{"C", "R", "U", "D"},
		},
		"HEAD/SPV": map[string]interface{}{
			"Dashboard":        []string{"R"},
			"Persetujuan":      []string{"R", "U"},
			"Workspace":        []string{"C", "R", "U"},
			"Penjualan":        []string{"C", "R", "U"},
			"Pembelian":        []string{"C", "R", "U"},
			"Biaya":            []string{"C", "R", "U"},
			"Produk":           []string{"C", "R", "U"},
			"Inventori":        []string{"C", "R", "U"},
			"Aset Tetap":       []string{"R"},
			"Kas & Bank":       []string{"C", "R", "U"},
			"Akun CoA":         []string{"R"},
			"Kontak":           []string{"C", "R", "U"},
			"Laporan Keuangan": []string{"R"},
			"Penggajian":       []string{"R"},
			"FAQ":              []string{"R"},
		},
		"Purchasing": map[string]interface{}{
			"Dashboard": []string{"R"},
			"Workspace": []string{"C", "R", "U"},
			"Pembelian": []string{"C", "R", "U"},
			"Biaya":     []string{"C", "R"},
			"Produk":    []string{"C", "R", "U"},
			"Inventori": []string{"R"},
			"Kontak":    []string{"C", "R", "U"},
			"FAQ":       []string{"R"},
		},
		"Gudang": map[string]interface{}{
			"Dashboard": []string{"R"},
			"Workspace": []string{"C", "R", "U"},
			"Penjualan": []string{"R"},
			"Pembelian": []string{"R"},
			"Produk":    []string{"R"},
			"Inventori": []string{"C", "R", "U"},
			"FAQ":       []string{"R"},
		},
	}
}

func toStringSlice(v interface{}) []string {
	switch arr := v.(type) {
	case []string:
		return arr
	case []interface{}:
		out := make([]string, 0, len(arr))
		for _, item := range arr {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return out
	default:
		return nil
	}
}

func sanitizePermissionsMatrix(rawPermissions map[string]interface{}, protectRole string) map[string]map[string][]string {
	normalized := make(map[string]map[string][]string, len(defaultRoles))

	for _, role := range defaultRoles {
		mapped := make(map[string][]string)
		roleVal, exists := rawPermissions[role]

		if exists && roleVal != nil {
			// Format lama 1D: ["Dashboard", "Penjualan", ...]
			if oldMenus := toStringSlice(roleVal); len(oldMenus) > 0 {
				for _, oldMenu := range oldMenus {
					if isValidMenu(oldMenu) {
						if meta, ok := settingModuleMeta[oldMenu]; ok {
							acts := make([]string, len(meta.AllowedActions))
							copy(acts, meta.AllowedActions)
							mapped[oldMenu] = acts
						} else {
							mapped[oldMenu] = []string{"C", "R", "U", "D"}
						}
					}
				}
			} else if roleMap, ok := roleVal.(map[string]interface{}); ok {
				// Format 2D CRUD: { "Penjualan": ["C", "R", ...] }
				for _, menu := range defaultMenus {
					rawActs, hasMenu := roleMap[menu]
					if !hasMenu {
						continue
					}
					actsList := toStringSlice(rawActs)
					if len(actsList) == 0 {
						continue
					}

					allowed := settingActions
					if meta, ok := settingModuleMeta[menu]; ok {
						allowed = meta.AllowedActions
					}
					allowedSet := make(map[string]bool, len(allowed))
					for _, a := range allowed {
						allowedSet[a] = true
					}

					selectedSet := make(map[string]bool)
					for _, a := range actsList {
						if allowedSet[a] {
							selectedSet[a] = true
						}
					}

					// Dependensi ketat: C / U / D wajib disertai R (Read)
					if len(selectedSet) > 0 && allowedSet["R"] {
						selectedSet["R"] = true
					}

					// Urutkan konsisten C, R, U, D
					ordered := make([]string, 0, len(selectedSet))
					for _, a := range settingActions {
						if selectedSet[a] {
							ordered = append(ordered, a)
						}
					}
					if len(ordered) > 0 {
						mapped[menu] = ordered
					}
				}
			}
		}

		normalized[role] = mapped
	}

	// Anti-Lockout: Developer selalu mempertahankan akses Pengaturan penuh
	normalized["Developer"]["Pengaturan"] = []string{"C", "R", "U", "D"}

	// Anti-Lockout: Role user yang sedang menyimpan matriks tetap punya R & U di Pengaturan
	if protectRole != "" && isValidRole(protectRole) {
		curSet := map[string]bool{"R": true, "U": true}
		for _, a := range normalized[protectRole]["Pengaturan"] {
			curSet[a] = true
		}
		ordered := make([]string, 0, len(curSet))
		for _, a := range settingActions {
			if curSet[a] {
				ordered = append(ordered, a)
			}
		}
		normalized[protectRole]["Pengaturan"] = ordered
	}

	return normalized
}

func (sc *SettingController) resolveSetting() (models.CompanySetting, error) {
	var setting models.CompanySetting
	if err := sc.DB.Order("id ASC").First(&setting).Error; err != nil {
		setting = models.CompanySetting{
			Name:    "PT Mekatata Perkasa Makmur",
			TaxRate: 11.0,
		}
		if createErr := sc.DB.Create(&setting).Error; createErr != nil {
			return setting, createErr
		}
	}
	return setting, nil
}

func (sc *SettingController) clearSettingsCaches(clearUsers, clearRoles bool) {
	sc.cacheMu.Lock()
	sc.indexCache = nil
	sc.indexExpiresAt = time.Time{}
	if clearUsers {
		sc.usersCache = nil
		sc.usersExpiresAt = time.Time{}
	}
	if clearRoles {
		sc.rolesCache = nil
		sc.rolesExpiresAt = time.Time{}
	}
	sc.cacheMu.Unlock()

	if clearRoles {
		ClearRolePermissionsCache()
	}
}

// Ambil ID user yang sedang login dari Gin context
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

// =========================================================================
// 1. GET /api/settings
// =========================================================================
func (sc *SettingController) GetSettings(c *gin.Context) {
	refresh := parseBoolQuery(c.Query("refresh"))
	now := time.Now()

	// 1. Cache dbSize 10 menit
	var dbSize interface{}
	sc.cacheMu.RLock()
	hasDbCache := !refresh && sc.dbSizeCache != nil && now.Before(sc.dbSizeExpires)
	if hasDbCache {
		dbSize = sc.dbSizeCache
	}
	sc.cacheMu.RUnlock()

	if !hasDbCache {
		dbSize = "N/A"
		var sizeRow struct {
			Size *float64 `gorm:"column:size"`
		}
		if err := sc.DB.Raw(
			"SELECT SUM(data_length + index_length) / 1024 / 1024 AS size FROM information_schema.tables WHERE table_schema = DATABASE()",
		).Scan(&sizeRow).Error; err == nil && sizeRow.Size != nil {
			dbSize = math.Round(*sizeRow.Size*100) / 100
		}
		sc.cacheMu.Lock()
		sc.dbSizeCache = dbSize
		sc.dbSizeExpires = now.Add(10 * time.Minute)
		sc.cacheMu.Unlock()
	}

	// 2. Cache index payload 60 detik
	sc.cacheMu.RLock()
	hasIndexCache := !refresh && sc.indexCache != nil && now.Before(sc.indexExpiresAt)
	var payload gin.H
	if hasIndexCache {
		payload = sc.indexCache
	}
	sc.cacheMu.RUnlock()

	if !hasIndexCache {
		setting, err := sc.resolveSetting()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal memuat pengaturan perusahaan."})
			return
		}

		var stats struct {
			TotalUsers int `gorm:"column:total_users"`
			AdminCount int `gorm:"column:admin_count"`
		}
		sc.DB.Table("users").
			Select("COUNT(*) AS total_users, COALESCE(SUM(CASE WHEN role IN ('Admin', 'Direktur', 'Developer') THEN 1 ELSE 0 END), 0) AS admin_count").
			Scan(&stats)

		staffCount := stats.TotalUsers - stats.AdminCount
		if staffCount < 0 {
			staffCount = 0
		}

		payload = gin.H{
			"setting": gin.H{
				"id":       setting.ID,
				"name":     setting.Name,
				"address":  setting.Address,
				"phone":    setting.Phone,
				"email":    setting.Email,
				"tax_rate": setting.TaxRate,
			},
			"totalUsers": stats.TotalUsers,
			"adminCount": stats.AdminCount,
			"staffCount": staffCount,
		}

		sc.cacheMu.Lock()
		sc.indexCache = payload
		sc.indexExpiresAt = now.Add(60 * time.Second)
		sc.cacheMu.Unlock()
	}

	respData := gin.H{}
	for k, v := range payload {
		respData[k] = v
	}
	respData["dbSize"] = dbSize

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   respData,
	})
}

// =========================================================================
// 2. PUT /api/settings
// =========================================================================
func (sc *SettingController) UpdateSettings(c *gin.Context) {
	var input UpdateSettingInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Format data tidak valid: " + err.Error()})
		return
	}

	setting, err := sc.resolveSetting()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Data pengaturan tidak ditemukan."})
		return
	}

	setting.Name = strings.TrimSpace(input.Name)
	setting.Address = strings.TrimSpace(input.Address)
	setting.Phone = strings.TrimSpace(input.Phone)
	setting.Email = strings.TrimSpace(input.Email)
	setting.TaxRate = input.TaxRate

	if err := sc.DB.Save(&setting).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal menyimpan pengaturan: " + err.Error()})
		return
	}

	sc.clearSettingsCaches(false, false)

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Profil Perusahaan berhasil diperbarui!",
		"data": gin.H{
			"id":       setting.ID,
			"name":     setting.Name,
			"address":  setting.Address,
			"phone":    setting.Phone,
			"email":    setting.Email,
			"tax_rate": setting.TaxRate,
		},
	})
}

// =========================================================================
// 3. GET /api/settings/roles & PUT /api/settings/roles
// =========================================================================
func (sc *SettingController) GetRolePermissions(c *gin.Context) {
	refresh := parseBoolQuery(c.Query("refresh"))
	now := time.Now()

	if !refresh {
		sc.cacheMu.RLock()
		if sc.rolesCache != nil && now.Before(sc.rolesExpiresAt) {
			cached := sc.rolesCache
			sc.cacheMu.RUnlock()
			c.JSON(http.StatusOK, gin.H{"status": "success", "data": cached})
			return
		}
		sc.cacheMu.RUnlock()
	}

	setting, err := sc.resolveSetting()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal memuat matriks hak akses."})
		return
	}

	defaults := getDefaultPermissions()
	var rawPerms map[string]interface{}
	if strings.TrimSpace(setting.RolePermissions) != "" {
		_ = json.Unmarshal([]byte(setting.RolePermissions), &rawPerms)
	}

	var normalized map[string]map[string][]string
	if len(rawPerms) == 0 {
		normalized = sanitizePermissionsMatrix(defaults, "")
	} else {
		normalized = sanitizePermissionsMatrix(rawPerms, "")
	}

	payload := gin.H{
		"roles":              defaultRoles,
		"menus":              defaultMenus,
		"moduleMeta":         settingModuleMeta,
		"permissions":        normalized,
		"defaultPermissions": sanitizePermissionsMatrix(defaults, ""),
	}

	sc.cacheMu.Lock()
	sc.rolesCache = payload
	sc.rolesExpiresAt = now.Add(60 * time.Second)
	sc.cacheMu.Unlock()

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   payload,
	})
}

func (sc *SettingController) UpdateRolePermissions(c *gin.Context) {
	var input UpdateRolePermissionsInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Format matriks hak akses tidak valid."})
		return
	}

	authRole := ""
	if r, exists := c.Get("role"); exists {
		authRole = fmt.Sprint(r)
	}

	raw := input.Permissions
	if raw == nil {
		raw = map[string]interface{}{}
	}
	sanitized := sanitizePermissionsMatrix(raw, authRole)

	setting, err := sc.resolveSetting()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Data pengaturan tidak ditemukan."})
		return
	}

	encoded, err := json.Marshal(sanitized)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal memproses format JSON hak akses."})
		return
	}

	setting.RolePermissions = string(encoded)
	if err := sc.DB.Save(&setting).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal menyimpan matriks hak akses: " + err.Error()})
		return
	}

	sc.clearSettingsCaches(false, true)

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Matriks Hak Akses (Role) berhasil diperbarui dan diterapkan ke seluruh modul!",
		"data":    sanitized,
	})
}

// =========================================================================
// 4. GET /api/settings/users, PUT & DELETE /api/settings/users/:id
// =========================================================================
func (sc *SettingController) GetUsers(c *gin.Context) {
	refresh := parseBoolQuery(c.Query("refresh"))
	now := time.Now()

	if !refresh {
		sc.cacheMu.RLock()
		if sc.usersCache != nil && now.Before(sc.usersExpiresAt) {
			cached := sc.usersCache
			sc.cacheMu.RUnlock()
			c.JSON(http.StatusOK, gin.H{"status": "success", "data": cached})
			return
		}
		sc.cacheMu.RUnlock()
	}

	users := make([]ManagedUserRow, 0)
	if err := sc.DB.Table("users").
		Select("id, name, full_name, username, email, COALESCE(NULLIF(role, ''), 'Staff') AS role").
		Order("name ASC").
		Scan(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal mengambil daftar pengguna: " + err.Error()})
		return
	}

	payload := gin.H{
		"users": users,
		"roles": defaultRoles,
	}

	sc.cacheMu.Lock()
	sc.usersCache = payload
	sc.usersExpiresAt = now.Add(60 * time.Second)
	sc.cacheMu.Unlock()

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   payload,
	})
}

func (sc *SettingController) UpdateUserRole(c *gin.Context) {
	targetID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || targetID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID pengguna tidak valid."})
		return
	}

	var input UpdateUserRoleInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Jabatan (Role) wajib dipilih."})
		return
	}

	newRole := strings.TrimSpace(input.Role)
	if !isValidRole(newRole) {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Role tidak valid."})
		return
	}

	var target ManagedUserRow
	if err := sc.DB.Table("users").
		Select("id, name, full_name, username, email, COALESCE(NULLIF(role, ''), 'Staff') AS role").
		Where("id = ?", targetID).
		First(&target).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Pengguna tidak ditemukan."})
		return
	}

	// Anti-Lockout: cegah penurunan jabatan akun sendiri
	currentUserID := getCurrentUserID(c)
	if currentUserID != 0 && currentUserID == uint(targetID) &&
		newRole != "Admin" && newRole != "Direktur" && newRole != "Developer" {
		c.JSON(http.StatusForbidden, gin.H{
			"status":  "error",
			"message": "Akses Ditolak: Anda tidak diizinkan menurunkan jabatan akun Anda sendiri (Anti-Lockout).",
		})
		return
	}

	if err := sc.DB.Table("users").Where("id = ?", targetID).Update("role", newRole).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal memperbarui jabatan pengguna: " + err.Error()})
		return
	}

	target.Role = newRole
	sc.clearSettingsCaches(true, false)

	displayName := target.Name
	if target.FullName != nil && strings.TrimSpace(*target.FullName) != "" {
		displayName = strings.TrimSpace(*target.FullName)
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": fmt.Sprintf("Hak akses untuk %s berhasil diperbarui menjadi %s!", displayName, newRole),
		"data":    target,
	})
}

func (sc *SettingController) DeleteUser(c *gin.Context) {
	targetID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || targetID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID pengguna tidak valid."})
		return
	}

	currentUserID := getCurrentUserID(c)
	if currentUserID != 0 && currentUserID == uint(targetID) {
		c.JSON(http.StatusForbidden, gin.H{
			"status":  "error",
			"message": "Akses Ditolak: Anda tidak dapat menghapus akun Anda sendiri.",
		})
		return
	}

	var count int64
	sc.DB.Table("users").Where("id = ?", targetID).Count(&count)
	if count == 0 {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Pengguna tidak ditemukan."})
		return
	}

	if err := sc.DB.Delete(&models.User{}, targetID).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Gagal menghapus akun pengguna. Akun mungkin masih terkait dengan data transaksi.",
		})
		return
	}

	sc.clearSettingsCaches(true, false)

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Akun pengguna berhasil dihapus permanen dari sistem ERP.",
	})
}