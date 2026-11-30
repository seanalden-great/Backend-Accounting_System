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

// controllers/inventory_controller.go
package controllers

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"accounting-be/models"
)

type InventoryController struct {
	DB *gorm.DB
}

type AdjustmentInput struct {
	Date        string `json:"date" binding:"required"`
	WarehouseID uint   `json:"warehouse_id" binding:"required,gte=1"`
	ProductSKU  string `json:"product_sku" binding:"required"`
	Type        string `json:"type" binding:"required,oneof=Penambahan Pengurangan"`
	Quantity    int    `json:"quantity" binding:"required,gte=1"`
	Reason      string `json:"reason" binding:"required,max=255"`
}

type TransferStockInput struct {
	Date            string `json:"date" binding:"required"`
	FromWarehouseID uint   `json:"from_warehouse_id" binding:"required,gte=1"`
	ToWarehouseID   uint   `json:"to_warehouse_id" binding:"required,gte=1"`
	ProductSKU      string `json:"product_sku" binding:"required"`
	Quantity        int    `json:"quantity" binding:"required,gte=1"`
	Notes           string `json:"notes" binding:"max=255"`
}

// Cari akun Persediaan (13% fallback 16%) dan HPP (60% fallback 5%), keduanya bukan header
func (ic *InventoryController) findInventoryAccounts(tx *gorm.DB) (models.Account, models.Account) {
	var invAcc, cogsAcc models.Account

	if err := tx.Where("code LIKE ? AND is_header = ?", "13%", false).First(&invAcc).Error; err != nil {
		tx.Where("code LIKE ? AND is_header = ?", "16%", false).First(&invAcc)
	}

	if err := tx.Where("code LIKE ? AND is_header = ?", "60%", false).First(&cogsAcc).Error; err != nil {
		tx.Where("code LIKE ? AND is_header = ?", "5%", false).First(&cogsAcc)
	}

	return invAcc, cogsAcc
}

func (ic *InventoryController) createAdjustmentJournal(
	tx *gorm.DB,
	parsedDate time.Time,
	warehouseID uint,
	sku string,
	adjType string,
	reason string,
	totalValue float64,
) error {
	if totalValue <= 0 {
		return nil
	}

	invAcc, cogsAcc := ic.findInventoryAccounts(tx)
	if invAcc.Code == "" || cogsAcc.Code == "" {
		return nil
	}

	jCode := fmt.Sprintf("ADJ-%s-%s", sku, time.Now().Format("150405"))
	journal := models.Journal{
		Date:        parsedDate,
		Description: fmt.Sprintf("Penyesuaian Stok Gudang ID:%d - %s (%s)", warehouseID, reason, jCode),
		ReferenceNo: jCode,
	}

	if err := tx.Create(&journal).Error; err != nil {
		return err
	}

	if adjType == "Penambahan" {
		if err := tx.Create(&models.JournalEntry{
			JournalID:   journal.ID,
			AccountCode: invAcc.Code,
			Debit:       totalValue,
			Credit:      0,
		}).Error; err != nil {
			return err
		}
		if err := tx.Create(&models.JournalEntry{
			JournalID:   journal.ID,
			AccountCode: cogsAcc.Code,
			Debit:       0,
			Credit:      totalValue,
		}).Error; err != nil {
			return err
		}
	} else {
		if err := tx.Create(&models.JournalEntry{
			JournalID:   journal.ID,
			AccountCode: cogsAcc.Code,
			Debit:       totalValue,
			Credit:      0,
		}).Error; err != nil {
			return err
		}
		if err := tx.Create(&models.JournalEntry{
			JournalID:   journal.ID,
			AccountCode: invAcc.Code,
			Debit:       0,
			Credit:      totalValue,
		}).Error; err != nil {
			return err
		}
	}

	return nil
}

func (ic *InventoryController) deleteRelatedAdjustmentJournal(tx *gorm.DB, warehouseID uint, reason string) error {
	pattern := fmt.Sprintf("Penyesuaian Stok Gudang ID:%d - %s%%", warehouseID, reason)
	var oldJournal models.Journal
	err := tx.Where("description LIKE ?", pattern).Order("id desc").First(&oldJournal).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return err
	}

	if err := tx.Where("journal_id = ?", oldJournal.ID).Delete(&models.JournalEntry{}).Error; err != nil {
		return err
	}
	return tx.Delete(&oldJournal).Error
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

