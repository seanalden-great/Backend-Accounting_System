// // controllers/auth_controller.go
// package controllers

// import (
// 	"net/http"
// 	"os"
// 	"time"

// 	"github.com/gin-gonic/gin"
// 	"github.com/golang-jwt/jwt/v5"
// 	"golang.org/x/crypto/bcrypt"
// 	"gorm.io/gorm"

// 	"accounting-be/models"
// )

// type AuthController struct {
// 	DB *gorm.DB
// }

// var jwtSecret = []byte(os.Getenv("JWT_SECRET_KEY")) // Pastikan Anda menambahkan variabel ini di Vercel nantinya

// type LoginInput struct {
// 	Username string `json:"username" binding:"required"`
// 	Password string `json:"password" binding:"required"`
// }

// type RegisterInput struct {
// 	Username    string `json:"username" binding:"required"`
// 	Password    string `json:"password" binding:"required"`
// 	FullName    string `json:"full_name"`
// 	Role        string `json:"role"`
// 	Permissions string `json:"permissions"`
// }

// // POST /api/auth/register (Biasanya hanya boleh diakses oleh Admin)
// func (ac *AuthController) Register(c *gin.Context) {
// 	var input RegisterInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format input tidak valid"})
// 		return
// 	}

// 	// Cek apakah username sudah dipakai
// 	var existingUser models.User
// 	if err := ac.DB.Where("username = ?", input.Username).First(&existingUser).Error; err == nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Username sudah terdaftar"})
// 		return
// 	}

// 	// Hash password menggunakan bcrypt
// 	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengenkripsi password"})
// 		return
// 	}

// 	user := models.User{
// 		Username:    input.Username,
// 		Password:    string(hashedPassword),
// 		FullName:    input.FullName,
// 		Role:        input.Role,
// 		Permissions: input.Permissions,
// 	}

// 	if err := ac.DB.Create(&user).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat user baru"})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "User berhasil didaftarkan!"})
// }

// // POST /api/auth/login
// func (ac *AuthController) Login(c *gin.Context) {
// 	var input LoginInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Username dan Password wajib diisi"})
// 		return
// 	}

// 	// 1. Cari user di database
// 	var user models.User
// 	if err := ac.DB.Where("username = ?", input.Username).First(&user).Error; err != nil {
// 		c.JSON(http.StatusUnauthorized, gin.H{"error": "Username atau Password salah"})
// 		return
// 	}

// 	// 2. Bandingkan password asli dengan hash di database
// 	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
// 		c.JSON(http.StatusUnauthorized, gin.H{"error": "Username atau Password salah"})
// 		return
// 	}

// 	// 3. Buat JWT Token
// 	// Kalau JWT_SECRET belum diset (misal di lokal), pakai default sementara
// 	secret := jwtSecret
// 	if len(secret) == 0 {
// 		secret = []byte("rahasia_perusahaan_bmp_123!") 
// 	}

// 	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
// 		"user_id":     user.ID,
// 		"username":    user.Username,
// 		"role":        user.Role,
// 		"permissions": user.Permissions,
// 		"exp":         time.Now().Add(time.Hour * 24).Unix(), // Token berlaku 24 Jam
// 	})

// 	tokenString, err := token.SignedString(secret)
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal meng-generate token"})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"token":  tokenString,
// 		"user": map[string]interface{}{
// 			"id":          user.ID,
// 			"username":    user.Username,
// 			"full_name":   user.FullName,
// 			"role":        user.Role,
// 			"permissions": user.Permissions,
// 		},
// 	})
// }

// // controllers/auth_controller.go
// package controllers

// import (
// 	"net/http"
// 	"net/mail"
// 	"os"
// 	"strings"
// 	"time"

// 	"github.com/gin-gonic/gin"
// 	"github.com/golang-jwt/jwt/v5"
// 	"golang.org/x/crypto/bcrypt"
// 	"gorm.io/gorm"

// 	"accounting-be/models"
// )

// type AuthController struct {
// 	DB *gorm.DB
// }

// type LoginInput struct {
// 	Username string `json:"username" binding:"required"`
// 	Password string `json:"password" binding:"required"`
// 	Remember bool   `json:"remember"`
// }

