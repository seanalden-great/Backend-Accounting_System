// // controllers/inventory_controller.go
// package controllers

// import (
// 	"net/http"
// 	"time"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"

// 	"accounting-be/models"
// )

// type InventoryController struct {
// 	DB *gorm.DB
// }

// type AdjustmentInput struct {
// 	Date       string `json:"date" binding:"required"`
// 	ProductSKU string `json:"product_sku" binding:"required"`
// 	Type       string `json:"type" binding:"required"`
// 	Quantity   int    `json:"quantity" binding:"required,min=1"`
// 	Reason     string `json:"reason" binding:"required"`
// }

// // GET /api/inventory/adjustments
// func (ic *InventoryController) GetAdjustments(c *gin.Context) {
// 	var adjustments []models.StockAdjustment
// 	if err := ic.DB.Preload("Product").Order("date desc, id desc").Find(&adjustments).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data penyesuaian stok"})
// 		return
// 	}
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "data": adjustments})
// }

// // POST /api/inventory/adjust
// func (ic *InventoryController) AdjustStock(c *gin.Context) {
// 	var input AdjustmentInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak valid: " + err.Error()})
// 		return
// 	}

// 	parsedDate, _ := time.Parse("2006-01-02", input.Date)
// 	tx := ic.DB.Begin()

// 	var product models.Product
// 	if err := tx.Where("sku = ?", input.ProductSKU).First(&product).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Produk tidak ditemukan"})
// 		return
// 	}

// 	// Validasi pengurangan stok
// 	if input.Type == "Pengurangan" && product.Stock < input.Quantity {
// 		tx.Rollback()
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Stok tidak mencukupi untuk dikurangi"})
// 		return
// 	}

// 	// Nilai penyesuaian dihitung berdasarkan HPP saat ini
// 	totalValue := float64(input.Quantity) * product.HPP

// 	adj := models.StockAdjustment{
// 		Date:       parsedDate,
// 		ProductSKU: input.ProductSKU,
// 		Type:       input.Type,
// 		Quantity:   input.Quantity,
// 		Reason:     input.Reason,
// 		TotalValue: totalValue,
// 	}

// 	if err := tx.Create(&adj).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat penyesuaian"})
// 		return
// 	}

// 	// Update Stok di Master Produk
// 	if input.Type == "Penambahan" {
// 		product.Stock += input.Quantity
// 	} else {
// 		product.Stock -= input.Quantity
// 	}

// 	if err := tx.Save(&product).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengupdate stok master"})
// 		return
// 	}

// 	// Catat Jurnal Akuntansi (Persediaan vs HPP/Beban Penyusutan)
// 	var invAcc, cogsAcc models.Account
// 	tx.Where("code LIKE ?", "113%").First(&invAcc)  // Persediaan
// 	tx.Where("code LIKE ?", "511%").First(&cogsAcc) // HPP / Selisih Persediaan

// 	if invAcc.Code != "" && cogsAcc.Code != "" && totalValue > 0 {
// 		jCode := "ADJ-" + input.ProductSKU + "-" + time.Now().Format("150405")
// 		j1 := models.Journal{Date: parsedDate, Description: "Penyesuaian Stok: " + input.Reason + " (" + jCode + ")"}
// 		tx.Create(&j1)

// 		if input.Type == "Penambahan" {
// 			tx.Create(&models.JournalEntry{JournalID: j1.ID, AccountCode: invAcc.Code, Debit: totalValue, Credit: 0})
// 			tx.Create(&models.JournalEntry{JournalID: j1.ID, AccountCode: cogsAcc.Code, Debit: 0, Credit: totalValue})
// 		} else {
// 			tx.Create(&models.JournalEntry{JournalID: j1.ID, AccountCode: cogsAcc.Code, Debit: totalValue, Credit: 0})
// 			tx.Create(&models.JournalEntry{JournalID: j1.ID, AccountCode: invAcc.Code, Debit: 0, Credit: totalValue})
// 		}
// 	}

// 	tx.Commit()
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Stok berhasil disesuaikan!"})
// }

// // controllers/inventory_controller.go
// package controllers

// import (
// 	"errors"
// 	"fmt"
// 	"net/http"
// 	"strings"
// 	"time"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"
// 	"gorm.io/gorm/clause"

// 	"accounting-be/models"
// )

// type InventoryController struct {
// 	DB *gorm.DB
// }

// type AdjustmentInput struct {
// 	Date        string `json:"date" binding:"required"`
// 	WarehouseID uint   `json:"warehouse_id" binding:"required,gte=1"`
// 	ProductSKU  string `json:"product_sku" binding:"required"`
// 	Type        string `json:"type" binding:"required,oneof=Penambahan Pengurangan"`
// 	Quantity    int    `json:"quantity" binding:"required,gte=1"`
// 	Reason      string `json:"reason" binding:"required,max=255"`
// }

// type TransferStockInput struct {
// 	Date            string `json:"date" binding:"required"`
// 	FromWarehouseID uint   `json:"from_warehouse_id" binding:"required,gte=1"`
// 	ToWarehouseID   uint   `json:"to_warehouse_id" binding:"required,gte=1"`
// 	ProductSKU      string `json:"product_sku" binding:"required"`
// 	Quantity        int    `json:"quantity" binding:"required,gte=1"`
// 	Notes           string `json:"notes" binding:"max=255"`
// }

// // Cari akun Persediaan (13% fallback 16%) dan HPP (60% fallback 5%), keduanya bukan header
// func (ic *InventoryController) findInventoryAccounts(tx *gorm.DB) (models.Account, models.Account) {
// 	var invAcc, cogsAcc models.Account

// 	if err := tx.Where("code LIKE ? AND is_header = ?", "13%", false).First(&invAcc).Error; err != nil {
// 		tx.Where("code LIKE ? AND is_header = ?", "16%", false).First(&invAcc)
// 	}

// 	if err := tx.Where("code LIKE ? AND is_header = ?", "60%", false).First(&cogsAcc).Error; err != nil {
// 		tx.Where("code LIKE ? AND is_header = ?", "5%", false).First(&cogsAcc)
// 	}

// 	return invAcc, cogsAcc
// }

// func (ic *InventoryController) createAdjustmentJournal(
// 	tx *gorm.DB,
// 	parsedDate time.Time,
// 	warehouseID uint,
// 	sku string,
// 	adjType string,
// 	reason string,
// 	totalValue float64,
// ) error {
// 	if totalValue <= 0 {
// 		return nil
// 	}

// 	invAcc, cogsAcc := ic.findInventoryAccounts(tx)
// 	if invAcc.Code == "" || cogsAcc.Code == "" {
// 		return nil
// 	}

// 	jCode := fmt.Sprintf("ADJ-%s-%s", sku, time.Now().Format("150405"))
// 	journal := models.Journal{
// 		Date:        parsedDate,
// 		Description: fmt.Sprintf("Penyesuaian Stok Gudang ID:%d - %s (%s)", warehouseID, reason, jCode),
// 		ReferenceNo: jCode,
// 	}

// 	if err := tx.Create(&journal).Error; err != nil {
// 		return err
// 	}

// 	if adjType == "Penambahan" {
// 		if err := tx.Create(&models.JournalEntry{
// 			JournalID:   journal.ID,
// 			AccountCode: invAcc.Code,
// 			Debit:       totalValue,
// 			Credit:      0,
// 		}).Error; err != nil {
// 			return err
// 		}
// 		if err := tx.Create(&models.JournalEntry{
// 			JournalID:   journal.ID,
// 			AccountCode: cogsAcc.Code,
// 			Debit:       0,
// 			Credit:      totalValue,
// 		}).Error; err != nil {
// 			return err
// 		}
// 	} else {
// 		if err := tx.Create(&models.JournalEntry{
// 			JournalID:   journal.ID,
// 			AccountCode: cogsAcc.Code,
// 			Debit:       totalValue,
// 			Credit:      0,
// 		}).Error; err != nil {
// 			return err
// 		}
// 		if err := tx.Create(&models.JournalEntry{
// 			JournalID:   journal.ID,
// 			AccountCode: invAcc.Code,
// 			Debit:       0,
// 			Credit:      totalValue,
// 		}).Error; err != nil {
// 			return err
// 		}
// 	}

// 	return nil
// }

// func (ic *InventoryController) deleteRelatedAdjustmentJournal(tx *gorm.DB, warehouseID uint, reason string) error {
// 	pattern := fmt.Sprintf("Penyesuaian Stok Gudang ID:%d - %s%%", warehouseID, reason)
// 	var oldJournal models.Journal
// 	err := tx.Where("description LIKE ?", pattern).Order("id desc").First(&oldJournal).Error
// 	if errors.Is(err, gorm.ErrRecordNotFound) {
// 		return nil
// 	}
// 	if err != nil {
// 		return err
// 	}

// 	if err := tx.Where("journal_id = ?", oldJournal.ID).Delete(&models.JournalEntry{}).Error; err != nil {
// 		return err
// 	}
// 	return tx.Delete(&oldJournal).Error
// }

// func (ic *InventoryController) firstOrCreateStock(tx *gorm.DB, warehouseID uint, sku string) (models.ProductStock, error) {
// 	var stock models.ProductStock
// 	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
// 		Where("warehouse_id = ? AND product_sku = ?", warehouseID, sku).
// 		First(&stock).Error

// 	if errors.Is(err, gorm.ErrRecordNotFound) {
// 		stock = models.ProductStock{
// 			WarehouseID: warehouseID,
// 			ProductSKU:  sku,
// 			Quantity:    0,
// 		}
// 		if createErr := tx.Create(&stock).Error; createErr != nil {
// 			return stock, createErr
// 		}
// 		return stock, nil
// 	}

// 	return stock, err
// }

// // GET /api/inventory/adjustments
// func (ic *InventoryController) GetAdjustments(c *gin.Context) {
// 	var adjustments []models.StockAdjustment
// 	if err := ic.DB.Preload("Product").Preload("Warehouse").
// 		Order("date desc, id desc").
// 		Find(&adjustments).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data penyesuaian stok: " + err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data":   adjustments,
// 	})
// }

// // POST /api/inventory/adjust
// func (ic *InventoryController) AdjustStock(c *gin.Context) {
// 	var input AdjustmentInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak valid: " + err.Error()})
// 		return
// 	}

// 	parsedDate, err := time.Parse("2006-01-02", input.Date)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format tanggal tidak valid (gunakan YYYY-MM-DD)."})
// 		return
// 	}

// 	reason := strings.TrimSpace(input.Reason)
// 	tx := ic.DB.Begin()
// 	if tx.Error != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memulai transaksi database."})
// 		return
// 	}

// 	var warehouse models.Warehouse
// 	if err := tx.First(&warehouse, input.WarehouseID).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Gudang tidak ditemukan."})
// 		return
// 	}

