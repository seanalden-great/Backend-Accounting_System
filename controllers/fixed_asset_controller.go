// // controllers/fixed_asset_controller.go
// package controllers

// import (
// 	"fmt"
// 	"net/http"
// 	"time"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"

// 	"accounting-be/models"
// )

// type FixedAssetController struct {
// 	DB *gorm.DB
// }

// type AssetInput struct {
// 	Name           string  `json:"name" binding:"required"`
// 	PurchaseDate   string  `json:"purchase_date" binding:"required"`
// 	PurchasePrice  float64 `json:"purchase_price" binding:"required,min=1"`
// 	UsefulLife     int     `json:"useful_life" binding:"required,min=1"`
// 	PaymentAccount string  `json:"payment_account" binding:"required"` // Kas/Bank (111)
// 	AssetAccount   string  `json:"asset_account" binding:"required"`   // Aset Tetap (121)
// }

// // GET /api/fixed-assets
// func (fac *FixedAssetController) GetAssets(c *gin.Context) {
// 	var assets []models.FixedAsset
// 	if err := fac.DB.Order("purchase_date desc, id desc").Find(&assets).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data aset"})
// 		return
// 	}
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "data": assets})
// }

// // POST /api/fixed-assets (Beli & Daftar Aset)
// func (fac *FixedAssetController) CreateAsset(c *gin.Context) {
// 	var input AssetInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak valid"})
// 		return
// 	}

// 	parsedDate, _ := time.Parse("2006-01-02", input.PurchaseDate)
// 	tx := fac.DB.Begin()

// 	asset := models.FixedAsset{
// 		Name:          input.Name,
// 		PurchaseDate:  parsedDate,
// 		PurchasePrice: input.PurchasePrice,
// 		UsefulLife:    input.UsefulLife,
// 	}

// 	if err := tx.Create(&asset).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan aset"})
// 		return
// 	}

// 	// Jurnal Pembelian Aset Tetap (Debit: Aset Tetap, Kredit: Kas/Bank)
// 	j1 := models.Journal{Date: parsedDate, Description: "Pembelian Aset Tetap: " + input.Name}
// 	tx.Create(&j1)
// 	tx.Create(&models.JournalEntry{JournalID: j1.ID, AccountCode: input.AssetAccount, Debit: input.PurchasePrice, Credit: 0})
// 	tx.Create(&models.JournalEntry{JournalID: j1.ID, AccountCode: input.PaymentAccount, Debit: 0, Credit: input.PurchasePrice})

// 	tx.Commit()
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Aset berhasil didaftarkan dan dibayar!"})
// }

// // PUT /api/fixed-assets/:id/depreciate (Susutkan Aset 1 Bulan)
// func (fac *FixedAssetController) DepreciateAsset(c *gin.Context) {
// 	id := c.Param("id")
// 	tx := fac.DB.Begin()

// 	var asset models.FixedAsset
// 	if err := tx.First(&asset, id).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Aset tidak ditemukan"})
// 		return
// 	}

// 	if asset.Status != "Aktif" {
// 		tx.Rollback()
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Aset sudah lunas disusutkan atau tidak aktif"})
// 		return
// 	}

// 	// Hitung penyusutan per bulan (Garis Lurus)
// 	deprAmount := asset.PurchasePrice / float64(asset.UsefulLife)
	
// 	// Cek apakah bulan ini akan melunasi aset
// 	if asset.AccumDepreciation+deprAmount >= asset.PurchasePrice {
// 		deprAmount = asset.PurchasePrice - asset.AccumDepreciation
// 		asset.Status = "Lunas Disusutkan"
// 	}

// 	asset.AccumDepreciation += deprAmount
// 	if err := tx.Save(&asset).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengupdate nilai penyusutan"})
// 		return
// 	}

// 	// Jurnal Penyusutan (Asumsi: Akun 512 untuk Beban Penyusutan, Akun 122 untuk Akumulasi Penyusutan)
// 	// Catatan: Anda bisa menyesuaikan kode akun ini sesuai Master Data Anda
// 	var deprExpAcc, accumAcc models.Account
// 	tx.Where("code LIKE ?", "51%").First(&deprExpAcc) // Cari Beban
// 	tx.Where("code LIKE ?", "122%").First(&accumAcc)  // Cari Akumulasi
	
// 	if deprExpAcc.Code != "" && accumAcc.Code != "" {
// 		j2 := models.Journal{Date: time.Now(), Description: fmt.Sprintf("Penyusutan 1 Bln: %s", asset.Name)}
// 		tx.Create(&j2)
// 		tx.Create(&models.JournalEntry{JournalID: j2.ID, AccountCode: deprExpAcc.Code, Debit: deprAmount, Credit: 0})
// 		tx.Create(&models.JournalEntry{JournalID: j2.ID, AccountCode: accumAcc.Code, Debit: 0, Credit: deprAmount})
// 	}

// 	tx.Commit()
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Penyusutan 1 bulan berhasil diproses!"})
// }

// // controllers/fixed_asset_controller.go
// package controllers

// import (
// 	"fmt"
// 	"math"
// 	"net/http"
// 	"strconv"
// 	"strings"
// 	"time"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"
// 	"gorm.io/gorm/clause"

// 	"accounting-be/models"
// )

// type FixedAssetController struct {
// 	DB *gorm.DB
// }

// type AssetInput struct {
// 	Name           string  `json:"name" binding:"required,max=100"`
// 	PurchaseDate   string  `json:"purchase_date" binding:"required"`
// 	PurchasePrice  float64 `json:"purchase_price" binding:"required,gte=1"`
// 	UsefulLife     int     `json:"useful_life" binding:"required,gte=1"`
// 	PaymentAccount string  `json:"payment_account" binding:"required"` // Kas/Bank (10x / 11x)
// 	AssetAccount   string  `json:"asset_account" binding:"required"`   // Aktiva Tetap (20x)
// }

// // GET /api/fixed-assets?status=...&search=...&page=1&per_page=15&all=true
// func (fac *FixedAssetController) GetAssets(c *gin.Context) {
// 	status := strings.TrimSpace(c.Query("status"))
// 	search := strings.TrimSpace(c.Query("search"))
// 	fetchAll := c.Query("all") == "true"

// 	query := fac.DB.Model(&models.FixedAsset{})

// 	if status != "" {
// 		query = query.Where("status = ?", status)
// 	}
// 	if search != "" {
// 		query = query.Where("name LIKE ?", "%"+search+"%")
// 	}

// 	var total int64
// 	if err := query.Count(&total).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghitung data aset tetap: " + err.Error()})
// 		return
// 	}

// 	var assets []models.FixedAsset
// 	orderedQuery := query.Order("purchase_date desc, id desc")

// 	if fetchAll {
// 		if err := orderedQuery.Find(&assets).Error; err != nil {
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data aset tetap: " + err.Error()})
// 			return
// 		}
// 		c.JSON(http.StatusOK, gin.H{
// 			"status": "success",
// 			"data":   assets,
// 			"total":  total,
// 		})
// 		return
// 	}

// 	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
// 	if err != nil || page < 1 {
// 		page = 1
// 	}

// 	perPage, err := strconv.Atoi(c.DefaultQuery("per_page", "15"))
// 	if err != nil || perPage < 1 || perPage > 100 {
// 		perPage = 15
// 	}

// 	offset := (page - 1) * perPage
// 	if err := orderedQuery.Limit(perPage).Offset(offset).Find(&assets).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data aset tetap: " + err.Error()})
// 		return
// 	}

// 	lastPage := int(math.Ceil(float64(total) / float64(perPage)))
// 	if lastPage < 1 {
// 		lastPage = 1
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data":   assets,
// 		"pagination": gin.H{
// 			"current_page": page,
// 			"per_page":     perPage,
// 			"total":        total,
// 			"last_page":    lastPage,
// 		},
// 	})
// }

// // POST /api/fixed-assets (Beli & Daftar Aset Tetap Baru)
// func (fac *FixedAssetController) CreateAsset(c *gin.Context) {
// 	var input AssetInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak valid: " + err.Error()})
// 		return
// 	}

// 	parsedDate, err := time.Parse("2006-01-02", input.PurchaseDate)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format tanggal pembelian tidak valid (gunakan YYYY-MM-DD)."})
// 		return
// 	}

// 	// Validasi keberadaan akun Aset (20x) & akun Pembayaran (10x/11x)
// 	var assetAccCount int64
// 	if err := fac.DB.Model(&models.Account{}).Where("code = ?", input.AssetAccount).Count(&assetAccCount).Error; err != nil || assetAccCount == 0 {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "Akun Aset Tetap tidak ditemukan di Chart of Accounts."})
// 		return
// 	}

// 	var payAccCount int64
// 	if err := fac.DB.Model(&models.Account{}).Where("code = ?", input.PaymentAccount).Count(&payAccCount).Error; err != nil || payAccCount == 0 {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "Akun Pembayaran (Kas/Bank) tidak ditemukan di Chart of Accounts."})
// 		return
// 	}

// 	tx := fac.DB.Begin()
// 	if tx.Error != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memulai transaksi database."})
// 		return
// 	}

// 	asset := models.FixedAsset{
// 		Name:              strings.TrimSpace(input.Name),
// 		PurchaseDate:      parsedDate,
// 		PurchasePrice:     input.PurchasePrice,
// 		UsefulLife:        input.UsefulLife,
// 		AccumDepreciation: 0,
// 		Status:            "Aktif",
// 	}

// 	if err := tx.Create(&asset).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan aset: " + err.Error()})
// 		return
// 	}

