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

// controllers/fixed_asset_controller.go
package controllers

import (
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"accounting-be/models"
)

type FixedAssetController struct {
	DB *gorm.DB
}

type AssetInput struct {
	Name           string  `json:"name" binding:"required,max=100"`
	PurchaseDate   string  `json:"purchase_date" binding:"required"`
	PurchasePrice  float64 `json:"purchase_price" binding:"required,gte=1"`
	UsefulLife     int     `json:"useful_life" binding:"required,gte=1"`
	PaymentAccount string  `json:"payment_account" binding:"required"` // Kas/Bank (10x / 11x)
	AssetAccount   string  `json:"asset_account" binding:"required"`   // Aktiva Tetap (20x)
}

// GET /api/fixed-assets?status=...&search=...&page=1&per_page=15&all=true
func (fac *FixedAssetController) GetAssets(c *gin.Context) {
	status := strings.TrimSpace(c.Query("status"))
	search := strings.TrimSpace(c.Query("search"))
	fetchAll := c.Query("all") == "true"

	query := fac.DB.Model(&models.FixedAsset{})

	if status != "" {
		query = query.Where("status = ?", status)
	}
	if search != "" {
		query = query.Where("name LIKE ?", "%"+search+"%")
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghitung data aset tetap: " + err.Error()})
		return
	}

	var assets []models.FixedAsset
	orderedQuery := query.Order("purchase_date desc, id desc")

	if fetchAll {
		if err := orderedQuery.Find(&assets).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data aset tetap: " + err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"status": "success",
			"data":   assets,
			"total":  total,
		})
		return
	}

	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}

	perPage, err := strconv.Atoi(c.DefaultQuery("per_page", "15"))
	if err != nil || perPage < 1 || perPage > 100 {
		perPage = 15
	}

	offset := (page - 1) * perPage
	if err := orderedQuery.Limit(perPage).Offset(offset).Find(&assets).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data aset tetap: " + err.Error()})
		return
	}

	lastPage := int(math.Ceil(float64(total) / float64(perPage)))
	if lastPage < 1 {
		lastPage = 1
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   assets,
		"pagination": gin.H{
			"current_page": page,
			"per_page":     perPage,
			"total":        total,
			"last_page":    lastPage,
		},
	})
}

// POST /api/fixed-assets (Beli & Daftar Aset Tetap Baru)
func (fac *FixedAssetController) CreateAsset(c *gin.Context) {
	var input AssetInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak valid: " + err.Error()})
		return
	}

	parsedDate, err := time.Parse("2006-01-02", input.PurchaseDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format tanggal pembelian tidak valid (gunakan YYYY-MM-DD)."})
		return
	}

	// Validasi keberadaan akun Aset (20x) & akun Pembayaran (10x/11x)
	var assetAccCount int64
	if err := fac.DB.Model(&models.Account{}).Where("code = ?", input.AssetAccount).Count(&assetAccCount).Error; err != nil || assetAccCount == 0 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "Akun Aset Tetap tidak ditemukan di Chart of Accounts."})
		return
	}

	var payAccCount int64
	if err := fac.DB.Model(&models.Account{}).Where("code = ?", input.PaymentAccount).Count(&payAccCount).Error; err != nil || payAccCount == 0 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "Akun Pembayaran (Kas/Bank) tidak ditemukan di Chart of Accounts."})
		return
	}

	tx := fac.DB.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memulai transaksi database."})
		return
	}

	asset := models.FixedAsset{
		Name:              strings.TrimSpace(input.Name),
		PurchaseDate:      parsedDate,
		PurchasePrice:     input.PurchasePrice,
		UsefulLife:        input.UsefulLife,
		AccumDepreciation: 0,
		Status:            "Aktif",
	}

	if err := tx.Create(&asset).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan aset: " + err.Error()})
		return
	}

	// Jurnal Pembelian Aset Tetap (Debit: Aset Tetap 20x, Kredit: Kas/Bank 10x/11x)
	journalCode := fmt.Sprintf("AST-%s-%d", time.Now().Format("20060102"), asset.ID)
	journal := models.Journal{
		Date:        parsedDate,
		Description: fmt.Sprintf("Pembelian Aset Tetap: %s (%s)", asset.Name, journalCode),
		ReferenceNo: journalCode,
	}

	if err := tx.Create(&journal).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat jurnal pembelian aset: " + err.Error()})
		return
	}

	if err := tx.Create(&models.JournalEntry{
		JournalID:   journal.ID,
		AccountCode: input.AssetAccount,
		Debit:       input.PurchasePrice,
		Credit:      0,
	}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat debit aset tetap: " + err.Error()})
		return
	}

	if err := tx.Create(&models.JournalEntry{
		JournalID:   journal.ID,
		AccountCode: input.PaymentAccount,
		Debit:       0,
		Credit:      input.PurchasePrice,
	}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat kredit kas/bank: " + err.Error()})
		return
	}

	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyelesaikan transaksi: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": "Aset berhasil didaftarkan dan dibayar!",
		"data":    asset,
	})
}

