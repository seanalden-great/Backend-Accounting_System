// // controllers/profile_controller.go
// package controllers

// import (
// 	"net/http"
// 	"strings"
// 	"time"

// 	"github.com/gin-gonic/gin"
// 	"github.com/golang-jwt/jwt/v5"
// 	"golang.org/x/crypto/bcrypt"
// 	"gorm.io/gorm"

// 	"accounting-be/models"
// )

// type ProfileController struct {
// 	DB *gorm.DB
// }

// type UpdateProfileInput struct {
// 	FullName             string `json:"full_name" binding:"max=255"`
// 	Name                 string `json:"name" binding:"required,max=255"`
// 	Username             string `json:"username" binding:"required,max=255"`
// 	Email                string `json:"email" binding:"omitempty,email,max=255"`
// 	Phone                string `json:"phone" binding:"max=50"`
// 	EmailNotifications   bool   `json:"email_notifications"`
// 	Password             string `json:"password"`
// 	PasswordConfirmation string `json:"password_confirmation"`
// }

// // GET /api/profile (Data user login + 5 riwayat login terakhir)
// func (pc *ProfileController) GetProfile(c *gin.Context) {
// 	userID := getCurrentUserID(c)
// 	if userID == 0 {
// 		c.JSON(http.StatusUnauthorized, gin.H{"error": "Sesi pengguna tidak valid."})
// 		return
// 	}

// 	var user models.User
// 	if err := pc.DB.First(&user, userID).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Pengguna tidak ditemukan."})
// 		return
// 	}

// 	loginLogs := make([]models.LoginActivity, 0)
// 	pc.DB.Where("user_id = ?", user.ID).
// 		Order("created_at DESC, id DESC").
// 		Limit(5).
// 		Find(&loginLogs)

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":     "success",
// 		"user":       buildUserPayload(pc.DB, user),
// 		"login_logs": loginLogs,
// 	})
// }

// // PUT /api/profile (Perbarui data personal, preferensi email, dan kata sandi)
// func (pc *ProfileController) UpdateProfile(c *gin.Context) {
// 	userID := getCurrentUserID(c)
// 	if userID == 0 {
// 		c.JSON(http.StatusUnauthorized, gin.H{"error": "Sesi pengguna tidak valid."})
// 		return
// 	}

// 	var user models.User
// 	if err := pc.DB.First(&user, userID).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Pengguna tidak ditemukan."})
// 		return
// 	}

// 	var input UpdateProfileInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{
// 			"error":  "Validasi gagal: pastikan Nama Panggilan, Username, dan format Email valid.",
// 			"errors": []string{err.Error()},
// 		})
// 		return
// 	}

// 	validationErrors := make([]string, 0)
// 	username := strings.TrimSpace(input.Username)
// 	emailStr := strings.TrimSpace(input.Email)

// 	// Validasi unik username (kecuali akun sendiri)
// 	var usernameCount int64
// 	pc.DB.Model(&models.User{}).Where("username = ? AND id != ?", username, user.ID).Count(&usernameCount)
// 	if usernameCount > 0 {
// 		validationErrors = append(validationErrors, "Username sudah digunakan oleh pengguna lain.")
// 	}

// 	// Validasi unik email jika diisi (kecuali akun sendiri)
// 	if emailStr != "" {
// 		var emailCount int64
// 		pc.DB.Model(&models.User{}).Where("email = ? AND id != ?", emailStr, user.ID).Count(&emailCount)
// 		if emailCount > 0 {
// 			validationErrors = append(validationErrors, "Alamat email sudah digunakan oleh pengguna lain.")
// 		}
// 	}

// 	// Validasi kata sandi baru (opsional: min 6 karakter & konfirmasi harus cocok)
// 	if input.Password != "" {
// 		if len(input.Password) < 6 {
// 			validationErrors = append(validationErrors, "Kata sandi baru minimal 6 karakter.")
// 		}
// 		if input.Password != input.PasswordConfirmation {
// 			validationErrors = append(validationErrors, "Konfirmasi kata sandi baru tidak cocok.")
// 		}
// 	}

// 	if len(validationErrors) > 0 {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{
// 			"error":  validationErrors[0],
// 			"errors": validationErrors,
// 		})
// 		return
// 	}

// 	oldUsername := user.Username

// 	user.FullName = strings.TrimSpace(input.FullName)
// 	user.Name = strings.TrimSpace(input.Name)
// 	user.Username = username
// 	user.Phone = strings.TrimSpace(input.Phone)
// 	user.EmailNotifications = input.EmailNotifications

// 	if emailStr != "" {
// 		user.Email = &emailStr
// 	}

// 	if input.Password != "" {
// 		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
// 		if err != nil {
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengenkripsi kata sandi baru."})
// 			return
// 		}
// 		user.Password = string(hashedPassword)
// 	}

// 	if err := pc.DB.Save(&user).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui profil: " + err.Error()})
// 		return
// 	}

