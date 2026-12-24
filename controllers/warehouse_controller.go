// // controllers/warehouse_controller.go
// package controllers

// import (
// 	"net/http"
// 	"strings"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"

// 	"accounting-be/models"
// )

// type WarehouseController struct {
// 	DB *gorm.DB
// }

// type WarehouseInput struct {
// 	Code     string `json:"code" binding:"required,max=50"`
// 	Name     string `json:"name" binding:"required,max=100"`
// 	Location string `json:"location"`
// }

// // GET /api/warehouses
// func (wc *WarehouseController) GetWarehouses(c *gin.Context) {
// 	var warehouses []models.Warehouse
// 	if err := wc.DB.Order("code asc").Find(&warehouses).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data gudang: " + err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data":   warehouses,
// 	})
// }

// // POST /api/warehouses
// func (wc *WarehouseController) CreateWarehouse(c *gin.Context) {
// 	var input WarehouseInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Data gudang tidak valid: " + err.Error()})
// 		return
// 	}

// 	code := strings.ToUpper(strings.TrimSpace(input.Code))
// 	name := strings.TrimSpace(input.Name)
// 	location := strings.TrimSpace(input.Location)

// 	var existingCount int64
// 	wc.DB.Model(&models.Warehouse{}).Where("code = ?", code).Count(&existingCount)
// 	if existingCount > 0 {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "Kode Gudang sudah digunakan."})
// 		return
// 	}

// 	warehouse := models.Warehouse{
// 		Code:     code,
// 		Name:     name,
// 		Location: location,
// 	}

// 	if err := wc.DB.Create(&warehouse).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menambahkan gudang: " + err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusCreated, gin.H{
// 		"status":    "success",
// 		"success":   true,
// 		"message":   "Gudang berhasil ditambahkan.",
// 		"warehouse": warehouse,
// 		"data":      warehouse,
// 	})
// }

// // PUT /api/warehouses/:id
// func (wc *WarehouseController) UpdateWarehouse(c *gin.Context) {
// 	id := c.Param("id")
// 	var warehouse models.Warehouse
// 	if err := wc.DB.First(&warehouse, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Gudang tidak ditemukan."})
// 		return
// 	}

// 	var input WarehouseInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Data gudang tidak valid: " + err.Error()})
// 		return
// 	}

// 	code := strings.ToUpper(strings.TrimSpace(input.Code))
// 	name := strings.TrimSpace(input.Name)
// 	location := strings.TrimSpace(input.Location)

// 	var dupCount int64
// 	wc.DB.Model(&models.Warehouse{}).Where("code = ? AND id != ?", code, warehouse.ID).Count(&dupCount)
// 	if dupCount > 0 {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "Kode Gudang sudah digunakan oleh gudang lain."})
// 		return
// 	}

// 	warehouse.Code = code
// 	warehouse.Name = name
// 	warehouse.Location = location

// 	if err := wc.DB.Save(&warehouse).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui data gudang: " + err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "Data gudang berhasil diperbarui.",
// 		"data":    warehouse,
// 	})
// }

// // DELETE /api/warehouses/:id
// func (wc *WarehouseController) DeleteWarehouse(c *gin.Context) {
// 	id := c.Param("id")
// 	var warehouse models.Warehouse
// 	if err := wc.DB.First(&warehouse, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Gudang tidak ditemukan."})
// 		return
// 	}

// 	// Proteksi 1: Gudang Utama bawaan sistem (ID 1) tidak boleh dihapus
// 	if warehouse.ID == 1 {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Gudang Utama tidak dapat dihapus dari sistem."})
// 		return
// 	}

// 	// Proteksi 2: Jangan izinkan hapus jika masih ada sisa stok fisik (> 0)
// 	var stockCount int64
// 	wc.DB.Model(&models.ProductStock{}).
// 		Where("warehouse_id = ? AND quantity > 0", warehouse.ID).
// 		Count(&stockCount)

// 	if stockCount > 0 {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Gudang tidak dapat dihapus karena masih menyimpan sisa stok barang fisik."})
// 		return
// 	}

// 	if err := wc.DB.Delete(&warehouse).Error; err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menghapus gudang karena masih terkait dengan data riwayat penyesuaian atau transaksi."})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "Gudang berhasil dihapus.",
// 	})
// }

// controllers/warehouse_controller.go
package controllers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type WarehouseController struct {
	DB *gorm.DB
}

type WarehouseInput struct {
	Code     string `json:"code" binding:"required,max=50"`
	Name     string `json:"name" binding:"required,max=150"`
	Location string `json:"location" binding:"omitempty,max=255"`
	PicName  string `json:"pic_name" binding:"omitempty,max=100"`
}

type warehouseDTO struct {
	ID       uint    `json:"id" gorm:"column:id"`
	Code     string  `json:"code" gorm:"column:code"`
	Name     string  `json:"name" gorm:"column:name"`
	Location *string `json:"location" gorm:"column:location"`
	PicName  *string `json:"pic_name" gorm:"column:pic_name"`
}