// GET /api/inventory/adjustments
func (ic *InventoryController) GetAdjustments(c *gin.Context) {
	var adjustments []models.StockAdjustment
	if err := ic.DB.Preload("Product").Preload("Warehouse").
		Order("date desc, id desc").
		Find(&adjustments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data penyesuaian stok: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   adjustments,
	})
}

// POST /api/inventory/adjust
func (ic *InventoryController) AdjustStock(c *gin.Context) {
	var input AdjustmentInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak valid: " + err.Error()})
		return
	}

	parsedDate, err := time.Parse("2006-01-02", input.Date)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format tanggal tidak valid (gunakan YYYY-MM-DD)."})
		return
	}

	reason := strings.TrimSpace(input.Reason)
	tx := ic.DB.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memulai transaksi database."})
		return
	}

	var warehouse models.Warehouse
	if err := tx.First(&warehouse, input.WarehouseID).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusNotFound, gin.H{"error": "Gudang tidak ditemukan."})
		return
	}

	var product models.Product
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("sku = ?", input.ProductSKU).
		First(&product).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusNotFound, gin.H{"error": "Produk tidak ditemukan."})
		return
	}

	stockRecord, err := ic.firstOrCreateStock(tx, input.WarehouseID, input.ProductSKU)
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengakses stok gudang: " + err.Error()})
		return
	}

	// Validasi pengurangan stok di gudang terpilih
	if input.Type == "Pengurangan" && stockRecord.Quantity < input.Quantity {
		tx.Rollback()
		c.JSON(http.StatusBadRequest, gin.H{"error": "Stok di gudang tersebut tidak mencukupi untuk dikurangi."})
		return
	}

	totalValue := float64(input.Quantity) * product.HPP

	// 1. Simpan Riwayat Penyesuaian
	adj := models.StockAdjustment{
		Date:        parsedDate,
		WarehouseID: input.WarehouseID,
		ProductSKU:  input.ProductSKU,
		Type:        input.Type,
		Quantity:    input.Quantity,
		Reason:      reason,
		TotalValue:  totalValue,
	}
	if err := tx.Create(&adj).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat penyesuaian stok: " + err.Error()})
		return
	}

	// 2. Update Stok Fisik di Tabel product_stocks
	if input.Type == "Penambahan" {
		stockRecord.Quantity += input.Quantity
	} else {
		stockRecord.Quantity -= input.Quantity
	}
	if err := tx.Save(&stockRecord).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengupdate stok gudang: " + err.Error()})
		return
	}

	// 3. Catat Jurnal Akuntansi (jika totalValue > 0)
	if err := ic.createAdjustmentJournal(tx, parsedDate, input.WarehouseID, product.SKU, input.Type, reason, totalValue); err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat jurnal penyesuaian: " + err.Error()})
		return
	}

	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyelesaikan transaksi: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": "Stok berhasil disesuaikan dan jurnal telah dicatat.",
		"data":    adj,
	})
}

