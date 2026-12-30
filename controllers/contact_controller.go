// // controllers/contact_controller.go
// package controllers

// import (
// 	"net/http"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"

// 	"accounting-be/models"
// )

// type ContactController struct {
// 	DB *gorm.DB
// }

// // GET /api/contacts (Bisa pakai filter ?type=Customer atau ?type=Supplier)
// func (cc *ContactController) GetContacts(c *gin.Context) {
// 	var contacts []models.Contact
	
// 	query := cc.DB.Order("name asc")
	
// 	// Tangkap query param jika ada filter tipe
// 	contactType := c.Query("type")
// 	if contactType != "" {
// 		query = query.Where("type = ?", contactType)
// 	}

// 	if err := query.Find(&contacts).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data kontak"})
// 		return
// 	}
	
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "data": contacts})
// }

// // POST /api/contacts
// func (cc *ContactController) CreateContact(c *gin.Context) {
// 	var contact models.Contact
// 	if err := c.ShouldBindJSON(&contact); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid"})
// 		return
// 	}

// 	if err := cc.DB.Create(&contact).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan kontak"})
// 		return
// 	}
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Kontak berhasil ditambahkan", "data": contact})
// }

// // PUT /api/contacts/:id
// func (cc *ContactController) UpdateContact(c *gin.Context) {
// 	id := c.Param("id")
// 	var contact models.Contact
	
// 	if err := cc.DB.First(&contact, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Kontak tidak ditemukan"})
// 		return
// 	}

// 	if err := c.ShouldBindJSON(&contact); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid"})
// 		return
// 	}

// 	if err := cc.DB.Save(&contact).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengupdate kontak"})
// 		return
// 	}
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Kontak berhasil diupdate"})
// }

// // DELETE /api/contacts/:id
// func (cc *ContactController) DeleteContact(c *gin.Context) {
// 	id := c.Param("id")
// 	if err := cc.DB.Delete(&models.Contact{}, id).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus kontak"})
// 		return
// 	}
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Kontak berhasil dihapus"})
// }

// // controllers/contact_controller.go
// package controllers

// import (
// 	"crypto/md5"
// 	"encoding/hex"
// 	"fmt"
// 	"html"
// 	"math"
// 	"net/http"
// 	"strconv"
// 	"strings"
// 	"sync"
// 	"time"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"

// 	"accounting-be/models"
// )

// type ContactController struct {
// 	DB *gorm.DB

// 	cacheMu     sync.RWMutex
// 	cacheVer    int64
// 	indexCache  map[string]*contactIndexCacheEntry
// }

// type contactDTO struct {
// 	ID          uint    `json:"id" gorm:"column:id"`
// 	Name        string  `json:"name" gorm:"column:name"`
// 	Type        string  `json:"type" gorm:"column:type"`
// 	TaxIDType   *string `json:"tax_id_type" gorm:"column:tax_id_type"`
// 	TaxIDNumber *string `json:"tax_id_number" gorm:"column:tax_id_number"`
// 	Phone       *string `json:"phone" gorm:"column:phone"`
// 	Email       *string `json:"email" gorm:"column:email"`
// 	Address     *string `json:"address" gorm:"column:address"`
// }

// type contactPagination struct {
// 	CurrentPage int   `json:"current_page"`
// 	LastPage    int   `json:"last_page"`
// 	PerPage     int   `json:"per_page"`
// 	Total       int64 `json:"total"`
// 	From        *int  `json:"from"`
// 	To          *int  `json:"to"`
// }

// type contactIndexData struct {
// 	Contacts   []contactDTO      `json:"contacts"`
// 	Pagination contactPagination `json:"pagination"`
// }

// type contactIndexCacheEntry struct {
// 	data      contactIndexData
// 	expiresAt time.Time
// }

// type ContactInput struct {
// 	Name        string `json:"name" binding:"required,max=150"`
// 	Type        string `json:"type" binding:"required,oneof=Customer Supplier"`
// 	TaxIDType   string `json:"tax_id_type" binding:"omitempty,oneof=NIK NPWP"`
// 	TaxIDNumber string `json:"tax_id_number" binding:"omitempty,max=30"`
// 	Phone       string `json:"phone" binding:"omitempty,max=20"`
// 	Email       string `json:"email" binding:"omitempty,email,max=100"`
// 	Address     string `json:"address"`
// }

// func (cc *ContactController) clearRelatedCaches() {
// 	cc.cacheMu.Lock()
// 	cc.cacheVer++
// 	cc.indexCache = make(map[string]*contactIndexCacheEntry)
// 	cc.cacheMu.Unlock()
// }

// func (cc *ContactController) canAction(c *gin.Context, action string, module string) bool {
// 	role := ""
// 	if r, exists := c.Get("role"); exists {
// 		role = fmt.Sprint(r)
// 	}
// 	if role == "" {
// 		return true
// 	}