// 	var product models.Product
// 	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
// 		Where("sku = ?", input.ProductSKU).
// 		First(&product).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Produk tidak ditemukan."})
// 		return
// 	}

// 	stockRecord, err := ic.firstOrCreateStock(tx, input.WarehouseID, input.ProductSKU)
// 	if err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengakses stok gudang: " + err.Error()})
// 		return
// 	}

// 	// Validasi pengurangan stok di gudang terpilih
// 	if input.Type == "Pengurangan" && stockRecord.Quantity < input.Quantity {
// 		tx.Rollback()
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Stok di gudang tersebut tidak mencukupi untuk dikurangi."})
// 		return
// 	}

// 	totalValue := float64(input.Quantity) * product.HPP

// 	// 1. Simpan Riwayat Penyesuaian
// 	adj := models.StockAdjustment{
// 		Date:        parsedDate,
// 		WarehouseID: input.WarehouseID,
// 		ProductSKU:  input.ProductSKU,
// 		Type:        input.Type,
// 		Quantity:    input.Quantity,
// 		Reason:      reason,
// 		TotalValue:  totalValue,
// 	}
// 	if err := tx.Create(&adj).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat penyesuaian stok: " + err.Error()})
// 		return
// 	}

// 	// 2. Update Stok Fisik di Tabel product_stocks
// 	if input.Type == "Penambahan" {
// 		stockRecord.Quantity += input.Quantity
// 	} else {
// 		stockRecord.Quantity -= input.Quantity
// 	}
// 	if err := tx.Save(&stockRecord).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengupdate stok gudang: " + err.Error()})
// 		return
// 	}

// 	// 3. Catat Jurnal Akuntansi (jika totalValue > 0)
// 	if err := ic.createAdjustmentJournal(tx, parsedDate, input.WarehouseID, product.SKU, input.Type, reason, totalValue); err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat jurnal penyesuaian: " + err.Error()})
// 		return
// 	}

// 	if err := tx.Commit().Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyelesaikan transaksi: " + err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusCreated, gin.H{
// 		"status":  "success",
// 		"message": "Stok berhasil disesuaikan dan jurnal telah dicatat.",
// 		"data":    adj,
// 	})
// }

// // PUT /api/inventory/:id (Full Edit: Rollback lama -> Terapkan baru -> Update DB)
// func (ic *InventoryController) UpdateAdjustment(c *gin.Context) {
// 	id := c.Param("id")
// 	var input AdjustmentInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak valid: " + err.Error()})
// 		return
// 	}

// 	parsedDate, err := time.Parse("2006-01-02", input.Date)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format tanggal tidak valid (gunakan YYYY-MM-DD)."})
// 		return
// 	}

// 	reason := strings.TrimSpace(input.Reason)
// 	tx := ic.DB.Begin()
// 	if tx.Error != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memulai transaksi database."})
// 		return
// 	}

// 	var adj models.StockAdjustment
// 	if err := tx.First(&adj, id).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Data penyesuaian stok tidak ditemukan."})
// 		return
// 	}

// 	if strings.Contains(adj.Reason, "[MUTASI") {
// 		tx.Rollback()
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Data Mutasi Antar Gudang tidak dapat diedit. Silakan buat form mutasi balik secara manual jika terjadi kesalahan."})
// 		return
// 	}

// 	// ==========================================
// 	// FASE 1: ROLLBACK DATA & JURNAL LAMA
// 	// ==========================================
// 	var oldStock models.ProductStock
// 	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
// 		Where("warehouse_id = ? AND product_sku = ?", adj.WarehouseID, adj.ProductSKU).
// 		First(&oldStock).Error; err == nil {
// 		if adj.Type == "Penambahan" {
// 			oldStock.Quantity -= adj.Quantity
// 		} else {
// 			oldStock.Quantity += adj.Quantity
// 		}
// 		if err := tx.Save(&oldStock).Error; err != nil {
// 			tx.Rollback()
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal melakukan rollback stok lama."})
// 			return
// 		}
// 	}

// 	if err := ic.deleteRelatedAdjustmentJournal(tx, adj.WarehouseID, adj.Reason); err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus jurnal lama: " + err.Error()})
// 		return
// 	}

// 	// ==========================================
// 	// FASE 2: TERAPKAN DATA BARU HASIL EDITAN
// 	// ==========================================
// 	var warehouse models.Warehouse
// 	if err := tx.First(&warehouse, input.WarehouseID).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Gudang tujuan tidak ditemukan."})
// 		return
// 	}

// 	var product models.Product
// 	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
// 		Where("sku = ?", input.ProductSKU).
// 		First(&product).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Produk tidak ditemukan."})
// 		return
// 	}

// 	newStock, err := ic.firstOrCreateStock(tx, input.WarehouseID, input.ProductSKU)
// 	if err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengakses stok gudang baru."})
// 		return
// 	}

// 	if input.Type == "Pengurangan" && newStock.Quantity < input.Quantity {
// 		tx.Rollback()
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Stok di gudang tidak mencukupi untuk dikurangi."})
// 		return
// 	}

// 	if input.Type == "Penambahan" {
// 		newStock.Quantity += input.Quantity
// 	} else {
// 		newStock.Quantity -= input.Quantity
// 	}
// 	if err := tx.Save(&newStock).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan stok fisik baru."})
// 		return
// 	}

// 	totalValue := float64(input.Quantity) * product.HPP
// 	if err := ic.createAdjustmentJournal(tx, parsedDate, input.WarehouseID, product.SKU, input.Type, reason, totalValue); err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat jurnal baru: " + err.Error()})
// 		return
// 	}

// 	// ==========================================
// 	// FASE 3: SIMPAN PERUBAHAN KE DATABASE
// 	// ==========================================
// 	adj.Date = parsedDate
// 	adj.WarehouseID = input.WarehouseID
// 	adj.ProductSKU = input.ProductSKU
// 	adj.Type = input.Type
// 	adj.Quantity = input.Quantity
// 	adj.Reason = reason
// 	adj.TotalValue = totalValue

// 	if err := tx.Save(&adj).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui data penyesuaian."})
// 		return
// 	}

// 	if err := tx.Commit().Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan perubahan: " + err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "Data Stock Opname berhasil diubah secara penuh beserta Jurnalnya.",
// 		"data":    adj,
// 	})
// }

// // DELETE /api/inventory/:id (Rollback Stok & Jurnal)
// func (ic *InventoryController) DeleteAdjustment(c *gin.Context) {
// 	id := c.Param("id")
// 	tx := ic.DB.Begin()
// 	if tx.Error != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memulai transaksi database."})
// 		return
// 	}

// 	var adj models.StockAdjustment
// 	if err := tx.First(&adj, id).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Data penyesuaian stok tidak ditemukan."})
// 		return
// 	}

// 	if strings.Contains(adj.Reason, "[MUTASI") {
// 		tx.Rollback()
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Data Mutasi Antar Gudang terenkripsi. Silakan buat form mutasi balik secara manual jika terjadi kesalahan."})
// 		return
// 	}

// 	// 1. Rollback stok fisik di gudang
// 	var stockRecord models.ProductStock
// 	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
// 		Where("warehouse_id = ? AND product_sku = ?", adj.WarehouseID, adj.ProductSKU).
// 		First(&stockRecord).Error; err == nil {
// 		if adj.Type == "Penambahan" {
// 			stockRecord.Quantity -= adj.Quantity
// 		} else {
// 			stockRecord.Quantity += adj.Quantity
// 		}
// 		if err := tx.Save(&stockRecord).Error; err != nil {
// 			tx.Rollback()
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal melakukan rollback stok gudang."})
// 			return
// 		}
// 	}

// 	// 2. Hapus jurnal terkait
// 	if err := ic.deleteRelatedAdjustmentJournal(tx, adj.WarehouseID, adj.Reason); err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus jurnal terkait."})
// 		return
// 	}

// 	// 3. Hapus catatan penyesuaian
// 	if err := tx.Delete(&adj).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus data penyesuaian."})
// 		return
// 	}

// 	if err := tx.Commit().Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyelesaikan pembatalan: " + err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "Penyesuaian stok berhasil dibatalkan. Stok dan Jurnal telah dikembalikan seperti semula.",
// 	})
// }

// // POST /api/inventory/transfer (Mutasi Antar Gudang - Tanpa Jurnal, TotalValue = 0)
// func (ic *InventoryController) TransferStock(c *gin.Context) {
// 	var input TransferStockInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Data mutasi tidak valid: " + err.Error()})
// 		return
// 	}

// 	if input.FromWarehouseID == input.ToWarehouseID {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Gudang Asal dan Gudang Tujuan tidak boleh sama."})
// 		return
// 	}

// 	parsedDate, err := time.Parse("2006-01-02", input.Date)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format tanggal tidak valid (gunakan YYYY-MM-DD)."})
// 		return
// 	}

// 	tx := ic.DB.Begin()
// 	if tx.Error != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memulai transaksi mutasi."})
// 		return
// 	}

// 	var fromWh, toWh models.Warehouse
// 	if err := tx.First(&fromWh, input.FromWarehouseID).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Gudang Asal tidak ditemukan."})
// 		return
// 	}
// 	if err := tx.First(&toWh, input.ToWarehouseID).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Gudang Tujuan tidak ditemukan."})
// 		return
// 	}

// 	var product models.Product
// 	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
// 		Where("sku = ?", input.ProductSKU).
// 		First(&product).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Produk tidak ditemukan."})
// 		return
// 	}

// 	// 1. Cek & Potong Stok Gudang Asal
// 	sourceStock, err := ic.firstOrCreateStock(tx, input.FromWarehouseID, input.ProductSKU)
// 	if err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membaca stok Gudang Asal."})
// 		return
// 	}
// 	if sourceStock.Quantity < input.Quantity {
// 		tx.Rollback()
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal: Stok di Gudang Asal tidak mencukupi untuk dipindahkan."})
// 		return
// 	}
// 	sourceStock.Quantity -= input.Quantity
// 	if err := tx.Save(&sourceStock).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memotong stok Gudang Asal."})
// 		return
// 	}

// 	// 2. Tambah Stok Gudang Tujuan
// 	destStock, err := ic.firstOrCreateStock(tx, input.ToWarehouseID, input.ProductSKU)
// 	if err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membaca stok Gudang Tujuan."})
// 		return
// 	}
// 	destStock.Quantity += input.Quantity
// 	if err := tx.Save(&destStock).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menambah stok Gudang Tujuan."})
// 		return
// 	}

// 	// 3. Catat 2 Baris Riwayat Berlawanan (TotalValue = 0 agar tidak dijurnal)
// 	sjCode := "TRF-" + time.Now().Format("150405")
// 	notes := strings.TrimSpace(input.Notes)
// 	reasonOut := fmt.Sprintf("[MUTASI KELUAR] Ke Gudang ID: %d (SJ: %s) - %s", input.ToWarehouseID, sjCode, notes)
// 	reasonIn := fmt.Sprintf("[MUTASI MASUK] Dari Gudang ID: %d (SJ: %s) - %s", input.FromWarehouseID, sjCode, notes)

