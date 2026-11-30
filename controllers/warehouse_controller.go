// controllers/warehouse_controller.go
package controllers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"accounting-be/models"
)

type WarehouseController struct {
	DB *gorm.DB
}

type WarehouseInput struct {
	Code     string `json:"code" binding:"required,max=50"`
	Name     string `json:"name" binding:"required,max=100"`
	Location string `json:"location"`
}

// GET /api/warehouses
func (wc *WarehouseController) GetWarehouses(c *gin.Context) {
	var warehouses []models.Warehouse
	if err := wc.DB.Order("code asc").Find(&warehouses).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data gudang: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   warehouses,
	})
}

// POST /api/warehouses
func (wc *WarehouseController) CreateWarehouse(c *gin.Context) {
	var input WarehouseInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data gudang tidak valid: " + err.Error()})
		return
	}

	code := strings.ToUpper(strings.TrimSpace(input.Code))
	name := strings.TrimSpace(input.Name)
	location := strings.TrimSpace(input.Location)

	var existingCount int64
	wc.DB.Model(&models.Warehouse{}).Where("code = ?", code).Count(&existingCount)
	if existingCount > 0 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "Kode Gudang sudah digunakan."})
		return
	}

	warehouse := models.Warehouse{
		Code:     code,
		Name:     name,
		Location: location,
	}

	if err := wc.DB.Create(&warehouse).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menambahkan gudang: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":    "success",
		"success":   true,
		"message":   "Gudang berhasil ditambahkan.",
		"warehouse": warehouse,
		"data":      warehouse,
	})
}

// PUT /api/warehouses/:id
func (wc *WarehouseController) UpdateWarehouse(c *gin.Context) {
	id := c.Param("id")
	var warehouse models.Warehouse
	if err := wc.DB.First(&warehouse, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Gudang tidak ditemukan."})
		return
	}

	var input WarehouseInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data gudang tidak valid: " + err.Error()})
		return
	}

	code := strings.ToUpper(strings.TrimSpace(input.Code))
	name := strings.TrimSpace(input.Name)
	location := strings.TrimSpace(input.Location)

	var dupCount int64
	wc.DB.Model(&models.Warehouse{}).Where("code = ? AND id != ?", code, warehouse.ID).Count(&dupCount)
	if dupCount > 0 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "Kode Gudang sudah digunakan oleh gudang lain."})
		return
	}

	warehouse.Code = code
	warehouse.Name = name
	warehouse.Location = location

	if err := wc.DB.Save(&warehouse).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui data gudang: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Data gudang berhasil diperbarui.",
		"data":    warehouse,
	})
}

// DELETE /api/warehouses/:id
func (wc *WarehouseController) DeleteWarehouse(c *gin.Context) {
	id := c.Param("id")
	var warehouse models.Warehouse
	if err := wc.DB.First(&warehouse, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Gudang tidak ditemukan."})
		return
	}

	// Proteksi 1: Gudang Utama bawaan sistem (ID 1) tidak boleh dihapus
	if warehouse.ID == 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Gudang Utama tidak dapat dihapus dari sistem."})
		return
	}

	// Proteksi 2: Jangan izinkan hapus jika masih ada sisa stok fisik (> 0)
	var stockCount int64
	wc.DB.Model(&models.ProductStock{}).
		Where("warehouse_id = ? AND quantity > 0", warehouse.ID).
		Count(&stockCount)

	if stockCount > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Gudang tidak dapat dihapus karena masih menyimpan sisa stok barang fisik."})
		return
	}

	if err := wc.DB.Delete(&warehouse).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menghapus gudang karena masih terkait dengan data riwayat penyesuaian atau transaksi."})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Gudang berhasil dihapus.",
	})
}