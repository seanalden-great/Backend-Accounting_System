// controllers/audit_helper.go
package controllers

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"accounting-be/models"
)

// AuditLogParams menampung data yang akan dicatat ke tabel audit_logs.
// Gunakan Action standar: "TAMBAH", "UBAH", "HAPUS", "APPROVE", "REJECT"
// agar badge warna di AuditLogPage.tsx tampil sesuai.
type AuditLogParams struct {
	Action      string
	Module      string
	TableName   string
	Description string
	OldData     interface{}
	NewData     interface{}
}

type auditSchemaInfo struct {
	once            sync.Once
	hasTable        bool
	hasModuleCol    bool
	hasTableNameCol bool
	hasIPCol        bool
	hasOldDataCol   bool
	hasNewDataCol   bool
	hasUpdatedAtCol bool
}

var globalAuditSchema auditSchemaInfo

var auditSensitiveKeys = map[string]bool{
	"password":       true,
	"password_hash":  true,
	"remember_token": true,
	"token":          true,
	"access_token":   true,
	"refresh_token":  true,
	"secret":         true,
}

func detectAuditLogSchema(db *gorm.DB) {
	globalAuditSchema.once.Do(func() {
		m := db.Migrator()
		globalAuditSchema.hasTable = m.HasTable("audit_logs")
		if !globalAuditSchema.hasTable {
			return
		}
		globalAuditSchema.hasModuleCol = m.HasColumn("audit_logs", "module")
		globalAuditSchema.hasTableNameCol = m.HasColumn("audit_logs", "table_name")
		globalAuditSchema.hasIPCol = m.HasColumn("audit_logs", "ip_address")
		globalAuditSchema.hasOldDataCol = m.HasColumn("audit_logs", "old_data")
		globalAuditSchema.hasNewDataCol = m.HasColumn("audit_logs", "new_data")
		globalAuditSchema.hasUpdatedAtCol = m.HasColumn("audit_logs", "updated_at")
	})
}

func auditTruncate(s string, maxLen int) string {
	runes := []rune(strings.TrimSpace(s))
	if len(runes) <= maxLen {
		return string(runes)
	}
	return string(runes[:maxLen])
}

func auditExtractUserID(c *gin.Context) *uint {
	if c == nil {
		return nil
	}

	if val, exists := c.Get("user_id"); exists && val != nil {
		var uid uint64
		switch v := val.(type) {
		case uint:
			uid = uint64(v)
		case uint64:
			uid = v
		case int:
			if v > 0 {
				uid = uint64(v)
			}
		case int64:
			if v > 0 {
				uid = uint64(v)
			}
		case float64:
			if v > 0 {
				uid = uint64(v)
			}
		default:
			if parsed, err := strconv.ParseUint(strings.TrimSpace(fmt.Sprint(v)), 10, 64); err == nil {
				uid = parsed
			}
		}
		if uid > 0 {
			u := uint(uid)
			return &u
		}
	}

	if uVal, exists := c.Get("user"); exists && uVal != nil {
		switch u := uVal.(type) {
		case models.User:
			if u.ID > 0 {
				id := u.ID
				return &id
			}
		case *models.User:
			if u != nil && u.ID > 0 {
				id := u.ID
				return &id
			}
		}
	}

	return nil
}

// auditExtractClientIP mengambil IP asli klien di balik proxy (termasuk Vercel).
func auditExtractClientIP(c *gin.Context) string {
	if c == nil {
		return ""
	}
	if xff := strings.TrimSpace(c.GetHeader("X-Forwarded-For")); xff != "" {
		firstIP := strings.TrimSpace(strings.Split(xff, ",")[0])
		if firstIP != "" {
			return auditTruncate(firstIP, 45)
		}
	}
	if realIP := strings.TrimSpace(c.GetHeader("X-Real-IP")); realIP != "" {
		return auditTruncate(realIP, 45)
	}
	return auditTruncate(c.ClientIP(), 45)
}

func auditIsNilValue(v interface{}) bool {
	if v == nil {
		return true
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Ptr, reflect.Slice:
		return rv.IsNil()
	}
	return false
}

func auditSanitizeMap(m map[string]interface{}) {
	for k, v := range m {
		if auditSensitiveKeys[strings.ToLower(k)] {
			delete(m, k)
			continue
		}
		if nested, ok := v.(map[string]interface{}); ok {
			auditSanitizeMap(nested)
		}
	}
}

func auditSerializePayload(data interface{}) *string {
	if auditIsNilValue(data) {
		return nil
	}

	// Jika sudah berupa string / *string
	if s, ok := data.(string); ok {
		trimmed := strings.TrimSpace(s)
		if trimmed == "" {
			return nil
		}
		return &trimmed
	}
	if sp, ok := data.(*string); ok {
		if sp == nil || strings.TrimSpace(*sp) == "" {
			return nil
		}
		trimmed := strings.TrimSpace(*sp)
		return &trimmed
	}

	raw, err := json.Marshal(data)
	if err != nil {
		return nil
	}

	// Hapus field sensitif (mis. password/token) jika payload berbentuk objek JSON
	var obj map[string]interface{}
	if err := json.Unmarshal(raw, &obj); err == nil && obj != nil {
		auditSanitizeMap(obj)
		if cleaned, err := json.Marshal(obj); err == nil {
			raw = cleaned
		}
	}

	res := string(raw)
	if res == "" || res == "null" {
		return nil
	}
	return &res
}

// RecordAuditLog mencatat aktivitas ke tabel audit_logs secara aman.
// Disarankan dipanggil SETELAH operasi utama / transaksi berhasil agar
// log tidak tercatat saat rollback dan kegagalan log tidak menggagalkan respons API.
func RecordAuditLog(db *gorm.DB, c *gin.Context, params AuditLogParams) error {
	if db == nil {
		return nil
	}

	detectAuditLogSchema(db)
	if !globalAuditSchema.hasTable {
		return nil
	}

	action := strings.ToUpper(strings.TrimSpace(params.Action))
	if action == "" {
		action = "AKTIVITAS"
	}

	now := time.Now()
	record := map[string]interface{}{
		"user_id":     auditExtractUserID(c),
		"action":      auditTruncate(action, 50),
		"description": strings.TrimSpace(params.Description),
		"created_at":  now,
	}

	if globalAuditSchema.hasModuleCol {
		record["module"] = auditTruncate(params.Module, 100)
	}
	if globalAuditSchema.hasTableNameCol {
		tbl := strings.TrimSpace(params.TableName)
		if tbl == "" {
			tbl = params.Module
		}
		record["table_name"] = auditTruncate(tbl, 100)
	}
	if globalAuditSchema.hasIPCol {
		record["ip_address"] = auditExtractClientIP(c)
	}
	if globalAuditSchema.hasOldDataCol {
		record["old_data"] = auditSerializePayload(params.OldData)
	}
	if globalAuditSchema.hasNewDataCol {
		record["new_data"] = auditSerializePayload(params.NewData)
	}
	if globalAuditSchema.hasUpdatedAtCol {
		record["updated_at"] = now
	}

	return db.Table("audit_logs").Create(&record).Error
}