// 	// Terbitkan ulang token JWT jika username berubah agar klaim sesi tetap sinkron
// 	var refreshedToken string
// 	if oldUsername != user.Username {
// 		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
// 			"user_id":     user.ID,
// 			"username":    user.Username,
// 			"role":        user.Role,
// 			"permissions": user.Permissions,
// 			"exp":         time.Now().Add(24 * time.Hour).Unix(),
// 		})
// 		if signed, err := token.SignedString(getJWTSecret()); err == nil {
// 			refreshedToken = signed
// 		}
// 	}

// 	response := gin.H{
// 		"status":  "success",
// 		"message": "Data profil dan keamanan berhasil diperbarui!",
// 		"user":    buildUserPayload(pc.DB, user),
// 	}
// 	if refreshedToken != "" {
// 		response["token"] = refreshedToken
// 	}

// 	c.JSON(http.StatusOK, response)
// }

// controllers/profile_controller.go
package controllers

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"accounting-be/models"
)

type ProfileController struct {
	DB *gorm.DB

	cacheMu   sync.RWMutex
	logsCache map[uint]*profileLogsCacheEntry
}

type profileLogsCacheEntry struct {
	logs      []gin.H
	expiresAt time.Time
}

type UpdateProfileInput struct {
	FullName             string  `json:"full_name" binding:"omitempty,max=255"`
	Name                 string  `json:"name" binding:"required,max=255"`
	Username             string  `json:"username" binding:"required,max=255"`
	Email                string  `json:"email" binding:"omitempty,email,max=255"`
	Phone                *string `json:"phone" binding:"omitempty,max=50"`
	EmailNotifications   *bool   `json:"email_notifications"`
	Password             string  `json:"password"`
	PasswordConfirmation string  `json:"password_confirmation"`
}

func (pc *ProfileController) ClearLoginLogsCache(userID uint) {
	pc.cacheMu.Lock()
	if pc.logsCache != nil {
		delete(pc.logsCache, userID)
	}
	pc.cacheMu.Unlock()
}

func formatProfileUser(user models.User) gin.H {
	role := strings.TrimSpace(user.Role)
	if role == "" {
		role = "Staff"
	}

	var emailVal interface{}
	if user.Email != nil && strings.TrimSpace(*user.Email) != "" {
		emailVal = *user.Email
	}

	var fullNameVal interface{}
	if strings.TrimSpace(user.FullName) != "" {
		fullNameVal = user.FullName
	}

	var phoneVal interface{}
	if strings.TrimSpace(user.Phone) != "" {
		phoneVal = user.Phone
	}

	return gin.H{
		"id":                  user.ID,
		"full_name":           fullNameVal,
		"name":                user.Name,
		"username":            user.Username,
		"email":               emailVal,
		"phone":               phoneVal,
		"role":                role,
		"email_notifications": user.EmailNotifications,
	}
}

func formatShortTimeWIB(t time.Time) string {
	wib := time.FixedZone("WIB", 7*3600)
	local := t.In(wib)
	shortMonths := map[time.Month]string{
		time.January: "Jan", time.February: "Feb", time.March: "Mar",
		time.April: "Apr", time.May: "Mei", time.June: "Jun",
		time.July: "Jul", time.August: "Agu", time.September: "Sep",
		time.October: "Okt", time.November: "Nov", time.December: "Des",
	}
	return fmt.Sprintf("%02d %s %d, %02d:%02d WIB",
		local.Day(), shortMonths[local.Month()], local.Year(), local.Hour(), local.Minute(),
	)
}

func (pc *ProfileController) getCachedLoginLogs(userID uint, forceRefresh bool) []gin.H {
	now := time.Now()
	if !forceRefresh {
		pc.cacheMu.RLock()
		if pc.logsCache != nil {
			if entry, ok := pc.logsCache[userID]; ok && now.Before(entry.expiresAt) {
				logs := entry.logs
				pc.cacheMu.RUnlock()
				return logs
			}
		}
		pc.cacheMu.RUnlock()
	}

	type loginLogRow struct {
		ID        uint       `gorm:"column:id"`
		IPAddress *string    `gorm:"column:ip_address"`
		UserAgent *string    `gorm:"column:user_agent"`
		CreatedAt *time.Time `gorm:"column:created_at"`
	}

	var rows []loginLogRow
	pc.DB.Table("login_activities").
		Select("id, ip_address, user_agent, created_at").
		Where("user_id = ?", userID).
		Order("created_at DESC, id DESC").
		Limit(5).
		Scan(&rows)

	logs := make([]gin.H, 0, len(rows))
	for _, r := range rows {
		var createdAtISO interface{}
		formattedTime := "-"
		if r.CreatedAt != nil && !r.CreatedAt.IsZero() {
			createdAtISO = r.CreatedAt.Format(time.RFC3339)
			formattedTime = formatShortTimeWIB(*r.CreatedAt)
		}

		logs = append(logs, gin.H{
			"id":             r.ID,
			"ip_address":     r.IPAddress,
			"user_agent":     r.UserAgent,
			"created_at":     createdAtISO,
			"formatted_time": formattedTime,
		})
	}

	pc.cacheMu.Lock()
	if pc.logsCache == nil {
		pc.logsCache = make(map[uint]*profileLogsCacheEntry)
	}
	pc.logsCache[userID] = &profileLogsCacheEntry{
		logs:      logs,
		expiresAt: now.Add(60 * time.Second),
	}
	pc.cacheMu.Unlock()

	return logs
}