// 	rolePerms := getCachedRolePermissions(cc.DB, false)
// 	if len(rolePerms) == 0 {
// 		return true
// 	}

// 	modPerms, ok := rolePerms[role]
// 	if !ok {
// 		return false
// 	}

// 	actions, ok := modPerms[module]
// 	if !ok {
// 		return false
// 	}

// 	for _, a := range actions {
// 		if a == action {
// 			return true
// 		}
// 	}
// 	return false
// }

// func normalizeContactTaxID(taxTypeRaw, taxNumberRaw string) (*string, *string) {
// 	num := strings.TrimSpace(taxNumberRaw)
// 	if num == "" {
// 		return nil, nil
// 	}
// 	t := strings.ToUpper(strings.TrimSpace(taxTypeRaw))
// 	if t != "NIK" && t != "NPWP" {
// 		t = "NPWP"
// 	}
// 	return &t, &num
// }

// func nullableTrimmedString(s string) *string {
// 	trimmed := strings.TrimSpace(s)
// 	if trimmed == "" {
// 		return nil
// 	}
// 	return &trimmed
// }

// // GET /api/contacts?type=Customer&search=...&page=1
// func (cc *ContactController) GetContacts(c *gin.Context) {
// 	contactType := strings.TrimSpace(c.Query("type"))
// 	search := strings.TrimSpace(c.Query("search"))
// 	refresh := parseBoolQuery(c.Query("refresh"))

// 	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
// 	if err != nil || page < 1 {
// 		page = 1
// 	}

// 	rawKey := fmt.Sprintf("%d|%s|%s", page, contactType, strings.ToLower(search))
// 	sum := md5.Sum([]byte(rawKey))

// 	cc.cacheMu.RLock()
// 	ver := cc.cacheVer
// 	cacheKey := fmt.Sprintf("api_web_contacts_v%d_index_v2_%s", ver, hex.EncodeToString(sum[:]))
// 	var cachedEntry *contactIndexCacheEntry
// 	if !refresh && cc.indexCache != nil {
// 		if entry, ok := cc.indexCache[cacheKey]; ok && time.Now().Before(entry.expiresAt) {
// 			cachedEntry = entry
// 		}
// 	}
// 	cc.cacheMu.RUnlock()

// 	var result contactIndexData

// 	if cachedEntry != nil {
// 		result = cachedEntry.data
// 	} else {
// 		query := cc.DB.Table("contacts")

// 		if contactType != "" {
// 			query = query.Where("type = ?", contactType)
// 		}

// 		if search != "" {
// 			like := "%" + search + "%"
// 			query = query.Where(
// 				"(name LIKE ? OR tax_id_number LIKE ? OR phone LIKE ? OR email LIKE ? OR address LIKE ?)",
// 				like, like, like, like, like,
// 			)
// 		}

// 		const perPage = 15
// 		var total int64
// 		if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
// 			c.JSON(http.StatusInternalServerError, gin.H{
// 				"status":  "error",
// 				"message": "Gagal menghitung data kontak.",
// 			})
// 			return
// 		}

// 		offset := (page - 1) * perPage
// 		var contacts []contactDTO
// 		if err := query.Session(&gorm.Session{}).
// 			Select("id, name, type, tax_id_type, tax_id_number, phone, email, address").
// 			Order("name ASC").
// 			Limit(perPage).
// 			Offset(offset).
// 			Scan(&contacts).Error; err != nil {
// 			c.JSON(http.StatusInternalServerError, gin.H{
// 				"status":  "error",
// 				"message": "Gagal mengambil data kontak.",
// 			})
// 			return
// 		}

// 		if contacts == nil {
// 			contacts = []contactDTO{}
// 		}

// 		lastPage := int(math.Ceil(float64(total) / float64(perPage)))
// 		if lastPage < 1 {
// 			lastPage = 1
// 		}

// 		var fromVal *int
// 		var toVal *int
// 		if len(contacts) > 0 {
// 			f := offset + 1
// 			t := offset + len(contacts)
// 			fromVal = &f
// 			toVal = &t
// 		}

// 		result = contactIndexData{
// 			Contacts: contacts,
// 			Pagination: contactPagination{
// 				CurrentPage: page,
// 				LastPage:    lastPage,
// 				PerPage:     perPage,
// 				Total:       total,
// 				From:        fromVal,
// 				To:          toVal,
// 			},
// 		}