// GET /api/warehouses
func (wc *WarehouseController) GetWarehouses(c *gin.Context) {
	warehouses := make([]warehouseDTO, 0)
	if err := wc.DB.Table("warehouses").
		Select("id, code, name, location, pic_name").
		Order("id ASC").
		Scan(&warehouses).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal mengambil data gudang: " + err.Error(),
			"error":   "Gagal mengambil data gudang: " + err.Error(),
		})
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
		msg := "Data gudang tidak valid: " + err.Error()
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": msg,
			"error":   msg,
		})
		return
	}

	code := strings.ToUpper(strings.TrimSpace(input.Code))
	name := strings.TrimSpace(input.Name)

	var existingCount int64
	wc.DB.Table("warehouses").Where("code = ?", code).Count(&existingCount)
	if existingCount > 0 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"status":  "error",
			"message": "Kode Gudang sudah digunakan.",
			"error":   "Kode Gudang sudah digunakan.",
		})
		return
	}

	now := time.Now()
	record := map[string]interface{}{
		"code":       code,
		"name":       name,
		"location":   nullableTrimmedString(input.Location),
		"pic_name":   nullableTrimmedString(input.PicName),
		"created_at": now,
		"updated_at": now,
	}

	if err := wc.DB.Table("warehouses").Create(&record).Error; err != nil {
		msg := "Gagal menambahkan gudang: " + err.Error()
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": msg,
			"error":   msg,
		})
		return
	}

	var created warehouseDTO
	wc.DB.Table("warehouses").
		Select("id, code, name, location, pic_name").
		Order("id DESC").
		First(&created)

	c.JSON(http.StatusCreated, gin.H{
		"status":    "success",
		"message":   "Gudang berhasil ditambahkan.",
		"data":      created,
		"warehouse": created,
	})
}

// PUT /api/warehouses/:id
func (wc *WarehouseController) UpdateWarehouse(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "ID gudang tidak valid.",
			"error":   "ID gudang tidak valid.",
		})
		return
	}

	var existing warehouseDTO
	if err := wc.DB.Table("warehouses").
		Select("id, code, name, location, pic_name").
		Where("id = ?", id).
		First(&existing).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Gudang tidak ditemukan.",
			"error":   "Gudang tidak ditemukan.",
		})
		return
	}

	var input WarehouseInput
	if err := c.ShouldBindJSON(&input); err != nil {
		msg := "Data gudang tidak valid: " + err.Error()
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": msg,
			"error":   msg,
		})
		return
	}

	code := strings.ToUpper(strings.TrimSpace(input.Code))
	name := strings.TrimSpace(input.Name)

	var dupCount int64
	wc.DB.Table("warehouses").Where("code = ? AND id != ?", code, id).Count(&dupCount)
	if dupCount > 0 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"status":  "error",
			"message": "Kode Gudang sudah digunakan oleh gudang lain.",
			"error":   "Kode Gudang sudah digunakan oleh gudang lain.",
		})
		return
	}

	updates := map[string]interface{}{
		"code":       code,
		"name":       name,
		"location":   nullableTrimmedString(input.Location),
		"pic_name":   nullableTrimmedString(input.PicName),
		"updated_at": time.Now(),
	}

	if err := wc.DB.Table("warehouses").Where("id = ?", id).Updates(updates).Error; err != nil {
		msg := "Gagal memperbarui data gudang: " + err.Error()
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": msg,
			"error":   msg,
		})
		return
	}

	var updated warehouseDTO
	wc.DB.Table("warehouses").
		Select("id, code, name, location, pic_name").
		Where("id = ?", id).
		First(&updated)

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Data gudang berhasil diperbarui.",
		"data":    updated,
	})
}

// DELETE /api/warehouses/:id
func (wc *WarehouseController) DeleteWarehouse(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "ID gudang tidak valid.",
			"error":   "ID gudang tidak valid.",
		})
		return
	}

	// Proteksi 1: Gudang Bawaan (ID 1) tidak dapat dihapus
	if id == 1 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"status":  "error",
			"message": "Gudang Bawaan tidak dapat dihapus.",
			"error":   "Gudang Bawaan tidak dapat dihapus.",
		})
		return
	}

	var existing warehouseDTO
	if err := wc.DB.Table("warehouses").Select("id, code, name").Where("id = ?", id).First(&existing).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Gudang tidak ditemukan.",
			"error":   "Gudang tidak ditemukan.",
		})
		return
	}

	// Proteksi 2: Jangan izinkan hapus jika masih ada sisa stok barang (> 0)
	var stockCheck struct {
		ID uint
	}
	if err := wc.DB.Table("product_stocks").
		Select("id").
		Where("warehouse_id = ? AND quantity > 0", id).
		Limit(1).
		First(&stockCheck).Error; err == nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"status":  "error",
			"message": "Gagal: Gudang ini masih memiliki sisa stok barang.",
			"error":   "Gagal: Gudang ini masih memiliki sisa stok barang.",
		})
		return
	}

	if err := wc.DB.Table("warehouses").Where("id = ?", id).Delete(nil).Error; err != nil {
		msg := "Gagal menghapus gudang karena masih terkait dengan data riwayat penyesuaian atau transaksi."
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"status":  "error",
			"message": msg,
			"error":   msg,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Gudang berhasil dihapus.",
	})
}