// 	adjOut := models.StockAdjustment{
// 		Date:        parsedDate,
// 		WarehouseID: input.FromWarehouseID,
// 		ProductSKU:  input.ProductSKU,
// 		Type:        "Pengurangan",
// 		Quantity:    input.Quantity,
// 		Reason:      reasonOut,
// 		TotalValue:  0,
// 	}
// 	adjIn := models.StockAdjustment{
// 		Date:        parsedDate,
// 		WarehouseID: input.ToWarehouseID,
// 		ProductSKU:  input.ProductSKU,
// 		Type:        "Penambahan",
// 		Quantity:    input.Quantity,
// 		Reason:      reasonIn,
// 		TotalValue:  0,
// 	}

// 	if err := tx.Create(&adjOut).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat mutasi keluar."})
// 		return
// 	}
// 	if err := tx.Create(&adjIn).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat mutasi masuk."})
// 		return
// 	}

// 	if err := tx.Commit().Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyelesaikan mutasi stok: " + err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusCreated, gin.H{
// 		"status":  "success",
// 		"message": "Mutasi antar gudang berhasil! Surat Jalan Internal otomatis dicatat.",
// 	})
// }

// controllers/inventory_controller.go
package controllers

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"html"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"accounting-be/models"
)

type InventoryController struct {
	DB *gorm.DB

	cacheMu  sync.RWMutex
	cacheVer int64
	cacheMap map[string]*invCacheEntry
}

type invCacheEntry struct {
	data      gin.H
	expiresAt time.Time
}

type TransferStockInput struct {
	Date            string `json:"date" binding:"required"`
	FromWarehouseID uint   `json:"from_warehouse_id" binding:"required,gte=1"`
	ToWarehouseID   uint   `json:"to_warehouse_id" binding:"required,gte=1"`
	ProductSKU      string `json:"product_sku" binding:"required"`
	Quantity        int    `json:"quantity" binding:"required,gte=1"`
	Notes           string `json:"notes" binding:"max=255"`
}

type StockOutInput struct {
	Date         string `json:"date" binding:"required"`
	WarehouseID  uint   `json:"warehouse_id" binding:"required,gte=1"`
	ProductSKU   string `json:"product_sku" binding:"required"`
	SakQty       *int   `json:"sak_qty"`
	Quantity     *int   `json:"quantity"`
	Purpose      string `json:"purpose" binding:"required,oneof=Produksi Penjualan Rusak"`
	DriverName   string `json:"driver_name" binding:"omitempty,max=100"`
	VehiclePlate string `json:"vehicle_plate" binding:"omitempty,max=30"`
	Reason       string `json:"reason" binding:"required,max=255"`
}

type adjustmentRow struct {
	ID            uint    `gorm:"column:id"`
	Date          string  `gorm:"column:date"`
	WarehouseID   uint    `gorm:"column:warehouse_id"`
	ProductSKU    string  `gorm:"column:product_sku"`
	Type          string  `gorm:"column:type"`
	Quantity      int     `gorm:"column:quantity"`
	Purpose       *string `gorm:"column:purpose"`
	Reason        *string `gorm:"column:reason"`
	Status        *string `gorm:"column:status"`
	EvidencePhoto *string `gorm:"column:evidence_photo"`
	TotalValue    float64 `gorm:"column:total_value"`
	ProductName   *string `gorm:"column:product_name"`
	ProductUnit   *string `gorm:"column:product_unit"`
	WarehouseName *string `gorm:"column:warehouse_name"`
}

func (ic *InventoryController) clearRelatedCaches() {
	ic.cacheMu.Lock()
	ic.cacheVer++
	ic.cacheMap = make(map[string]*invCacheEntry)
	ic.cacheMu.Unlock()
}

func (ic *InventoryController) getCache(suffix string, refresh bool) (gin.H, string, bool) {
	ic.cacheMu.RLock()
	key := fmt.Sprintf("api_web_inventory_v%d_%s", ic.cacheVer, suffix)
	if !refresh && ic.cacheMap != nil {
		if entry, ok := ic.cacheMap[key]; ok && time.Now().Before(entry.expiresAt) {
			data := entry.data
			ic.cacheMu.RUnlock()
			return data, key, true
		}
	}
	ic.cacheMu.RUnlock()
	return nil, key, false
}

func (ic *InventoryController) setCache(key string, data gin.H) {
	ic.cacheMu.Lock()
	if ic.cacheMap == nil {
		ic.cacheMap = make(map[string]*invCacheEntry)
	}
	ic.cacheMap[key] = &invCacheEntry{
		data:      data,
		expiresAt: time.Now().Add(60 * time.Second),
	}
	ic.cacheMu.Unlock()
}

func (ic *InventoryController) canAction(c *gin.Context, action, module string) bool {
	role := ""
	if r, exists := c.Get("role"); exists {
		role = fmt.Sprint(r)
	}
	if role == "" {
		return true
	}
	rolePerms := getCachedRolePermissions(ic.DB, false)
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

func convertToTon(qty int, unit string) float64 {
	u := strings.ToLower(strings.TrimSpace(unit))
	switch u {
	case "ton":
		return float64(qty)
	case "kg", "kilogram":
		return float64(qty) / 1000.0
	case "karung", "sak":
		return (float64(qty) * 50.0) / 1000.0
	default:
		return 0.0
	}
}

func resolveEvidenceURL(path *string) *string {
	if path == nil || strings.TrimSpace(*path) == "" {
		return nil
	}
	p := strings.TrimSpace(*path)
	if strings.HasPrefix(p, "http://") || strings.HasPrefix(p, "https://") {
		return &p
	}
	baseURL := strings.TrimRight(os.Getenv("APP_URL"), "/")
	if baseURL != "" {
		full := baseURL + "/uploads/" + strings.TrimLeft(p, "/")
		return &full
	}
	rel := "/uploads/" + strings.TrimLeft(p, "/")
	return &rel
}

func saveUploadedInventoryFile(c *gin.Context, fieldName, subdir string, maxMB int64, allowed map[string]bool) (*string, error) {
	file, err := c.FormFile(fieldName)
	if err != nil {
		return nil, nil
	}
	if file.Size > maxMB*1024*1024 {
		return nil, fmt.Errorf("ukuran file maksimal %d MB", maxMB)
	}
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !allowed[ext] {
		return nil, errors.New("format file tidak diizinkan")
	}

	uploadDir := filepath.Join("uploads", subdir)
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return nil, err
	}
	filename := fmt.Sprintf("%s_%d%s", subdir, time.Now().UnixNano(), ext)
	fullPath := filepath.Join(uploadDir, filename)
	if err := c.SaveUploadedFile(file, fullPath); err != nil {
		return nil, err
	}
	rel := filepath.ToSlash(filepath.Join(subdir, filename))
	return &rel, nil
}

func formatAdjustmentRow(r adjustmentRow) gin.H {
	var prodObj interface{}
	if r.ProductName != nil {
		unit := "Unit"
		if r.ProductUnit != nil && *r.ProductUnit != "" {
			unit = *r.ProductUnit
		}
		prodObj = gin.H{"sku": r.ProductSKU, "name": *r.ProductName, "unit": unit}
	}
	var whObj interface{}
	if r.WarehouseName != nil {
		whObj = gin.H{"id": r.WarehouseID, "name": *r.WarehouseName}
	}

	return gin.H{
		"id":                 r.ID,
		"date":               r.Date,
		"warehouse_id":       r.WarehouseID,
		"product_sku":        r.ProductSKU,
		"type":               r.Type,
		"quantity":           r.Quantity,
		"purpose":            r.Purpose,
		"reason":             r.Reason,
		"status":             r.Status,
		"evidence_photo":     r.EvidencePhoto,
		"evidence_photo_url": resolveEvidenceURL(r.EvidencePhoto),
		"total_value":        r.TotalValue,
		"product":            prodObj,
		"warehouse":          whObj,
	}
}

func (ic *InventoryController) fetchFormattedAdjustmentByID(id uint) gin.H {
	var r adjustmentRow
	ic.DB.Table("stock_adjustments sa").
		Select(`
			sa.id,
			COALESCE(DATE_FORMAT(sa.date, '%Y-%m-%d'), '') AS date,
			sa.warehouse_id,
			sa.product_sku,
			sa.type,
			sa.quantity,
			sa.purpose,
			sa.reason,
			sa.status,
			sa.evidence_photo,
			COALESCE(sa.total_value, 0) AS total_value,
			p.name AS product_name,
			p.unit AS product_unit,
			w.name AS warehouse_name
		`).
		Joins("LEFT JOIN products p ON sa.product_sku = p.sku").
		Joins("LEFT JOIN warehouses w ON sa.warehouse_id = w.id").
		Where("sa.id = ?", id).
		First(&r)
	return formatAdjustmentRow(r)
}

func (ic *InventoryController) firstOrCreateStock(tx *gorm.DB, warehouseID uint, sku string) (models.ProductStock, error) {
	var stock models.ProductStock
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("warehouse_id = ? AND product_sku = ?", warehouseID, sku).
		First(&stock).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		stock = models.ProductStock{
			WarehouseID: warehouseID,
			ProductSKU:  sku,
			Quantity:    0,
		}
		if createErr := tx.Create(&stock).Error; createErr != nil {
			return stock, createErr
		}
		return stock, nil
	}
	return stock, err
}

// func (ic *InventoryController) findInventoryAccounts(tx *gorm.DB) (models.Account, models.Account) {
// 	var invAcc, cogsAcc models.Account
// 	if err := tx.Where("code LIKE ? AND is_header = ?", "13%", false).First(&invAcc).Error; err != nil {
// 		tx.Where("code LIKE ? AND is_header = ?", "16%", false).First(&invAcc)
// 	}
// 	if err := tx.Where("code LIKE ? AND is_header = ?", "60%", false).First(&cogsAcc).Error; err != nil {
// 		tx.Where("code LIKE ? AND is_header = ?", "5%", false).First(&cogsAcc)
// 	}
// 	return invAcc, cogsAcc
// }

func (ic *InventoryController) findInventoryAccounts(tx *gorm.DB) (models.Account, models.Account) {
	var invAcc, cogsAcc models.Account
	tx.Where("code LIKE ? AND is_header = ?", "117%", false).Order("code ASC").First(&invAcc)

	if err := tx.Where("code LIKE ? AND is_header = ?", "511%", false).Order("code ASC").First(&cogsAcc).Error; err != nil {
		tx.Where("code LIKE ? AND is_header = ?", "5%", false).Order("code ASC").First(&cogsAcc)
	}
	return invAcc, cogsAcc
}