// PUT /api/inventory/:id (Full Edit: Rollback lama -> Terapkan baru -> Update DB)
func (ic *InventoryController) UpdateAdjustment(c *gin.Context) {
	id := c.Param("id")
	var input AdjustmentInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak valid: " + err.Error()})
		return
	}

	parsedDate, err := time.Parse("2006-01-02", input.Date)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format tanggal tidak valid (gunakan YYYY-MM-DD)."})
		return
	}

	reason := strings.TrimSpace(input.Reason)
	tx := ic.DB.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memulai transaksi database."})
		return
	}

	var adj models.StockAdjustment
	if err := tx.First(&adj, id).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusNotFound, gin.H{"error": "Data penyesuaian stok tidak ditemukan."})
		return
	}

	if strings.Contains(adj.Reason, "[MUTASI") {
		tx.Rollback()
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data Mutasi Antar Gudang tidak dapat diedit. Silakan buat form mutasi balik secara manual jika terjadi kesalahan."})
		return
	}

	// ==========================================
	// FASE 1: ROLLBACK DATA & JURNAL LAMA
	// ==========================================
	var oldStock models.ProductStock
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("warehouse_id = ? AND product_sku = ?", adj.WarehouseID, adj.ProductSKU).
		First(&oldStock).Error; err == nil {
		if adj.Type == "Penambahan" {
			oldStock.Quantity -= adj.Quantity
		} else {
			oldStock.Quantity += adj.Quantity
		}
		if err := tx.Save(&oldStock).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal melakukan rollback stok lama."})
			return
		}
	}

	if err := ic.deleteRelatedAdjustmentJournal(tx, adj.WarehouseID, adj.Reason); err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus jurnal lama: " + err.Error()})
		return
	}

	// ==========================================
	// FASE 2: TERAPKAN DATA BARU HASIL EDITAN
	// ==========================================
	var warehouse models.Warehouse
	if err := tx.First(&warehouse, input.WarehouseID).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusNotFound, gin.H{"error": "Gudang tujuan tidak ditemukan."})
		return
	}

	var product models.Product
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("sku = ?", input.ProductSKU).
		First(&product).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusNotFound, gin.H{"error": "Produk tidak ditemukan."})
		return
	}

	newStock, err := ic.firstOrCreateStock(tx, input.WarehouseID, input.ProductSKU)
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengakses stok gudang baru."})
		return
	}

	if input.Type == "Pengurangan" && newStock.Quantity < input.Quantity {
		tx.Rollback()
		c.JSON(http.StatusBadRequest, gin.H{"error": "Stok di gudang tidak mencukupi untuk dikurangi."})
		return
	}

	if input.Type == "Penambahan" {
		newStock.Quantity += input.Quantity
	} else {
		newStock.Quantity -= input.Quantity
	}
	if err := tx.Save(&newStock).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan stok fisik baru."})
		return
	}

	totalValue := float64(input.Quantity) * product.HPP
	if err := ic.createAdjustmentJournal(tx, parsedDate, input.WarehouseID, product.SKU, input.Type, reason, totalValue); err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat jurnal baru: " + err.Error()})
		return
	}

	// ==========================================
	// FASE 3: SIMPAN PERUBAHAN KE DATABASE
	// ==========================================
	adj.Date = parsedDate
	adj.WarehouseID = input.WarehouseID
	adj.ProductSKU = input.ProductSKU
	adj.Type = input.Type
	adj.Quantity = input.Quantity
	adj.Reason = reason
	adj.TotalValue = totalValue

	if err := tx.Save(&adj).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui data penyesuaian."})
		return
	}

	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan perubahan: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Data Stock Opname berhasil diubah secara penuh beserta Jurnalnya.",
		"data":    adj,
	})
}

// DELETE /api/inventory/:id (Rollback Stok & Jurnal)
func (ic *InventoryController) DeleteAdjustment(c *gin.Context) {
	id := c.Param("id")
	tx := ic.DB.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memulai transaksi database."})
		return
	}

	var adj models.StockAdjustment
	if err := tx.First(&adj, id).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusNotFound, gin.H{"error": "Data penyesuaian stok tidak ditemukan."})
		return
	}

	if strings.Contains(adj.Reason, "[MUTASI") {
		tx.Rollback()
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data Mutasi Antar Gudang terenkripsi. Silakan buat form mutasi balik secara manual jika terjadi kesalahan."})
		return
	}

	// 1. Rollback stok fisik di gudang
	var stockRecord models.ProductStock
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("warehouse_id = ? AND product_sku = ?", adj.WarehouseID, adj.ProductSKU).
		First(&stockRecord).Error; err == nil {
		if adj.Type == "Penambahan" {
			stockRecord.Quantity -= adj.Quantity
		} else {
			stockRecord.Quantity += adj.Quantity
		}
		if err := tx.Save(&stockRecord).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal melakukan rollback stok gudang."})
			return
		}
	}

	// 2. Hapus jurnal terkait
	if err := ic.deleteRelatedAdjustmentJournal(tx, adj.WarehouseID, adj.Reason); err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus jurnal terkait."})
		return
	}

	// 3. Hapus catatan penyesuaian
	if err := tx.Delete(&adj).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus data penyesuaian."})
		return
	}

	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyelesaikan pembatalan: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Penyesuaian stok berhasil dibatalkan. Stok dan Jurnal telah dikembalikan seperti semula.",
	})
}