// 	// Jurnal Pembelian Aset Tetap (Debit: Aset Tetap 20x, Kredit: Kas/Bank 10x/11x)
// 	journalCode := fmt.Sprintf("AST-%s-%d", time.Now().Format("20060102"), asset.ID)
// 	journal := models.Journal{
// 		Date:        parsedDate,
// 		Description: fmt.Sprintf("Pembelian Aset Tetap: %s (%s)", asset.Name, journalCode),
// 		ReferenceNo: journalCode,
// 	}

// 	if err := tx.Create(&journal).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat jurnal pembelian aset: " + err.Error()})
// 		return
// 	}

// 	if err := tx.Create(&models.JournalEntry{
// 		JournalID:   journal.ID,
// 		AccountCode: input.AssetAccount,
// 		Debit:       input.PurchasePrice,
// 		Credit:      0,
// 	}).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat debit aset tetap: " + err.Error()})
// 		return
// 	}

// 	if err := tx.Create(&models.JournalEntry{
// 		JournalID:   journal.ID,
// 		AccountCode: input.PaymentAccount,
// 		Debit:       0,
// 		Credit:      input.PurchasePrice,
// 	}).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat kredit kas/bank: " + err.Error()})
// 		return
// 	}

// 	if err := tx.Commit().Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyelesaikan transaksi: " + err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusCreated, gin.H{
// 		"status":  "success",
// 		"message": "Aset berhasil didaftarkan dan dibayar!",
// 		"data":    asset,
// 	})
// }

// // PUT /api/fixed-assets/:id/depreciate (Susutkan Aset 1 Bulan - Garis Lurus)
// func (fac *FixedAssetController) DepreciateAsset(c *gin.Context) {
// 	id := c.Param("id")
// 	tx := fac.DB.Begin()
// 	if tx.Error != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memulai transaksi database."})
// 		return
// 	}

// 	var asset models.FixedAsset
// 	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&asset, id).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Aset tidak ditemukan."})
// 		return
// 	}

// 	if asset.Status != "Aktif" {
// 		tx.Rollback()
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Aset sudah lunas disusutkan atau tidak aktif."})
// 		return
// 	}

// 	// Hitung penyusutan per bulan (Garis Lurus), dibulatkan 2 desimal
// 	deprAmount := math.Round((asset.PurchasePrice/float64(asset.UsefulLife))*100) / 100

// 	// Cek apakah bulan ini melunasi nilai buku aset (toleransi pembulatan 0.01)
// 	if asset.AccumDepreciation+deprAmount >= asset.PurchasePrice-0.01 {
// 		deprAmount = math.Round((asset.PurchasePrice-asset.AccumDepreciation)*100) / 100
// 		asset.Status = "Lunas Disusutkan"
// 	}

// 	asset.AccumDepreciation = math.Round((asset.AccumDepreciation+deprAmount)*100) / 100
// 	if err := tx.Save(&asset).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengupdate nilai penyusutan aset."})
// 		return
// 	}

// 	// 1. Lacak Akun Aset Tetap (20x) yang digunakan saat pembelian awal (AST-%-{asset.ID})
// 	assetKeyword := ""
// 	var buyJournal models.Journal
// 	buyPattern := fmt.Sprintf("AST-%%-%d", asset.ID)
// 	if err := tx.Where("reference_no LIKE ?", buyPattern).Order("id asc").First(&buyJournal).Error; err == nil {
// 		var buyEntry models.JournalEntry
// 		if err := tx.Where("journal_id = ? AND account_code LIKE ?", buyJournal.ID, "20%").First(&buyEntry).Error; err == nil {
// 			var buyAcc models.Account
// 			if err := tx.Where("code = ?", buyEntry.AccountCode).First(&buyAcc).Error; err == nil {
// 				assetKeyword = strings.TrimSpace(buyAcc.Name)
// 			}
// 		}
// 	}

// 	// 2. Cari Akun Akumulasi Penyusutan (21x, non-header) yang sesuai kata kunci aset
// 	var accumAcc models.Account
// 	if assetKeyword != "" {
// 		tx.Where("code LIKE ? AND is_header = ? AND name LIKE ?", "21%", false, "%"+assetKeyword+"%").First(&accumAcc)
// 	}
// 	if accumAcc.Code == "" {
// 		tx.Where("code LIKE ? AND is_header = ?", "21%", false).First(&accumAcc)
// 	}

// 	// 3. Cari Akun Beban Penyusutan (77x, non-header) yang sesuai kata kunci aset
// 	var deprExpAcc models.Account
// 	if assetKeyword != "" {
// 		tx.Where("code LIKE ? AND is_header = ? AND name LIKE ?", "77%", false, "%"+assetKeyword+"%").First(&deprExpAcc)
// 	}
// 	if deprExpAcc.Code == "" {
// 		tx.Where("code LIKE ? AND is_header = ?", "77%", false).First(&deprExpAcc)
// 	}