func (ic *InventoryController) createAdjustmentJournal(
	tx *gorm.DB,
	parsedDate time.Time,
	warehouseID uint,
	sku string,
	adjType string,
	totalValue float64,
	reason string,
) error {
	if totalValue <= 0 {
		return nil
	}
	invAcc, cogsAcc := ic.findInventoryAccounts(tx)
	if invAcc.Code == "" || cogsAcc.Code == "" {
		return nil
	}

	jCode := fmt.Sprintf("ADJ-%s-%s", sku, time.Now().Format("20060102150405"))
	journal := models.Journal{
		Date:        parsedDate,
		Description: fmt.Sprintf("Penyesuaian Stok Gudang ID:%d - %s (%s)", warehouseID, reason, jCode),
		ReferenceNo: jCode,
	}
	if err := tx.Create(&journal).Error; err != nil {
		return err
	}

	var entries []models.JournalEntry
	if adjType == "Penambahan" {
		entries = []models.JournalEntry{
			{JournalID: journal.ID, AccountCode: invAcc.Code, Debit: totalValue, Credit: 0},
			{JournalID: journal.ID, AccountCode: cogsAcc.Code, Debit: 0, Credit: totalValue},
		}
	} else {
		entries = []models.JournalEntry{
			{JournalID: journal.ID, AccountCode: cogsAcc.Code, Debit: totalValue, Credit: 0},
			{JournalID: journal.ID, AccountCode: invAcc.Code, Debit: 0, Credit: totalValue},
		}
	}
	return tx.Create(&entries).Error
}

// GET /api/inventory
func (ic *InventoryController) GetAdjustments(c *gin.Context) {
	refresh := parseBoolQuery(c.Query("refresh"))
	if cached, _, ok := ic.getCache("index", refresh); ok {
		c.JSON(http.StatusOK, gin.H{"status": "success", "data": cached})
		return
	}

	var rows []adjustmentRow
	ic.DB.Table("stock_adjustments sa").
		Select(`
			sa.id,
			COALESCE(DATE_FORMAT(sa.date, '%Y-%m-%d'), '') AS date,
			sa.warehouse_id,
			sa.product_sku,
			sa.type,
			sa.quantity,
			sa.purpose,
			sa.reason,
			sa.status,
			sa.evidence_photo,
			COALESCE(sa.total_value, 0) AS total_value,
			p.name AS product_name,
			p.unit AS product_unit,
			w.name AS warehouse_name
		`).
		Joins("LEFT JOIN products p ON sa.product_sku = p.sku").
		Joins("LEFT JOIN warehouses w ON sa.warehouse_id = w.id").
		Order("sa.date DESC, sa.id DESC").
		Scan(&rows)

	adjustments := make([]gin.H, 0, len(rows))
	for _, r := range rows {
		adjustments = append(adjustments, formatAdjustmentRow(r))
	}

	type prodOpt struct {
		SKU  string `json:"sku"`
		Name string `json:"name"`
		Unit string `json:"unit"`
	}
	type whOpt struct {
		ID   uint   `json:"id"`
		Code string `json:"code"`
		Name string `json:"name"`
	}
	type supOpt struct {
		ID   uint   `json:"id"`
		Name string `json:"name"`
	}

	var products []prodOpt
	var warehouses []whOpt
	var suppliers []supOpt

	ic.DB.Table("products").Select("sku, name, unit").Where("deleted_at IS NULL").Order("name ASC").Scan(&products)
	ic.DB.Table("warehouses").Select("id, code, name").Order("name ASC").Scan(&warehouses)
	ic.DB.Table("contacts").Select("id, name").Where("type = ?", "Supplier").Order("name ASC").Scan(&suppliers)

	payload := gin.H{
		"adjustments": adjustments,
		"products":    products,
		"warehouses":  warehouses,
		"suppliers":   suppliers,
	}

	_, key, _ := ic.getCache("index", true)
	ic.setCache(key, payload)

	c.JSON(http.StatusOK, gin.H{"status": "success", "data": payload})
}

// GET /api/inventory/dashboard
func (ic *InventoryController) Dashboard(c *gin.Context) {
	refresh := parseBoolQuery(c.Query("refresh"))
	if cached, _, ok := ic.getCache("dashboard_v2", refresh); ok {
		c.JSON(http.StatusOK, gin.H{"status": "success", "data": cached})
		return
	}

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	tomorrowStr := today.AddDate(0, 0, 1).Format("2006-01-02")
	sevenDaysFrom := today.AddDate(0, 0, -6).Format("2006-01-02")
	thirtyDaysAgo := today.AddDate(0, 0, -29).Format("2006-01-02")

	// 1. Total Stok Seluruh Gudang
	var totalStock int
	ic.DB.Table("product_stocks").Select("COALESCE(SUM(quantity), 0)").Scan(&totalStock)

	// 2. Pergerakan 7 Hari (3 query GROUP BY)
	type dayQty struct {
		D   string `gorm:"column:d"`
		Qty int    `gorm:"column:qty"`
	}
	var poRows, soRows []dayQty
	ic.DB.Table("purchase_items").
		Select("DATE_FORMAT(purchases.date, '%Y-%m-%d') AS d, COALESCE(SUM(purchase_items.quantity), 0) AS qty").
		Joins("JOIN purchases ON purchase_items.purchase_id = purchases.id").
		Where("purchases.date >= ? AND purchases.date < ?", sevenDaysFrom, tomorrowStr).
		Group("d").Scan(&poRows)

	ic.DB.Table("sale_items").
		Select("DATE_FORMAT(sales.date, '%Y-%m-%d') AS d, COALESCE(SUM(sale_items.quantity), 0) AS qty").
		Joins("JOIN sales ON sale_items.sale_id = sales.id").
		Where("sales.date >= ? AND sales.date < ?", sevenDaysFrom, tomorrowStr).
		Group("d").Scan(&soRows)

	type dayAdj struct {
		D      string `gorm:"column:d"`
		QtyIn  int    `gorm:"column:qty_in"`
		QtyOut int    `gorm:"column:qty_out"`
	}
	var adjRows []dayAdj
	ic.DB.Table("stock_adjustments").
		Select(`
			DATE_FORMAT(date, '%Y-%m-%d') AS d,
			COALESCE(SUM(CASE WHEN type = 'Penambahan' THEN quantity ELSE 0 END), 0) AS qty_in,
			COALESCE(SUM(CASE WHEN type = 'Pengurangan' THEN quantity ELSE 0 END), 0) AS qty_out
		`).
		Where("date >= ? AND date < ? AND status = 'Approved' AND (reason IS NULL OR reason NOT LIKE '%[MUTASI%')", sevenDaysFrom, tomorrowStr).
		Group("d").Scan(&adjRows)

	poMap := map[string]int{}
	for _, r := range poRows {
		poMap[r.D] = r.Qty
	}
	soMap := map[string]int{}
	for _, r := range soRows {
		soMap[r.D] = r.Qty
	}
	adjMap := map[string]dayAdj{}
	for _, r := range adjRows {
		adjMap[r.D] = r
	}

	chart7Labels := make([]string, 0, 7)
	chart7In := make([]int, 0, 7)
	chart7Out := make([]int, 0, 7)

	for i := 6; i >= 0; i-- {
		dObj := today.AddDate(0, 0, -i)
		dStr := dObj.Format("2006-01-02")
		adj := adjMap[dStr]
		chart7Labels = append(chart7Labels, dObj.Format("02 Jan"))
		chart7In = append(chart7In, poMap[dStr]+adj.QtyIn)
		chart7Out = append(chart7Out, soMap[dStr]+adj.QtyOut)
	}

	todayIn := chart7In[len(chart7In)-1]
	todayOut := chart7Out[len(chart7Out)-1]

	// 3. Rekap stok semua produk (lowStockProducts & inStockProducts)
	type prodStockItem struct {
		ID         uint   `json:"id" gorm:"column:id"`
		SKU        string `json:"sku" gorm:"column:sku"`
		Name       string `json:"name" gorm:"column:name"`
		Category   string `json:"category" gorm:"column:category"`
		Unit       string `json:"unit" gorm:"column:unit"`
		MinStock   int    `json:"min_stock" gorm:"column:min_stock"`
		TotalStock int    `json:"total_stock" gorm:"column:total_stock"`
	}
	var allProd []prodStockItem
	ic.DB.Table("products").
		Select(`
			products.id,
			products.sku,
			products.name,
			COALESCE(products.category, '') AS category,
			COALESCE(NULLIF(products.unit, ''), 'Unit') AS unit,
			COALESCE(products.min_stock, 0) AS min_stock,
			COALESCE(SUM(product_stocks.quantity), 0) AS total_stock
		`).
		Joins("LEFT JOIN product_stocks ON products.sku = product_stocks.product_sku").
		Where("products.deleted_at IS NULL").
		Group("products.id, products.sku, products.name, products.category, products.unit, products.min_stock").
		Scan(&allProd)

	lowStockProducts := []prodStockItem{}
	inStockProducts := []prodStockItem{}
	for _, p := range allProd {
		if (p.MinStock > 0 && p.TotalStock <= p.MinStock) || p.TotalStock <= 0 {
			lowStockProducts = append(lowStockProducts, p)
		}
		if p.TotalStock > 0 {
			inStockProducts = append(inStockProducts, p)
		}
	}
	sort.Slice(lowStockProducts, func(i, j int) bool { return lowStockProducts[i].TotalStock < lowStockProducts[j].TotalStock })
	sort.Slice(inStockProducts, func(i, j int) bool { return inStockProducts[i].TotalStock > inStockProducts[j].TotalStock })

	// 4. Grafik 30 Hari: Top 7 PG / Kategori
	type pgOutRow struct {
		PGName   string `gorm:"column:pg_name"`
		TotalOut int    `gorm:"column:total_out"`
	}
	var topPg []pgOutRow
	ic.DB.Table("sale_items").
		Select("COALESCE(NULLIF(products.category, ''), 'Tanpa Kategori / PG') AS pg_name, COALESCE(SUM(sale_items.quantity), 0) AS total_out").
		Joins("JOIN sales ON sale_items.sale_id = sales.id").
		Joins("JOIN products ON sale_items.product_sku = products.sku").
		Where("sales.date >= ? AND sales.date < ?", thirtyDaysAgo, tomorrowStr).
		Group("pg_name").
		Order("total_out DESC").
		Limit(7).
		Scan(&topPg)

	chart30Labels := make([]string, 0, len(topPg))
	chart30Values := make([]int, 0, len(topPg))
	for _, row := range topPg {
		chart30Labels = append(chart30Labels, row.PGName)
		chart30Values = append(chart30Values, row.TotalOut)
	}

	payload := gin.H{
		"totalStock":       totalStock,
		"todayIn":          todayIn,
		"todayOut":         todayOut,
		"lowStockProducts": lowStockProducts,
		"inStockProducts":  inStockProducts,
		"chart7Labels":     chart7Labels,
		"chart7In":         chart7In,
		"chart7Out":        chart7Out,
		"chart30Labels":    chart30Labels,
		"chart30Values":    chart30Values,
	}

	_, key, _ := ic.getCache("dashboard_v2", true)
	ic.setCache(key, payload)

	c.JSON(http.StatusOK, gin.H{"status": "success", "data": payload})
}