// type RegisterInput struct {
// 	FullName    string `json:"full_name" binding:"required,max=100"`
// 	Username    string `json:"username" binding:"required,max=50"`
// 	Email       string `json:"email" binding:"omitempty,email,max=255"`
// 	Password    string `json:"password" binding:"required,min=6"`
// 	Role        string `json:"role" binding:"required,oneof=Admin Gudang Developer Direktur HEAD/SPV Purchasing"`
// 	Permissions string `json:"permissions"`
// }

// func getJWTSecret() []byte {
// 	secret := os.Getenv("JWT_SECRET_KEY")
// 	if secret == "" {
// 		return []byte("rahasia_perusahaan_bmp_123!")
// 	}
// 	return []byte(secret)
// }

// func buildUserPayload(db *gorm.DB, user models.User) map[string]interface{} {
// 	var setting models.CompanySetting
// 	var rolePerms map[string]map[string][]string
// 	if err := db.First(&setting, 1).Error; err == nil && setting.RolePermissions != "" {
// 		rolePerms = models.ParseRolePermissions(setting.RolePermissions)
// 	}

// 	emailVal := ""
// 	if user.Email != nil {
// 		emailVal = *user.Email
// 	}

// 	return map[string]interface{}{
// 		"id":                  user.ID,
// 		"name":                user.Name,
// 		"full_name":           user.FullName,
// 		"username":            user.Username,
// 		"email":               emailVal,
// 		"phone":               user.Phone,
// 		"role":                user.Role,
// 		"permissions":         user.Permissions,
// 		"email_notifications": user.EmailNotifications,
// 		"role_permissions":    rolePerms,
// 	}
// }

// // POST /api/auth/register
// func (ac *AuthController) Register(c *gin.Context) {
// 	var input RegisterInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format input tidak valid: " + err.Error()})
// 		return
// 	}

// 	username := strings.TrimSpace(input.Username)
// 	fullName := strings.TrimSpace(input.FullName)
// 	emailStr := strings.TrimSpace(input.Email)

// 	var existingCount int64
// 	ac.DB.Model(&models.User{}).Where("username = ?", username).Count(&existingCount)
// 	if existingCount > 0 {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "Username sudah terdaftar."})
// 		return
// 	}

// 	var emailPtr *string
// 	if emailStr != "" {
// 		var emailCount int64
// 		ac.DB.Model(&models.User{}).Where("email = ?", emailStr).Count(&emailCount)
// 		if emailCount > 0 {
// 			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "Alamat email sudah terdaftar."})
// 			return
// 		}
// 		emailPtr = &emailStr
// 	}

// 	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengenkripsi password"})
// 		return
// 	}

// 	user := models.User{
// 		Name:               fullName,
// 		FullName:           fullName,
// 		Username:           username,
// 		Email:              emailPtr,
// 		Password:           string(hashedPassword),
// 		Role:               input.Role,
// 		Permissions:        input.Permissions,
// 		EmailNotifications: true,
// 	}

// 	if err := ac.DB.Create(&user).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mendaftarkan akun."})
// 		return
// 	}

// 	c.JSON(http.StatusCreated, gin.H{
// 		"status":  "success",
// 		"message": "Akun berhasil didaftarkan! Silakan Login.",
// 	})
// }

// // POST /api/auth/login
// func (ac *AuthController) Login(c *gin.Context) {
// 	var input LoginInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Username/Email dan Password wajib diisi"})
// 		return
// 	}

// 	identifier := strings.TrimSpace(input.Username)

// 	// Deteksi otomatis apakah input berupa Email atau Username (sama seperti Laravel AuthController)
// 	var user models.User
// 	query := ac.DB.Model(&models.User{})
// 	if _, err := mail.ParseAddress(identifier); err == nil && strings.Contains(identifier, "@") {
// 		query = query.Where("email = ?", identifier)
// 	} else {
// 		query = query.Where("username = ?", identifier)
// 	}

// 	if err := query.First(&user).Error; err != nil {
// 		c.JSON(http.StatusUnauthorized, gin.H{"error": "Username/Email atau Password salah."})
// 		return
// 	}

// 	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
// 		c.JSON(http.StatusUnauthorized, gin.H{"error": "Username/Email atau Password salah."})
// 		return
// 	}