// 	if deprExpAcc.Code == "" || accumAcc.Code == "" {
// 		tx.Rollback()
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{
// 			"error": "Konfigurasi Akun Beban Penyusutan (77x) atau Akumulasi (21x) tidak cocok atau belum ada di sistem!",
// 		})
// 		return
// 	}

// 	// 4. Pembuatan Jurnal Penyusutan Bulanan (kode unik dengan tanggal + jam)
// 	now := time.Now()
// 	journalCode := fmt.Sprintf("DPR-%s-%d", now.Format("20060102150405"), asset.ID)
// 	journal := models.Journal{
// 		Date:        now,
// 		Description: fmt.Sprintf("Penyusutan 1 Bln: %s (%s)", asset.Name, journalCode),
// 		ReferenceNo: journalCode,
// 	}

// 	if err := tx.Create(&journal).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat jurnal penyusutan: " + err.Error()})
// 		return
// 	}

// 	if err := tx.Create(&models.JournalEntry{
// 		JournalID:   journal.ID,
// 		AccountCode: deprExpAcc.Code,
// 		Debit:       deprAmount,
// 		Credit:      0,
// 	}).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat debit beban penyusutan: " + err.Error()})
// 		return
// 	}

// 	if err := tx.Create(&models.JournalEntry{
// 		JournalID:   journal.ID,
// 		AccountCode: accumAcc.Code,
// 		Debit:       0,
// 		Credit:      deprAmount,
// 	}).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat kredit akumulasi penyusutan: " + err.Error()})
// 		return
// 	}

// 	if err := tx.Commit().Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyelesaikan transaksi penyusutan: " + err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": fmt.Sprintf("Penyusutan 1 bulan berhasil diproses secara otomatis ke akun %s (%s)!", accumAcc.Name, accumAcc.Code),
// 		"data":    asset,
// 	})
// }

// controllers/fixed_asset_controller.go
// package controllers

// import (
// 	"crypto/md5"
// 	"encoding/hex"
// 	"fmt"
// 	"html"
// 	"math"
// 	"net/http"
// 	"regexp"
// 	"strconv"
// 	"strings"
// 	"sync"
// 	"time"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"
// 	"gorm.io/gorm/clause"

// 	"accounting-be/models"
// )

// type FixedAssetController struct {
// 	DB *gorm.DB

// 	cacheMu    sync.RWMutex
// 	cacheVer   int64
// 	indexCache map[string]*fixedAssetCacheEntry
// }

// const fixedAssetModuleName = "Aset Tetap"

// var ymRegex = regexp.MustCompile(`^\d{4}-\d{2}$`)

// type fixedAssetCacheEntry struct {
// 	data      gin.H
// 	expiresAt time.Time
// }

// type AssetInput struct {
// 	Name           string  `json:"name" binding:"required,max=100"`
// 	PurchaseDate   string  `json:"purchase_date" binding:"required"`
// 	PurchasePrice  float64 `json:"purchase_price" binding:"required,gte=1"`
// 	UsefulLife     int     `json:"useful_life" binding:"required,gte=1"`
// 	PaymentAccount string  `json:"payment_account" binding:"required"`
// 	AssetAccount   string  `json:"asset_account" binding:"required"`
// }

// type DepreciateAllInput struct {
// 	Month string `json:"month"`
// }

// type assetAccountOption struct {
// 	Code string `json:"code"`
// 	Name string `json:"name"`
// }

// func (fac *FixedAssetController) clearRelatedCaches() {
// 	fac.cacheMu.Lock()
// 	fac.cacheVer++
// 	fac.indexCache = make(map[string]*fixedAssetCacheEntry)
// 	fac.cacheMu.Unlock()
// }

// func (fac *FixedAssetController) canAction(c *gin.Context, action string) bool {
// 	role := ""
// 	if r, exists := c.Get("role"); exists {
// 		role = fmt.Sprint(r)
// 	}
// 	if role == "" {
// 		return true
// 	}
// 	rolePerms := getCachedRolePermissions(fac.DB, false)
// 	if len(rolePerms) == 0 {
// 		return true
// 	}
// 	modPerms, ok := rolePerms[role]
// 	if !ok {
// 		return false
// 	}
// 	actions, ok := modPerms[fixedAssetModuleName]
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

// // Kembalikan map[asset_id]true untuk aset yang sudah disusutkan pada bulan YYYY-MM
// func (fac *FixedAssetController) getDepreciatedAssetMapForMonth(db *gorm.DB, yearMonth string) map[uint]bool {
// 	monthDt, err := time.Parse("2006-01", yearMonth)
// 	if err != nil {
// 		return map[uint]bool{}
// 	}
// 	startOfMonth := monthDt.Format("2006-01-02")
// 	nextMonthStart := monthDt.AddDate(0, 1, 0).Format("2006-01-02")

// 	var refs []string
// 	db.Table("journals").
// 		Where("reference_no LIKE ? AND date >= ? AND date < ?", "DPR-%", startOfMonth, nextMonthStart).
// 		Pluck("reference_no", &refs)

// 	res := make(map[uint]bool, len(refs))
// 	for _, ref := range refs {
// 		parts := strings.Split(ref, "-")
// 		if len(parts) > 0 {
// 			if id, err := strconv.ParseUint(parts[len(parts)-1], 10, 64); err == nil && id > 0 {
// 				res[uint(id)] = true
// 			}
// 		}
// 	}
// 	return res
// }

// // Ambil map[asset_id]nama_akun_aset_20x dalam 1 query JOIN untuk semua aset kandidat
// func (fac *FixedAssetController) loadAssetKeywordsMap(db *gorm.DB, assetIDs []uint) map[uint]string {
// 	res := make(map[uint]string)
// 	if len(assetIDs) == 0 {
// 		return res
// 	}

// 	idLookup := make(map[uint]bool, len(assetIDs))
// 	for _, id := range assetIDs {
// 		idLookup[id] = true
// 	}

// 	type kwRow struct {
// 		ReferenceNo string
// 		Name        string
// 	}
// 	var rows []kwRow
// 	// db.Table("journals").
// 	// 	Select("journals.reference_no, accounts.name").
// 	// 	Joins("JOIN journal_entries ON journals.id = journal_entries.journal_id").
// 	// 	Joins("JOIN accounts ON journal_entries.account_code = accounts.code").
// 	// 	Where("journals.reference_no LIKE ? AND journal_entries.account_code LIKE ?", "AST-%", "20%").
// 	// 	Scan(&rows)

// 	db.Table("journals").
// 		Select("journals.reference_no, accounts.name").
// 		Joins("JOIN journal_entries ON journals.id = journal_entries.journal_id").
// 		Joins("JOIN accounts ON journal_entries.account_code = accounts.code").
// 		Where("journals.reference_no LIKE ? AND journal_entries.account_code LIKE ?", "AST-%", "121.1%").
// 		Scan(&rows)

// 	for _, r := range rows {
// 		parts := strings.Split(r.ReferenceNo, "-")
// 		if len(parts) > 0 {
// 			if id, err := strconv.ParseUint(parts[len(parts)-1], 10, 64); err == nil && idLookup[uint(id)] {
// 				res[uint(id)] = r.Name
// 			}
// 		}
// 	}
// 	return res
// }

// func matchDepreciationAccounts(
// 	assetKeyword string,
// 	accumCandidates []assetAccountOption,
// 	expCandidates []assetAccountOption,
// ) (*assetAccountOption, *assetAccountOption) {
// 	kwLower := strings.ToLower(strings.TrimSpace(assetKeyword))

// 	var accumAcc *assetAccountOption
// 	if kwLower != "" {
// 		for i := range accumCandidates {
// 			if strings.Contains(strings.ToLower(accumCandidates[i].Name), kwLower) {
// 				accumAcc = &accumCandidates[i]
// 				break
// 			}
// 		}
// 	}
// 	if accumAcc == nil && len(accumCandidates) > 0 {
// 		accumAcc = &accumCandidates[0]
// 	}

// 	var deprExpAcc *assetAccountOption
// 	if kwLower != "" {
// 		for i := range expCandidates {
// 			if strings.Contains(strings.ToLower(expCandidates[i].Name), kwLower) {
// 				deprExpAcc = &expCandidates[i]
// 				break
// 			}
// 		}
// 	}
// 	if deprExpAcc == nil && len(expCandidates) > 0 {
// 		deprExpAcc = &expCandidates[0]
// 	}

// 	return deprExpAcc, accumAcc
// }

// func formatFixedAsset(ast models.FixedAsset, depreciatedThisMonth bool) gin.H {
// 	bookValue := ast.PurchasePrice - ast.AccumDepreciation
// 	if bookValue < 0 {
// 		bookValue = 0
// 	}
// 	return gin.H{
// 		"id":                     ast.ID,
// 		"name":                   ast.Name,
// 		"purchase_date":          ast.PurchaseDate.Format("2006-01-02"),
// 		"purchase_price":         ast.PurchasePrice,
// 		"useful_life":            ast.UsefulLife,
// 		"accum_depreciation":     ast.AccumDepreciation,
// 		"book_value":             bookValue,
// 		"status":                 ast.Status,
// 		"depreciated_this_month": depreciatedThisMonth,
// 	}
// }

// // GET /api/fixed-assets?status=...&search=...&page=1
// func (fac *FixedAssetController) GetAssets(c *gin.Context) {
// 	status := strings.TrimSpace(c.Query("status"))
// 	search := strings.TrimSpace(c.Query("search"))
// 	refresh := parseBoolQuery(c.Query("refresh"))
// 	currentYm := time.Now().Format("2006-01")

// 	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
// 	if err != nil || page < 1 {
// 		page = 1
// 	}

// 	rawKey := fmt.Sprintf("%s|%d|%s|%s", currentYm, page, status, strings.ToLower(search))
// 	sum := md5.Sum([]byte(rawKey))

// 	fac.cacheMu.RLock()
// 	cacheKey := fmt.Sprintf("api_web_fixed_assets_v%d_index_%s", fac.cacheVer, hex.EncodeToString(sum[:]))
// 	var cached *fixedAssetCacheEntry
// 	if !refresh && fac.indexCache != nil {
// 		if entry, ok := fac.indexCache[cacheKey]; ok && time.Now().Before(entry.expiresAt) {
// 			cached = entry
// 		}
// 	}
// 	fac.cacheMu.RUnlock()

// 	var payload gin.H
// 	if cached != nil {
// 		payload = cached.data
// 	} else {
// 		query := fac.DB.Model(&models.FixedAsset{})
// 		if status != "" {
// 			query = query.Where("status = ?", status)
// 		}
// 		if search != "" {
// 			query = query.Where("name LIKE ?", "%"+search+"%")
// 		}

// 		const perPage = 15
// 		var total int64
// 		if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
// 			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal menghitung data aset tetap: " + err.Error()})
// 			return
// 		}

// 		offset := (page - 1) * perPage
// 		var assets []models.FixedAsset
// 		if err := query.Session(&gorm.Session{}).
// 			Order("purchase_date DESC, id DESC").
// 			Limit(perPage).
// 			Offset(offset).
// 			Find(&assets).Error; err != nil {
// 			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal mengambil data aset tetap: " + err.Error()})
// 			return
// 		}

// 		depMap := fac.getDepreciatedAssetMapForMonth(fac.DB, currentYm)
// 		monthDt, _ := time.Parse("2006-01", currentYm)
// 		nextMonthStart := monthDt.AddDate(0, 1, 0).Format("2006-01-02")

// 		var activeEligibleIDs []uint
// 		fac.DB.Table("fixed_assets").
// 			Where("status = ? AND purchase_date < ?", "Aktif", nextMonthStart).
// 			Pluck("id", &activeEligibleIDs)

// 		pendingCount := 0
// 		for _, id := range activeEligibleIDs {
// 			if !depMap[id] {
// 				pendingCount++
// 			}
// 		}

// 		// var accounts []assetAccountOption
// 		// fac.DB.Table("accounts").
// 		// 	Select("code, name").
// 		// 	Where("is_header = ? AND (code LIKE '10%' OR code LIKE '11%' OR code LIKE '20%')", false).
// 		// 	Order("code ASC").
// 		// 	Scan(&accounts)

// 		// banks := []assetAccountOption{}
// 		// assetAccounts := []assetAccountOption{}
// 		// for _, a := range accounts {
// 		// 	if strings.HasPrefix(a.Code, "10") || strings.HasPrefix(a.Code, "11") {
// 		// 		banks = append(banks, a)
// 		// 	} else if strings.HasPrefix(a.Code, "20") {
// 		// 		assetAccounts = append(assetAccounts, a)
// 		// 	}
// 		// }

// 		var accounts []assetAccountOption
// 		fac.DB.Table("accounts").
// 			Select("code, name").
// 			Where("is_header = ? AND (code LIKE '111%' OR code LIKE '112%' OR code LIKE '121.1%')", false).
// 			Order("code ASC").
// 			Scan(&accounts)

// 		banks := []assetAccountOption{}
// 		assetAccounts := []assetAccountOption{}
// 		for _, a := range accounts {
// 			if strings.HasPrefix(a.Code, "111") || strings.HasPrefix(a.Code, "112") {
// 				banks = append(banks, a)
// 			} else if strings.HasPrefix(a.Code, "121.1") {
// 				assetAccounts = append(assetAccounts, a)
// 			}
// 		}

// 		formattedAssets := make([]gin.H, 0, len(assets))
// 		for _, a := range assets {
// 			formattedAssets = append(formattedAssets, formatFixedAsset(a, depMap[a.ID]))
// 		}

// 		lastPage := int(math.Ceil(float64(total) / float64(perPage)))
// 		if lastPage < 1 {
// 			lastPage = 1
// 		}
// 		var fromVal, toVal *int
// 		if len(assets) > 0 {
// 			f := offset + 1
// 			t := offset + len(assets)
// 			fromVal = &f
// 			toVal = &t
// 		}

// 		payload = gin.H{
// 			"assets":                     formattedAssets,
// 			"current_month":              currentYm,
// 			"pending_depreciation_count": pendingCount,
// 			"pagination": gin.H{
// 				"current_page": page,
// 				"last_page":    lastPage,
// 				"per_page":     perPage,
// 				"total":        total,
// 				"from":         fromVal,
// 				"to":           toVal,
// 			},
// 			"banks":         banks,
// 			"assetAccounts": assetAccounts,
// 		}

// 		fac.cacheMu.Lock()
// 		if fac.indexCache == nil {
// 			fac.indexCache = make(map[string]*fixedAssetCacheEntry)
// 		}
// 		fac.indexCache[cacheKey] = &fixedAssetCacheEntry{
// 			data:      payload,
// 			expiresAt: time.Now().Add(60 * time.Second),
// 		}
// 		fac.cacheMu.Unlock()
// 	}

// 	respData := gin.H{}
// 	for k, v := range payload {
// 		respData[k] = v
// 	}
// 	respData["permissions"] = gin.H{
// 		"can_create": fac.canAction(c, "C"),
// 		"can_update": fac.canAction(c, "U"),
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data":   respData,
// 	})
// }

// // POST /api/fixed-assets
// func (fac *FixedAssetController) CreateAsset(c *gin.Context) {
// 	if !fac.canAction(c, "C") {
// 		c.JSON(http.StatusForbidden, gin.H{
// 			"status":  "error",
// 			"message": "Akses ditolak: Anda tidak memiliki izin menambah aset tetap.",
// 		})
// 		return
// 	}

// 	var input AssetInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Data tidak valid: " + err.Error()})
// 		return
// 	}

// 	parsedDate, err := time.Parse("2006-01-02", input.PurchaseDate)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Format tanggal pembelian tidak valid (gunakan YYYY-MM-DD)."})
// 		return
// 	}

// 	var assetAccCount, payAccCount int64
// 	fac.DB.Model(&models.Account{}).Where("code = ?", input.AssetAccount).Count(&assetAccCount)
// 	if assetAccCount == 0 {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Akun Aset Tetap tidak ditemukan di Chart of Accounts."})
// 		return
// 	}
// 	fac.DB.Model(&models.Account{}).Where("code = ?", input.PaymentAccount).Count(&payAccCount)
// 	if payAccCount == 0 {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Akun Pembayaran (Kas/Bank) tidak ditemukan di Chart of Accounts."})
// 		return
// 	}

// 	var asset models.FixedAsset
// 	err = fac.DB.Transaction(func(tx *gorm.DB) error {
// 		asset = models.FixedAsset{
// 			Name:              strings.TrimSpace(input.Name),
// 			PurchaseDate:      parsedDate,
// 			PurchasePrice:     input.PurchasePrice,
// 			UsefulLife:        input.UsefulLife,
// 			AccumDepreciation: 0,
// 			Status:            "Aktif",
// 		}
// 		if err := tx.Create(&asset).Error; err != nil {
// 			return err
// 		}

// 		journalCode := fmt.Sprintf("AST-%s-%d", time.Now().Format("20060102"), asset.ID)
// 		journal := models.Journal{
// 			Date:        parsedDate,
// 			Description: fmt.Sprintf("Pembelian Aset Tetap: %s (%s)", asset.Name, journalCode),
// 			ReferenceNo: journalCode,
// 		}
// 		if err := tx.Create(&journal).Error; err != nil {
// 			return err
// 		}

// 		entries := []models.JournalEntry{
// 			{JournalID: journal.ID, AccountCode: input.AssetAccount, Debit: input.PurchasePrice, Credit: 0},
// 			{JournalID: journal.ID, AccountCode: input.PaymentAccount, Debit: 0, Credit: input.PurchasePrice},
// 		}
// 		return tx.Create(&entries).Error
// 	})

// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal menyimpan aset: " + err.Error()})
// 		return
// 	}

// 	fac.clearRelatedCaches()

// 	c.JSON(http.StatusCreated, gin.H{
// 		"status":  "success",
// 		"message": "Aset berhasil didaftarkan dan dibayar!",
// 		"data":    formatFixedAsset(asset, false),
// 	})
// }

// // POST /api/fixed-assets/:id/depreciate
// func (fac *FixedAssetController) DepreciateAsset(c *gin.Context) {
// 	if !fac.canAction(c, "U") {
// 		c.JSON(http.StatusForbidden, gin.H{
// 			"status":  "error",
// 			"message": "Akses ditolak: Anda tidak memiliki izin menyusutkan aset.",
// 		})
// 		return
// 	}

// 	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
// 	if err != nil || id == 0 {
// 		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID aset tidak valid."})
// 		return
// 	}

// 	now := time.Now()
// 	currentYm := now.Format("2006-01")
// 	ymCompact := now.Format("200601")

// 	var asset models.FixedAsset
// 	var accumName, accumCode string
// 	statusCode := http.StatusInternalServerError

// 	err = fac.DB.Transaction(func(tx *gorm.DB) error {
// 		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&asset, id).Error; err != nil {
// 			statusCode = http.StatusNotFound
// 			return fmt.Errorf("Aset tidak ditemukan.")
// 		}

// 		if asset.Status != "Aktif" {
// 			statusCode = http.StatusUnprocessableEntity
// 			return fmt.Errorf("Aset sudah lunas disusutkan atau tidak aktif.")
// 		}

// 		// Proteksi Anti-Dobel untuk bulan berjalan
// 		depMap := fac.getDepreciatedAssetMapForMonth(tx, currentYm)
// 		if depMap[asset.ID] {
// 			statusCode = http.StatusUnprocessableEntity
// 			return fmt.Errorf("Aset %q sudah disusutkan pada periode %s (proteksi anti-dobel).", asset.Name, currentYm)
// 		}

// 		usefulLife := asset.UsefulLife
// 		if usefulLife < 1 {
// 			usefulLife = 1
// 		}
// 		deprAmount := asset.PurchasePrice / float64(usefulLife)

// 		if asset.AccumDepreciation+deprAmount >= asset.PurchasePrice {
// 			deprAmount = asset.PurchasePrice - asset.AccumDepreciation
// 			asset.Status = "Lunas Disusutkan"
// 		}

// 		asset.AccumDepreciation += deprAmount
// 		if err := tx.Save(&asset).Error; err != nil {
// 			return err
// 		}

// 		keywordsMap := fac.loadAssetKeywordsMap(tx, []uint{asset.ID})

// 		// var deprAccounts []assetAccountOption
// 		// tx.Table("accounts").
// 		// 	Select("code, name").
// 		// 	Where("is_header = ? AND (code LIKE '21%' OR code LIKE '77%')", false).
// 		// 	Order("code ASC").
// 		// 	Scan(&deprAccounts)

// 		// var accumCandidates, expCandidates []assetAccountOption
// 		// for _, a := range deprAccounts {
// 		// 	if strings.HasPrefix(a.Code, "21") {
// 		// 		accumCandidates = append(accumCandidates, a)
// 		// 	} else if strings.HasPrefix(a.Code, "77") {
// 		// 		expCandidates = append(expCandidates, a)
// 		// 	}
// 		// }

// 		var deprAccounts []assetAccountOption
// 		tx.Table("accounts").
// 			Select("code, name").
// 			Where("is_header = ? AND (code LIKE '121.2%' OR code LIKE '516%')", false).
// 			Order("code ASC").
// 			Scan(&deprAccounts)

// 		var accumCandidates, expCandidates []assetAccountOption
// 		for _, a := range deprAccounts {
// 			if strings.HasPrefix(a.Code, "121.2") {
// 				accumCandidates = append(accumCandidates, a)
// 			} else if strings.HasPrefix(a.Code, "516") {
// 				expCandidates = append(expCandidates, a)
// 			}
// 		}

// 		deprExpAcc, accumAcc := matchDepreciationAccounts(keywordsMap[asset.ID], accumCandidates, expCandidates)
// 		if deprExpAcc == nil || accumAcc == nil {
// 			statusCode = http.StatusUnprocessableEntity
// 			return fmt.Errorf("Konfigurasi Akun Beban Penyusutan (77x) atau Akumulasi (21x) tidak cocok atau belum ada di sistem!")
// 		}

// 		accumName = accumAcc.Name
// 		accumCode = accumAcc.Code

// 		journalCode := fmt.Sprintf("DPR-%s-%d", ymCompact, asset.ID)
// 		journal := models.Journal{
// 			Date:        now,
// 			Description: fmt.Sprintf("Penyusutan 1 Bln (%s): %s (%s)", currentYm, asset.Name, journalCode),
// 			ReferenceNo: journalCode,
// 		}
// 		if err := tx.Create(&journal).Error; err != nil {
// 			return err
// 		}

// 		entries := []models.JournalEntry{
// 			{JournalID: journal.ID, AccountCode: deprExpAcc.Code, Debit: deprAmount, Credit: 0},
// 			{JournalID: journal.ID, AccountCode: accumAcc.Code, Debit: 0, Credit: deprAmount},
// 		}
// 		return tx.Create(&entries).Error
// 	})

// 	if err != nil {
// 		c.JSON(statusCode, gin.H{"status": "error", "message": err.Error()})
// 		return
// 	}

// 	fac.clearRelatedCaches()

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": fmt.Sprintf("Penyusutan 1 bulan (%s) berhasil diproses otomatis ke akun %s (%s)!", currentYm, accumName, accumCode),
// 		"data":    formatFixedAsset(asset, true),
// 	})
// }

// // POST /api/fixed-assets/depreciate-all
// func (fac *FixedAssetController) DepreciateAll(c *gin.Context) {
// 	if !fac.canAction(c, "U") {
// 		c.JSON(http.StatusForbidden, gin.H{
// 			"status":  "error",
// 			"message": "Akses ditolak: Anda tidak memiliki izin menyusutkan aset.",
// 		})
// 		return
// 	}

// 	var input DepreciateAllInput
// 	_ = c.ShouldBindJSON(&input)

// 	now := time.Now()
// 	targetMonth := strings.TrimSpace(input.Month)
// 	if targetMonth == "" {
// 		targetMonth = now.Format("2006-01")
// 	} else if !ymRegex.MatchString(targetMonth) {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Format bulan tidak valid (gunakan YYYY-MM)."})
// 		return
// 	}

// 	monthDt, err := time.Parse("2006-01", targetMonth)
// 	if err != nil {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Format bulan tidak valid (gunakan YYYY-MM)."})
// 		return
// 	}

// 	nextMonthStart := monthDt.AddDate(0, 1, 0).Format("2006-01-02")
// 	ymCompact := monthDt.Format("200601")

// 	journalDate := monthDt.AddDate(0, 1, -1) // akhir bulan target
// 	if targetMonth == now.Format("2006-01") {
// 		journalDate = now
// 	}

// 	processedCount := 0
// 	skippedCount := 0
// 	totalAmount := 0.0
// 	statusCode := http.StatusInternalServerError

// 	err = fac.DB.Transaction(func(tx *gorm.DB) error {
// 		var activeAssets []models.FixedAsset
// 		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
// 			Where("status = ? AND purchase_date < ?", "Aktif", nextMonthStart).
// 			Order("id ASC").
// 			Find(&activeAssets).Error; err != nil {
// 			return err
// 		}

// 		if len(activeAssets) == 0 {
// 			statusCode = http.StatusUnprocessableEntity
// 			return fmt.Errorf("Tidak ada aset aktif yang dapat disusutkan untuk periode %s.", targetMonth)
// 		}

// 		alreadyDepreciatedMap := fac.getDepreciatedAssetMapForMonth(tx, targetMonth)

// 		// var deprAccounts []assetAccountOption
// 		// tx.Table("accounts").
// 		// 	Select("code, name").
// 		// 	Where("is_header = ? AND (code LIKE '21%' OR code LIKE '77%')", false).
// 		// 	Order("code ASC").
// 		// 	Scan(&deprAccounts)

// 		// var accumCandidates, expCandidates []assetAccountOption
// 		// for _, a := range deprAccounts {
// 		// 	if strings.HasPrefix(a.Code, "21") {
// 		// 		accumCandidates = append(accumCandidates, a)
// 		// 	} else if strings.HasPrefix(a.Code, "77") {
// 		// 		expCandidates = append(expCandidates, a)
// 		// 	}
// 		// }

// 		var deprAccounts []assetAccountOption
// 		tx.Table("accounts").
// 			Select("code, name").
// 			Where("is_header = ? AND (code LIKE '121.2%' OR code LIKE '516%')", false).
// 			Order("code ASC").
// 			Scan(&deprAccounts)

// 		var accumCandidates, expCandidates []assetAccountOption
// 		for _, a := range deprAccounts {
// 			if strings.HasPrefix(a.Code, "121.2") {
// 				accumCandidates = append(accumCandidates, a)
// 			} else if strings.HasPrefix(a.Code, "516") {
// 				expCandidates = append(expCandidates, a)
// 			}
// 		}

// 		if len(accumCandidates) == 0 || len(expCandidates) == 0 {
// 			statusCode = http.StatusUnprocessableEntity
// 			return fmt.Errorf("Konfigurasi Akun Beban Penyusutan (77x) atau Akumulasi (21x) belum tersedia di CoA!")
// 		}

// 		candidateIDs := make([]uint, 0, len(activeAssets))
// 		for _, a := range activeAssets {
// 			if !alreadyDepreciatedMap[a.ID] {
// 				candidateIDs = append(candidateIDs, a.ID)
// 			}
// 		}

// 		keywordsMap := fac.loadAssetKeywordsMap(tx, candidateIDs)
// 		entriesToSave := make([]models.JournalEntry, 0, len(candidateIDs)*2)

// 		for i := range activeAssets {
// 			asset := &activeAssets[i]
// 			if alreadyDepreciatedMap[asset.ID] {
// 				skippedCount++
// 				continue
// 			}

// 			usefulLife := asset.UsefulLife
// 			if usefulLife < 1 {
// 				usefulLife = 1
// 			}
// 			deprAmount := asset.PurchasePrice / float64(usefulLife)

// 			if asset.AccumDepreciation+deprAmount >= asset.PurchasePrice {
// 				deprAmount = asset.PurchasePrice - asset.AccumDepreciation
// 				asset.Status = "Lunas Disusutkan"
// 			}

// 			if deprAmount <= 0 {
// 				skippedCount++
// 				continue
// 			}

// 			asset.AccumDepreciation += deprAmount
// 			if err := tx.Save(asset).Error; err != nil {
// 				return err
// 			}

// 			deprExpAcc, accumAcc := matchDepreciationAccounts(keywordsMap[asset.ID], accumCandidates, expCandidates)
// 			journalCode := fmt.Sprintf("DPR-%s-%d", ymCompact, asset.ID)

// 			journal := models.Journal{
// 				Date:        journalDate,
// 				Description: fmt.Sprintf("Penyusutan Bulanan (%s): %s (%s)", targetMonth, asset.Name, journalCode),
// 				ReferenceNo: journalCode,
// 			}
// 			if err := tx.Create(&journal).Error; err != nil {
// 				return err
// 			}

// 			entriesToSave = append(entriesToSave,
// 				models.JournalEntry{JournalID: journal.ID, AccountCode: deprExpAcc.Code, Debit: deprAmount, Credit: 0},
// 				models.JournalEntry{JournalID: journal.ID, AccountCode: accumAcc.Code, Debit: 0, Credit: deprAmount},
// 			)

// 			processedCount++
// 			totalAmount += deprAmount
// 		}

// 		if processedCount == 0 {
// 			statusCode = http.StatusUnprocessableEntity
// 			return fmt.Errorf("Semua aset aktif sudah disusutkan untuk periode %s (proteksi anti-dobel aktif).", targetMonth)
// 		}

// 		return tx.Create(&entriesToSave).Error
// 	})

// 	if err != nil {
// 		c.JSON(statusCode, gin.H{"status": "error", "message": err.Error()})
// 		return
// 	}

// 	fac.clearRelatedCaches()

// 	skipNote := ""
// 	if skippedCount > 0 {
// 		skipNote = fmt.Sprintf(" (%d aset dilewati karena sudah disusutkan bulan ini)", skippedCount)
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": fmt.Sprintf("Penyusutan massal periode %s selesai: %d aset diproses senilai Rp %s%s.", targetMonth, processedCount, formatRupiahID(totalAmount), skipNote),
// 		"data": gin.H{
// 			"month":           targetMonth,
// 			"processed_count": processedCount,
// 			"skipped_count":   skippedCount,
// 			"total_amount":    totalAmount,
// 		},
// 	})
// }

// // GET /api/fixed-assets/export?type=internal|pajak&format=csv|json&status=...&search=...
// func (fac *FixedAssetController) ExportAssets(c *gin.Context) {
// 	reportType := c.DefaultQuery("type", "internal")
// 	format := c.DefaultQuery("format", "json")
// 	status := strings.TrimSpace(c.Query("status"))
// 	search := strings.TrimSpace(c.Query("search"))

// 	query := fac.DB.Model(&models.FixedAsset{}).Order("purchase_date DESC, id DESC")
// 	if status != "" {
// 		query = query.Where("status = ?", status)
// 	}
// 	if search != "" {
// 		query = query.Where("name LIKE ?", "%"+search+"%")
// 	}

// 	var assets []models.FixedAsset
// 	if err := query.Find(&assets).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal mengekspor data aset tetap."})
// 		return
// 	}

// 	reportName := "DAFTAR ASET TETAP & PENYUSUTAN (INTERNAL)"
// 	if reportType == "pajak" {
// 		reportName = "DAFTAR ASET TETAP & PENYUSUTAN (PAJAK)"
// 	}
// 	if status != "" {
// 		reportName += " - " + strings.ToUpper(status)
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
// 		sb.WriteString(`<th style="padding:8px; text-align:center; width:250px;">Nama Aset / Inventaris</th>`)
// 		sb.WriteString(`<th style="padding:8px; text-align:center; width:120px;">Tgl Beli</th>`)
// 		sb.WriteString(`<th style="padding:8px; text-align:center; width:100px;">Umur (Bln)</th>`)
// 		sb.WriteString(`<th style="padding:8px; text-align:center; width:150px;">Harga Beli Awal</th>`)
// 		sb.WriteString(`<th style="padding:8px; text-align:center; width:150px;">Akumulasi Susut</th>`)
// 		sb.WriteString(`<th style="padding:8px; text-align:center; width:150px;">Nilai Buku (Sisa)</th>`)
// 		sb.WriteString(`</tr></thead><tbody>`)

// 		var totalBeli, totalSusut, totalBuku float64
// 		for i, ast := range assets {
// 			bookValue := ast.PurchasePrice - ast.AccumDepreciation
// 			totalBeli += ast.PurchasePrice
// 			totalSusut += ast.AccumDepreciation
// 			totalBuku += bookValue

// 			sb.WriteString("<tr>")
// 			sb.WriteString(fmt.Sprintf(`<td style="padding:8px; text-align:center;">%d</td>`, i+1))
// 			sb.WriteString(`<td style="padding:8px; font-weight:bold;">` + html.EscapeString(ast.Name) + `</td>`)
// 			sb.WriteString(`<td style="padding:8px; text-align:center;">` + ast.PurchaseDate.Format("02/01/2006") + `</td>`)
// 			sb.WriteString(fmt.Sprintf(`<td style="padding:8px; text-align:center;">%d</td>`, ast.UsefulLife))
// 			sb.WriteString(`<td style="padding:8px; text-align:right;">Rp ` + formatRupiahID(ast.PurchasePrice) + `</td>`)
// 			sb.WriteString(`<td style="padding:8px; text-align:right; color: #dc2626;">Rp ` + formatRupiahID(ast.AccumDepreciation) + `</td>`)
// 			sb.WriteString(`<td style="padding:8px; text-align:right; font-weight:bold; color: #047857;">Rp ` + formatRupiahID(bookValue) + `</td>`)
// 			sb.WriteString("</tr>")
// 		}

// 		sb.WriteString(`<tr style="background-color: #f8fafc; font-weight: bold;">`)
// 		sb.WriteString(`<td colspan="4" style="padding:8px; text-align:right;">TOTAL KESELURUHAN</td>`)
// 		sb.WriteString(`<td style="padding:8px; text-align:right;">Rp ` + formatRupiahID(totalBeli) + `</td>`)
// 		sb.WriteString(`<td style="padding:8px; text-align:right; color: #dc2626;">Rp ` + formatRupiahID(totalSusut) + `</td>`)
// 		sb.WriteString(`<td style="padding:8px; text-align:right; color: #047857;">Rp ` + formatRupiahID(totalBuku) + `</td>`)
// 		sb.WriteString(`</tr></tbody></table></body></html>`)

// 		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=AsetTetap_%s.xls", reportType))
// 		c.Header("Pragma", "no-cache")
// 		c.Header("Cache-Control", "must-revalidate, post-check=0, pre-check=0")
// 		c.Header("Expires", "0")
// 		c.Data(http.StatusOK, "application/vnd.ms-excel; charset=utf-8", []byte(sb.String()))
// 		return
// 	}

// 	formatted := make([]gin.H, 0, len(assets))
// 	var sumPurchase, sumAccum, sumBook float64
// 	for _, a := range assets {
// 		f := formatFixedAsset(a, false)
// 		formatted = append(formatted, f)
// 		sumPurchase += a.PurchasePrice
// 		sumAccum += a.AccumDepreciation
// 		sumBook += f["book_value"].(float64)
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data": gin.H{
// 			"reportName": reportName,
// 			"assets":     formatted,
// 			"totals": gin.H{
// 				"purchase_price":     sumPurchase,
// 				"accum_depreciation": sumAccum,
// 				"book_value":         sumBook,
// 			},
// 		},
// 	})
// }

// controllers/fixed_asset_controller.go
package controllers

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"html"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"accounting-be/models"
)