// GET /api/inventory/current-stock?warehouse_id=...&product_sku=...
func (ic *InventoryController) GetCurrentStock(c *gin.Context) {
	whIDStr := strings.TrimSpace(c.Query("warehouse_id"))
	sku := strings.TrimSpace(c.Query("product_sku"))
	whID, err := strconv.ParseUint(whIDStr, 10, 64)
	if err != nil || whID == 0 || sku == "" {
		c.JSON(http.StatusOK, gin.H{"stock": 0, "unit": "Unit", "hpp": 0})
		return
	}

	type curStockRow struct {
		Unit     string  `gorm:"column:unit"`
		HPP      float64 `gorm:"column:hpp"`
		Quantity int     `gorm:"column:quantity"`
	}
	var row curStockRow
	ic.DB.Table("products").
		Select("COALESCE(NULLIF(products.unit, ''), 'Unit') AS unit, COALESCE(products.hpp, 0) AS hpp, COALESCE(product_stocks.quantity, 0) AS quantity").
		Joins("LEFT JOIN product_stocks ON products.sku = product_stocks.product_sku AND product_stocks.warehouse_id = ?", whID).
		Where("products.sku = ?", sku).
		Scan(&row)

	unit := row.Unit
	if unit == "" {
		unit = "Unit"
	}
	c.JSON(http.StatusOK, gin.H{
		"stock": row.Quantity,
		"unit":  unit,
		"hpp":   row.HPP,
	})
}

// POST /api/inventory/adjust (Stock Opname + Foto Bukti)
func (ic *InventoryController) AdjustStock(c *gin.Context) {
	if !ic.canAction(c, "C", "Inventori") {
		c.JSON(http.StatusForbidden, gin.H{"status": "error", "message": "Akses ditolak: Anda tidak memiliki izin melakukan Stock Opname."})
		return
	}

	dateStr := strings.TrimSpace(c.PostForm("date"))
	whID, errWh := strconv.ParseUint(strings.TrimSpace(c.PostForm("warehouse_id")), 10, 64)
	sku := strings.TrimSpace(c.PostForm("product_sku"))
	physicalStock, errPhys := strconv.Atoi(strings.TrimSpace(c.PostForm("physical_stock")))
	reason := strings.TrimSpace(c.PostForm("reason"))

	parsedDate, errDate := time.Parse("2006-01-02", dateStr)
	if errDate != nil || errWh != nil || whID == 0 || sku == "" || errPhys != nil || physicalStock < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Data Stock Opname tidak lengkap atau tidak valid."})
		return
	}

	var createdID uint
	var adjType, prodUnit string
	var diffQty int
	var noDiff bool
	var uploadedPath *string
	statusCode := http.StatusInternalServerError

	err := ic.DB.Transaction(func(tx *gorm.DB) error {
		var product models.Product
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("sku = ?", sku).First(&product).Error; err != nil {
			statusCode = http.StatusNotFound
			return errors.New("Produk tidak ditemukan.")
		}
		prodUnit = product.Unit

		stockRecord, err := ic.firstOrCreateStock(tx, uint(whID), sku)
		if err != nil {
			return err
		}

		systemStock := stockRecord.Quantity
		diff := physicalStock - systemStock
		if diff == 0 {
			noDiff = true
			return nil
		}

		if reason == "" {
			statusCode = http.StatusUnprocessableEntity
			return errors.New("Selisih stok terdeteksi! Berita Acara / Alasan wajib diisi.")
		}

		allowedImg := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true}
		photoPath, upErr := saveUploadedInventoryFile(c, "evidence_photo", "opname_evidences", 2, allowedImg)
		if upErr != nil {
			statusCode = http.StatusUnprocessableEntity
			return upErr
		}
		if photoPath == nil {
			statusCode = http.StatusUnprocessableEntity
			return errors.New("Selisih stok terdeteksi! Foto Bukti Opname wajib diunggah (Max 2MB).")
		}
		uploadedPath = photoPath

		if diff > 0 {
			adjType = "Penambahan"
			diffQty = diff
		} else {
			adjType = "Pengurangan"
			diffQty = -diff
		}
		totalValue := float64(diffQty) * product.HPP

		adjData := map[string]interface{}{
			"date":           dateStr,
			"warehouse_id":   whID,
			"product_sku":    sku,
			"type":           adjType,
			"quantity":       diffQty,
			"reason":         fmt.Sprintf("[OPNAME: Sistem %d -> Fisik %d] %s", systemStock, physicalStock, reason),
			"purpose":        "Stock Opname",
			"status":         "Approved",
			"evidence_photo": *photoPath,
			"total_value":    totalValue,
			"created_at":     time.Now(),
			"updated_at":     time.Now(),
		}
		if err := tx.Table("stock_adjustments").Create(&adjData).Error; err != nil {
			return err
		}
		tx.Raw("SELECT LAST_INSERT_ID()").Scan(&createdID)

		stockRecord.Quantity = physicalStock
		if err := tx.Save(&stockRecord).Error; err != nil {
			return err
		}

		return ic.createAdjustmentJournal(tx, parsedDate, uint(whID), product.SKU, adjType, totalValue, reason)
	})

	if err != nil {
		if uploadedPath != nil {
			_ = os.Remove(filepath.Join("uploads", filepath.FromSlash(*uploadedPath)))
		}
		c.JSON(statusCode, gin.H{"status": "error", "message": err.Error()})
		return
	}

	if noDiff {
		c.JSON(http.StatusOK, gin.H{
			"status":  "success",
			"message": "Stok fisik sama persis dengan stok sistem (Selisih 0). Tidak perlu penyesuaian.",
		})
		return
	}

	ic.clearRelatedCaches()
	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": fmt.Sprintf("Stock Opname berhasil! Selisih %s %d %s telah disesuaikan & dijurnal.", adjType, diffQty, prodUnit),
		"data":    ic.fetchFormattedAdjustmentByID(createdID),
	})
}

// PUT /api/inventory/:id (Dikunci demi audit)
func (ic *InventoryController) UpdateAdjustment(c *gin.Context) {
	c.JSON(http.StatusForbidden, gin.H{
		"status":  "error",
		"message": "Akses dikunci: Transaksi inventori lama tidak dapat diedit demi integritas audit.",
	})
}

// DELETE /api/inventory/:id (Dikunci demi audit)
func (ic *InventoryController) DeleteAdjustment(c *gin.Context) {
	c.JSON(http.StatusForbidden, gin.H{
		"status":  "error",
		"message": "Akses dikunci: Transaksi inventori lama tidak dapat dihapus. Gunakan Stock Opname baru jika perlu koreksi.",
	})
}

// POST /api/inventory/transfer
func (ic *InventoryController) TransferStock(c *gin.Context) {
	var input TransferStockInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Data mutasi tidak valid: " + err.Error()})
		return
	}
	if input.FromWarehouseID == input.ToWarehouseID {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Gudang Asal dan Gudang Tujuan tidak boleh sama."})
		return
	}
	if _, err := time.Parse("2006-01-02", input.Date); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Format tanggal tidak valid (YYYY-MM-DD)."})
		return
	}

	sjCode := "TRF-" + time.Now().Format("150405")
	statusCode := http.StatusInternalServerError

	err := ic.DB.Transaction(func(tx *gorm.DB) error {
		var product models.Product
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("sku = ?", input.ProductSKU).First(&product).Error; err != nil {
			statusCode = http.StatusNotFound
			return errors.New("Produk tidak ditemukan.")
		}

		sourceStock, err := ic.firstOrCreateStock(tx, input.FromWarehouseID, input.ProductSKU)
		if err != nil {
			return err
		}
		if sourceStock.Quantity < input.Quantity {
			statusCode = http.StatusUnprocessableEntity
			return errors.New("Gagal: Stok di Gudang Asal tidak mencukupi untuk dipindahkan.")
		}
		sourceStock.Quantity -= input.Quantity
		if err := tx.Save(&sourceStock).Error; err != nil {
			return err
		}

		destStock, err := ic.firstOrCreateStock(tx, input.ToWarehouseID, input.ProductSKU)
		if err != nil {
			return err
		}
		destStock.Quantity += input.Quantity
		if err := tx.Save(&destStock).Error; err != nil {
			return err
		}

		nowTs := time.Now()
		rows := []map[string]interface{}{
			{
				"date":         input.Date,
				"warehouse_id": input.FromWarehouseID,
				"product_sku":  input.ProductSKU,
				"type":         "Pengurangan",
				"quantity":     input.Quantity,
				"reason":       fmt.Sprintf("[MUTASI KELUAR] Ke Gudang ID: %d (SJ: %s) - %s", input.ToWarehouseID, sjCode, strings.TrimSpace(input.Notes)),
				"status":       "Approved",
				"total_value":  0,
				"created_at":   nowTs,
				"updated_at":   nowTs,
			},
			{
				"date":         input.Date,
				"warehouse_id": input.ToWarehouseID,
				"product_sku":  input.ProductSKU,
				"type":         "Penambahan",
				"quantity":     input.Quantity,
				"reason":       fmt.Sprintf("[MUTASI MASUK] Dari Gudang ID: %d (SJ: %s) - %s", input.FromWarehouseID, sjCode, strings.TrimSpace(input.Notes)),
				"status":       "Approved",
				"total_value":  0,
				"created_at":   nowTs,
				"updated_at":   nowTs,
			},
		}
		return tx.Table("stock_adjustments").Create(&rows).Error
	})

	if err != nil {
		c.JSON(statusCode, gin.H{"status": "error", "message": err.Error()})
		return
	}

	ic.clearRelatedCaches()
	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": fmt.Sprintf("Mutasi antar gudang berhasil! Surat Jalan Internal (%s) otomatis dicatat.", sjCode),
	})
}