// 		cc.cacheMu.Lock()
// 		if cc.indexCache == nil {
// 			cc.indexCache = make(map[string]*contactIndexCacheEntry)
// 		}
// 		cc.indexCache[cacheKey] = &contactIndexCacheEntry{
// 			data:      result,
// 			expiresAt: time.Now().Add(60 * time.Second),
// 		}
// 		cc.cacheMu.Unlock()
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data": gin.H{
// 			"contacts":   result.Contacts,
// 			"pagination": result.Pagination,
// 			"permissions": gin.H{
// 				"can_create": cc.canAction(c, "C", "Kontak"),
// 				"can_update": cc.canAction(c, "U", "Kontak"),
// 				"can_delete": cc.canAction(c, "D", "Kontak"),
// 			},
// 		},
// 	})
// }

// // POST /api/contacts
// func (cc *ContactController) CreateContact(c *gin.Context) {
// 	if !cc.canAction(c, "C", "Kontak") {
// 		c.JSON(http.StatusForbidden, gin.H{
// 			"status":  "error",
// 			"success": false,
// 			"message": "Akses ditolak: Anda tidak memiliki izin menambah kontak.",
// 		})
// 		return
// 	}

// 	var input ContactInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{
// 			"status":  "error",
// 			"success": false,
// 			"message": "Format data tidak valid: " + err.Error(),
// 		})
// 		return
// 	}

// 	taxType, taxNum := normalizeContactTaxID(input.TaxIDType, input.TaxIDNumber)

// 	record := map[string]interface{}{
// 		"name":          strings.TrimSpace(input.Name),
// 		"type":          input.Type,
// 		"tax_id_type":   taxType,
// 		"tax_id_number": taxNum,
// 		"phone":         nullableTrimmedString(input.Phone),
// 		"email":         nullableTrimmedString(input.Email),
// 		"address":       nullableTrimmedString(input.Address),
// 		"created_at":    time.Now(),
// 		"updated_at":    time.Now(),
// 	}

// 	if err := cc.DB.Table("contacts").Create(&record).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{
// 			"status":  "error",
// 			"success": false,
// 			"message": "Gagal menyimpan kontak: " + err.Error(),
// 		})
// 		return
// 	}

// 	var created contactDTO
// 	cc.DB.Table("contacts").
// 		Select("id, name, type, tax_id_type, tax_id_number, phone, email, address").
// 		Order("id DESC").
// 		First(&created)

// 	cc.clearRelatedCaches()

// 	c.JSON(http.StatusCreated, gin.H{
// 		"status":  "success",
// 		"success": true,
// 		"message": "Kontak berhasil ditambahkan.",
// 		"data":    created,
// 		"contact": created,
// 	})
// }

// // PUT /api/contacts/:id
// func (cc *ContactController) UpdateContact(c *gin.Context) {
// 	if !cc.canAction(c, "U", "Kontak") {
// 		c.JSON(http.StatusForbidden, gin.H{
// 			"status":  "error",
// 			"message": "Akses ditolak: Anda tidak memiliki izin mengubah kontak.",
// 		})
// 		return
// 	}

// 	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
// 	if err != nil || id == 0 {
// 		c.JSON(http.StatusBadRequest, gin.H{
// 			"status":  "error",
// 			"message": "ID kontak tidak valid.",
// 		})
// 		return
// 	}

// 	var existing models.Contact
// 	if err := cc.DB.First(&existing, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{
// 			"status":  "error",
// 			"message": "Kontak tidak ditemukan.",
// 		})
// 		return
// 	}

// 	var input ContactInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{
// 			"status":  "error",
// 			"message": "Format data tidak valid: " + err.Error(),
// 		})
// 		return
// 	}

// 	taxType, taxNum := normalizeContactTaxID(input.TaxIDType, input.TaxIDNumber)

// 	updates := map[string]interface{}{
// 		"name":          strings.TrimSpace(input.Name),
// 		"type":          input.Type,
// 		"tax_id_type":   taxType,
// 		"tax_id_number": taxNum,
// 		"phone":         nullableTrimmedString(input.Phone),
// 		"email":         nullableTrimmedString(input.Email),
// 		"address":       nullableTrimmedString(input.Address),
// 		"updated_at":    time.Now(),
// 	}

// 	if err := cc.DB.Table("contacts").Where("id = ?", id).Updates(updates).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{
// 			"status":  "error",
// 			"message": "Gagal memperbarui kontak: " + err.Error(),
// 		})
// 		return
// 	}

// 	var updated contactDTO
// 	cc.DB.Table("contacts").
// 		Select("id, name, type, tax_id_type, tax_id_number, phone, email, address").
// 		Where("id = ?", id).
// 		First(&updated)

// 	cc.clearRelatedCaches()

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "Kontak berhasil diperbarui.",
// 		"data":    updated,
// 	})
// }

// // DELETE /api/contacts/:id
// func (cc *ContactController) DeleteContact(c *gin.Context) {
// 	if !cc.canAction(c, "D", "Kontak") {
// 		c.JSON(http.StatusForbidden, gin.H{
// 			"status":  "error",
// 			"message": "Akses ditolak: Anda tidak memiliki izin menghapus kontak.",
// 		})
// 		return
// 	}

