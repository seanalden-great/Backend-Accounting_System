// controllers/audit_log_controller.go
package controllers

import (
	"crypto/md5"
	"encoding/hex"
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

type AuditLogController struct {
	DB *gorm.DB

	cacheMu     sync.RWMutex
	metaCache   *auditMetaCacheEntry
	resultCache map[string]*auditResultCacheEntry
}

type auditMetaData struct {
	Tables  []string `json:"tables"`
	Actions []string `json:"actions"`
}

type auditMetaCacheEntry struct {
	data      auditMetaData
	expiresAt time.Time
}

type auditPagination struct {
	CurrentPage int  `json:"current_page"`
	LastPage    int  `json:"last_page"`
	PerPage     int  `json:"per_page"`
	Total       int64 `json:"total"`
	From        *int `json:"from"`
	To          *int `json:"to"`
}

type auditUserDTO struct {
	ID       uint   `json:"id"`
	Name     string `json:"name"`
	FullName string `json:"full_name"`
	Role     string `json:"role"`
}

type auditLogDTO struct {
	ID          uint          `json:"id"`
	UserID      *uint         `json:"user_id"`
	Action      string        `json:"action"`
	Module      string        `json:"module"`
	TableName   string        `json:"table_name"`
	Description string        `json:"description"`
	IPAddress   string        `json:"ip_address"`
	OldData     interface{}   `json:"old_data"`
	NewData     interface{}   `json:"new_data"`
	CreatedAt   *string       `json:"created_at"`
	User        *auditUserDTO `json:"user"`
}

type auditResultData struct {
	Logs       []auditLogDTO   `json:"logs"`
	Pagination auditPagination `json:"pagination"`
}

type auditResultCacheEntry struct {
	data      auditResultData
	expiresAt time.Time
}

type auditLogJoinRow struct {
	ID          uint       `gorm:"column:id"`
	UserID      *uint      `gorm:"column:user_id"`
	Action      *string    `gorm:"column:action"`
	Module      *string    `gorm:"column:module"`
	TableName   *string    `gorm:"column:table_name"`
	Description *string    `gorm:"column:description"`
	IPAddress   *string    `gorm:"column:ip_address"`
	OldData     *string    `gorm:"column:old_data"`
	NewData     *string    `gorm:"column:new_data"`
	CreatedAt   *time.Time `gorm:"column:created_at"`
	UID         *uint      `gorm:"column:u_id"`
	UName       *string    `gorm:"column:u_name"`
	UFullName   *string    `gorm:"column:u_full_name"`
	URole       *string    `gorm:"column:u_role"`
}

var allowedAuditLogRoles = map[string]bool{
	"Direktur":  true,
	"Developer": true,
	"Admin":     true,
	"HEAD/SPV":  true,
}

func (alc *AuditLogController) getUserRole(c *gin.Context) string {
	if uVal, exists := c.Get("user"); exists {
		switch u := uVal.(type) {
		case models.User:
			return u.Role
		case *models.User:
			if u != nil {
				return u.Role
			}
		}
	}
	if r, exists := c.Get("role"); exists {
		return fmt.Sprint(r)
	}
	if uidVal, exists := c.Get("user_id"); exists {
		var u models.User
		if err := alc.DB.Select("role").Where("id = ?", uidVal).First(&u).Error; err == nil {
			return u.Role
		}
	}
	return ""
}

func normalizeAuditPayload(raw *string) interface{} {
	if raw == nil {
		return nil
	}
	val := *raw
	trimmed := strings.TrimSpace(val)
	if trimmed == "" {
		return val
	}
	var decoded interface{}
	if err := json.Unmarshal([]byte(trimmed), &decoded); err == nil {
		return decoded
	}
	return val
}

func strOrEmpty(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func parseBoolQuery(v string) bool {
	lower := strings.ToLower(strings.TrimSpace(v))
	return lower == "1" || lower == "true" || lower == "yes" || lower == "on"
}

func (alc *AuditLogController) getCachedMeta(forceRefresh bool) (auditMetaData, error) {
	now := time.Now()

	if !forceRefresh {
		alc.cacheMu.RLock()
		if alc.metaCache != nil && now.Before(alc.metaCache.expiresAt) {
			data := alc.metaCache.data
			alc.cacheMu.RUnlock()
			return data, nil
		}
		alc.cacheMu.RUnlock()
	}

	var tables []string
	if err := alc.DB.Table("audit_logs").
		Where("table_name IS NOT NULL AND table_name != ''").
		Distinct("table_name").
		Order("table_name ASC").
		Pluck("table_name", &tables).Error; err != nil {
		return auditMetaData{}, err
	}

	var actions []string
	if err := alc.DB.Table("audit_logs").
		Where("action IS NOT NULL AND action != ''").
		Distinct("action").
		Order("action ASC").
		Pluck("action", &actions).Error; err != nil {
		return auditMetaData{}, err
	}

	if tables == nil {
		tables = []string{}
	}
	if actions == nil {
		actions = []string{}
	}

	meta := auditMetaData{
		Tables:  tables,
		Actions: actions,
	}

	alc.cacheMu.Lock()
	alc.metaCache = &auditMetaCacheEntry{
		data:      meta,
		expiresAt: now.Add(5 * time.Minute),
	}
	alc.cacheMu.Unlock()

	return meta, nil
}

// GET /api/audit-logs?search=...&action=...&table_name=...&date=...&page=1
func (alc *AuditLogController) Index(c *gin.Context) {
	userRole := alc.getUserRole(c)
	if !allowedAuditLogRoles[userRole] {
		c.JSON(http.StatusForbidden, gin.H{
			"status":  "error",
			"message": "Akses ditolak: Anda tidak memiliki izin melihat Activity Log.",
		})
		return
	}

	search := strings.TrimSpace(c.Query("search"))
	action := strings.TrimSpace(c.Query("action"))
	tableName := strings.TrimSpace(c.Query("table_name"))
	dateStr := strings.TrimSpace(c.Query("date"))
	refresh := parseBoolQuery(c.Query("refresh"))

	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}

	// Cache key identik dengan Laravel
	rawKey := fmt.Sprintf("%d|%s|%s|%s|%s", page, action, tableName, dateStr, strings.ToLower(search))
	sum := md5.Sum([]byte(rawKey))
	queryCacheKey := "api_web_audit_logs_v1_" + hex.EncodeToString(sum[:])

	// 1. Ambil metadata dropdown (tables & actions) dengan cache 5 menit
	meta, err := alc.getCachedMeta(refresh)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal memuat metadata Activity Log.",
		})
		return
	}

	// 2. Cek cache hasil paginasi (30 detik, bypass via ?refresh=1)
	now := time.Now()
	if !refresh {
		alc.cacheMu.RLock()
		if alc.resultCache != nil {
			if entry, ok := alc.resultCache[queryCacheKey]; ok && now.Before(entry.expiresAt) {
				cached := entry.data
				alc.cacheMu.RUnlock()
				c.JSON(http.StatusOK, gin.H{
					"status": "success",
					"data": gin.H{
						"logs":       cached.Logs,
						"pagination": cached.Pagination,
						"tables":     meta.Tables,
						"actions":    meta.Actions,
					},
				})
				return
			}
		}
		alc.cacheMu.RUnlock()
	}

	// 3. Bangun query utama
	baseQuery := alc.DB.Table("audit_logs").
		Joins("LEFT JOIN users ON audit_logs.user_id = users.id")

	if action != "" {
		baseQuery = baseQuery.Where("audit_logs.action = ?", action)
	}

	if tableName != "" {
		baseQuery = baseQuery.Where("audit_logs.table_name = ?", tableName)
	}

	// Range scan ramah Index MySQL (menggantikan DATE(created_at))
	if dateStr != "" {
		if parsedDate, parseErr := time.Parse("2006-01-02", dateStr); parseErr == nil {
			dayStart := parsedDate.Format("2006-01-02 00:00:00")
			nextDay := parsedDate.AddDate(0, 0, 1).Format("2006-01-02 00:00:00")
			baseQuery = baseQuery.Where("audit_logs.created_at >= ? AND audit_logs.created_at < ?", dayStart, nextDay)
		}
	}

	if search != "" {
		like := "%" + search + "%"
		baseQuery = baseQuery.Where(
			`(audit_logs.description LIKE ? OR audit_logs.module LIKE ? OR audit_logs.table_name LIKE ? OR audit_logs.ip_address LIKE ? OR users.name LIKE ? OR users.full_name LIKE ?)`,
			like, like, like, like, like, like,
		)
	}

	const perPage = 20
	var total int64
	if err := baseQuery.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal menghitung total Activity Log.",
		})
		return
	}

	offset := (page - 1) * perPage
	var rows []auditLogJoinRow
	if err := baseQuery.Session(&gorm.Session{}).
		Select(`
			audit_logs.id,
			audit_logs.user_id,
			audit_logs.action,
			audit_logs.module,
			audit_logs.table_name,
			audit_logs.description,
			audit_logs.ip_address,
			audit_logs.old_data,
			audit_logs.new_data,
			audit_logs.created_at,
			users.id AS u_id,
			users.name AS u_name,
			users.full_name AS u_full_name,
			users.role AS u_role
		`).
		Order("audit_logs.created_at DESC, audit_logs.id DESC").
		Limit(perPage).
		Offset(offset).
		Scan(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal mengambil data Activity Log.",
		})
		return
	}

	logs := make([]auditLogDTO, 0, len(rows))
	for _, r := range rows {
		var createdAtISO *string
		if r.CreatedAt != nil && !r.CreatedAt.IsZero() {
			iso := r.CreatedAt.Format(time.RFC3339)
			createdAtISO = &iso
		}

		var userDTO *auditUserDTO
		if r.UID != nil {
			userDTO = &auditUserDTO{
				ID:       *r.UID,
				Name:     strOrEmpty(r.UName),
				FullName: strOrEmpty(r.UFullName),
				Role:     strOrEmpty(r.URole),
			}
		}

		logs = append(logs, auditLogDTO{
			ID:          r.ID,
			UserID:      r.UserID,
			Action:      strOrEmpty(r.Action),
			Module:      strOrEmpty(r.Module),
			TableName:   strOrEmpty(r.TableName),
			Description: strOrEmpty(r.Description),
			IPAddress:   strOrEmpty(r.IPAddress),
			OldData:     normalizeAuditPayload(r.OldData),
			NewData:     normalizeAuditPayload(r.NewData),
			CreatedAt:   createdAtISO,
			User:        userDTO,
		})
	}

	lastPage := int(math.Ceil(float64(total) / float64(perPage)))
	if lastPage < 1 {
		lastPage = 1
	}

	var fromVal *int
	var toVal *int
	if len(logs) > 0 {
		f := offset + 1
		t := offset + len(logs)
		fromVal = &f
		toVal = &t
	}

	result := auditResultData{
		Logs: logs,
		Pagination: auditPagination{
			CurrentPage: page,
			LastPage:    lastPage,
			PerPage:     perPage,
			Total:       total,
			From:        fromVal,
			To:          toVal,
		},
	}

	// Simpan ke cache selama 30 detik
	alc.cacheMu.Lock()
	if alc.resultCache == nil {
		alc.resultCache = make(map[string]*auditResultCacheEntry)
	}
	alc.resultCache[queryCacheKey] = &auditResultCacheEntry{
		data:      result,
		expiresAt: time.Now().Add(30 * time.Second),
	}
	alc.cacheMu.Unlock()

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"logs":       result.Logs,
			"pagination": result.Pagination,
			"tables":     meta.Tables,
			"actions":    meta.Actions,
		},
	})
}