// GET /api/inventory/stock-in
func (ic *InventoryController) StockInIndex(c *gin.Context) {
	refresh := parseBoolQuery(c.Query("refresh"))
	if cached, _, ok := ic.getCache("stock_in", refresh); ok {
		c.JSON(http.StatusOK, gin.H{"status": "success", "data": cached})
		return
	}

	var rows []adjustmentRow
	ic.DB.Table("stock_adjustments sa").
		Select(`
			sa.id, COALESCE(DATE_FORMAT(sa.date, '%Y-%m-%d'), '') AS date,
			sa.warehouse_id, sa.product_sku, sa.type, sa.quantity, sa.purpose,
			sa.reason, sa.status, sa.evidence_photo, COALESCE(sa.total_value, 0) AS total_value,
			p.name AS product_name, p.unit AS product_unit, w.name AS warehouse_name
		`).
		Joins("LEFT JOIN products p ON sa.product_sku = p.sku").
		Joins("LEFT JOIN warehouses w ON sa.warehouse_id = w.id").
		Where("sa.type = 'Penambahan' AND (sa.reason IS NULL OR sa.reason NOT LIKE '%[MUTASI%')").
		Order("sa.date DESC, sa.id DESC").
		Scan(&rows)

	stockIns := make([]gin.H, 0, len(rows))
	for _, r := range rows {
		stockIns = append(stockIns, formatAdjustmentRow(r))
	}

	var products []struct {
		SKU  string `json:"sku"`
		Name string `json:"name"`
		Unit string `json:"unit"`
	}
	var warehouses []struct {
		ID   uint   `json:"id"`
		Code string `json:"code"`
		Name string `json:"name"`
	}
	var suppliers []struct {
		ID   uint   `json:"id"`
		Name string `json:"name"`
	}
	ic.DB.Table("products").Select("sku, name, unit").Where("deleted_at IS NULL").Order("name ASC").Scan(&products)
	ic.DB.Table("warehouses").Select("id, code, name").Order("name ASC").Scan(&warehouses)
	ic.DB.Table("contacts").Select("id, name").Where("type = ?", "Supplier").Order("name ASC").Scan(&suppliers)

	payload := gin.H{
		"stockIns":   stockIns,
		"products":   products,
		"warehouses": warehouses,
		"suppliers":  suppliers,
	}

	_, key, _ := ic.getCache("stock_in", true)
	ic.setCache(key, payload)

	c.JSON(http.StatusOK, gin.H{"status": "success", "data": payload})
}

// POST /api/inventory/stock-in
func (ic *InventoryController) StockIn(c *gin.Context) {
	if !ic.canAction(c, "C", "Inventori") {
		c.JSON(http.StatusForbidden, gin.H{"status": "error", "message": "Akses ditolak: Anda tidak memiliki izin mencatat barang masuk."})
		return
	}

	dateStr := strings.TrimSpace(c.PostForm("date"))
	contactID, errC := strconv.ParseUint(strings.TrimSpace(c.PostForm("contact_id")), 10, 64)
	whID, errWh := strconv.ParseUint(strings.TrimSpace(c.PostForm("warehouse_id")), 10, 64)
	sku := strings.TrimSpace(c.PostForm("product_sku"))
	qty, errQty := strconv.Atoi(strings.TrimSpace(c.PostForm("quantity")))
	price, errPrice := strconv.ParseFloat(strings.TrimSpace(c.PostForm("price")), 64)
	taxMode := strings.ToLower(strings.TrimSpace(c.PostForm("tax_mode")))
	notes := strings.TrimSpace(c.PostForm("notes"))

	parsedDate, errDate := time.Parse("2006-01-02", dateStr)
	if errDate != nil || errC != nil || errWh != nil || sku == "" || errQty != nil || qty < 1 || errPrice != nil || price < 0 || (taxMode != "include" && taxMode != "exclude") {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Data barang masuk tidak lengkap atau tidak valid."})
		return
	}

	allowedSJ := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".pdf": true}
	sjPath, upErr := saveUploadedInventoryFile(c, "surat_jalan", "surat_jalan", 2, allowedSJ)
	if upErr != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": upErr.Error()})
		return
	}
	if sjPath == nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "File surat_jalan wajib diunggah (Max 2MB)."})
		return
	}

	var createdID uint
	var prodName, prodUnit, whName string

	err := ic.DB.Transaction(func(tx *gorm.DB) error {
		var supplier models.Contact
		if err := tx.First(&supplier, contactID).Error; err != nil {
			return errors.New("Supplier tidak ditemukan.")
		}
		var warehouse models.Warehouse
		if err := tx.First(&warehouse, whID).Error; err != nil {
			return errors.New("Gudang tidak ditemukan.")
		}
		whName = warehouse.Name

		var product models.Product
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("sku = ?", sku).First(&product).Error; err != nil {
			return errors.New("Produk tidak ditemukan.")
		}
		prodName = product.Name
		prodUnit = product.Unit

		var unitDpp, totalDpp, totalPpn, grandTotal float64
		var taxLabel string
		if taxMode == "include" {
			unitDpp = price / 1.11
			totalDpp = unitDpp * float64(qty)
			grandTotal = price * float64(qty)
			totalPpn = grandTotal - totalDpp
			taxLabel = "Include PPN"
		} else {
			unitDpp = price
			totalDpp = unitDpp * float64(qty)
			totalPpn = totalDpp * 0.11
			grandTotal = totalDpp + totalPpn
			taxLabel = "Exclude PPN"
		}

		var globalStock int
		tx.Table("product_stocks").Select("COALESCE(SUM(quantity), 0)").Where("product_sku = ?", product.SKU).Scan(&globalStock)
		oldTotalValue := float64(globalStock) * product.HPP
		newTotalStock := globalStock + qty
		newHpp := unitDpp
		if newTotalStock > 0 {
			newHpp = (oldTotalValue + totalDpp) / float64(newTotalStock)
		}

		if err := tx.Model(&product).Updates(map[string]interface{}{
			"hpp":       newHpp,
			"buy_price": unitDpp,
		}).Error; err != nil {
			return err
		}

		stockRecord, err := ic.firstOrCreateStock(tx, warehouse.ID, product.SKU)
		if err != nil {
			return err
		}
		stockRecord.Quantity += qty
		if err := tx.Save(&stockRecord).Error; err != nil {
			return err
		}

		reasonText := fmt.Sprintf("[MASUK - %s | %s] DPP: Rp %s | PPN: Rp %s", supplier.Name, taxLabel, formatRupiahID(totalDpp), formatRupiahID(totalPpn))
		if notes != "" {
			reasonText += " | " + notes
		}

		adjData := map[string]interface{}{
			"date":           dateStr,
			"warehouse_id":   warehouse.ID,
			"product_sku":    product.SKU,
			"type":           "Penambahan",
			"quantity":       qty,
			"purpose":        "Barang Masuk",
			"reason":         reasonText,
			"status":         "Approved",
			"evidence_photo": *sjPath,
			"total_value":    grandTotal,
			"created_at":     time.Now(),
			"updated_at":     time.Now(),
		}
		if err := tx.Table("stock_adjustments").Create(&adjData).Error; err != nil {
			return err
		}
		tx.Raw("SELECT LAST_INSERT_ID()").Scan(&createdID)

		// if grandTotal > 0 {
		// 	invAcc, _ := ic.findInventoryAccounts(tx)
		// 	var apAcc models.Account
		// 	if err := tx.Where("code LIKE ? AND is_header = ?", "31%", false).First(&apAcc).Error; err != nil {
		// 		tx.Where("code LIKE ? AND is_header = ?", "3%", false).First(&apAcc)
		// 	}

		if grandTotal > 0 {
			invAcc, _ := ic.findInventoryAccounts(tx)
			var apAcc models.Account
			if err := tx.Where("code LIKE ? AND is_header = ?", "211%", false).Order("code ASC").First(&apAcc).Error; err != nil {
				tx.Where("code LIKE ? AND is_header = ?", "21%", false).Order("code ASC").First(&apAcc)
			}
			if invAcc.Code != "" && apAcc.Code != "" {
				jCode := fmt.Sprintf("IN-%s-%s", product.SKU, time.Now().Format("20060102150405"))
				journal := models.Journal{
					Date:        parsedDate,
					Description: fmt.Sprintf("Barang Masuk (%s) ke %s - SKU %s (%s)", supplier.Name, warehouse.Name, product.SKU, jCode),
					ReferenceNo: jCode,
				}
				if err := tx.Create(&journal).Error; err != nil {
					return err
				}
				entries := []models.JournalEntry{
					{JournalID: journal.ID, AccountCode: invAcc.Code, Debit: grandTotal, Credit: 0},
					{JournalID: journal.ID, AccountCode: apAcc.Code, Debit: 0, Credit: grandTotal},
				}
				if err := tx.Create(&entries).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})

	if err != nil {
		_ = os.Remove(filepath.Join("uploads", filepath.FromSlash(*sjPath)))
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal memproses barang masuk: " + err.Error()})
		return
	}

	ic.clearRelatedCaches()
	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": fmt.Sprintf("Barang Masuk berhasil! Stok %s di %s bertambah +%d %s.", prodName, whName, qty, prodUnit),
		"data":    ic.fetchFormattedAdjustmentByID(createdID),
	})
}

// GET /api/inventory/stock-out
func (ic *InventoryController) StockOutIndex(c *gin.Context) {
	refresh := parseBoolQuery(c.Query("refresh"))
	if cached, _, ok := ic.getCache("stock_out", refresh); ok {
		c.JSON(http.StatusOK, gin.H{"status": "success", "data": cached})
		return
	}

	var rows []adjustmentRow
	ic.DB.Table("stock_adjustments sa").
		Select(`
			sa.id, COALESCE(DATE_FORMAT(sa.date, '%Y-%m-%d'), '') AS date,
			sa.warehouse_id, sa.product_sku, sa.type, sa.quantity, sa.purpose,
			sa.reason, sa.status, sa.evidence_photo, COALESCE(sa.total_value, 0) AS total_value,
			p.name AS product_name, p.unit AS product_unit, w.name AS warehouse_name
		`).
		Joins("LEFT JOIN products p ON sa.product_sku = p.sku").
		Joins("LEFT JOIN warehouses w ON sa.warehouse_id = w.id").
		Where("sa.type = 'Pengurangan' AND (sa.reason IS NULL OR sa.reason NOT LIKE '%[MUTASI%')").
		Order("sa.date DESC, sa.id DESC").
		Scan(&rows)

	stockOuts := make([]gin.H, 0, len(rows))
	for _, r := range rows {
		stockOuts = append(stockOuts, formatAdjustmentRow(r))
	}

	var products []struct {
		SKU  string `json:"sku"`
		Name string `json:"name"`
		Unit string `json:"unit"`
	}
	var warehouses []struct {
		ID   uint   `json:"id"`
		Code string `json:"code"`
		Name string `json:"name"`
	}
	ic.DB.Table("products").Select("sku, name, unit").Where("deleted_at IS NULL").Order("name ASC").Scan(&products)
	ic.DB.Table("warehouses").Select("id, code, name").Order("name ASC").Scan(&warehouses)

	payload := gin.H{
		"stockOuts":  stockOuts,
		"products":   products,
		"warehouses": warehouses,
	}

	_, key, _ := ic.getCache("stock_out", true)
	ic.setCache(key, payload)

	c.JSON(http.StatusOK, gin.H{"status": "success", "data": payload})
}