// 	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
// 	if err != nil || id == 0 {
// 		c.JSON(http.StatusBadRequest, gin.H{
// 			"status":  "error",
// 			"message": "ID kontak tidak valid.",
// 		})
// 		return
// 	}

// 	var existing models.Contact
// 	if err := cc.DB.First(&existing, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{
// 			"status":  "error",
// 			"message": "Kontak tidak ditemukan.",
// 		})
// 		return
// 	}

// 	if err := cc.DB.Delete(&existing).Error; err != nil {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{
// 			"status":  "error",
// 			"message": "Gagal menghapus kontak. Pastikan kontak ini belum dipakai di transaksi Pembelian/Penjualan.",
// 		})
// 		return
// 	}

// 	cc.clearRelatedCaches()

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "Kontak berhasil dihapus.",
// 	})
// }

// // GET /api/contacts/export?contact_type=...&search=...&type=internal|pajak&format=csv|json
// func (cc *ContactController) ExportContacts(c *gin.Context) {
// 	contactType := strings.TrimSpace(c.Query("contact_type"))
// 	search := strings.TrimSpace(c.Query("search"))
// 	reportType := c.DefaultQuery("type", "internal")
// 	format := c.DefaultQuery("format", "json")

// 	query := cc.DB.Table("contacts").
// 		Select("id, name, type, tax_id_type, tax_id_number, phone, email, address").
// 		Order("name ASC")

// 	if contactType != "" {
// 		query = query.Where("type = ?", contactType)
// 	}
// 	if search != "" {
// 		like := "%" + search + "%"
// 		query = query.Where(
// 			"(name LIKE ? OR tax_id_number LIKE ? OR phone LIKE ? OR email LIKE ? OR address LIKE ?)",
// 			like, like, like, like, like,
// 		)
// 	}

// 	var contacts []contactDTO
// 	if err := query.Scan(&contacts).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{
// 			"status":  "error",
// 			"message": "Gagal mengekspor data kontak.",
// 		})
// 		return
// 	}
// 	if contacts == nil {
// 		contacts = []contactDTO{}
// 	}

// 	reportName := "DAFTAR KONTAK / RELASI (INTERNAL)"
// 	if reportType == "pajak" {
// 		reportName = "DAFTAR KONTAK / RELASI BUKU (PAJAK)"
// 	}
// 	if contactType != "" {
// 		reportName += " - " + strings.ToUpper(contactType)
// 	}

// 	if format == "csv" {
// 		var sb strings.Builder
// 		sb.WriteString(`<html xmlns:x="urn:schemas-microsoft-com:office:excel"><head><meta http-equiv="Content-Type" content="text/html; charset=utf-8"></head><body>`)
// 		sb.WriteString(`<table border="0" style="font-family: Arial, sans-serif;">`)
// 		sb.WriteString(`<tr><th colspan="7" style="font-size:16px; font-weight:bold; text-align:center;">PT. MEKATATA PERKASA MAKMUR</th></tr>`)
// 		sb.WriteString(`<tr><th colspan="7" style="font-size:14px; font-weight:bold; text-align:center;">` + html.EscapeString(reportName) + `</th></tr>`)
// 		sb.WriteString(`<tr><td colspan="7"></td></tr></table>`)

// 		sb.WriteString(`<table border="1" style="font-family: Arial, sans-serif; font-size: 12px; border-collapse: collapse;">`)
// 		sb.WriteString(`<thead style="background-color: #e2e8f0;"><tr>`)
// 		sb.WriteString(`<th style="padding:8px; text-align:center; width:50px;">No.</th>`)
// 		sb.WriteString(`<th style="padding:8px; text-align:center; width:200px;">Nama Kontak</th>`)
// 		sb.WriteString(`<th style="padding:8px; text-align:center; width:100px;">Tipe</th>`)
// 		sb.WriteString(`<th style="padding:8px; text-align:center; width:180px;">NIK / NPWP</th>`)
// 		sb.WriteString(`<th style="padding:8px; text-align:center; width:150px;">No. Telepon</th>`)
// 		sb.WriteString(`<th style="padding:8px; text-align:center; width:200px;">Email</th>`)
// 		sb.WriteString(`<th style="padding:8px; text-align:center; width:300px;">Alamat Lengkap</th>`)
// 		sb.WriteString(`</tr></thead><tbody>`)

// 		for i, ct := range contacts {
// 			taxDisplay := "-"
// 			if ct.TaxIDNumber != nil && *ct.TaxIDNumber != "" {
// 				tType := "NPWP"
// 				if ct.TaxIDType != nil && *ct.TaxIDType != "" {
// 					tType = *ct.TaxIDType
// 				}
// 				taxDisplay = tType + ": " + *ct.TaxIDNumber
// 			}