type FixedAssetController struct {
	DB *gorm.DB

	cacheMu    sync.RWMutex
	cacheVer   int64
	indexCache map[string]*fixedAssetCacheEntry
}

const fixedAssetModuleName = "Aset Tetap"

var ymRegex = regexp.MustCompile(`^\d{4}-\d{2}$`)

type fixedAssetCacheEntry struct {
	data      gin.H
	expiresAt time.Time
}

type AssetInput struct {
	Name           string  `json:"name" binding:"required,max=100"`
	PurchaseDate   string  `json:"purchase_date" binding:"required"`
	PurchasePrice  float64 `json:"purchase_price" binding:"required,gte=1"`
	UsefulLife     int     `json:"useful_life" binding:"required,gte=1"`
	PaymentAccount string  `json:"payment_account" binding:"required"`
	AssetAccount   string  `json:"asset_account" binding:"required"`
}

type DepreciateAllInput struct {
	Month string `json:"month"`
}

type assetAccountOption struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

func (fac *FixedAssetController) clearRelatedCaches() {
	fac.cacheMu.Lock()
	fac.cacheVer++
	fac.indexCache = make(map[string]*fixedAssetCacheEntry)
	fac.cacheMu.Unlock()
}

func (fac *FixedAssetController) canAction(c *gin.Context, action string) bool {
	role := ""
	if r, exists := c.Get("role"); exists {
		role = fmt.Sprint(r)
	}
	if role == "" {
		return true
	}
	rolePerms := getCachedRolePermissions(fac.DB, false)
	if len(rolePerms) == 0 {
		return true
	}
	modPerms, ok := rolePerms[role]
	if !ok {
		return false
	}
	actions, ok := modPerms[fixedAssetModuleName]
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

// Kembalikan map[asset_id]true untuk aset yang sudah disusutkan pada bulan YYYY-MM
func (fac *FixedAssetController) getDepreciatedAssetMapForMonth(db *gorm.DB, yearMonth string) map[uint]bool {
	monthDt, err := time.Parse("2006-01", yearMonth)
	if err != nil {
		return map[uint]bool{}
	}
	startOfMonth := monthDt.Format("2006-01-02")
	nextMonthStart := monthDt.AddDate(0, 1, 0).Format("2006-01-02")

	var refs []string
	db.Table("journals").
		Where("reference_no LIKE ? AND date >= ? AND date < ?", "DPR-%", startOfMonth, nextMonthStart).
		Pluck("reference_no", &refs)

	res := make(map[uint]bool, len(refs))
	for _, ref := range refs {
		parts := strings.Split(ref, "-")
		if len(parts) > 0 {
			if id, err := strconv.ParseUint(parts[len(parts)-1], 10, 64); err == nil && id > 0 {
				res[uint(id)] = true
			}
		}
	}
	return res
}

// Ambil map[asset_id]nama_akun_aset_121.1x dalam 1 query JOIN untuk semua aset kandidat
func (fac *FixedAssetController) loadAssetKeywordsMap(db *gorm.DB, assetIDs []uint) map[uint]string {
	res := make(map[uint]string)
	if len(assetIDs) == 0 {
		return res
	}

	idLookup := make(map[uint]bool, len(assetIDs))
	for _, id := range assetIDs {
		idLookup[id] = true
	}

	type kwRow struct {
		ReferenceNo string
		Name        string
	}
	var rows []kwRow
	db.Table("journals").
		Select("journals.reference_no, accounts.name").
		Joins("JOIN journal_entries ON journals.id = journal_entries.journal_id").
		Joins("JOIN accounts ON journal_entries.account_code = accounts.code").
		Where("journals.reference_no LIKE ? AND journal_entries.account_code LIKE ?", "AST-%", "121.1%").
		Scan(&rows)

	for _, r := range rows {
		parts := strings.Split(r.ReferenceNo, "-")
		if len(parts) > 0 {
			if id, err := strconv.ParseUint(parts[len(parts)-1], 10, 64); err == nil && idLookup[uint(id)] {
				res[uint(id)] = r.Name
			}
		}
	}
	return res
}

func matchDepreciationAccounts(
	assetKeyword string,
	accumCandidates []assetAccountOption,
	expCandidates []assetAccountOption,
) (*assetAccountOption, *assetAccountOption) {
	kwLower := strings.ToLower(strings.TrimSpace(assetKeyword))

	var accumAcc *assetAccountOption
	if kwLower != "" {
		for i := range accumCandidates {
			if strings.Contains(strings.ToLower(accumCandidates[i].Name), kwLower) {
				accumAcc = &accumCandidates[i]
				break
			}
		}
	}
	if accumAcc == nil && len(accumCandidates) > 0 {
		accumAcc = &accumCandidates[0]
	}

	var deprExpAcc *assetAccountOption
	if kwLower != "" {
		for i := range expCandidates {
			if strings.Contains(strings.ToLower(expCandidates[i].Name), kwLower) {
				deprExpAcc = &expCandidates[i]
				break
			}
		}
	}
	if deprExpAcc == nil && len(expCandidates) > 0 {
		deprExpAcc = &expCandidates[0]
	}

	return deprExpAcc, accumAcc
}

func formatFixedAsset(ast models.FixedAsset, depreciatedThisMonth bool) gin.H {
	bookValue := ast.PurchasePrice - ast.AccumDepreciation
	if bookValue < 0 {
		bookValue = 0
	}
	return gin.H{
		"id":                     ast.ID,
		"name":                   ast.Name,
		"purchase_date":          ast.PurchaseDate.Format("2006-01-02"),
		"purchase_price":         ast.PurchasePrice,
		"useful_life":            ast.UsefulLife,
		"accum_depreciation":     ast.AccumDepreciation,
		"book_value":             bookValue,
		"status":                 ast.Status,
		"depreciated_this_month": depreciatedThisMonth,
	}
}

// GET /api/fixed-assets?status=...&search=...&page=1
func (fac *FixedAssetController) GetAssets(c *gin.Context) {
	status := strings.TrimSpace(c.Query("status"))
	search := strings.TrimSpace(c.Query("search"))
	refresh := parseBoolQuery(c.Query("refresh"))
	currentYm := time.Now().Format("2006-01")

	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}

	rawKey := fmt.Sprintf("%s|%d|%s|%s", currentYm, page, status, strings.ToLower(search))
	sum := md5.Sum([]byte(rawKey))

	fac.cacheMu.RLock()
	cacheKey := fmt.Sprintf("api_web_fixed_assets_v%d_index_%s", fac.cacheVer, hex.EncodeToString(sum[:]))
	var cached *fixedAssetCacheEntry
	if !refresh && fac.indexCache != nil {
		if entry, ok := fac.indexCache[cacheKey]; ok && time.Now().Before(entry.expiresAt) {
			cached = entry
		}
	}
	fac.cacheMu.RUnlock()

	var payload gin.H
	if cached != nil {
		payload = cached.data
	} else {
		query := fac.DB.Model(&models.FixedAsset{})
		if status != "" {
			query = query.Where("status = ?", status)
		}
		if search != "" {
			query = query.Where("name LIKE ?", "%"+search+"%")
		}

		const perPage = 15
		var total int64
		if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal menghitung data aset tetap: " + err.Error()})
			return
		}

		offset := (page - 1) * perPage
		var assets []models.FixedAsset
		if err := query.Session(&gorm.Session{}).
			Order("purchase_date DESC, id DESC").
			Limit(perPage).
			Offset(offset).
			Find(&assets).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal mengambil data aset tetap: " + err.Error()})
			return
		}

		depMap := fac.getDepreciatedAssetMapForMonth(fac.DB, currentYm)
		monthDt, _ := time.Parse("2006-01", currentYm)
		nextMonthStart := monthDt.AddDate(0, 1, 0).Format("2006-01-02")

		var activeEligibleIDs []uint
		fac.DB.Table("fixed_assets").
			Where("status = ? AND purchase_date < ?", "Aktif", nextMonthStart).
			Pluck("id", &activeEligibleIDs)

		pendingCount := 0
		for _, id := range activeEligibleIDs {
			if !depMap[id] {
				pendingCount++
			}
		}

		var accounts []assetAccountOption
		fac.DB.Table("accounts").
			Select("code, name").
			Where("is_header = ? AND (code LIKE '111%' OR code LIKE '112%' OR code LIKE '121.1%')", false).
			Order("code ASC").
			Scan(&accounts)

		banks := []assetAccountOption{}
		assetAccounts := []assetAccountOption{}
		for _, a := range accounts {
			if strings.HasPrefix(a.Code, "111") || strings.HasPrefix(a.Code, "112") {
				banks = append(banks, a)
			} else if strings.HasPrefix(a.Code, "121.1") {
				assetAccounts = append(assetAccounts, a)
			}
		}

		formattedAssets := make([]gin.H, 0, len(assets))
		for _, a := range assets {
			formattedAssets = append(formattedAssets, formatFixedAsset(a, depMap[a.ID]))
		}

		lastPage := int(math.Ceil(float64(total) / float64(perPage)))
		if lastPage < 1 {
			lastPage = 1
		}
		var fromVal, toVal *int
		if len(assets) > 0 {
			f := offset + 1
			t := offset + len(assets)
			fromVal = &f
			toVal = &t
		}

		payload = gin.H{
			"assets":                     formattedAssets,
			"current_month":              currentYm,
			"pending_depreciation_count": pendingCount,
			"pagination": gin.H{
				"current_page": page,
				"last_page":    lastPage,
				"per_page":     perPage,
				"total":        total,
				"from":         fromVal,
				"to":           toVal,
			},
			"banks":         banks,
			"assetAccounts": assetAccounts,
		}

		fac.cacheMu.Lock()
		if fac.indexCache == nil {
			fac.indexCache = make(map[string]*fixedAssetCacheEntry)
		}
		fac.indexCache[cacheKey] = &fixedAssetCacheEntry{
			data:      payload,
			expiresAt: time.Now().Add(60 * time.Second),
		}
		fac.cacheMu.Unlock()
	}

	respData := gin.H{}
	for k, v := range payload {
		respData[k] = v
	}
	respData["permissions"] = gin.H{
		"can_create": fac.canAction(c, "C"),
		"can_update": fac.canAction(c, "U"),
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   respData,
	})
}