// PUT /api/fixed-assets/:id/depreciate (Susutkan Aset 1 Bulan - Garis Lurus)
func (fac *FixedAssetController) DepreciateAsset(c *gin.Context) {
	id := c.Param("id")
	tx := fac.DB.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memulai transaksi database."})
		return
	}

	var asset models.FixedAsset
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&asset, id).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusNotFound, gin.H{"error": "Aset tidak ditemukan."})
		return
	}

	if asset.Status != "Aktif" {
		tx.Rollback()
		c.JSON(http.StatusBadRequest, gin.H{"error": "Aset sudah lunas disusutkan atau tidak aktif."})
		return
	}

	// Hitung penyusutan per bulan (Garis Lurus), dibulatkan 2 desimal
	deprAmount := math.Round((asset.PurchasePrice/float64(asset.UsefulLife))*100) / 100

	// Cek apakah bulan ini melunasi nilai buku aset (toleransi pembulatan 0.01)
	if asset.AccumDepreciation+deprAmount >= asset.PurchasePrice-0.01 {
		deprAmount = math.Round((asset.PurchasePrice-asset.AccumDepreciation)*100) / 100
		asset.Status = "Lunas Disusutkan"
	}

	asset.AccumDepreciation = math.Round((asset.AccumDepreciation+deprAmount)*100) / 100
	if err := tx.Save(&asset).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengupdate nilai penyusutan aset."})
		return
	}

	// 1. Lacak Akun Aset Tetap (20x) yang digunakan saat pembelian awal (AST-%-{asset.ID})
	assetKeyword := ""
	var buyJournal models.Journal
	buyPattern := fmt.Sprintf("AST-%%-%d", asset.ID)
	if err := tx.Where("reference_no LIKE ?", buyPattern).Order("id asc").First(&buyJournal).Error; err == nil {
		var buyEntry models.JournalEntry
		if err := tx.Where("journal_id = ? AND account_code LIKE ?", buyJournal.ID, "20%").First(&buyEntry).Error; err == nil {
			var buyAcc models.Account
			if err := tx.Where("code = ?", buyEntry.AccountCode).First(&buyAcc).Error; err == nil {
				assetKeyword = strings.TrimSpace(buyAcc.Name)
			}
		}
	}

	// 2. Cari Akun Akumulasi Penyusutan (21x, non-header) yang sesuai kata kunci aset
	var accumAcc models.Account
	if assetKeyword != "" {
		tx.Where("code LIKE ? AND is_header = ? AND name LIKE ?", "21%", false, "%"+assetKeyword+"%").First(&accumAcc)
	}
	if accumAcc.Code == "" {
		tx.Where("code LIKE ? AND is_header = ?", "21%", false).First(&accumAcc)
	}

	// 3. Cari Akun Beban Penyusutan (77x, non-header) yang sesuai kata kunci aset
	var deprExpAcc models.Account
	if assetKeyword != "" {
		tx.Where("code LIKE ? AND is_header = ? AND name LIKE ?", "77%", false, "%"+assetKeyword+"%").First(&deprExpAcc)
	}
	if deprExpAcc.Code == "" {
		tx.Where("code LIKE ? AND is_header = ?", "77%", false).First(&deprExpAcc)
	}

	if deprExpAcc.Code == "" || accumAcc.Code == "" {
		tx.Rollback()
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"error": "Konfigurasi Akun Beban Penyusutan (77x) atau Akumulasi (21x) tidak cocok atau belum ada di sistem!",
		})
		return
	}

	// 4. Pembuatan Jurnal Penyusutan Bulanan (kode unik dengan tanggal + jam)
	now := time.Now()
	journalCode := fmt.Sprintf("DPR-%s-%d", now.Format("20060102150405"), asset.ID)
	journal := models.Journal{
		Date:        now,
		Description: fmt.Sprintf("Penyusutan 1 Bln: %s (%s)", asset.Name, journalCode),
		ReferenceNo: journalCode,
	}

	if err := tx.Create(&journal).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat jurnal penyusutan: " + err.Error()})
		return
	}

	if err := tx.Create(&models.JournalEntry{
		JournalID:   journal.ID,
		AccountCode: deprExpAcc.Code,
		Debit:       deprAmount,
		Credit:      0,
	}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat debit beban penyusutan: " + err.Error()})
		return
	}

	if err := tx.Create(&models.JournalEntry{
		JournalID:   journal.ID,
		AccountCode: accumAcc.Code,
		Debit:       0,
		Credit:      deprAmount,
	}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat kredit akumulasi penyusutan: " + err.Error()})
		return
	}

	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyelesaikan transaksi penyusutan: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": fmt.Sprintf("Penyusutan 1 bulan berhasil diproses secara otomatis ke akun %s (%s)!", accumAcc.Name, accumAcc.Code),
		"data":    asset,
	})
}