// 			phone := "-"
// 			if ct.Phone != nil && *ct.Phone != "" {
// 				phone = *ct.Phone
// 			}
// 			email := "-"
// 			if ct.Email != nil && *ct.Email != "" {
// 				email = *ct.Email
// 			}
// 			address := "-"
// 			if ct.Address != nil && *ct.Address != "" {
// 				address = *ct.Address
// 			}

// 			sb.WriteString("<tr>")
// 			sb.WriteString(fmt.Sprintf(`<td style="padding:8px; text-align:center;">%d</td>`, i+1))
// 			sb.WriteString(`<td style="padding:8px; font-weight:bold;">` + html.EscapeString(ct.Name) + `</td>`)
// 			sb.WriteString(`<td style="padding:8px; text-align:center;">` + html.EscapeString(ct.Type) + `</td>`)
// 			sb.WriteString(`<td style="padding:8px;">` + html.EscapeString(taxDisplay) + `</td>`)
// 			sb.WriteString(`<td style="padding:8px;">` + html.EscapeString(phone) + `</td>`)
// 			sb.WriteString(`<td style="padding:8px;">` + html.EscapeString(email) + `</td>`)
// 			sb.WriteString(`<td style="padding:8px;">` + html.EscapeString(address) + `</td>`)
// 			sb.WriteString("</tr>")
// 		}

// 		sb.WriteString(`</tbody></table></body></html>`)

// 		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=Kontak_%s.xls", reportType))
// 		c.Header("Pragma", "no-cache")
// 		c.Header("Cache-Control", "must-revalidate, post-check=0, pre-check=0")
// 		c.Header("Expires", "0")
// 		c.Data(http.StatusOK, "application/vnd.ms-excel; charset=utf-8", []byte(sb.String()))
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data": gin.H{
// 			"reportName": reportName,
// 			"contacts":   contacts,
// 		},
// 	})
// }

// controllers/contact_controller.go
package controllers

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"html"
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

type ContactController struct {
	DB *gorm.DB

	cacheMu    sync.RWMutex
	cacheVer   int64
	indexCache map[string]*contactIndexCacheEntry
}

type contactDTO struct {
	ID          uint    `json:"id" gorm:"column:id"`
	Name        string  `json:"name" gorm:"column:name"`
	Type        string  `json:"type" gorm:"column:type"`
	TaxIDType   *string `json:"tax_id_type" gorm:"column:tax_id_type"`
	TaxIDNumber *string `json:"tax_id_number" gorm:"column:tax_id_number"`
	Phone       *string `json:"phone" gorm:"column:phone"`
	Email       *string `json:"email" gorm:"column:email"`
	Address     *string `json:"address" gorm:"column:address"`
}

type contactPagination struct {
	CurrentPage int   `json:"current_page"`
	LastPage    int   `json:"last_page"`
	PerPage     int   `json:"per_page"`
	Total       int64 `json:"total"`
	From        *int  `json:"from"`
	To          *int  `json:"to"`
}

type contactIndexData struct {
	Contacts   []contactDTO      `json:"contacts"`
	Pagination contactPagination `json:"pagination"`
}

type contactIndexCacheEntry struct {
	data      contactIndexData
	expiresAt time.Time
}

type ContactInput struct {
	Name        string `json:"name" binding:"required,max=150"`
	Type        string `json:"type" binding:"required,oneof=Customer Supplier"`
	TaxIDType   string `json:"tax_id_type" binding:"omitempty,oneof=NIK NPWP"`
	TaxIDNumber string `json:"tax_id_number" binding:"omitempty,max=30"`
	Phone       string `json:"phone" binding:"omitempty,max=20"`
	Email       string `json:"email" binding:"omitempty,email,max=100"`
	Address     string `json:"address"`
}

func (cc *ContactController) clearRelatedCaches() {
	cc.cacheMu.Lock()
	cc.cacheVer++
	cc.indexCache = make(map[string]*contactIndexCacheEntry)
	cc.cacheMu.Unlock()
}

func (cc *ContactController) canAction(c *gin.Context, action string, module string) bool {
	role := ""
	if r, exists := c.Get("role"); exists {
		role = fmt.Sprint(r)
	}
	if role == "" {
		return true
	}

	rolePerms := getCachedRolePermissions(cc.DB, false)
	if len(rolePerms) == 0 {
		return true
	}

	modPerms, ok := rolePerms[role]
	if !ok {
		return false
	}

	actions, ok := modPerms[module]
	if !ok {
		return false
	}

	for _, a := range actions {
		if a == action {
			return true
		}
	}
	return false
}