// POST /api/fixed-assets
func (fac *FixedAssetController) CreateAsset(c *gin.Context) {
	if !fac.canAction(c, "C") {
		c.JSON(http.StatusForbidden, gin.H{
			"status":  "error",
			"message": "Akses ditolak: Anda tidak memiliki izin menambah aset tetap.",
		})
		return
	}

	var input AssetInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Data tidak valid: " + err.Error()})
		return
	}

	parsedDate, err := time.Parse("2006-01-02", input.PurchaseDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Format tanggal pembelian tidak valid (gunakan YYYY-MM-DD)."})
		return
	}

	var assetAccCount, payAccCount int64
	fac.DB.Model(&models.Account{}).Where("code = ?", input.AssetAccount).Count(&assetAccCount)
	if assetAccCount == 0 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Akun Aset Tetap tidak ditemukan di Chart of Accounts."})
		return
	}
	fac.DB.Model(&models.Account{}).Where("code = ?", input.PaymentAccount).Count(&payAccCount)
	if payAccCount == 0 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Akun Pembayaran (Kas/Bank) tidak ditemukan di Chart of Accounts."})
		return
	}

	var asset models.FixedAsset
	err = fac.DB.Transaction(func(tx *gorm.DB) error {
		asset = models.FixedAsset{
			Name:              strings.TrimSpace(input.Name),
			PurchaseDate:      parsedDate,
			PurchasePrice:     input.PurchasePrice,
			UsefulLife:        input.UsefulLife,
			AccumDepreciation: 0,
			Status:            "Aktif",
		}
		if err := tx.Create(&asset).Error; err != nil {
			return err
		}

		journalCode := fmt.Sprintf("AST-%s-%d", time.Now().Format("20060102"), asset.ID)
		journal := models.Journal{
			Date:        parsedDate,
			Description: fmt.Sprintf("Pembelian Aset Tetap: %s (%s)", asset.Name, journalCode),
			ReferenceNo: journalCode,
		}
		if err := tx.Create(&journal).Error; err != nil {
			return err
		}

		entries := []models.JournalEntry{
			{JournalID: journal.ID, AccountCode: input.AssetAccount, Debit: input.PurchasePrice, Credit: 0},
			{JournalID: journal.ID, AccountCode: input.PaymentAccount, Debit: 0, Credit: input.PurchasePrice},
		}
		return tx.Create(&entries).Error
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal menyimpan aset: " + err.Error()})
		return
	}

	fac.clearRelatedCaches()

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": "Aset berhasil didaftarkan dan dibayar!",
		"data":    formatFixedAsset(asset, false),
	})
}