// POST /api/inventory/stock-out
func (ic *InventoryController) StockOut(c *gin.Context) {
	if !ic.canAction(c, "C", "Inventori") {
		c.JSON(http.StatusForbidden, gin.H{"status": "error", "message": "Akses ditolak: Anda tidak memiliki izin mencatat barang keluar."})
		return
	}

	var input StockOutInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Data barang keluar tidak valid: " + err.Error()})
		return
	}
	parsedDate, err := time.Parse("2006-01-02", input.Date)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Format tanggal tidak valid (YYYY-MM-DD)."})
		return
	}

	// Konversi otomatis Sak -> Kg (1 Sak = 50 Kg)
	var qty int
	if input.SakQty != nil && *input.SakQty >= 1 {
		qty = (*input.SakQty) * 50
	} else if input.Quantity != nil && *input.Quantity >= 1 {
		qty = *input.Quantity
	} else {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "quantity atau sak_qty minimal 1."})
		return
	}

	var createdID uint
	var needsApproval bool
	var qtySummary string
	statusCode := http.StatusInternalServerError

	err = ic.DB.Transaction(func(tx *gorm.DB) error {
		var product models.Product
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("sku = ?", input.ProductSKU).First(&product).Error; err != nil {
			statusCode = http.StatusNotFound
			return errors.New("Produk tidak ditemukan.")
		}

		stockRecord, err := ic.firstOrCreateStock(tx, input.WarehouseID, input.ProductSKU)
		if err != nil {
			return err
		}

		if stockRecord.Quantity < qty {
			statusCode = http.StatusUnprocessableEntity
			return fmt.Errorf("Stok tidak mencukupi! Diminta %d Kg, sisa stok di gudang hanya %d %s.", qty, stockRecord.Quantity, product.Unit)
		}

		totalValue := float64(qty) * product.HPP
		needsApproval = totalValue > 1000000

		metaParts := []string{}
		if input.SakQty != nil && *input.SakQty >= 1 {
			qtySummary = fmt.Sprintf("%d Sak (%d Kg)", *input.SakQty, qty)
			metaParts = append(metaParts, qtySummary)
		} else {
			qtySummary = fmt.Sprintf("%d %s", qty, product.Unit)
		}
		if dn := strings.TrimSpace(input.DriverName); dn != "" {
			metaParts = append(metaParts, "Supir: "+dn)
		}
		if vp := strings.TrimSpace(input.VehiclePlate); vp != "" {
			metaParts = append(metaParts, "Plat: "+vp)
		}
		metaParts = append(metaParts, strings.TrimSpace(input.Reason))

		reasonText := fmt.Sprintf("[KELUAR - %s] %s", input.Purpose, strings.Join(metaParts, " | "))
		statusVal := "Approved"
		if needsApproval {
			statusVal = "Menunggu Approval"
		}

		adjData := map[string]interface{}{
			"date":         input.Date,
			"warehouse_id": input.WarehouseID,
			"product_sku":  input.ProductSKU,
			"type":         "Pengurangan",
			"quantity":     qty,
			"purpose":      input.Purpose,
			"reason":       reasonText,
			"status":       statusVal,
			"total_value":  totalValue,
			"created_at":   time.Now(),
			"updated_at":   time.Now(),
		}
		if err := tx.Table("stock_adjustments").Create(&adjData).Error; err != nil {
			return err
		}
		tx.Raw("SELECT LAST_INSERT_ID()").Scan(&createdID)

		if needsApproval {
			return nil
		}

		stockRecord.Quantity -= qty
		if err := tx.Save(&stockRecord).Error; err != nil {
			return err
		}

		return ic.createAdjustmentJournal(tx, parsedDate, input.WarehouseID, product.SKU, "Pengurangan", totalValue, reasonText)
	})

	if err != nil {
		c.JSON(statusCode, gin.H{"status": "error", "message": err.Error()})
		return
	}

	ic.clearRelatedCaches()
	msg := fmt.Sprintf("Barang keluar (%s) berhasil dicatat dan stok telah dikurangi.", qtySummary)
	if needsApproval {
		msg = "Transaksi di atas Rp 1.000.000! Pengajuan Barang Keluar tersimpan dengan status Menunggu Approval Bos."
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": msg,
		"data":    ic.fetchFormattedAdjustmentByID(createdID),
	})
}

// POST /api/inventory/:id/approve
func (ic *InventoryController) ApproveAdjustment(c *gin.Context) {
	role := ""
	if r, exists := c.Get("role"); exists {
		role = fmt.Sprint(r)
	}
	allowedRoles := map[string]bool{"Direktur": true, "Developer": true, "HEAD/SPV": true}
	if !allowedRoles[role] && !ic.canAction(c, "U", "Persetujuan") {
		c.JSON(http.StatusForbidden, gin.H{
			"status":  "error",
			"message": "Akses ditolak: Hanya SuperAdmin / Direktur yang dapat menyetujui transaksi ini.",
		})
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID transaksi tidak valid."})
		return
	}

	statusCode := http.StatusInternalServerError
	err = ic.DB.Transaction(func(tx *gorm.DB) error {
		var adj adjustmentRow
		if err := tx.Table("stock_adjustments").
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id, DATE_FORMAT(date, '%Y-%m-%d') AS date, warehouse_id, product_sku, type, quantity, reason, status, COALESCE(total_value, 0) AS total_value").
			Where("id = ?", id).First(&adj).Error; err != nil {
			statusCode = http.StatusNotFound
			return errors.New("Transaksi penyesuaian tidak ditemukan.")
		}

		if adj.Status == nil || *adj.Status != "Menunggu Approval" {
			statusCode = http.StatusUnprocessableEntity
			return errors.New("Transaksi ini sudah diproses sebelumnya.")
		}

		var stockRecord models.ProductStock
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("warehouse_id = ? AND product_sku = ?", adj.WarehouseID, adj.ProductSKU).
			First(&stockRecord).Error; err != nil || stockRecord.Quantity < adj.Quantity {
			statusCode = http.StatusUnprocessableEntity
			return errors.New("Approval gagal: Stok di gudang saat ini tidak lagi mencukupi.")
		}

		stockRecord.Quantity -= adj.Quantity
		if err := tx.Save(&stockRecord).Error; err != nil {
			return err
		}

		if err := tx.Table("stock_adjustments").Where("id = ?", id).Update("status", "Approved").Error; err != nil {
			return err
		}

		parsedDate, _ := time.Parse("2006-01-02", adj.Date)
		reason := ""
		if adj.Reason != nil {
			reason = *adj.Reason
		}
		return ic.createAdjustmentJournal(tx, parsedDate, adj.WarehouseID, adj.ProductSKU, "Pengurangan", adj.TotalValue, reason)
	})

	if err != nil {
		c.JSON(statusCode, gin.H{"status": "error", "message": err.Error()})
		return
	}

	ic.clearRelatedCaches()
	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Transaksi berhasil disetujui! Stok telah dipotong dan jurnal tercatat.",
		"data":    ic.fetchFormattedAdjustmentByID(uint(id)),
	})
}