func normalizeContactTaxID(taxTypeRaw, taxNumberRaw string) (*string, *string) {
	num := strings.TrimSpace(taxNumberRaw)
	if num == "" {
		return nil, nil
	}
	t := strings.ToUpper(strings.TrimSpace(taxTypeRaw))
	if t != "NIK" && t != "NPWP" {
		t = "NPWP"
	}
	return &t, &num
}

func nullableTrimmedString(s string) *string {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

// GET /api/contacts?type=Customer&search=...&page=1
func (cc *ContactController) GetContacts(c *gin.Context) {
	contactType := strings.TrimSpace(c.Query("type"))
	search := strings.TrimSpace(c.Query("search"))
	refresh := parseBoolQuery(c.Query("refresh"))

	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}

	rawKey := fmt.Sprintf("%d|%s|%s", page, contactType, strings.ToLower(search))
	sum := md5.Sum([]byte(rawKey))

	cc.cacheMu.RLock()
	ver := cc.cacheVer
	cacheKey := fmt.Sprintf("api_web_contacts_v%d_index_v2_%s", ver, hex.EncodeToString(sum[:]))
	var cachedEntry *contactIndexCacheEntry
	if !refresh && cc.indexCache != nil {
		if entry, ok := cc.indexCache[cacheKey]; ok && time.Now().Before(entry.expiresAt) {
			cachedEntry = entry
		}
	}
	cc.cacheMu.RUnlock()

	var result contactIndexData

	if cachedEntry != nil {
		result = cachedEntry.data
	} else {
		query := cc.DB.Table("contacts")

		if contactType != "" {
			query = query.Where("type = ?", contactType)
		}

		if search != "" {
			like := "%" + search + "%"
			query = query.Where(
				"(name LIKE ? OR tax_id_number LIKE ? OR phone LIKE ? OR email LIKE ? OR address LIKE ?)",
				like, like, like, like, like,
			)
		}

		const perPage = 15
		var total int64
		if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"status":  "error",
				"message": "Gagal menghitung data kontak.",
			})
			return
		}

		offset := (page - 1) * perPage
		var contacts []contactDTO
		if err := query.Session(&gorm.Session{}).
			Select("id, name, type, tax_id_type, tax_id_number, phone, email, address").
			Order("name ASC").
			Limit(perPage).
			Offset(offset).
			Scan(&contacts).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"status":  "error",
				"message": "Gagal mengambil data kontak.",
			})
			return
		}

		if contacts == nil {
			contacts = []contactDTO{}
		}

		lastPage := int(math.Ceil(float64(total) / float64(perPage)))
		if lastPage < 1 {
			lastPage = 1
		}

		var fromVal *int
		var toVal *int
		if len(contacts) > 0 {
			f := offset + 1
			t := offset + len(contacts)
			fromVal = &f
			toVal = &t
		}

		result = contactIndexData{
			Contacts: contacts,
			Pagination: contactPagination{
				CurrentPage: page,
				LastPage:    lastPage,
				PerPage:     perPage,
				Total:       total,
				From:        fromVal,
				To:          toVal,
			},
		}

		cc.cacheMu.Lock()
		if cc.indexCache == nil {
			cc.indexCache = make(map[string]*contactIndexCacheEntry)
		}
		cc.indexCache[cacheKey] = &contactIndexCacheEntry{
			data:      result,
			expiresAt: time.Now().Add(60 * time.Second),
		}
		cc.cacheMu.Unlock()
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"contacts":   result.Contacts,
			"pagination": result.Pagination,
			"permissions": gin.H{
				"can_create": cc.canAction(c, "C", "Kontak"),
				"can_update": cc.canAction(c, "U", "Kontak"),
				"can_delete": cc.canAction(c, "D", "Kontak"),
			},
		},
	})
}

// POST /api/contacts
func (cc *ContactController) CreateContact(c *gin.Context) {
	if !cc.canAction(c, "C", "Kontak") {
		c.JSON(http.StatusForbidden, gin.H{
			"status":  "error",
			"success": false,
			"message": "Akses ditolak: Anda tidak memiliki izin menambah kontak.",
		})
		return
	}

	var input ContactInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"success": false,
			"message": "Format data tidak valid: " + err.Error(),
		})
		return
	}

	taxType, taxNum := normalizeContactTaxID(input.TaxIDType, input.TaxIDNumber)

	record := map[string]interface{}{
		"name":          strings.TrimSpace(input.Name),
		"type":          input.Type,
		"tax_id_type":   taxType,
		"tax_id_number": taxNum,
		"phone":         nullableTrimmedString(input.Phone),
		"email":         nullableTrimmedString(input.Email),
		"address":       nullableTrimmedString(input.Address),
		"created_at":    time.Now(),
		"updated_at":    time.Now(),
	}

	if err := cc.DB.Table("contacts").Create(&record).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"success": false,
			"message": "Gagal menyimpan kontak: " + err.Error(),
		})
		return
	}

	var created contactDTO
	cc.DB.Table("contacts").
		Select("id, name, type, tax_id_type, tax_id_number, phone, email, address").
		Order("id DESC").
		First(&created)

	cc.clearRelatedCaches()

	_ = RecordAuditLog(cc.DB, c, AuditLogParams{
		Action:      "TAMBAH",
		Module:      "Kontak",
		TableName:   "contacts",
		Description: fmt.Sprintf("Menambahkan kontak baru: %s (%s)", created.Name, created.Type),
		NewData:     created,
	})

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"success": true,
		"message": "Kontak berhasil ditambahkan.",
		"data":    created,
		"contact": created,
	})
}