// 	// Catat riwayat aktivitas login (IP Address & User-Agent)
// 	ac.DB.Create(&models.LoginActivity{
// 		UserID:    user.ID,
// 		IPAddress: c.ClientIP(),
// 		UserAgent: c.GetHeader("User-Agent"),
// 	})

// 	// Masa berlaku token: 30 hari jika Remember aktif, default 24 jam
// 	tokenDuration := 24 * time.Hour
// 	if input.Remember {
// 		tokenDuration = 30 * 24 * time.Hour
// 	}

// 	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
// 		"user_id":     user.ID,
// 		"username":    user.Username,
// 		"role":        user.Role,
// 		"permissions": user.Permissions,
// 		"exp":         time.Now().Add(tokenDuration).Unix(),
// 	})

// 	tokenString, err := token.SignedString(getJWTSecret())
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal meng-generate token"})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"token":  tokenString,
// 		"user":   buildUserPayload(ac.DB, user),
// 	})
// }

// controllers/auth_controller.go
package controllers

import (
	"net/http"
	"net/mail"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"accounting-be/models"
)

type AuthController struct {
	DB *gorm.DB
}

type LoginInput struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Remember bool   `json:"remember"`
}

type RegisterInput struct {
	FullName    string `json:"full_name" binding:"required,max=100"`
	Username    string `json:"username" binding:"required,max=50"`
	Email       string `json:"email" binding:"omitempty,email,max=255"`
	Password    string `json:"password" binding:"required,min=6"`
	Role        string `json:"role" binding:"required,oneof=Admin Gudang Developer Direktur HEAD/SPV Purchasing"`
	Permissions string `json:"permissions"`
}

// Cache in-memory 60 detik untuk role_permissions (setara Cache::remember di Laravel)
var (
	rolePermCacheMu      sync.RWMutex
	rolePermCacheData    map[string]map[string][]string
	rolePermCacheExpires time.Time
)

func ClearRolePermissionsCache() {
	rolePermCacheMu.Lock()
	rolePermCacheData = nil
	rolePermCacheExpires = time.Time{}
	rolePermCacheMu.Unlock()
}

func getCachedRolePermissions(db *gorm.DB, forceRefresh bool) map[string]map[string][]string {
	now := time.Now()
	if !forceRefresh {
		rolePermCacheMu.RLock()
		if !rolePermCacheExpires.IsZero() && now.Before(rolePermCacheExpires) {
			cached := rolePermCacheData
			rolePermCacheMu.RUnlock()
			return cached
		}
		rolePermCacheMu.RUnlock()
	}

	var setting models.CompanySetting
	var rolePerms map[string]map[string][]string
	if err := db.First(&setting, 1).Error; err == nil && setting.RolePermissions != "" {
		rolePerms = models.ParseRolePermissions(setting.RolePermissions)
	}

	rolePermCacheMu.Lock()
	rolePermCacheData = rolePerms
	rolePermCacheExpires = now.Add(60 * time.Second)
	rolePermCacheMu.Unlock()

	return rolePerms
}

func getJWTSecret() []byte {
	secret := os.Getenv("JWT_SECRET_KEY")
	if secret == "" {
		return []byte("rahasia_perusahaan_bmp_123!")
	}
	return []byte(secret)
}

func buildUserPayload(db *gorm.DB, user models.User, forceRefresh ...bool) map[string]interface{} {
	refresh := len(forceRefresh) > 0 && forceRefresh[0]
	rolePerms := getCachedRolePermissions(db, refresh)

	emailVal := ""
	if user.Email != nil {
		emailVal = *user.Email
	}

	fullName := strings.TrimSpace(user.FullName)
	if fullName == "" {
		fullName = strings.TrimSpace(user.Name)
	}

	return map[string]interface{}{
		"id":                  user.ID,
		"name":                user.Name,
		"full_name":           fullName,
		"username":            user.Username,
		"email":               emailVal,
		"phone":               user.Phone,
		"role":                user.Role,
		"permissions":         user.Permissions,
		"email_notifications": user.EmailNotifications,
		"role_permissions":    rolePerms,
	}
}