// GET /api/profile (Data user login + 5 riwayat login terakhir dengan cache 60 detik)
func (pc *ProfileController) GetProfile(c *gin.Context) {
	userID := getCurrentUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"status":  "error",
			"message": "Sesi pengguna tidak valid.",
			"error":   "Sesi pengguna tidak valid.",
		})
		return
	}

	var user models.User
	if err := pc.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Pengguna tidak ditemukan.",
			"error":   "Pengguna tidak ditemukan.",
		})
		return
	}

	refresh := parseBoolQuery(c.Query("refresh"))
	loginLogs := pc.getCachedLoginLogs(user.ID, refresh)

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"user":      formatProfileUser(user),
			"loginLogs": loginLogs,
		},
	})
}

// PUT /api/profile (Perbarui data personal, preferensi email, dan kata sandi)
func (pc *ProfileController) UpdateProfile(c *gin.Context) {
	userID := getCurrentUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"status":  "error",
			"message": "Sesi pengguna tidak valid.",
			"error":   "Sesi pengguna tidak valid.",
		})
		return
	}

	var user models.User
	if err := pc.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Pengguna tidak ditemukan.",
			"error":   "Pengguna tidak ditemukan.",
		})
		return
	}

	var input UpdateProfileInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"status":  "error",
			"message": "Validasi gagal: pastikan Nama Panggilan, Username, dan format Email valid.",
			"error":   "Validasi gagal: pastikan Nama Panggilan, Username, dan format Email valid.",
			"errors":  []string{err.Error()},
		})
		return
	}

	validationErrors := make([]string, 0)
	username := strings.TrimSpace(input.Username)
	emailStr := strings.TrimSpace(input.Email)

	// Validasi unik username (kecuali akun sendiri)
	var usernameCount int64
	pc.DB.Model(&models.User{}).Where("username = ? AND id != ?", username, user.ID).Count(&usernameCount)
	if usernameCount > 0 {
		validationErrors = append(validationErrors, "Username sudah digunakan oleh pengguna lain.")
	}

	// Validasi unik email jika diisi (kecuali akun sendiri)
	if emailStr != "" {
		var emailCount int64
		pc.DB.Model(&models.User{}).Where("email = ? AND id != ?", emailStr, user.ID).Count(&emailCount)
		if emailCount > 0 {
			validationErrors = append(validationErrors, "Alamat email sudah digunakan oleh pengguna lain.")
		}
	}

	// Validasi kata sandi baru (opsional: min 6 karakter & konfirmasi harus cocok)
	if input.Password != "" {
		if len(input.Password) < 6 {
			validationErrors = append(validationErrors, "Kata sandi baru minimal 6 karakter.")
		}
		if input.Password != input.PasswordConfirmation {
			validationErrors = append(validationErrors, "Konfirmasi kata sandi baru tidak cocok.")
		}
	}

	if len(validationErrors) > 0 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"status":  "error",
			"message": validationErrors[0],
			"error":   validationErrors[0],
			"errors":  validationErrors,
		})
		return
	}

	oldUsername := user.Username

	user.FullName = strings.TrimSpace(input.FullName)
	user.Name = strings.TrimSpace(input.Name)
	user.Username = username

	if emailStr != "" {
		user.Email = &emailStr
	}
	if input.Phone != nil && strings.TrimSpace(*input.Phone) != "" {
		user.Phone = strings.TrimSpace(*input.Phone)
	}
	if input.EmailNotifications != nil {
		user.EmailNotifications = *input.EmailNotifications
	} else {
		user.EmailNotifications = false
	}

	if input.Password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"status":  "error",
				"message": "Gagal mengenkripsi kata sandi baru.",
			})
			return
		}
		user.Password = string(hashedPassword)
	}

	if err := pc.DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal memperbarui profil: " + err.Error(),
		})
		return
	}

	// Terbitkan ulang token JWT jika username berubah agar klaim sesi tetap sinkron
	var refreshedToken string
	if oldUsername != user.Username {
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"user_id":     user.ID,
			"username":    user.Username,
			"role":        user.Role,
			"permissions": user.Permissions,
			"exp":         time.Now().Add(24 * time.Hour).Unix(),
		})
		if signed, err := token.SignedString(getJWTSecret()); err == nil {
			refreshedToken = signed
		}
	}

	response := gin.H{
		"status":  "success",
		"message": "Data profil dan keamanan berhasil diperbarui!",
		"data":    formatProfileUser(user),
	}
	if refreshedToken != "" {
		response["token"] = refreshedToken
	}

	c.JSON(http.StatusOK, response)
}