// POST /api/fixed-assets/:id/depreciate
func (fac *FixedAssetController) DepreciateAsset(c *gin.Context) {
	if !fac.canAction(c, "U") {
		c.JSON(http.StatusForbidden, gin.H{
			"status":  "error",
			"message": "Akses ditolak: Anda tidak memiliki izin menyusutkan aset.",
		})
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID aset tidak valid."})
		return
	}

	now := time.Now()
	currentYm := now.Format("2006-01")
	ymCompact := now.Format("200601")

	var asset models.FixedAsset
	var accumName, accumCode string
	statusCode := http.StatusInternalServerError

	err = fac.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&asset, id).Error; err != nil {
			statusCode = http.StatusNotFound
			return fmt.Errorf("Aset tidak ditemukan.")
		}

		if asset.Status != "Aktif" {
			statusCode = http.StatusUnprocessableEntity
			return fmt.Errorf("Aset sudah lunas disusutkan atau tidak aktif.")
		}

		// Proteksi Anti-Dobel untuk bulan berjalan
		depMap := fac.getDepreciatedAssetMapForMonth(tx, currentYm)
		if depMap[asset.ID] {
			statusCode = http.StatusUnprocessableEntity
			return fmt.Errorf("Aset %q sudah disusutkan pada periode %s (proteksi anti-dobel).", asset.Name, currentYm)
		}

		usefulLife := asset.UsefulLife
		if usefulLife < 1 {
			usefulLife = 1
		}
		deprAmount := asset.PurchasePrice / float64(usefulLife)

		if asset.AccumDepreciation+deprAmount >= asset.PurchasePrice {
			deprAmount = asset.PurchasePrice - asset.AccumDepreciation
			asset.Status = "Lunas Disusutkan"
		}

		asset.AccumDepreciation += deprAmount
		if err := tx.Save(&asset).Error; err != nil {
			return err
		}

		keywordsMap := fac.loadAssetKeywordsMap(tx, []uint{asset.ID})

		var deprAccounts []assetAccountOption
		tx.Table("accounts").
			Select("code, name").
			Where("is_header = ? AND (code LIKE '121.2%' OR code LIKE '515%' OR code LIKE '534%')", false).
			Order("code ASC").
			Scan(&deprAccounts)

		var accumCandidates, expCandidates []assetAccountOption
		for _, a := range deprAccounts {
			if strings.HasPrefix(a.Code, "121.2") {
				accumCandidates = append(accumCandidates, a)
			} else if strings.HasPrefix(a.Code, "515") || strings.HasPrefix(a.Code, "534") {
				expCandidates = append(expCandidates, a)
			}
		}

		deprExpAcc, accumAcc := matchDepreciationAccounts(keywordsMap[asset.ID], accumCandidates, expCandidates)
		if deprExpAcc == nil || accumAcc == nil {
			statusCode = http.StatusUnprocessableEntity
			return fmt.Errorf("Konfigurasi Akun Beban Penyusutan (515.x / 534.x) atau Akumulasi (121.2x) tidak cocok atau belum ada di sistem!")
		}

		accumName = accumAcc.Name
		accumCode = accumAcc.Code

		journalCode := fmt.Sprintf("DPR-%s-%d", ymCompact, asset.ID)
		journal := models.Journal{
			Date:        now,
			Description: fmt.Sprintf("Penyusutan 1 Bln (%s): %s (%s)", currentYm, asset.Name, journalCode),
			ReferenceNo: journalCode,
		}
		if err := tx.Create(&journal).Error; err != nil {
			return err
		}

		entries := []models.JournalEntry{
			{JournalID: journal.ID, AccountCode: deprExpAcc.Code, Debit: deprAmount, Credit: 0},
			{JournalID: journal.ID, AccountCode: accumAcc.Code, Debit: 0, Credit: deprAmount},
		}
		return tx.Create(&entries).Error
	})

	if err != nil {
		c.JSON(statusCode, gin.H{"status": "error", "message": err.Error()})
		return
	}

	fac.clearRelatedCaches()

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": fmt.Sprintf("Penyusutan 1 bulan (%s) berhasil diproses otomatis ke akun %s (%s)!", currentYm, accumName, accumCode),
		"data":    formatFixedAsset(asset, true),
	})
}