// PUT /api/contacts/:id
func (cc *ContactController) UpdateContact(c *gin.Context) {
	if !cc.canAction(c, "U", "Kontak") {
		c.JSON(http.StatusForbidden, gin.H{
			"status":  "error",
			"message": "Akses ditolak: Anda tidak memiliki izin mengubah kontak.",
		})
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "ID kontak tidak valid.",
		})
		return
	}

	var existing models.Contact
	if err := cc.DB.First(&existing, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Kontak tidak ditemukan.",
		})
		return
	}

	var oldContact contactDTO
	cc.DB.Table("contacts").
		Select("id, name, type, tax_id_type, tax_id_number, phone, email, address").
		Where("id = ?", id).
		First(&oldContact)

	var input ContactInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Format data tidak valid: " + err.Error(),
		})
		return
	}

	taxType, taxNum := normalizeContactTaxID(input.TaxIDType, input.TaxIDNumber)

	updates := map[string]interface{}{
		"name":          strings.TrimSpace(input.Name),
		"type":          input.Type,
		"tax_id_type":   taxType,
		"tax_id_number": taxNum,
		"phone":         nullableTrimmedString(input.Phone),
		"email":         nullableTrimmedString(input.Email),
		"address":       nullableTrimmedString(input.Address),
		"updated_at":    time.Now(),
	}

	if err := cc.DB.Table("contacts").Where("id = ?", id).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal memperbarui kontak: " + err.Error(),
		})
		return
	}

	var updated contactDTO
	cc.DB.Table("contacts").
		Select("id, name, type, tax_id_type, tax_id_number, phone, email, address").
		Where("id = ?", id).
		First(&updated)

	cc.clearRelatedCaches()

	_ = RecordAuditLog(cc.DB, c, AuditLogParams{
		Action:      "UBAH",
		Module:      "Kontak",
		TableName:   "contacts",
		Description: fmt.Sprintf("Memperbarui kontak #%d: %s (%s)", updated.ID, updated.Name, updated.Type),
		OldData:     oldContact,
		NewData:     updated,
	})

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Kontak berhasil diperbarui.",
		"data":    updated,
	})
}

// DELETE /api/contacts/:id
func (cc *ContactController) DeleteContact(c *gin.Context) {
	if !cc.canAction(c, "D", "Kontak") {
		c.JSON(http.StatusForbidden, gin.H{
			"status":  "error",
			"message": "Akses ditolak: Anda tidak memiliki izin menghapus kontak.",
		})
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "ID kontak tidak valid.",
		})
		return
	}

	var existing models.Contact
	if err := cc.DB.First(&existing, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Kontak tidak ditemukan.",
		})
		return
	}

	var oldContact contactDTO
	cc.DB.Table("contacts").
		Select("id, name, type, tax_id_type, tax_id_number, phone, email, address").
		Where("id = ?", id).
		First(&oldContact)

	if err := cc.DB.Delete(&existing).Error; err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"status":  "error",
			"message": "Gagal menghapus kontak. Pastikan kontak ini belum dipakai di transaksi Pembelian/Penjualan.",
		})
		return
	}

	cc.clearRelatedCaches()

	_ = RecordAuditLog(cc.DB, c, AuditLogParams{
		Action:      "HAPUS",
		Module:      "Kontak",
		TableName:   "contacts",
		Description: fmt.Sprintf("Menghapus kontak #%d: %s (%s)", oldContact.ID, oldContact.Name, oldContact.Type),
		OldData:     oldContact,
	})

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Kontak berhasil dihapus.",
	})
}