// POST /api/auth/register
func (ac *AuthController) Register(c *gin.Context) {
	var input RegisterInput
	if err := c.ShouldBindJSON(&input); err != nil {
		msg := "Format input tidak valid: " + err.Error()
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": msg,
			"error":   msg,
		})
		return
	}

	username := strings.TrimSpace(input.Username)
	fullName := strings.TrimSpace(input.FullName)
	emailStr := strings.TrimSpace(input.Email)

	var existingCount int64
	ac.DB.Model(&models.User{}).Where("username = ?", username).Count(&existingCount)
	if existingCount > 0 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"status":  "error",
			"message": "Username sudah terdaftar.",
			"error":   "Username sudah terdaftar.",
		})
		return
	}

	var emailPtr *string
	if emailStr != "" {
		var emailCount int64
		ac.DB.Model(&models.User{}).Where("email = ?", emailStr).Count(&emailCount)
		if emailCount > 0 {
			c.JSON(http.StatusUnprocessableEntity, gin.H{
				"status":  "error",
				"message": "Alamat email sudah terdaftar.",
				"error":   "Alamat email sudah terdaftar.",
			})
			return
		}
		emailPtr = &emailStr
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal mengenkripsi password.",
			"error":   "Gagal mengenkripsi password.",
		})
		return
	}

	user := models.User{
		Name:               fullName,
		FullName:           fullName,
		Username:           username,
		Email:              emailPtr,
		Password:           string(hashedPassword),
		Role:               input.Role,
		Permissions:        input.Permissions,
		EmailNotifications: true,
	}

	if err := ac.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal mendaftarkan akun.",
			"error":   "Gagal mendaftarkan akun.",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": "Akun berhasil didaftarkan! Silakan Login.",
		"user":    buildUserPayload(ac.DB, user),
	})
}

// POST /api/auth/login
func (ac *AuthController) Login(c *gin.Context) {
	var input LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Username/Email dan Password wajib diisi.",
			"error":   "Username/Email dan Password wajib diisi.",
		})
		return
	}

	identifier := strings.TrimSpace(input.Username)

	// Deteksi otomatis apakah input berupa Email atau Username
	var user models.User
	query := ac.DB.Model(&models.User{})
	if _, err := mail.ParseAddress(identifier); err == nil && strings.Contains(identifier, "@") {
		query = query.Where("email = ?", identifier)
	} else {
		query = query.Where("username = ?", identifier)
	}

	if err := query.First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"status":  "error",
			"message": "Username/Email atau Password salah.",
			"error":   "Username/Email atau Password salah.",
		})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"status":  "error",
			"message": "Username/Email atau Password salah.",
			"error":   "Username/Email atau Password salah.",
		})
		return
	}

	// Catat riwayat aktivitas login (IP Address & User-Agent)
	ac.DB.Create(&models.LoginActivity{
		UserID:    user.ID,
		IPAddress: c.ClientIP(),
		UserAgent: c.GetHeader("User-Agent"),
	})

	// Masa berlaku token: 30 hari jika Remember aktif, default 24 jam
	tokenDuration := 24 * time.Hour
	if input.Remember {
		tokenDuration = 30 * 24 * time.Hour
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":     user.ID,
		"username":    user.Username,
		"role":        user.Role,
		"permissions": user.Permissions,
		"exp":         time.Now().Add(tokenDuration).Unix(),
	})

	tokenString, err := token.SignedString(getJWTSecret())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal meng-generate token.",
			"error":   "Gagal meng-generate token.",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Login berhasil.",
		"token":   tokenString,
		"user":    buildUserPayload(ac.DB, user),
	})
}

// GET /api/auth/me (Cek sesi token aktif + sync role & matrix terbaru)
func (ac *AuthController) Me(c *gin.Context) {
	uidVal, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"status":  "error",
			"message": "Sesi tidak valid.",
			"error":   "Sesi tidak valid.",
		})
		return
	}

	var userID uint
	switch v := uidVal.(type) {
	case float64:
		userID = uint(v)
	case uint:
		userID = v
	case int:
		userID = uint(v)
	}

	var user models.User
	if err := ac.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"status":  "error",
			"message": "Pengguna tidak ditemukan.",
			"error":   "Pengguna tidak ditemukan.",
		})
		return
	}

	refreshQuery := strings.ToLower(strings.TrimSpace(c.Query("refresh")))
	forceRefresh := refreshQuery == "1" || refreshQuery == "true"

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"user":   buildUserPayload(ac.DB, user, forceRefresh),
	})
}

// POST /api/auth/logout
func (ac *AuthController) Logout(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Logout berhasil.",
	})
}