// --- BUILD REPORT DATA (5 QUERY KONSTAN GROUP BY) ---
func (ic *InventoryController) buildReportData(c *gin.Context) gin.H {
	now := time.Now()
	defaultStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02")
	defaultEnd := now.Format("2006-01-02")

	startDate := strings.TrimSpace(c.DefaultQuery("start_date", defaultStart))
	endDate := strings.TrimSpace(c.DefaultQuery("end_date", defaultEnd))
	whIDStr := strings.TrimSpace(c.Query("warehouse_id"))
	category := strings.TrimSpace(c.Query("category"))

	parsedEnd, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		parsedEnd = now
	}
	endNextDay := parsedEnd.AddDate(0, 0, 1).Format("2006-01-02")

	type whRow struct {
		ID   uint   `json:"id"`
		Name string `json:"name"`
	}
	var warehouses []whRow
	ic.DB.Table("warehouses").Select("id, name").Order("name ASC").Scan(&warehouses)

	var whID uint64
	var selectedWarehouse *whRow
	whNameFilter := ""
	if whIDStr != "" {
		if v, err := strconv.ParseUint(whIDStr, 10, 64); err == nil && v > 0 {
			whID = v
			for i := range warehouses {
				if uint64(warehouses[i].ID) == whID {
					selectedWarehouse = &warehouses[i]
					whNameFilter = warehouses[i].Name
					break
				}
			}
		}
	}

	type prodRow struct {
		SKU      string
		Name     string
		Category string
		Unit     string
		MinStock int
		HPP      float64
	}
	prodQuery := ic.DB.Table("products").
		Select("sku, name, COALESCE(category, '') AS category, COALESCE(NULLIF(unit, ''), 'Unit') AS unit, COALESCE(min_stock, 0) AS min_stock, COALESCE(hpp, 0) AS hpp").
		Where("deleted_at IS NULL").
		Order("name ASC")
	if category != "" {
		prodQuery = prodQuery.Where("category = ?", category)
	}
	var products []prodRow
	prodQuery.Scan(&products)

	skus := make([]string, 0, len(products))
	for _, p := range products {
		skus = append(skus, p.SKU)
	}

	stocksMap := map[string]int{}
	type aggRow struct {
		ProductSKU string `gorm:"column:product_sku"`
		QtyIn      int    `gorm:"column:qty_in"`
		QtyOut     int    `gorm:"column:qty_out"`
		LastDate   string `gorm:"column:last_date"`
	}
	poMap := map[string]aggRow{}
	soMap := map[string]aggRow{}
	adjMap := map[string]aggRow{}

	if len(skus) > 0 {
		// 1. Stok akhir per SKU
		type stockAgg struct {
			ProductSKU string `gorm:"column:product_sku"`
			TotalQty   int    `gorm:"column:total_qty"`
		}
		var sRows []stockAgg
		sq := ic.DB.Table("product_stocks").Select("product_sku, COALESCE(SUM(quantity), 0) AS total_qty").Where("product_sku IN ?", skus)
		if whID > 0 {
			sq = sq.Where("warehouse_id = ?", whID)
		}
		sq.Group("product_sku").Scan(&sRows)
		for _, r := range sRows {
			stocksMap[r.ProductSKU] = r.TotalQty
		}

		// 2. PO Masuk
		var poRows []aggRow
		pq := ic.DB.Table("purchase_items").
			Select("purchase_items.product_sku, COALESCE(SUM(purchase_items.quantity), 0) AS qty_in, COALESCE(DATE_FORMAT(MAX(purchases.date), '%Y-%m-%d'), '') AS last_date").
			Joins("JOIN purchases ON purchase_items.purchase_id = purchases.id").
			Where("purchase_items.product_sku IN ? AND purchases.date >= ? AND purchases.date < ?", skus, startDate, endNextDay)
		if whNameFilter != "" {
			pq = pq.Where("purchases.notes LIKE ?", "%"+whNameFilter+"%")
		}
		pq.Group("purchase_items.product_sku").Scan(&poRows)
		for _, r := range poRows {
			poMap[r.ProductSKU] = r
		}

		// 3. SO Keluar
		var soRows []aggRow
		soq := ic.DB.Table("sale_items").
			Select("sale_items.product_sku, COALESCE(SUM(sale_items.quantity), 0) AS qty_out, COALESCE(DATE_FORMAT(MAX(sales.date), '%Y-%m-%d'), '') AS last_date").
			Joins("JOIN sales ON sale_items.sale_id = sales.id").
			Where("sale_items.product_sku IN ? AND sales.date >= ? AND sales.date < ?", skus, startDate, endNextDay)
		if whNameFilter != "" {
			soq = soq.Where("sales.notes LIKE ?", "%"+whNameFilter+"%")
		}
		soq.Group("sale_items.product_sku").Scan(&soRows)
		for _, r := range soRows {
			soMap[r.ProductSKU] = r
		}

		// 4. Penyesuaian
		var adjRows []aggRow
		aq := ic.DB.Table("stock_adjustments").
			Select(`
				product_sku,
				COALESCE(SUM(CASE WHEN type = 'Penambahan' THEN quantity ELSE 0 END), 0) AS qty_in,
				COALESCE(SUM(CASE WHEN type = 'Pengurangan' THEN quantity ELSE 0 END), 0) AS qty_out,
				COALESCE(DATE_FORMAT(MAX(date), '%Y-%m-%d'), '') AS last_date
			`).
			Where("product_sku IN ? AND date >= ? AND date < ? AND status = 'Approved' AND (reason IS NULL OR reason NOT LIKE '%[MUTASI%')", skus, startDate, endNextDay)
		if whID > 0 {
			aq = aq.Where("warehouse_id = ?", whID)
		}
		aq.Group("product_sku").Scan(&adjRows)
		for _, r := range adjRows {
			adjMap[r.ProductSKU] = r
		}
	}

	rows := make([]gin.H, 0, len(products))
	var totalInQty, totalOutQty, totalCurrentStock int
	var totalInTon, totalOutTon float64

	for _, p := range products {
		po := poMap[p.SKU]
		so := soMap[p.SKU]
		adj := adjMap[p.SKU]

		curStock := stocksMap[p.SKU]
		qtyIn := po.QtyIn + adj.QtyIn
		qtyOut := so.QtyOut + adj.QtyOut
		inTon := convertToTon(qtyIn, p.Unit)
		outTon := convertToTon(qtyOut, p.Unit)

		totalInQty += qtyIn
		totalOutQty += qtyOut
		totalInTon += inTon
		totalOutTon += outTon
		totalCurrentStock += curStock

		lastDate := ""
		for _, d := range []string{po.LastDate, so.LastDate, adj.LastDate} {
			if d > lastDate {
				lastDate = d
			}
		}
		var lastDateOut interface{}
		if lastDate != "" {
			lastDateOut = lastDate
		}

		catDisplay := p.Category
		if catDisplay == "" {
			catDisplay = "-"
		}

		rows = append(rows, gin.H{
			"last_date":     lastDateOut,
			"sku":           p.SKU,
			"name":          p.Name,
			"category":      catDisplay,
			"unit":          p.Unit,
			"min_stock":     p.MinStock,
			"qty_in":        qtyIn,
			"qty_out":       qtyOut,
			"in_ton":        inTon,
			"out_ton":       outTon,
			"current_stock": curStock,
			"hpp":           p.HPP,
		})
	}

	var categories []string
	ic.DB.Table("products").
		Where("category IS NOT NULL AND category != '' AND deleted_at IS NULL").
		Distinct("category").Order("category ASC").Pluck("category", &categories)

	var catOut interface{}
	if category != "" {
		catOut = category
	}
	var whIdOut interface{}
	if whIDStr != "" {
		whIdOut = whIDStr
	}

	return gin.H{
		"rows":              rows,
		"warehouses":        warehouses,
		"categories":        categories,
		"selectedWarehouse": selectedWarehouse,
		"startDate":         startDate,
		"endDate":           endDate,
		"warehouseId":       whIdOut,
		"category":          catOut,
		"totalInQty":        totalInQty,
		"totalOutQty":       totalOutQty,
		"totalInTon":        totalInTon,
		"totalOutTon":       totalOutTon,
		"totalCurrentStock": totalCurrentStock,
	}
}

// GET /api/inventory/report
func (ic *InventoryController) Report(c *gin.Context) {
	refresh := parseBoolQuery(c.Query("refresh"))
	rawKey := fmt.Sprintf("%s|%s|%s|%s",
		c.Query("start_date"), c.Query("end_date"), c.Query("warehouse_id"), strings.ToLower(strings.TrimSpace(c.Query("category"))),
	)
	sum := md5.Sum([]byte(rawKey))
	suffix := "report_" + hex.EncodeToString(sum[:])

	if cached, _, ok := ic.getCache(suffix, refresh); ok {
		c.JSON(http.StatusOK, gin.H{"status": "success", "data": cached})
		return
	}

	data := ic.buildReportData(c)
	_, key, _ := ic.getCache(suffix, true)
	ic.setCache(key, data)

	c.JSON(http.StatusOK, gin.H{"status": "success", "data": data})
}

// GET /api/inventory/report/export?format=excel|json
func (ic *InventoryController) ExportReport(c *gin.Context) {
	format := c.DefaultQuery("format", "json")
	data := ic.buildReportData(c)

	if format == "excel" {
		whName := "Semua Gudang"
		if sw, ok := data["selectedWarehouse"].(*struct {
			ID   uint   `json:"id"`
			Name string `json:"name"`
		}); ok && sw != nil {
			whName = sw.Name
		}
		catName := "Semua Kategori / PG"
		if cat, ok := data["category"].(string); ok && cat != "" {
			catName = cat
		}

		startDate := fmt.Sprint(data["startDate"])
		endDate := fmt.Sprint(data["endDate"])

		var sb strings.Builder
		sb.WriteString(`<html xmlns:x="urn:schemas-microsoft-com:office:excel"><head><meta http-equiv="Content-Type" content="text/html; charset=utf-8"></head><body>`)
		sb.WriteString(`<table border="0" style="font-family: Arial, sans-serif;">`)
		sb.WriteString(`<tr><th colspan="9" style="font-size:16px; font-weight:bold; text-align:center;">PT. MEKATATA PERKASA MAKMUR</th></tr>`)
		sb.WriteString(`<tr><th colspan="9" style="font-size:13px; font-weight:bold; text-align:center;">LAPORAN STOK & MUTASI GULA HARIAN</th></tr>`)
		sb.WriteString(fmt.Sprintf(`<tr><td colspan="9" style="text-align:center; font-size:11px;">Periode: %s s/d %s | Gudang: %s | Kategori: %s</td></tr>`,
			html.EscapeString(startDate), html.EscapeString(endDate), html.EscapeString(whName), html.EscapeString(catName)))
		sb.WriteString(`<tr><td colspan="9"></td></tr></table>`)

		sb.WriteString(`<table border="1" style="font-family: Arial, sans-serif; font-size: 11px; border-collapse: collapse;">`)
		sb.WriteString(`<thead style="background-color: #e2e8f0;"><tr>`)
		sb.WriteString(`<th style="padding:6px;">Tanggal</th><th style="padding:6px;">SKU</th><th style="padding:6px;">Nama Barang</th><th style="padding:6px;">Kategori / PG</th>`)
		sb.WriteString(`<th style="padding:6px;">Satuan</th><th style="padding:6px;">Masuk (Qty)</th><th style="padding:6px;">Masuk (Ton)</th>`)
		sb.WriteString(`<th style="padding:6px;">Keluar (Qty)</th><th style="padding:6px;">Stok Akhir</th>`)
		sb.WriteString(`</tr></thead><tbody>`)

		for _, r := range data["rows"].([]gin.H) {
			tgl := "-"
			if ld, ok := r["last_date"].(string); ok && ld != "" {
				if parsed, err := time.Parse("2006-01-02", ld); err == nil {
					tgl = parsed.Format("02/01/2006")
				}
			}
			sb.WriteString("<tr>")
			sb.WriteString(`<td style="padding:6px; text-align:center;">` + html.EscapeString(tgl) + `</td>`)
			sb.WriteString(`<td style="padding:6px; font-weight:bold;">` + html.EscapeString(fmt.Sprint(r["sku"])) + `</td>`)
			sb.WriteString(`<td style="padding:6px;">` + html.EscapeString(fmt.Sprint(r["name"])) + `</td>`)
			sb.WriteString(`<td style="padding:6px; text-align:center;">` + html.EscapeString(fmt.Sprint(r["category"])) + `</td>`)
			sb.WriteString(`<td style="padding:6px; text-align:center;">` + html.EscapeString(fmt.Sprint(r["unit"])) + `</td>`)
			sb.WriteString(`<td style="padding:6px; text-align:right; color:#059669;">` + formatRupiahID(float64(r["qty_in"].(int))) + `</td>`)
			sb.WriteString(fmt.Sprintf(`<td style="padding:6px; text-align:right; font-weight:bold;">%.2f</td>`, r["in_ton"].(float64)))
			sb.WriteString(`<td style="padding:6px; text-align:right; color:#dc2626;">` + formatRupiahID(float64(r["qty_out"].(int))) + `</td>`)
			sb.WriteString(`<td style="padding:6px; text-align:right; font-weight:bold;">` + formatRupiahID(float64(r["current_stock"].(int))) + `</td>`)
			sb.WriteString("</tr>")
		}

		sb.WriteString(`<tr style="background-color:#f8fafc; font-weight:bold;">`)
		sb.WriteString(`<td colspan="5" style="padding:6px; text-align:right;">TOTAL</td>`)
		sb.WriteString(`<td style="padding:6px; text-align:right;">` + formatRupiahID(float64(data["totalInQty"].(int))) + `</td>`)
		sb.WriteString(fmt.Sprintf(`<td style="padding:6px; text-align:right;">%.2f Ton</td>`, data["totalInTon"].(float64)))
		sb.WriteString(`<td style="padding:6px; text-align:right;">` + formatRupiahID(float64(data["totalOutQty"].(int))) + `</td>`)
		sb.WriteString(`<td style="padding:6px; text-align:right;">` + formatRupiahID(float64(data["totalCurrentStock"].(int))) + `</td>`)
		sb.WriteString(`</tr></tbody></table></body></html>`)

		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=Laporan_Stok_%s_sd_%s.xls", startDate, endDate))
		c.Header("Pragma", "no-cache")
		c.Header("Cache-Control", "must-revalidate, post-check=0, pre-check=0")
		c.Header("Expires", "0")
		c.Data(http.StatusOK, "application/vnd.ms-excel; charset=utf-8", []byte(sb.String()))
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success", "data": data})
}