// POST /api/fixed-assets/depreciate-all
func (fac *FixedAssetController) DepreciateAll(c *gin.Context) {
	if !fac.canAction(c, "U") {
		c.JSON(http.StatusForbidden, gin.H{
			"status":  "error",
			"message": "Akses ditolak: Anda tidak memiliki izin menyusutkan aset.",
		})
		return
	}

	var input DepreciateAllInput
	_ = c.ShouldBindJSON(&input)

	now := time.Now()
	targetMonth := strings.TrimSpace(input.Month)
	if targetMonth == "" {
		targetMonth = now.Format("2006-01")
	} else if !ymRegex.MatchString(targetMonth) {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Format bulan tidak valid (gunakan YYYY-MM)."})
		return
	}

	monthDt, err := time.Parse("2006-01", targetMonth)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Format bulan tidak valid (gunakan YYYY-MM)."})
		return
	}

	nextMonthStart := monthDt.AddDate(0, 1, 0).Format("2006-01-02")
	ymCompact := monthDt.Format("200601")

	journalDate := monthDt.AddDate(0, 1, -1) // akhir bulan target
	if targetMonth == now.Format("2006-01") {
		journalDate = now
	}

	processedCount := 0
	skippedCount := 0
	totalAmount := 0.0
	statusCode := http.StatusInternalServerError

	err = fac.DB.Transaction(func(tx *gorm.DB) error {
		var activeAssets []models.FixedAsset
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("status = ? AND purchase_date < ?", "Aktif", nextMonthStart).
			Order("id ASC").
			Find(&activeAssets).Error; err != nil {
			return err
		}

		if len(activeAssets) == 0 {
			statusCode = http.StatusUnprocessableEntity
			return fmt.Errorf("Tidak ada aset aktif yang dapat disusutkan untuk periode %s.", targetMonth)
		}

		alreadyDepreciatedMap := fac.getDepreciatedAssetMapForMonth(tx, targetMonth)

		var deprAccounts []assetAccountOption
		tx.Table("accounts").
			Select("code, name").
			Where("is_header = ? AND (code LIKE '121.2%' OR code LIKE '515%' OR code LIKE '534%')", false).
			Order("code ASC").
			Scan(&deprAccounts)

		var accumCandidates, expCandidates []assetAccountOption
		for _, a := range deprAccounts {
			if strings.HasPrefix(a.Code, "121.2") {
				accumCandidates = append(accumCandidates, a)
			} else if strings.HasPrefix(a.Code, "515") || strings.HasPrefix(a.Code, "534") {
				expCandidates = append(expCandidates, a)
			}
		}

		if len(accumCandidates) == 0 || len(expCandidates) == 0 {
			statusCode = http.StatusUnprocessableEntity
			return fmt.Errorf("Konfigurasi Akun Beban Penyusutan (515.x / 534.x) atau Akumulasi (121.2x) belum tersedia di CoA!")
		}

		candidateIDs := make([]uint, 0, len(activeAssets))
		for _, a := range activeAssets {
			if !alreadyDepreciatedMap[a.ID] {
				candidateIDs = append(candidateIDs, a.ID)
			}
		}

		keywordsMap := fac.loadAssetKeywordsMap(tx, candidateIDs)
		entriesToSave := make([]models.JournalEntry, 0, len(candidateIDs)*2)

		for i := range activeAssets {
			asset := &activeAssets[i]
			if alreadyDepreciatedMap[asset.ID] {
				skippedCount++
				continue
			}

			usefulLife := asset.UsefulLife
			if usefulLife < 1 {
				usefulLife = 1
			}
			deprAmount := asset.PurchasePrice / float64(usefulLife)

			if asset.AccumDepreciation+deprAmount >= asset.PurchasePrice {
				deprAmount = asset.PurchasePrice - asset.AccumDepreciation
				asset.Status = "Lunas Disusutkan"
			}

			if deprAmount <= 0 {
				skippedCount++
				continue
			}

			asset.AccumDepreciation += deprAmount
			if err := tx.Save(asset).Error; err != nil {
				return err
			}

			deprExpAcc, accumAcc := matchDepreciationAccounts(keywordsMap[asset.ID], accumCandidates, expCandidates)
			journalCode := fmt.Sprintf("DPR-%s-%d", ymCompact, asset.ID)

			journal := models.Journal{
				Date:        journalDate,
				Description: fmt.Sprintf("Penyusutan Bulanan (%s): %s (%s)", targetMonth, asset.Name, journalCode),
				ReferenceNo: journalCode,
			}
			if err := tx.Create(&journal).Error; err != nil {
				return err
			}

			entriesToSave = append(entriesToSave,
				models.JournalEntry{JournalID: journal.ID, AccountCode: deprExpAcc.Code, Debit: deprAmount, Credit: 0},
				models.JournalEntry{JournalID: journal.ID, AccountCode: accumAcc.Code, Debit: 0, Credit: deprAmount},
			)

			processedCount++
			totalAmount += deprAmount
		}

		if processedCount == 0 {
			statusCode = http.StatusUnprocessableEntity
			return fmt.Errorf("Semua aset aktif sudah disusutkan untuk periode %s (proteksi anti-dobel aktif).", targetMonth)
		}

		return tx.Create(&entriesToSave).Error
	})

	if err != nil {
		c.JSON(statusCode, gin.H{"status": "error", "message": err.Error()})
		return
	}

	fac.clearRelatedCaches()

	skipNote := ""
	if skippedCount > 0 {
		skipNote = fmt.Sprintf(" (%d aset dilewati karena sudah disusutkan bulan ini)", skippedCount)
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": fmt.Sprintf("Penyusutan massal periode %s selesai: %d aset diproses senilai Rp %s%s.", targetMonth, processedCount, formatRupiahID(totalAmount), skipNote),
		"data": gin.H{
			"month":           targetMonth,
			"processed_count": processedCount,
			"skipped_count":   skippedCount,
			"total_amount":    totalAmount,
		},
	})
}