// GET /api/contacts/export?contact_type=...&search=...&type=internal|pajak&format=csv|json
func (cc *ContactController) ExportContacts(c *gin.Context) {
	contactType := strings.TrimSpace(c.Query("contact_type"))
	search := strings.TrimSpace(c.Query("search"))
	reportType := c.DefaultQuery("type", "internal")
	format := c.DefaultQuery("format", "json")

	query := cc.DB.Table("contacts").
		Select("id, name, type, tax_id_type, tax_id_number, phone, email, address").
		Order("name ASC")

	if contactType != "" {
		query = query.Where("type = ?", contactType)
	}
	if search != "" {
		like := "%" + search + "%"
		query = query.Where(
			"(name LIKE ? OR tax_id_number LIKE ? OR phone LIKE ? OR email LIKE ? OR address LIKE ?)",
			like, like, like, like, like,
		)
	}

	var contacts []contactDTO
	if err := query.Scan(&contacts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal mengekspor data kontak.",
		})
		return
	}
	if contacts == nil {
		contacts = []contactDTO{}
	}

	reportName := "DAFTAR KONTAK / RELASI (INTERNAL)"
	if reportType == "pajak" {
		reportName = "DAFTAR KONTAK / RELASI BUKU (PAJAK)"
	}
	if contactType != "" {
		reportName += " - " + strings.ToUpper(contactType)
	}

	if format == "csv" {
		var sb strings.Builder
		sb.WriteString(`<html xmlns:x="urn:schemas-microsoft-com:office:excel"><head><meta http-equiv="Content-Type" content="text/html; charset=utf-8"></head><body>`)
		sb.WriteString(`<table border="0" style="font-family: Arial, sans-serif;">`)
		sb.WriteString(`<tr><th colspan="7" style="font-size:16px; font-weight:bold; text-align:center;">PT. MEKATATA PERKASA MAKMUR</th></tr>`)
		sb.WriteString(`<tr><th colspan="7" style="font-size:14px; font-weight:bold; text-align:center;">` + html.EscapeString(reportName) + `</th></tr>`)
		sb.WriteString(`<tr><td colspan="7"></td></tr></table>`)

		sb.WriteString(`<table border="1" style="font-family: Arial, sans-serif; font-size: 12px; border-collapse: collapse;">`)
		sb.WriteString(`<thead style="background-color: #e2e8f0;"><tr>`)
		sb.WriteString(`<th style="padding:8px; text-align:center; width:50px;">No.</th>`)
		sb.WriteString(`<th style="padding:8px; text-align:center; width:200px;">Nama Kontak</th>`)
		sb.WriteString(`<th style="padding:8px; text-align:center; width:100px;">Tipe</th>`)
		sb.WriteString(`<th style="padding:8px; text-align:center; width:180px;">NIK / NPWP</th>`)
		sb.WriteString(`<th style="padding:8px; text-align:center; width:150px;">No. Telepon</th>`)
		sb.WriteString(`<th style="padding:8px; text-align:center; width:200px;">Email</th>`)
		sb.WriteString(`<th style="padding:8px; text-align:center; width:300px;">Alamat Lengkap</th>`)
		sb.WriteString(`</tr></thead><tbody>`)

		for i, ct := range contacts {
			taxDisplay := "-"
			if ct.TaxIDNumber != nil && *ct.TaxIDNumber != "" {
				tType := "NPWP"
				if ct.TaxIDType != nil && *ct.TaxIDType != "" {
					tType = *ct.TaxIDType
				}
				taxDisplay = tType + ": " + *ct.TaxIDNumber
			}

			phone := "-"
			if ct.Phone != nil && *ct.Phone != "" {
				phone = *ct.Phone
			}
			email := "-"
			if ct.Email != nil && *ct.Email != "" {
				email = *ct.Email
			}
			address := "-"
			if ct.Address != nil && *ct.Address != "" {
				address = *ct.Address
			}

			sb.WriteString("<tr>")
			sb.WriteString(fmt.Sprintf(`<td style="padding:8px; text-align:center;">%d</td>`, i+1))
			sb.WriteString(`<td style="padding:8px; font-weight:bold;">` + html.EscapeString(ct.Name) + `</td>`)
			sb.WriteString(`<td style="padding:8px; text-align:center;">` + html.EscapeString(ct.Type) + `</td>`)
			sb.WriteString(`<td style="padding:8px;">` + html.EscapeString(taxDisplay) + `</td>`)
			sb.WriteString(`<td style="padding:8px;">` + html.EscapeString(phone) + `</td>`)
			sb.WriteString(`<td style="padding:8px;">` + html.EscapeString(email) + `</td>`)
			sb.WriteString(`<td style="padding:8px;">` + html.EscapeString(address) + `</td>`)
			sb.WriteString("</tr>")
		}

		sb.WriteString(`</tbody></table></body></html>`)

		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=Kontak_%s.xls", reportType))
		c.Header("Pragma", "no-cache")
		c.Header("Cache-Control", "must-revalidate, post-check=0, pre-check=0")
		c.Header("Expires", "0")
		c.Data(http.StatusOK, "application/vnd.ms-excel; charset=utf-8", []byte(sb.String()))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"reportName": reportName,
			"contacts":   contacts,
		},
	})
}