// POST /api/inventory/transfer (Mutasi Antar Gudang - Tanpa Jurnal, TotalValue = 0)
func (ic *InventoryController) TransferStock(c *gin.Context) {
	var input TransferStockInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data mutasi tidak valid: " + err.Error()})
		return
	}

	if input.FromWarehouseID == input.ToWarehouseID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Gudang Asal dan Gudang Tujuan tidak boleh sama."})
		return
	}

	parsedDate, err := time.Parse("2006-01-02", input.Date)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format tanggal tidak valid (gunakan YYYY-MM-DD)."})
		return
	}

	tx := ic.DB.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memulai transaksi mutasi."})
		return
	}

	var fromWh, toWh models.Warehouse
	if err := tx.First(&fromWh, input.FromWarehouseID).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusNotFound, gin.H{"error": "Gudang Asal tidak ditemukan."})
		return
	}
	if err := tx.First(&toWh, input.ToWarehouseID).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusNotFound, gin.H{"error": "Gudang Tujuan tidak ditemukan."})
		return
	}

	var product models.Product
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("sku = ?", input.ProductSKU).
		First(&product).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusNotFound, gin.H{"error": "Produk tidak ditemukan."})
		return
	}

	// 1. Cek & Potong Stok Gudang Asal
	sourceStock, err := ic.firstOrCreateStock(tx, input.FromWarehouseID, input.ProductSKU)
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membaca stok Gudang Asal."})
		return
	}
	if sourceStock.Quantity < input.Quantity {
		tx.Rollback()
		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal: Stok di Gudang Asal tidak mencukupi untuk dipindahkan."})
		return
	}
	sourceStock.Quantity -= input.Quantity
	if err := tx.Save(&sourceStock).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memotong stok Gudang Asal."})
		return
	}

	// 2. Tambah Stok Gudang Tujuan
	destStock, err := ic.firstOrCreateStock(tx, input.ToWarehouseID, input.ProductSKU)
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membaca stok Gudang Tujuan."})
		return
	}
	destStock.Quantity += input.Quantity
	if err := tx.Save(&destStock).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menambah stok Gudang Tujuan."})
		return
	}

	// 3. Catat 2 Baris Riwayat Berlawanan (TotalValue = 0 agar tidak dijurnal)
	sjCode := "TRF-" + time.Now().Format("150405")
	notes := strings.TrimSpace(input.Notes)
	reasonOut := fmt.Sprintf("[MUTASI KELUAR] Ke Gudang ID: %d (SJ: %s) - %s", input.ToWarehouseID, sjCode, notes)
	reasonIn := fmt.Sprintf("[MUTASI MASUK] Dari Gudang ID: %d (SJ: %s) - %s", input.FromWarehouseID, sjCode, notes)

	adjOut := models.StockAdjustment{
		Date:        parsedDate,
		WarehouseID: input.FromWarehouseID,
		ProductSKU:  input.ProductSKU,
		Type:        "Pengurangan",
		Quantity:    input.Quantity,
		Reason:      reasonOut,
		TotalValue:  0,
	}
	adjIn := models.StockAdjustment{
		Date:        parsedDate,
		WarehouseID: input.ToWarehouseID,
		ProductSKU:  input.ProductSKU,
		Type:        "Penambahan",
		Quantity:    input.Quantity,
		Reason:      reasonIn,
		TotalValue:  0,
	}

	if err := tx.Create(&adjOut).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat mutasi keluar."})
		return
	}
	if err := tx.Create(&adjIn).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat mutasi masuk."})
		return
	}

	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyelesaikan mutasi stok: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": "Mutasi antar gudang berhasil! Surat Jalan Internal otomatis dicatat.",
	})
}