// GET /api/fixed-assets/export?type=internal|pajak&format=csv|json&status=...&search=...
func (fac *FixedAssetController) ExportAssets(c *gin.Context) {
	reportType := c.DefaultQuery("type", "internal")
	format := c.DefaultQuery("format", "json")
	status := strings.TrimSpace(c.Query("status"))
	search := strings.TrimSpace(c.Query("search"))

	query := fac.DB.Model(&models.FixedAsset{}).Order("purchase_date DESC, id DESC")
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if search != "" {
		query = query.Where("name LIKE ?", "%"+search+"%")
	}

	var assets []models.FixedAsset
	if err := query.Find(&assets).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal mengekspor data aset tetap."})
		return
	}

	reportName := "DAFTAR ASET TETAP & PENYUSUTAN (INTERNAL)"
	if reportType == "pajak" {
		reportName = "DAFTAR ASET TETAP & PENYUSUTAN (PAJAK)"
	}
	if status != "" {
		reportName += " - " + strings.ToUpper(status)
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
		sb.WriteString(`<th style="padding:8px; text-align:center; width:250px;">Nama Aset / Inventaris</th>`)
		sb.WriteString(`<th style="padding:8px; text-align:center; width:120px;">Tgl Beli</th>`)
		sb.WriteString(`<th style="padding:8px; text-align:center; width:100px;">Umur (Bln)</th>`)
		sb.WriteString(`<th style="padding:8px; text-align:center; width:150px;">Harga Beli Awal</th>`)
		sb.WriteString(`<th style="padding:8px; text-align:center; width:150px;">Akumulasi Susut</th>`)
		sb.WriteString(`<th style="padding:8px; text-align:center; width:150px;">Nilai Buku (Sisa)</th>`)
		sb.WriteString(`</tr></thead><tbody>`)

		var totalBeli, totalSusut, totalBuku float64
		for i, ast := range assets {
			bookValue := ast.PurchasePrice - ast.AccumDepreciation
			totalBeli += ast.PurchasePrice
			totalSusut += ast.AccumDepreciation
			totalBuku += bookValue

			sb.WriteString("<tr>")
			sb.WriteString(fmt.Sprintf(`<td style="padding:8px; text-align:center;">%d</td>`, i+1))
			sb.WriteString(`<td style="padding:8px; font-weight:bold;">` + html.EscapeString(ast.Name) + `</td>`)
			sb.WriteString(`<td style="padding:8px; text-align:center;">` + ast.PurchaseDate.Format("02/01/2006") + `</td>`)
			sb.WriteString(fmt.Sprintf(`<td style="padding:8px; text-align:center;">%d</td>`, ast.UsefulLife))
			sb.WriteString(`<td style="padding:8px; text-align:right;">Rp ` + formatRupiahID(ast.PurchasePrice) + `</td>`)
			sb.WriteString(`<td style="padding:8px; text-align:right; color: #dc2626;">Rp ` + formatRupiahID(ast.AccumDepreciation) + `</td>`)
			sb.WriteString(`<td style="padding:8px; text-align:right; font-weight:bold; color: #047857;">Rp ` + formatRupiahID(bookValue) + `</td>`)
			sb.WriteString("</tr>")
		}

		sb.WriteString(`<tr style="background-color: #f8fafc; font-weight: bold;">`)
		sb.WriteString(`<td colspan="4" style="padding:8px; text-align:right;">TOTAL KESELURUHAN</td>`)
		sb.WriteString(`<td style="padding:8px; text-align:right;">Rp ` + formatRupiahID(totalBeli) + `</td>`)
		sb.WriteString(`<td style="padding:8px; text-align:right; color: #dc2626;">Rp ` + formatRupiahID(totalSusut) + `</td>`)
		sb.WriteString(`<td style="padding:8px; text-align:right; color: #047857;">Rp ` + formatRupiahID(totalBuku) + `</td>`)
		sb.WriteString(`</tr></tbody></table></body></html>`)

		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=AsetTetap_%s.xls", reportType))
		c.Header("Pragma", "no-cache")
		c.Header("Cache-Control", "must-revalidate, post-check=0, pre-check=0")
		c.Header("Expires", "0")
		c.Data(http.StatusOK, "application/vnd.ms-excel; charset=utf-8", []byte(sb.String()))
		return
	}

	formatted := make([]gin.H, 0, len(assets))
	var sumPurchase, sumAccum, sumBook float64
	for _, a := range assets {
		f := formatFixedAsset(a, false)
		formatted = append(formatted, f)
		sumPurchase += a.PurchasePrice
		sumAccum += a.AccumDepreciation
		sumBook += f["book_value"].(float64)
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"reportName": reportName,
			"assets":     formatted,
			"totals": gin.H{
				"purchase_price":     sumPurchase,
				"accum_depreciation": sumAccum,
				"book_value":         sumBook,
			},
		},
	})
}