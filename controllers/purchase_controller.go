// // controllers/purchase_controller.go
// package controllers

// import (
// 	"net/http"
// 	"time"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"

// 	"accounting-be/models"
// )

// type PurchaseController struct {
// 	DB *gorm.DB
// }

// // Format JSON yang diharapkan dari Frontend
// type PurchaseItemInput struct {
// 	ProductSKU string  `json:"product_sku" binding:"required"`
// 	Quantity   int     `json:"quantity" binding:"required,min=1"`
// 	Price      float64 `json:"price" binding:"required,min=0"`
// }

// type PurchaseInput struct {
// 	Date        string              `json:"date" binding:"required"`
// 	DueDate     string              `json:"due_date"`
// 	ReferenceNo string              `json:"reference_no"`
// 	ContactID   uint                `json:"contact_id" binding:"required"`
// 	Notes       string              `json:"notes"`
// 	Items       []PurchaseItemInput `json:"items" binding:"required,min=1"`
// }

// // POST /api/purchases
// func (pc *PurchaseController) CreatePurchase(c *gin.Context) {
// 	var input PurchaseInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
// 		return
// 	}

// 	parsedDate, err := time.Parse("2006-01-02", input.Date)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format tanggal tidak valid, gunakan YYYY-MM-DD"})
// 		return
// 	}

// 	var parsedDueDate time.Time
// 	if input.DueDate != "" {
// 		parsedDueDate, _ = time.Parse("2006-01-02", input.DueDate)
// 	} else {
// 		parsedDueDate = parsedDate // Default disamakan dengan tanggal nota
// 	}

// 	// Mulai Transaksi Database
// 	tx := pc.DB.Begin()

// 	// 1. Simpan Header (Nilai Total di-set 0 dulu)
// 	purchase := models.Purchase{
// 		Date:        parsedDate,
// 		DueDate:     parsedDueDate,
// 		ReferenceNo: input.ReferenceNo,
// 		ContactID:   input.ContactID,
// 		Status:      "Pesanan", // Default Fase Awal
// 		Notes:       input.Notes,
// 		Total:       0, 
// 	}

// 	if err := tx.Create(&purchase).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan header pesanan"})
// 		return
// 	}

// 	// 2. Simpan Detail Item sekaligus menghitung Grand Total
// 	var grandTotal float64
// 	for _, itemInput := range input.Items {
// 		subTotal := float64(itemInput.Quantity) * itemInput.Price
// 		grandTotal += subTotal

// 		purchaseItem := models.PurchaseItem{
// 			PurchaseID: purchase.ID,
// 			ProductSKU: itemInput.ProductSKU,
// 			Quantity:   itemInput.Quantity,
// 			Price:      itemInput.Price,
// 			SubTotal:   subTotal,
// 		}

// 		if err := tx.Create(&purchaseItem).Error; err != nil {
// 			tx.Rollback()
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan detail pesanan: " + itemInput.ProductSKU})
// 			return
// 		}
// 	}

// 	// 3. Perbarui Nilai Total di Header
// 	if err := tx.Model(&purchase).Update("Total", grandTotal).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengupdate total pesanan"})
// 		return
// 	}

// 	// Selesaikan Transaksi
// 	tx.Commit()

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "Pesanan Pembelian (PO) berhasil dibuat",
// 	})
// }

// // GET /api/purchases (Menyediakan filter ?status=Pesanan)
// func (pc *PurchaseController) GetPurchases(c *gin.Context) {
// 	var purchases []models.Purchase
	
// 	// Tarik semua relasi secara otomatis agar JSON komplit
// 	query := pc.DB.Preload("Contact").
// 		Preload("Items").
// 		Preload("Items.Product").
// 		Preload("PaymentAccount").
// 		Order("date desc, id desc")

// 	status := c.Query("status")
// 	if status != "" {
// 		query = query.Where("status = ?", status)
// 	}

// 	if err := query.Find(&purchases).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data pembelian"})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{"status": "success", "data": purchases})
// }

// func (pc *PurchaseController) ReceivePurchase(c *gin.Context) {
// 	id := c.Param("id")
// 	var purchase models.Purchase

// 	// Tarik data Header beserta Detail Item-nya
// 	if err := pc.DB.Preload("Items").First(&purchase, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Pesanan tidak ditemukan"})
// 		return
// 	}

// 	// Validasi status
// 	if purchase.Status != "Pesanan" {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Pesanan ini sudah diproses atau dibatalkan"})
// 		return
// 	}

// 	// Mulai Transaksi
// 	tx := pc.DB.Begin()

// 	// 1. Ubah Status Header menjadi Pengiriman
// 	purchase.Status = "Pengiriman"
// 	if err := tx.Save(&purchase).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengupdate status pesanan"})
// 		return
// 	}

// 	// 2. Loop setiap barang, lalu Update Stok & Kalkulasi HPP (Moving Average)
// 	for _, item := range purchase.Items {
// 		var product models.Product
// 		if err := tx.Where("sku = ?", item.ProductSKU).First(&product).Error; err != nil {
// 			tx.Rollback()
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Produk tidak ditemukan: " + item.ProductSKU})
// 			return
// 		}

// 		// Rumus Moving Average HPP:
// 		// HPP Baru = ((Stok Lama * HPP Lama) + (Qty Datang * Harga Beli Datang)) / (Stok Lama + Qty Datang)
// 		oldTotalValue := float64(product.Stock) * product.HPP
// 		newIncomingValue := float64(item.Quantity) * item.Price
// 		newTotalStock := product.Stock + item.Quantity

// 		var newHPP float64
// 		if newTotalStock > 0 {
// 			newHPP = (oldTotalValue + newIncomingValue) / float64(newTotalStock)
// 		}

// 		// Update Master Produk
// 		product.Stock = newTotalStock
// 		product.HPP = newHPP
// 		product.BuyPrice = item.Price // Update referensi harga beli terakhir

// 		if err := tx.Save(&product).Error; err != nil {
// 			tx.Rollback()
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengupdate stok produk: " + product.SKU})
// 			return
// 		}
// 	}

// 	// Commit Transaksi
// 	tx.Commit()

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success", 
// 		"message": "Barang berhasil diterima, Stok & HPP telah diperbarui otomatis!",
// 	})
// }

// type BillInput struct {
// 	DueDate string `json:"due_date" binding:"required"`
// 	PaymentAccount string `json:"payment_account" binding:"required"` // Tambahan: Menerima kode bank dari frontend
// }

// // PUT /api/purchases/:id/bill
// // func (pc *PurchaseController) CreateBill(c *gin.Context) {
// // 	id := c.Param("id")
// // 	var input BillInput
// // 	if err := c.ShouldBindJSON(&input); err != nil {
// // 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format tanggal jatuh tempo tidak valid"})
// // 		return
// // 	}

// // 	parsedDueDate, err := time.Parse("2006-01-02", input.DueDate)
// // 	if err != nil {
// // 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format tanggal salah, gunakan YYYY-MM-DD"})
// // 		return
// // 	}

// // 	var purchase models.Purchase
// // 	if err := pc.DB.Preload("Items").First(&purchase, id).Error; err != nil {
// // 		c.JSON(http.StatusNotFound, gin.H{"error": "Data pengiriman pembelian tidak ditemukan"})
// // 		return
// // 	}

// // 	if purchase.Status != "Pengiriman" {
// // 		c.JSON(http.StatusBadRequest, gin.H{"error": "Hanya dokumen dengan status 'Pengiriman' yang dapat dibuatkan tagihan"})
// // 		return
// // 	}

// // 	tx := pc.DB.Begin()

// // 	// 1. Update Status dan Tanggal Jatuh Tempo Header
// // 	purchase.Status = "Tagihan"
// // 	purchase.DueDate = parsedDueDate
// // 	if err := tx.Save(&purchase).Error; err != nil {
// // 		tx.Rollback()
// // 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengupdate status tagihan"})
// // 		return
// // 	}

// // 	// 2. Otomatis Buat Jurnal Akuntansi (Double-Entry)
// // 	// Cari Akun Persediaan (Biasanya kode berawalan '113' atau sesuaikan CoA Anda) dan Utang Usaha ('211')
// // 	// var inventoryAccount models.Account
// // 	// var apAccount models.Account

// // 	// tx.Where("code LIKE ?", "160%").First(&inventoryAccount) // Persediaan
// // 	// if inventoryAccount.Code == "" {
// // 	// 	tx.Where("code LIKE ?", "11%").First(&inventoryAccount) // Fallback ke aset lancar jika tidak ketemu
// // 	// }
// // 	// tx.Where("code LIKE ?", "310%").First(&apAccount)         // Utang Usaha

// // 	// if inventoryAccount.Code == "" || apAccount.Code == "" {
// // 	// 	tx.Rollback()
// // 	// 	c.JSON(http.StatusInternalServerError, gin.H{"error": "Akun Persediaan atau Utang Usaha belum dikonfigurasi di CoA"})
// // 	// 	return
// // 	// }
	
// // 	// 2. Otomatis Buat Jurnal Akuntansi (Double-Entry)
// // 	var inventoryAccount models.Account
// // 	var apAccount models.Account

// // 	// PERBAIKAN: Cari berdasarkan awalan 16% DAN wajib is_header = false (Akun Detail)
// // 	tx.Where("code LIKE ? AND is_header = ?", "16%", false).First(&inventoryAccount) // Persediaan
// // 	if inventoryAccount.Code == "" {
// // 		tx.Where("code LIKE ? AND is_header = ?", "11%", false).First(&inventoryAccount) // Fallback
// // 	}
	
// // 	// PERBAIKAN: Cari berdasarkan awalan 31% DAN wajib is_header = false (Akun Detail)
// // 	tx.Where("code LIKE ? AND is_header = ?", "31%", false).First(&apAccount)         // Utang Usaha

// // 	if inventoryAccount.Code == "" || apAccount.Code == "" {
// // 		tx.Rollback()
// // 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Akun Persediaan atau Utang Usaha (Detail) belum dikonfigurasi di CoA"})
// // 		return
// // 	}

// // 	// journalCode := "BILL-" + time.Now().Format("20060102") + "-" + id
// // 	// journal := models.Journal{
// // 	// 	Date:        time.Now(),
// // 	// 	Description: "Tagihan Pembelian dari PO #" + id + " (Ref: " + purchase.ReferenceNo + ")",
// // 	// 	Reference:   journalCode,
// // 	// }
	
// // 	journalCode := "BILL-" + time.Now().Format("20060102") + "-" + id
// // 	journal := models.Journal{
// // 		Date:        time.Now(),
// // 		// Masukkan journalCode ke dalam Description
// // 		Description: "Tagihan Pembelian dari PO #" + id + " (Ref: " + purchase.ReferenceNo + ") - " + journalCode, 
// // 	}

// // 	if err := tx.Create(&journal).Error; err != nil {
// // 		tx.Rollback()
// // 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat jurnal akuntansi"})
// // 		return
// // 	}

// // 	entries := []models.JournalEntry{
// // 		{JournalID: journal.ID, AccountCode: inventoryAccount.Code, Debit: purchase.Total, Credit: 0},
// // 		{JournalID: journal.ID, AccountCode: apAccount.Code, Debit: 0, Credit: purchase.Total},
// // 	}

// // 	for _, entry := range entries {
// // 		if err := tx.Create(&entry).Error; err != nil {
// // 			tx.Rollback()
// // 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat rincian jurnal"})
// // 			return
// // 		}
// // 	}

// // 	tx.Commit()
// // 	c.JSON(http.StatusOK, gin.H{
// // 		"status":  "success",
// // 		"message": "Tagihan Pembelian berhasil diterbitkan & Jurnal Akuntansi otomatis tercatat!",
// // 	})
// // }

// // PUT /api/purchases/:id/bill
// // func (pc *PurchaseController) CreateBill(c *gin.Context) {
// // 	id := c.Param("id")
// // 	var input BillInput
// // 	if err := c.ShouldBindJSON(&input); err != nil {
// // 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format input tagihan tidak valid"})
// // 		return
// // 	}

// // 	parsedDueDate, err := time.Parse("2006-01-02", input.DueDate)
// // 	if err != nil {
// // 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format tanggal salah, gunakan YYYY-MM-DD"})
// // 		return
// // 	}

// // 	var purchase models.Purchase
// // 	if err := pc.DB.Preload("Items").First(&purchase, id).Error; err != nil {
// // 		c.JSON(http.StatusNotFound, gin.H{"error": "Data pengiriman pembelian tidak ditemukan"})
// // 		return
// // 	}

// // 	if purchase.Status != "Pengiriman" {
// // 		c.JSON(http.StatusBadRequest, gin.H{"error": "Hanya dokumen dengan status 'Pengiriman' yang dapat dibuatkan tagihan"})
// // 		return
// // 	}

// // 	tx := pc.DB.Begin()

// // 	// 1. Update Status dan Tanggal Jatuh Tempo Header
// // 	purchase.Status = "Tagihan"
// // 	purchase.DueDate = parsedDueDate
// // 	purchase.PaymentAccountCode = &input.PaymentAccount
// // 	if err := tx.Save(&purchase).Error; err != nil {
// // 		tx.Rollback()
// // 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengupdate status tagihan"})
// // 		return
// // 	}

// // 	// 2. Otomatis Buat Jurnal Akuntansi (Debit: Persediaan, Kredit: Bank)
// // 	var inventoryAccount models.Account
// // 	var bankAccount models.Account

// // 	// Cari Akun Persediaan
// // 	tx.Where("code LIKE ? AND is_header = ?", "16%", false).First(&inventoryAccount)
// // 	if inventoryAccount.Code == "" {
// // 		tx.Where("code LIKE ? AND is_header = ?", "11%", false).First(&inventoryAccount)
// // 	}
	
// // 	// Cari Akun Bank berdasarkan pilihan di Frontend
// // 	tx.Where("code = ? AND is_header = ?", input.PaymentAccount, false).First(&bankAccount)

// // 	if inventoryAccount.Code == "" || bankAccount.Code == "" {
// // 		tx.Rollback()
// // 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Akun Persediaan atau Akun Bank tidak ditemukan di sistem"})
// // 		return
// // 	}

// // 	journalCode := "BILL-" + time.Now().Format("20060102") + "-" + id
// // 	journal := models.Journal{
// // 		Date:        time.Now(),
// // 		Description: "Pembayaran Tagihan PO #" + id + " (Ref: " + purchase.ReferenceNo + ") - " + journalCode, 
// // 	}

// // 	if err := tx.Create(&journal).Error; err != nil {
// // 		tx.Rollback()
// // 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat jurnal akuntansi"})
// // 		return
// // 	}

// // 	// Debit: Persediaan (Barang Masuk) | Kredit: Bank (Uang Keluar)
// // 	entries := []models.JournalEntry{
// // 		{JournalID: journal.ID, AccountCode: inventoryAccount.Code, Debit: purchase.Total, Credit: 0},
// // 		{JournalID: journal.ID, AccountCode: bankAccount.Code, Debit: 0, Credit: purchase.Total},
// // 	}

// // 	for _, entry := range entries {
// // 		if err := tx.Create(&entry).Error; err != nil {
// // 			tx.Rollback()
// // 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat rincian jurnal"})
// // 			return
// // 		}
// // 	}

// // 	tx.Commit()
// // 	c.JSON(http.StatusOK, gin.H{
// // 		"status":  "success",
// // 		"message": "Tagihan Pembelian lunas dibayar & Jurnal Kas Keluar otomatis tercatat!",
// // 	})
// // }

// // PUT /api/purchases/:id/bill
// func (pc *PurchaseController) CreateBill(c *gin.Context) {
// 	id := c.Param("id")
// 	var input BillInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format input tagihan tidak valid"})
// 		return
// 	}

// 	parsedDueDate, err := time.Parse("2006-01-02", input.DueDate)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format tanggal salah, gunakan YYYY-MM-DD"})
// 		return
// 	}

// 	var purchase models.Purchase
// 	if err := pc.DB.Preload("Items").First(&purchase, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Data pengiriman pembelian tidak ditemukan"})
// 		return
// 	}

// 	if purchase.Status != "Pengiriman" {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Hanya dokumen dengan status 'Pengiriman' yang dapat dibuatkan tagihan"})
// 		return
// 	}

// 	tx := pc.DB.Begin()

// 	purchase.Status = "Tagihan"
// 	purchase.DueDate = parsedDueDate
// 	purchase.PaymentAccountCode = &input.PaymentAccount
// 	if err := tx.Save(&purchase).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengupdate status tagihan"})
// 		return
// 	}

// 	// === PERBAIKAN: Cari Akun Persediaan (13%) dan Bank ===
// 	var inventoryAccount models.Account
// 	var bankAccount models.Account

// 	// Sesuai Excel CoA: 130 adalah Persediaan Induk, 131 adalah Persediaan Gula (is_header = false)
// 	tx.Where("code LIKE ? AND is_header = ?", "13%", false).First(&inventoryAccount)
	
// 	// Cari Akun Bank berdasarkan pilihan di Frontend (Kas atau Bank: Awalan 10 atau 11)
// 	tx.Where("code = ? AND is_header = ?", input.PaymentAccount, false).First(&bankAccount)

// 	if inventoryAccount.Code == "" {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Akun Persediaan Detail (Awalan 13) belum ada di Chart of Accounts!"})
// 		return
// 	}
// 	if bankAccount.Code == "" {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Akun Bank pembayar tidak valid atau merupakan akun Induk!"})
// 		return
// 	}

// 	journalCode := "BILL-" + time.Now().Format("20060102") + "-" + id
// 	journal := models.Journal{
// 		Date:        time.Now(),
// 		Description: "Pembayaran Tunai PO #" + id + " (Ref: " + purchase.ReferenceNo + ") - " + journalCode, 
// 	}

// 	if err := tx.Create(&journal).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat jurnal akuntansi"})
// 		return
// 	}

// 	// JURNAL STANDAR AKUNTANSI PEMBELIAN:
// 	// Debit: Persediaan (Bertambah) | Kredit: Kas/Bank (Berkurang)
// 	entries := []models.JournalEntry{
// 		{JournalID: journal.ID, AccountCode: inventoryAccount.Code, Debit: purchase.Total, Credit: 0},
// 		{JournalID: journal.ID, AccountCode: bankAccount.Code, Debit: 0, Credit: purchase.Total},
// 	}

// 	for _, entry := range entries {
// 		if err := tx.Create(&entry).Error; err != nil {
// 			tx.Rollback()
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat rincian jurnal"})
// 			return
// 		}
// 	}

// 	tx.Commit()
// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "Pembelian berhasil dilunasi & Jurnal (Debit Persediaan, Kredit Bank) tercatat!",
// 	})
// }

// // controllers/purchase_controller.go
// package controllers

// import (
// 	"fmt"
// 	"net/http"
// 	"strconv"
// 	"strings"
// 	"time"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"

// 	"accounting-be/models"
// )

// type PurchaseController struct {
// 	DB *gorm.DB
// }

// func (pc *PurchaseController) generateDocNumber(docType string, date time.Time) string {
// 	month := int(date.Month())
// 	year := date.Year()
// 	suffix := fmt.Sprintf("/%s/MPM/%s/%d", docType, romanMonths[date.Month()], year)

// 	var latestRef string
// 	if docType == "PO" || docType == "RFQ" {
// 		pc.DB.Model(&models.Purchase{}).
// 			Select("reference_no").
// 			Where("YEAR(date) = ? AND MONTH(date) = ? AND reference_no LIKE ?", year, month, "%"+suffix).
// 			Order("id DESC").
// 			Limit(1).
// 			Scan(&latestRef)
// 	} else {
// 		pc.DB.Model(&models.Journal{}).
// 			Select("reference_no").
// 			Where("YEAR(date) = ? AND MONTH(date) = ? AND reference_no LIKE ?", year, month, "%"+suffix).
// 			Order("id DESC").
// 			Limit(1).
// 			Scan(&latestRef)
// 	}

// 	nextSeq := 1
// 	if latestRef != "" {
// 		parts := strings.Split(latestRef, "/")
// 		if len(parts) > 0 {
// 			if n, err := strconv.Atoi(parts[0]); err == nil {
// 				nextSeq = n + 1
// 			}
// 		}
// 	}

// 	return fmt.Sprintf("%03d%s", nextSeq, suffix)
// }

// func (pc *PurchaseController) findDetailAccount(tx *gorm.DB, prefixes ...string) models.Account {
// 	var acc models.Account
// 	for _, p := range prefixes {
// 		if err := tx.Where("code LIKE ? AND is_header = ?", p, false).First(&acc).Error; err == nil && acc.Code != "" {
// 			return acc
// 		}
// 	}
// 	return acc
// }

// // GET /api/purchases
// func (pc *PurchaseController) GetPurchases(c *gin.Context) {
// 	var purchases []models.Purchase
// 	query := pc.DB.Preload("Contact").
// 		Preload("Items").
// 		Preload("Items.Product").
// 		Preload("PaymentAccount").
// 		Order("date desc, id desc")

// 	if status := c.Query("status"); status != "" {
// 		query = query.Where("status = ?", status)
// 	}

// 	if err := query.Find(&purchases).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data pembelian"})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":        "success",
// 		"data":          purchases,
// 		"nextDocNumber": pc.generateDocNumber("PO", time.Now()),
// 	})
// }

// type PurchaseItemInput struct {
// 	ProductSKU string  `json:"product_sku" binding:"required"`
// 	Quantity   int     `json:"quantity" binding:"required,min=1"`
// 	Price      float64 `json:"price" binding:"required,min=0"`
// 	TaxRate    int     `json:"tax_rate"`
// }

// type PurchaseInput struct {
// 	Date      string              `json:"date" binding:"required"`
// 	DueDate   string              `json:"due_date"`
// 	ContactID uint                `json:"contact_id" binding:"required"`
// 	Notes     string              `json:"notes"`
// 	Action    string              `json:"action"` // "quotation" (RFQ) atau "po"
// 	Items     []PurchaseItemInput `json:"items" binding:"required,min=1"`
// }

// // POST /api/purchases
// func (pc *PurchaseController) CreatePurchase(c *gin.Context) {
// 	var input PurchaseInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
// 		return
// 	}

// 	parsedDate, err := time.Parse("2006-01-02", input.Date)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format tanggal tidak valid, gunakan YYYY-MM-DD"})
// 		return
// 	}
// 	parsedDueDate := parsedDate
// 	if input.DueDate != "" {
// 		if d, err := time.Parse("2006-01-02", input.DueDate); err == nil {
// 			parsedDueDate = d
// 		}
// 	}

// 	prefix := "PO"
// 	status := "Menunggu Persetujuan"
// 	if input.Action == "quotation" {
// 		prefix = "RFQ"
// 		status = "Penawaran"
// 	}

// 	refNo := pc.generateDocNumber(prefix, parsedDate)
// 	tx := pc.DB.Begin()

// 	purchase := models.Purchase{
// 		Date:        parsedDate,
// 		DueDate:     parsedDueDate,
// 		ReferenceNo: refNo,
// 		ContactID:   input.ContactID,
// 		Status:      status,
// 		Notes:       input.Notes,
// 	}

// 	if err := tx.Create(&purchase).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan dokumen pembelian"})
// 		return
// 	}

// 	var grandTotal, grandTax float64
// 	for _, item := range input.Items {
// 		dpp := float64(item.Quantity) * item.Price
// 		taxAmount := dpp * (float64(item.TaxRate) / 100.0)
// 		subTotal := dpp + taxAmount

// 		grandTax += taxAmount
// 		grandTotal += subTotal

// 		purchaseItem := models.PurchaseItem{
// 			PurchaseID: purchase.ID,
// 			ProductSKU: item.ProductSKU,
// 			Quantity:   item.Quantity,
// 			Price:      item.Price,
// 			TaxRate:    item.TaxRate,
// 			TaxAmount:  taxAmount,
// 			SubTotal:   subTotal,
// 		}
// 		if err := tx.Create(&purchaseItem).Error; err != nil {
// 			tx.Rollback()
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan detail item pembelian"})
// 			return
// 		}
// 	}

// 	if err := tx.Model(&purchase).Updates(map[string]interface{}{
// 		"total":     grandTotal,
// 		"total_tax": grandTax,
// 	}).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui total pembelian"})
// 		return
// 	}

// 	tx.Commit()
// 	msg := "Pesanan Pembelian (PO)"
// 	if input.Action == "quotation" {
// 		msg = "Draf Permintaan (RFQ)"
// 	}
// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": fmt.Sprintf("Dokumen %s berhasil dibuat dengan nomor: %s", msg, refNo),
// 		"data":    purchase,
// 	})
// }

// // POST /api/purchases/:id/convert (RFQ -> Menunggu Persetujuan)
// func (pc *PurchaseController) ConvertToPO(c *gin.Context) {
// 	id := c.Param("id")
// 	var purchase models.Purchase
// 	if err := pc.DB.First(&purchase, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Dokumen tidak ditemukan"})
// 		return
// 	}
// 	if purchase.Status != "Penawaran" {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Hanya dokumen draf Penawaran (RFQ) yang dapat diubah ke PO"})
// 		return
// 	}

// 	refNo := pc.generateDocNumber("PO", time.Now())
// 	purchase.Status = "Menunggu Persetujuan"
// 	purchase.ReferenceNo = refNo
// 	purchase.Notes = strings.TrimSpace(purchase.Notes + "\n[Sistem] Harga disepakati Supplier. Diubah dari Draf Penawaran (RFQ) ke PO pada " + time.Now().Format("02/01/2006"))

// 	pc.DB.Save(&purchase)
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Draf RFQ berhasil diubah menjadi Pesanan Pembelian (PO): " + refNo})
// }

// // POST /api/purchases/:id/approve
// func (pc *PurchaseController) ApprovePurchase(c *gin.Context) {
// 	id := c.Param("id")
// 	var purchase models.Purchase
// 	if err := pc.DB.First(&purchase, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Pesanan tidak ditemukan"})
// 		return
// 	}
// 	if purchase.Status != "Menunggu Persetujuan" {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Dokumen tidak dalam status Menunggu Persetujuan"})
// 		return
// 	}

// 	purchase.Status = "Pesanan"
// 	purchase.Notes = strings.TrimSpace(purchase.Notes + "\n[DISETUJUI] (" + time.Now().Format("02/01/2006 15:04") + ")")
// 	pc.DB.Save(&purchase)
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Pesanan Pembelian (PO) berhasil disetujui dan siap diterima di gudang."})
// }

// // POST /api/purchases/:id/reject
// func (pc *PurchaseController) RejectPurchase(c *gin.Context) {
// 	id := c.Param("id")
// 	var purchase models.Purchase
// 	if err := pc.DB.First(&purchase, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Pesanan tidak ditemukan"})
// 		return
// 	}

// 	purchase.Status = "Ditolak"
// 	purchase.Notes = strings.TrimSpace(purchase.Notes + "\n[DITOLAK] (" + time.Now().Format("02/01/2006 15:04") + ")")
// 	pc.DB.Save(&purchase)
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Pesanan Pembelian (PO) telah ditolak."})
// }

// // PUT /api/purchases/:id/receive (Penerimaan: Tambah Stok + Moving Average HPP + Jurnal Persediaan vs Hutang Usaha)
// func (pc *PurchaseController) ReceivePurchase(c *gin.Context) {
// 	id := c.Param("id")
// 	var purchase models.Purchase
// 	if err := pc.DB.Preload("Items").First(&purchase, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Pesanan tidak ditemukan"})
// 		return
// 	}
// 	if purchase.Status != "Pesanan" {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Pesanan ini sudah diproses atau dibatalkan"})
// 		return
// 	}

// 	tx := pc.DB.Begin()

// 	for _, item := range purchase.Items {
// 		var product models.Product
// 		if err := tx.Where("sku = ?", item.ProductSKU).First(&product).Error; err != nil {
// 			tx.Rollback()
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Produk tidak ditemukan: " + item.ProductSKU})
// 			return
// 		}

// 		oldTotalValue := float64(product.Stock) * product.HPP
// 		newIncomingValue := float64(item.Quantity) * item.Price
// 		newTotalStock := product.Stock + item.Quantity

// 		var newHPP float64
// 		if newTotalStock > 0 {
// 			newHPP = (oldTotalValue + newIncomingValue) / float64(newTotalStock)
// 		}

// 		product.Stock = newTotalStock
// 		product.HPP = newHPP
// 		product.BuyPrice = item.Price

// 		if err := tx.Save(&product).Error; err != nil {
// 			tx.Rollback()
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengupdate stok produk: " + product.SKU})
// 			return
// 		}
// 	}

// 	invAcc := pc.findDetailAccount(tx, "13%", "16%")
// 	apAcc := pc.findDetailAccount(tx, "31%", "3%")

// 	if invAcc.Code == "" || apAcc.Code == "" {
// 		tx.Rollback()
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Akun Persediaan (13) atau Akun Hutang Usaha (awalan 3) belum ditemukan di CoA!"})
// 		return
// 	}

// 	now := time.Now()
// 	journalCode := fmt.Sprintf("RCV-P-%s-%d", now.Format("20060102"), purchase.ID)

// 	purchase.Status = "Pengiriman"
// 	purchase.Notes = strings.TrimSpace(purchase.Notes + "\n[Masuk Gudang] Diterima & dicatat dengan ref: " + journalCode)
// 	if err := tx.Save(&purchase).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengupdate status penerimaan"})
// 		return
// 	}

// 	// Jurnal: Debit Persediaan | Kredit Hutang Usaha
// 	journal := models.Journal{
// 		Date:        now,
// 		Description: fmt.Sprintf("Penerimaan Barang PO #%d (%s)", purchase.ID, journalCode),
// 		ReferenceNo: journalCode,
// 	}
// 	tx.Create(&journal)
// 	tx.Create(&models.JournalEntry{JournalID: journal.ID, AccountCode: invAcc.Code, Debit: purchase.Total, Credit: 0})
// 	tx.Create(&models.JournalEntry{JournalID: journal.ID, AccountCode: apAcc.Code, Debit: 0, Credit: purchase.Total})

// 	tx.Commit()
// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "Barang diterima! Stok, HPP Moving Average, dan Jurnal Hutang Usaha berhasil dicatat.",
// 	})
// }

// type BillInput struct {
// 	DueDate        string `json:"due_date" binding:"required"`
// 	PaymentAccount string `json:"payment_account" binding:"required"`
// }

// // PUT /api/purchases/:id/bill (Pelunasan: Debit Hutang Usaha | Kredit Kas/Bank)
// func (pc *PurchaseController) CreateBill(c *gin.Context) {
// 	id := c.Param("id")
// 	var input BillInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Harap pilih tanggal lunas dan rekening pembayar"})
// 		return
// 	}

// 	parsedDueDate, err := time.Parse("2006-01-02", input.DueDate)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format tanggal salah, gunakan YYYY-MM-DD"})
// 		return
// 	}

// 	var purchase models.Purchase
// 	if err := pc.DB.First(&purchase, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Data penerimaan tidak ditemukan"})
// 		return
// 	}
// 	if purchase.Status != "Pengiriman" {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Hanya dokumen berstatus Pengiriman yang dapat dilunasi"})
// 		return
// 	}

// 	tx := pc.DB.Begin()
// 	apAcc := pc.findDetailAccount(tx, "31%", "3%")
// 	var bankAcc models.Account
// 	tx.Where("code = ? AND is_header = ?", input.PaymentAccount, false).First(&bankAcc)

// 	if apAcc.Code == "" || bankAcc.Code == "" {
// 		tx.Rollback()
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Akun Hutang Usaha (awalan 3) atau Akun Bank tidak valid di CoA"})
// 		return
// 	}

// 	journalCode := pc.generateDocNumber("PI", parsedDueDate)

// 	purchase.Status = "Tagihan"
// 	purchase.DueDate = parsedDueDate
// 	purchase.PaymentAccountCode = &input.PaymentAccount
// 	purchase.Notes = strings.TrimSpace(purchase.Notes + "\n[Lunas] Tagihan dibayar dengan nomor: " + journalCode)
// 	if err := tx.Save(&purchase).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui status tagihan"})
// 		return
// 	}

// 	// Jurnal: Debit Hutang Usaha | Kredit Kas/Bank
// 	journal := models.Journal{
// 		Date:        parsedDueDate,
// 		Description: fmt.Sprintf("Pelunasan Hutang PO #%d (Ref: %s)", purchase.ID, purchase.ReferenceNo),
// 		ReferenceNo: journalCode,
// 	}
// 	tx.Create(&journal)
// 	tx.Create(&models.JournalEntry{JournalID: journal.ID, AccountCode: apAcc.Code, Debit: purchase.Total, Credit: 0})
// 	tx.Create(&models.JournalEntry{JournalID: journal.ID, AccountCode: bankAcc.Code, Debit: 0, Credit: purchase.Total})

// 	tx.Commit()
// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "Tagihan Pembelian lunas dengan nomor " + journalCode + ". Saldo Hutang telah ditutup dari Bank.",
// 	})
// }

// type PurchaseReturnInput struct {
// 	Reason string `json:"reason" binding:"required"`
// }

// // POST /api/purchases/:id/return (Retur Pembelian / Debit Note)
// func (pc *PurchaseController) ProcessReturn(c *gin.Context) {
// 	id := c.Param("id")
// 	var input PurchaseReturnInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Alasan retur wajib diisi"})
// 		return
// 	}

// 	var purchase models.Purchase
// 	if err := pc.DB.Preload("Items").First(&purchase, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Pesanan tidak ditemukan"})
// 		return
// 	}
// 	if purchase.Status != "Pengiriman" && purchase.Status != "Tagihan" && purchase.Status != "Selesai" {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Hanya pesanan yang sudah diterima yang dapat diretur"})
// 		return
// 	}

// 	tx := pc.DB.Begin()
// 	for _, item := range purchase.Items {
// 		var product models.Product
// 		if err := tx.Where("sku = ?", item.ProductSKU).First(&product).Error; err != nil {
// 			tx.Rollback()
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Produk tidak ditemukan: " + item.ProductSKU})
// 			return
// 		}
// 		if product.Stock < item.Quantity {
// 			tx.Rollback()
// 			c.JSON(http.StatusBadRequest, gin.H{"error": "Stok tidak mencukupi untuk diretur pada produk: " + product.Name})
// 			return
// 		}
// 		product.Stock -= item.Quantity
// 		tx.Save(&product)
// 	}

// 	apAcc := pc.findDetailAccount(tx, "31%", "3%")
// 	invAcc := pc.findDetailAccount(tx, "13%", "16%")

// 	now := time.Now()
// 	retCode := pc.generateDocNumber("RET", now)

// 	if apAcc.Code != "" && invAcc.Code != "" {
// 		j1 := models.Journal{
// 			Date:        now,
// 			Description: fmt.Sprintf("Retur Pembelian (Debit Note) PO #%d - %s", purchase.ID, input.Reason),
// 			ReferenceNo: retCode,
// 		}
// 		tx.Create(&j1)
// 		tx.Create(&models.JournalEntry{JournalID: j1.ID, AccountCode: apAcc.Code, Debit: purchase.Total, Credit: 0})
// 		tx.Create(&models.JournalEntry{JournalID: j1.ID, AccountCode: invAcc.Code, Debit: 0, Credit: purchase.Total})
// 	}

// 	purchase.Status = "Diretur"
// 	purchase.Notes = strings.TrimSpace(purchase.Notes + fmt.Sprintf("\n[RETUR] %s (Surat Jalan Retur: %s)", input.Reason, retCode))
// 	tx.Save(&purchase)

// 	tx.Commit()
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Retur Pembelian (Debit Note) berhasil diproses: " + retCode})
// }

// // GET /api/purchases/aging (Laporan Umur Hutang / AP Aging)
// func (pc *PurchaseController) GetPayableAging(c *gin.Context) {
// 	var unpaidPurchases []models.Purchase
// 	pc.DB.Preload("Contact").
// 		Where("status = ?", "Pengiriman").
// 		Order("due_date asc").
// 		Find(&unpaidPurchases)

// 	now := time.Now().Truncate(24 * time.Hour)
// 	agingData := map[string]float64{
// 		"belum_jatuh_tempo": 0,
// 		"1_30_hari":         0,
// 		"31_60_hari":        0,
// 		"61_90_hari":        0,
// 		"lebih_90_hari":     0,
// 	}

// 	details := make([]map[string]interface{}, 0, len(unpaidPurchases))
// 	var totalHutang float64

// 	for _, po := range unpaidPurchases {
// 		due := po.DueDate.Truncate(24 * time.Hour)
// 		diffDays := int(now.Sub(due).Hours() / 24)

// 		category := "belum_jatuh_tempo"
// 		daysOverdue := 0

// 		if diffDays <= 0 {
// 			agingData["belum_jatuh_tempo"] += po.Total
// 		} else {
// 			daysOverdue = diffDays
// 			switch {
// 			case daysOverdue <= 30:
// 				category = "1_30_hari"
// 				agingData["1_30_hari"] += po.Total
// 			case daysOverdue <= 60:
// 				category = "31_60_hari"
// 				agingData["31_60_hari"] += po.Total
// 			case daysOverdue <= 90:
// 				category = "61_90_hari"
// 				agingData["61_90_hari"] += po.Total
// 			default:
// 				category = "lebih_90_hari"
// 				agingData["lebih_90_hari"] += po.Total
// 			}
// 		}

// 		totalHutang += po.Total
// 		ref := po.ReferenceNo
// 		if ref == "" {
// 			ref = fmt.Sprintf("PO #%d", po.ID)
// 		}

// 		details = append(details, map[string]interface{}{
// 			"id":           po.ID,
// 			"reference_no": ref,
// 			"supplier":     po.Contact.Name,
// 			"phone":        po.Contact.Phone,
// 			"due_date":     po.DueDate.Format("2006-01-02"),
// 			"total":        po.Total,
// 			"category":     category,
// 			"days_overdue": daysOverdue,
// 		})
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":      "success",
// 		"agingData":   agingData,
// 		"details":     details,
// 		"totalHutang": totalHutang,
// 	})
// }

// // GET /api/purchases/overview
// func (pc *PurchaseController) GetPurchasesOverview(c *gin.Context) {
// 	var purchases []models.Purchase
// 	pc.DB.Preload("Contact").Preload("Items.Product").Order("date desc, id desc").Find(&purchases)

// 	type TopProduct struct {
// 		ProductSKU   string  `json:"product_sku"`
// 		ProductName  string  `json:"product_name"`
// 		TotalQty     float64 `json:"total_qty"`
// 		TotalRevenue float64 `json:"total_revenue"`
// 	}
// 	topProducts := []TopProduct{}
// 	pc.DB.Table("purchase_items").
// 		Select("purchase_items.product_sku, COALESCE(products.name, purchase_items.product_sku) AS product_name, SUM(purchase_items.quantity) AS total_qty, SUM(purchase_items.sub_total) AS total_revenue").
// 		Joins("LEFT JOIN products ON products.sku = purchase_items.product_sku").
// 		Group("purchase_items.product_sku, products.name").
// 		Order("total_qty DESC").
// 		Limit(5).
// 		Scan(&topProducts)

// 	var predictions interface{} = nil
// 	if len(topProducts) > 0 {
// 		topSKU := topProducts[0].ProductSKU
// 		type HistPoint struct {
// 			Month string  `json:"month"`
// 			Qty   float64 `json:"qty"`
// 		}
// 		history := make([]HistPoint, 0, 6)
// 		now := time.Now()

// 		for i := 5; i >= 0; i-- {
// 			d := now.AddDate(0, -i, 0)
// 			var qty float64
// 			pc.DB.Table("purchase_items").
// 				Select("COALESCE(SUM(purchase_items.quantity), 0)").
// 				Joins("JOIN purchases ON purchases.id = purchase_items.purchase_id").
// 				Where("purchase_items.product_sku = ? AND MONTH(purchases.date) = ? AND YEAR(purchases.date) = ?", topSKU, int(d.Month()), d.Year()).
// 				Scan(&qty)
// 			history = append(history, HistPoint{Month: d.Format("Jan 2006"), Qty: qty})
// 		}

// 		n := float64(len(history))
// 		var sumX, sumY, sumXY, sumX2 float64
// 		for i, h := range history {
// 			x := float64(i + 1)
// 			y := h.Qty
// 			sumX += x
// 			sumY += y
// 			sumXY += x * y
// 			sumX2 += x * x
// 		}

// 		denom := (n * sumX2) - (sumX * sumX)
// 		var b float64
// 		if denom != 0 {
// 			b = ((n * sumXY) - (sumX * sumY)) / denom
// 		}
// 		a := (sumY - (b * sumX)) / n
// 		predVal := a + (b * (n + 1))
// 		if predVal < 0 {
// 			predVal = 0
// 		}

// 		trend := "Cenderung Stabil ➖"
// 		if b > 0 {
// 			trend = "Meningkat Tajam 📈"
// 		} else if b < 0 {
// 			trend = "Menurun 📉"
// 		}

// 		predictions = gin.H{
// 			"product":               topProducts[0].ProductName,
// 			"history":               history,
// 			"next_month_prediction": int(predVal + 0.5),
// 			"trend":                 trend,
// 		}
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":      "success",
// 		"purchases":   purchases,
// 		"topProducts": topProducts,
// 		"predictions": predictions,
// 	})
// }

// controllers/purchase_controller.go
package controllers

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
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

type PurchaseController struct {
	DB *gorm.DB

	cacheMu  sync.RWMutex
	cacheVer int64
	cacheMap map[string]*purchaseCacheEntry
}

const purchaseModuleName = "Pembelian"

var (
	reWhNote      = regexp.MustCompile(`(?i)Diterima dan disimpan di:\s*([^\r\n]+)`)
	reCleanWhNote = regexp.MustCompile(`(?i)\r?\n?\[Masuk Gudang\][^\r\n]*`)
)

type purchaseCacheEntry struct {
	data      gin.H
	expiresAt time.Time
}

type PurchaseItemInput struct {
	ProductSKU string  `json:"product_sku" binding:"required"`
	Quantity   int     `json:"quantity" binding:"required,min=1"`
	Price      float64 `json:"price" binding:"required,min=0"`
	Discount   float64 `json:"discount" binding:"gte=0"`
	TaxRate    int     `json:"tax_rate" binding:"oneof=0 11 12"`
}

type PurchaseInput struct {
	Date      string              `json:"date" binding:"required"`
	DueDate   string              `json:"due_date"`
	ContactID uint                `json:"contact_id" binding:"required"`
	Notes     string              `json:"notes"`
	Action    string              `json:"action" binding:"omitempty,oneof=po quotation"`
	Items     []PurchaseItemInput `json:"items" binding:"required,min=1,dive"`
}

type PurchaseUpdateInput struct {
	Date      *string             `json:"date"`
	DueDate   *string             `json:"due_date"`
	ContactID *uint               `json:"contact_id"`
	Notes     *string             `json:"notes"`
	Items     []PurchaseItemInput `json:"items"`
}

type ReceivePurchaseInput struct {
	WarehouseID uint `json:"warehouse_id" binding:"required,gte=1"`
}

type BillInput struct {
	DueDate        string  `json:"due_date" binding:"required"`
	PaymentAccount string  `json:"payment_account" binding:"required"`
	Amount         float64 `json:"amount" binding:"omitempty,gte=1"`
	PaymentType    string  `json:"payment_type" binding:"omitempty,oneof=DP Cicilan Pelunasan"`
	PaymentNotes   string  `json:"payment_notes" binding:"omitempty,max=255"`
}

type UpdatePaymentInput struct {
	Date           string  `json:"date" binding:"required"`
	PaymentAccount string  `json:"payment_account" binding:"required"`
	Amount         float64 `json:"amount" binding:"required,gte=1"`
	PaymentType    string  `json:"payment_type" binding:"required,oneof=DP Cicilan Pelunasan"`
	Notes          string  `json:"notes" binding:"omitempty,max=255"`
}

type PurchaseReturnInput struct {
	WarehouseID uint   `json:"warehouse_id" binding:"required,gte=1"`
	Reason      string `json:"reason" binding:"required,max=255"`
}

type UpdateDeliveryInput struct {
	Date  string `json:"date" binding:"required"`
	Notes string `json:"notes"`
}

func (pc *PurchaseController) clearRelatedCaches() {
	pc.cacheMu.Lock()
	pc.cacheVer++
	pc.cacheMap = make(map[string]*purchaseCacheEntry)
	pc.cacheMu.Unlock()
}

func (pc *PurchaseController) getCache(suffix string, refresh bool) (gin.H, string, bool) {
	pc.cacheMu.RLock()
	key := fmt.Sprintf("api_web_purchases_v%d_%s", pc.cacheVer, suffix)
	if !refresh && pc.cacheMap != nil {
		if entry, ok := pc.cacheMap[key]; ok && time.Now().Before(entry.expiresAt) {
			data := entry.data
			pc.cacheMu.RUnlock()
			return data, key, true
		}
	}
	pc.cacheMu.RUnlock()
	return nil, key, false
}

func (pc *PurchaseController) setCache(key string, data gin.H) {
	pc.cacheMu.Lock()
	if pc.cacheMap == nil {
		pc.cacheMap = make(map[string]*purchaseCacheEntry)
	}
	pc.cacheMap[key] = &purchaseCacheEntry{
		data:      data,
		expiresAt: time.Now().Add(60 * time.Second),
	}
	pc.cacheMu.Unlock()
}

func (pc *PurchaseController) canAction(c *gin.Context, action, module string) bool {
	role := ""
	if r, exists := c.Get("role"); exists {
		role = fmt.Sprint(r)
	}
	if role == "" {
		return true
	}
	rolePerms := getCachedRolePermissions(pc.DB, false)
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

func (pc *PurchaseController) denyUnless(c *gin.Context, actions []string, msg string, module ...string) bool {
	mod := purchaseModuleName
	if len(module) > 0 && module[0] != "" {
		mod = module[0]
	}
	for _, a := range actions {
		if pc.canAction(c, a, mod) {
			return false
		}
	}
	c.JSON(http.StatusForbidden, gin.H{"status": "error", "message": msg})
	return true
}

func (pc *PurchaseController) purchasePermissions(c *gin.Context) gin.H {
	return gin.H{
		"can_create":  pc.canAction(c, "C", purchaseModuleName),
		"can_read":    pc.canAction(c, "R", purchaseModuleName),
		"can_update":  pc.canAction(c, "U", purchaseModuleName),
		"can_delete":  pc.canAction(c, "D", purchaseModuleName),
		"can_approve": pc.canAction(c, "U", "Persetujuan"),
	}
}

func (pc *PurchaseController) getActorName(c *gin.Context) string {
	if uidVal, exists := c.Get("user_id"); exists {
		var u models.User
		if err := pc.DB.Select("full_name, name").Where("id = ?", uidVal).First(&u).Error; err == nil {
			if strings.TrimSpace(u.FullName) != "" {
				return strings.TrimSpace(u.FullName)
			}
			if strings.TrimSpace(u.Name) != "" {
				return strings.TrimSpace(u.Name)
			}
		}
	}
	return "System"
}

func (pc *PurchaseController) generateDocNumber(docType string, date time.Time) string {
	startOfMonth := time.Date(date.Year(), date.Month(), 1, 0, 0, 0, 0, date.Location()).Format("2006-01-02")
	nextMonthStart := time.Date(date.Year(), date.Month()+1, 1, 0, 0, 0, 0, date.Location()).Format("2006-01-02")
	suffix := fmt.Sprintf("/%s/MPM/%s/%d", docType, romanMonths[date.Month()], date.Year())

	var latestRef string
	tableName := "journals"
	if docType == "PO" || docType == "RFQ" {
		tableName = "purchases"
	}
	pc.DB.Table(tableName).
		Select("reference_no").
		Where("date >= ? AND date < ? AND reference_no LIKE ?", startOfMonth, nextMonthStart, "%"+suffix).
		Order("id DESC").
		Limit(1).
		Scan(&latestRef)

	nextSeq := 1
	if latestRef != "" {
		parts := strings.Split(latestRef, "/")
		if len(parts) > 0 {
			if n, err := strconv.Atoi(parts[0]); err == nil {
				nextSeq = n + 1
			}
		}
	}
	return fmt.Sprintf("%03d%s", nextSeq, suffix)
}

func (pc *PurchaseController) findDetailAccount(tx *gorm.DB, prefixes ...string) models.Account {
	var acc models.Account
	for _, p := range prefixes {
		if err := tx.Where("code LIKE ? AND is_header = ?", p, false).First(&acc).Error; err == nil && acc.Code != "" {
			return acc
		}
	}
	return acc
}

// Helper: muat daftar pembelian beserta relasi (contact, items.product, paymentAccount, payments)
type purchaseBaseRow struct {
	ID                 uint    `gorm:"column:id"`
	Date               string  `gorm:"column:date"`
	DueDate            string  `gorm:"column:due_date"`
	ReferenceNo        string  `gorm:"column:reference_no"`
	ContactID          uint    `gorm:"column:contact_id"`
	PaymentAccountCode *string `gorm:"column:payment_account_code"`
	Total              float64 `gorm:"column:total"`
	PaidAmount         float64 `gorm:"column:paid_amount"`
	Status             string  `gorm:"column:status"`
	Notes              string  `gorm:"column:notes"`
	ContactName        *string `gorm:"column:contact_name"`
	ContactPhone       *string `gorm:"column:contact_phone"`
	PayAccName         *string `gorm:"column:pay_acc_name"`
}

func (pc *PurchaseController) hydratePurchases(rows []purchaseBaseRow, includePayments bool) []gin.H {
	if len(rows) == 0 {
		return []gin.H{}
	}

	ids := make([]uint, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.ID)
	}

	// Batch load items
	type itemRow struct {
		ID          uint    `gorm:"column:id"`
		PurchaseID  uint    `gorm:"column:purchase_id"`
		ProductSKU  string  `gorm:"column:product_sku"`
		Quantity    int     `gorm:"column:quantity"`
		Price       float64 `gorm:"column:price"`
		Discount    float64 `gorm:"column:discount"`
		TaxRate     int     `gorm:"column:tax_rate"`
		SubTotal    float64 `gorm:"column:sub_total"`
		ProductName *string `gorm:"column:product_name"`
		ProductUnit *string `gorm:"column:product_unit"`
	}
	var iRows []itemRow
	pc.DB.Table("purchase_items pi").
		Select("pi.id, pi.purchase_id, pi.product_sku, pi.quantity, pi.price, COALESCE(pi.discount, 0) AS discount, COALESCE(pi.tax_rate, 0) AS tax_rate, pi.sub_total, p.name AS product_name, p.unit AS product_unit").
		Joins("LEFT JOIN products p ON pi.product_sku = p.sku").
		Where("pi.purchase_id IN ?", ids).
		Scan(&iRows)

	itemsMap := make(map[uint][]gin.H)
	for _, it := range iRows {
		var prodObj interface{}
		if it.ProductName != nil {
			prodObj = gin.H{"sku": it.ProductSKU, "name": *it.ProductName, "unit": it.ProductUnit}
		}
		itemsMap[it.PurchaseID] = append(itemsMap[it.PurchaseID], gin.H{
			"id":          it.ID,
			"purchase_id": it.PurchaseID,
			"product_sku": it.ProductSKU,
			"quantity":    it.Quantity,
			"price":       it.Price,
			"discount":    it.Discount,
			"tax_rate":    it.TaxRate,
			"sub_total":   it.SubTotal,
			"product":     prodObj,
		})
	}

	// Batch load payments jika diminta
	paymentsMap := make(map[uint][]gin.H)
	if includePayments {
		type payRow struct {
			ID                 uint    `gorm:"column:id"`
			PurchaseID         uint    `gorm:"column:purchase_id"`
			Date               string  `gorm:"column:date"`
			PaymentType        string  `gorm:"column:payment_type"`
			PaymentAccountCode string  `gorm:"column:payment_account_code"`
			Amount             float64 `gorm:"column:amount"`
			ReferenceNo        *string `gorm:"column:reference_no"`
			Notes              *string `gorm:"column:notes"`
			AccName            *string `gorm:"column:acc_name"`
		}
		var pRows []payRow
		pc.DB.Table("purchase_payments pp").
			Select("pp.id, pp.purchase_id, COALESCE(DATE_FORMAT(pp.date, '%Y-%m-%d'), '') AS date, pp.payment_type, pp.payment_account_code, pp.amount, pp.reference_no, pp.notes, a.name AS acc_name").
			Joins("LEFT JOIN accounts a ON pp.payment_account_code = a.code").
			Where("pp.purchase_id IN ?", ids).
			Order("pp.date ASC, pp.id ASC").
			Scan(&pRows)

		for _, pr := range pRows {
			var accObj interface{}
			if pr.AccName != nil {
				accObj = gin.H{"code": pr.PaymentAccountCode, "name": *pr.AccName}
			}
			paymentsMap[pr.PurchaseID] = append(paymentsMap[pr.PurchaseID], gin.H{
				"id":                   pr.ID,
				"purchase_id":          pr.PurchaseID,
				"date":                 pr.Date,
				"payment_type":         pr.PaymentType,
				"payment_account_code": pr.PaymentAccountCode,
				"amount":               pr.Amount,
				"reference_no":         pr.ReferenceNo,
				"notes":                pr.Notes,
				"payment_account":      accObj,
			})
		}
	}

	out := make([]gin.H, 0, len(rows))
	for _, r := range rows {
		var contactObj interface{}
		if r.ContactName != nil {
			contactObj = gin.H{"id": r.ContactID, "name": *r.ContactName, "phone": r.ContactPhone}
		}
		var payAccObj interface{}
		if r.PaymentAccountCode != nil && r.PayAccName != nil {
			payAccObj = gin.H{"code": *r.PaymentAccountCode, "name": *r.PayAccName}
		}
		items := itemsMap[r.ID]
		if items == nil {
			items = []gin.H{}
		}
		obj := gin.H{
			"id":                   r.ID,
			"date":                 r.Date,
			"due_date":             r.DueDate,
			"reference_no":         r.ReferenceNo,
			"contact_id":           r.ContactID,
			"payment_account_code": r.PaymentAccountCode,
			"total":                r.Total,
			"paid_amount":          r.PaidAmount,
			"status":               r.Status,
			"notes":                r.Notes,
			"contact":              contactObj,
			"payment_account":      payAccObj,
			"items":                items,
		}
		if includePayments {
			pays := paymentsMap[r.ID]
			if pays == nil {
				pays = []gin.H{}
			}
			obj["payments"] = pays
		}
		out = append(out, obj)
	}
	return out
}

const purchaseSelectJoinSQL = `
	p.id,
	COALESCE(DATE_FORMAT(p.date, '%Y-%m-%d'), '') AS date,
	COALESCE(DATE_FORMAT(p.due_date, '%Y-%m-%d'), '') AS due_date,
	COALESCE(p.reference_no, '') AS reference_no,
	p.contact_id,
	p.payment_account_code,
	COALESCE(p.total, 0) AS total,
	COALESCE(p.paid_amount, 0) AS paid_amount,
	COALESCE(p.status, '') AS status,
	COALESCE(p.notes, '') AS notes,
	c.name AS contact_name,
	c.phone AS contact_phone,
	a.name AS pay_acc_name
`

// =========================================================================
// 1. GET /api/purchases
// =========================================================================
func (pc *PurchaseController) GetPurchases(c *gin.Context) {
	if pc.denyUnless(c, []string{"R"}, "Akses ditolak: Anda tidak memiliki izin melihat data Pembelian.") {
		return
	}

	status := strings.TrimSpace(c.Query("status"))
	refresh := parseBoolQuery(c.Query("refresh"))

	suffix := "index_v2_all"
	if status != "" {
		sum := md5.Sum([]byte(status))
		suffix = "index_v2_" + hex.EncodeToString(sum[:])
	}

	var payload gin.H
	if cached, _, ok := pc.getCache(suffix, refresh); ok {
		payload = cached
	} else {
		q := pc.DB.Table("purchases p").
			Select(purchaseSelectJoinSQL).
			Joins("LEFT JOIN contacts c ON p.contact_id = c.id").
			Joins("LEFT JOIN accounts a ON p.payment_account_code = a.code")

		if status != "" {
			q = q.Where("p.status = ?", status)
		}

		var rows []purchaseBaseRow
		if err := q.Order("p.date DESC, p.id DESC").Scan(&rows).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal mengambil data pembelian."})
			return
		}

		var suppliers []struct {
			ID   uint   `json:"id"`
			Name string `json:"name"`
		}
		pc.DB.Table("contacts").Select("id, name").Where("type = ?", "Supplier").Order("name ASC").Scan(&suppliers)

		var products []struct {
			SKU        string  `json:"sku"`
			Name       string  `json:"name"`
			Unit       string  `json:"unit"`
			BuyPrice   float64 `json:"buy_price"`
			TotalStock int     `json:"total_stock"`
		}
		pc.DB.Table("products").
			Select("products.sku, products.name, COALESCE(products.unit, '') AS unit, COALESCE(products.buy_price, 0) AS buy_price, COALESCE(SUM(product_stocks.quantity), 0) AS total_stock").
			Joins("LEFT JOIN product_stocks ON products.sku = product_stocks.product_sku").
			Where("products.deleted_at IS NULL").
			Group("products.sku, products.name, products.unit, products.buy_price").
			Order("products.name ASC").
			Scan(&products)

		payload = gin.H{
			"purchases":     pc.hydratePurchases(rows, false),
			"nextDocNumber": pc.generateDocNumber("PO", time.Now()),
			"suppliers":     suppliers,
			"products":      products,
		}

		_, key, _ := pc.getCache(suffix, true)
		pc.setCache(key, payload)
	}

	respData := gin.H{}
	for k, v := range payload {
		respData[k] = v
	}
	respData["permissions"] = pc.purchasePermissions(c)

	c.JSON(http.StatusOK, gin.H{"status": "success", "data": respData})
}

// =========================================================================
// 2. GET /api/purchases/:id
// =========================================================================
func (pc *PurchaseController) ShowPurchase(c *gin.Context) {
	if pc.denyUnless(c, []string{"R"}, "Akses ditolak: Anda tidak memiliki izin melihat detail Pembelian.") {
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID pembelian tidak valid."})
		return
	}

	var rows []purchaseBaseRow
	pc.DB.Table("purchases p").
		Select(purchaseSelectJoinSQL).
		Joins("LEFT JOIN contacts c ON p.contact_id = c.id").
		Joins("LEFT JOIN accounts a ON p.payment_account_code = a.code").
		Where("p.id = ?", id).
		Scan(&rows)

	if len(rows) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Dokumen pembelian tidak ditemukan."})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   pc.hydratePurchases(rows, true)[0],
	})
}

// =========================================================================
// 3. POST /api/purchases
// =========================================================================
func (pc *PurchaseController) CreatePurchase(c *gin.Context) {
	if pc.denyUnless(c, []string{"C"}, "Akses ditolak: Anda tidak memiliki izin membuat dokumen Pembelian.") {
		return
	}

	var input PurchaseInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Format data tidak valid: " + err.Error()})
		return
	}

	parsedDate, err := time.Parse("2006-01-02", input.Date)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Format tanggal tidak valid (gunakan YYYY-MM-DD)."})
		return
	}
	dueDateStr := input.Date
	if strings.TrimSpace(input.DueDate) != "" {
		dueDateStr = strings.TrimSpace(input.DueDate)
	}

	action := input.Action
	if action == "" {
		action = "po"
	}
	prefix := "PO"
	status := "Menunggu Persetujuan"
	if action == "quotation" {
		prefix = "RFQ"
		status = "Penawaran"
	}

	refNo := pc.generateDocNumber(prefix, parsedDate)
	var createdID uint

	err = pc.DB.Transaction(func(tx *gorm.DB) error {
		header := map[string]interface{}{
			"date":           input.Date,
			"due_date":       dueDateStr,
			"reference_no":   refNo,
			"contact_id":     input.ContactID,
			"status":         status,
			"notes":          input.Notes,
			"total":          0,
			"paid_amount":    0,
			"total_tax":      0,
			"total_discount": 0,
			"created_at":     time.Now(),
			"updated_at":     time.Now(),
		}
		if err := tx.Table("purchases").Create(&header).Error; err != nil {
			return err
		}
		tx.Raw("SELECT LAST_INSERT_ID()").Scan(&createdID)

		var grandTotal, grandTax, grandDiscount float64
		itemRows := make([]map[string]interface{}, 0, len(input.Items))

		for _, item := range input.Items {
			bruto := float64(item.Quantity) * item.Price
			discount := math.Min(bruto, item.Discount)
			dpp := bruto - discount
			taxAmount := dpp * (float64(item.TaxRate) / 100.0)
			subTotal := dpp + taxAmount

			grandDiscount += discount
			grandTax += taxAmount
			grandTotal += subTotal

			itemRows = append(itemRows, map[string]interface{}{
				"purchase_id": createdID,
				"product_sku": item.ProductSKU,
				"quantity":    item.Quantity,
				"price":       item.Price,
				"discount":    discount,
				"tax_rate":    item.TaxRate,
				"tax_amount":  taxAmount,
				"sub_total":   subTotal,
			})
		}

		if err := tx.Table("purchase_items").Create(&itemRows).Error; err != nil {
			return err
		}

		return tx.Table("purchases").Where("id = ?", createdID).Updates(map[string]interface{}{
			"total":          grandTotal,
			"total_tax":      grandTax,
			"total_discount": grandDiscount,
		}).Error
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal menyimpan dokumen pembelian: " + err.Error()})
		return
	}

	pc.clearRelatedCaches()

	var rows []purchaseBaseRow
	pc.DB.Table("purchases p").Select(purchaseSelectJoinSQL).
		Joins("LEFT JOIN contacts c ON p.contact_id = c.id").
		Joins("LEFT JOIN accounts a ON p.payment_account_code = a.code").
		Where("p.id = ?", createdID).Scan(&rows)

	msg := "Pesanan Pembelian (PO)"
	if action == "quotation" {
		msg = "Draf Permintaan (RFQ)"
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": fmt.Sprintf("Dokumen %s berhasil dibuat dengan nomor: %s", msg, refNo),
		"data":    pc.hydratePurchases(rows, false)[0],
	})
}

// =========================================================================
// 4. POST /api/purchases/:id/receive (Multi-Gudang + Moving Average HPP)
// =========================================================================
func (pc *PurchaseController) ReceivePurchase(c *gin.Context) {
	if pc.denyUnless(c, []string{"C", "U"}, "Akses ditolak: Anda tidak memiliki izin memproses penerimaan barang Pembelian.") {
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID pembelian tidak valid."})
		return
	}

	var input ReceivePurchaseInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "warehouse_id wajib diisi."})
		return
	}

	var whName string
	statusCode := http.StatusInternalServerError

	err = pc.DB.Transaction(func(tx *gorm.DB) error {
		var purchase struct {
			ID     uint
			Status string
			Total  float64
			Notes  string
		}
		if err := tx.Table("purchases").Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id, status, total, COALESCE(notes, '') AS notes").
			Where("id = ?", id).First(&purchase).Error; err != nil {
			statusCode = http.StatusNotFound
			return errors.New("Pesanan tidak ditemukan.")
		}

		var warehouse models.Warehouse
		if err := tx.First(&warehouse, input.WarehouseID).Error; err != nil {
			statusCode = http.StatusNotFound
			return errors.New("Gudang tidak ditemukan.")
		}
		whName = warehouse.Name

		if purchase.Status != "Pesanan" {
			statusCode = http.StatusUnprocessableEntity
			return errors.New("Pesanan ini sudah diproses atau dibatalkan.")
		}

		var items []struct {
			ProductSKU string
			Quantity   int
			Price      float64
			Discount   float64
		}
		tx.Table("purchase_items").Select("product_sku, quantity, price, COALESCE(discount, 0) AS discount").
			Where("purchase_id = ?", purchase.ID).Scan(&items)

		for _, item := range items {
			var product models.Product
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("sku = ?", item.ProductSKU).First(&product).Error; err != nil {
				return fmt.Errorf("Produk tidak ditemukan: %s", item.ProductSKU)
			}

			var globalStock int
			tx.Table("product_stocks").Select("COALESCE(SUM(quantity), 0)").Where("product_sku = ?", item.ProductSKU).Scan(&globalStock)

			bruto := float64(item.Quantity) * item.Price
			netIncoming := math.Max(0, bruto-item.Discount)
			netUnitPrice := item.Price
			if item.Quantity > 0 {
				netUnitPrice = netIncoming / float64(item.Quantity)
			}

			oldTotalValue := float64(globalStock) * product.HPP
			newTotalStock := globalStock + item.Quantity
			newHPP := 0.0
			if newTotalStock > 0 {
				newHPP = (oldTotalValue + netIncoming) / float64(newTotalStock)
			}

			if err := tx.Model(&product).Updates(map[string]interface{}{
				"hpp":       newHPP,
				"buy_price": netUnitPrice,
			}).Error; err != nil {
				return err
			}

			var stockRec models.ProductStock
			errStock := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("warehouse_id = ? AND product_sku = ?", warehouse.ID, item.ProductSKU).
				First(&stockRec).Error
			if errors.Is(errStock, gorm.ErrRecordNotFound) {
				stockRec = models.ProductStock{WarehouseID: warehouse.ID, ProductSKU: item.ProductSKU, Quantity: item.Quantity}
				if err := tx.Create(&stockRec).Error; err != nil {
					return err
				}
			} else if errStock == nil {
				stockRec.Quantity += item.Quantity
				if err := tx.Save(&stockRec).Error; err != nil {
					return err
				}
			} else {
				return errStock
			}
		}

		// invAcc := pc.findDetailAccount(tx, "13%", "16%")
		// apAcc := pc.findDetailAccount(tx, "31%", "3%")
		// if invAcc.Code == "" || apAcc.Code == "" {
		// 	statusCode = http.StatusUnprocessableEntity
		// 	return errors.New("Akun Persediaan (13) atau Akun Hutang Usaha (3) belum ditemukan di CoA!")
		// }

		invAcc := pc.findDetailAccount(tx, "117%")
		apAcc := pc.findDetailAccount(tx, "211%", "21%")
		if invAcc.Code == "" || apAcc.Code == "" {
			statusCode = http.StatusUnprocessableEntity
			return errors.New("Akun Persediaan (117%) atau Akun Hutang Usaha (211%) belum ditemukan di CoA!")
		}

		newNotes := strings.TrimSpace(purchase.Notes + "\n[Masuk Gudang] Diterima dan disimpan di: " + warehouse.Name)
		if err := tx.Table("purchases").Where("id = ?", purchase.ID).Updates(map[string]interface{}{
			"status": "Pengiriman",
			"notes":  newNotes,
		}).Error; err != nil {
			return err
		}

		now := time.Now()
		journalCode := fmt.Sprintf("RCV-P-%s-%d", now.Format("20060102"), purchase.ID)
		journal := models.Journal{
			Date:        now,
			Description: fmt.Sprintf("Penerimaan Barang PO #%d (Gudang: %s)", purchase.ID, warehouse.Name),
			ReferenceNo: journalCode,
		}
		if err := tx.Create(&journal).Error; err != nil {
			return err
		}

		entries := []models.JournalEntry{
			{JournalID: journal.ID, AccountCode: invAcc.Code, Debit: purchase.Total, Credit: 0},
			{JournalID: journal.ID, AccountCode: apAcc.Code, Debit: 0, Credit: purchase.Total},
		}
		return tx.Create(&entries).Error
	})

	if err != nil {
		c.JSON(statusCode, gin.H{"status": "error", "message": err.Error()})
		return
	}

	pc.clearRelatedCaches()
	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": fmt.Sprintf("Barang diterima di %s! Stok, HPP, dan Jurnal Hutang berhasil dicatat.", whName),
	})
}

// =========================================================================
// 5. POST /api/purchases/:id/bill (DP / Cicilan / Pelunasan Multi-Bank)
// =========================================================================
func (pc *PurchaseController) CreateBill(c *gin.Context) {
	if pc.denyUnless(c, []string{"C", "U"}, "Akses ditolak: Anda tidak memiliki izin mencatat pembayaran tagihan Pembelian.") {
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID pembelian tidak valid."})
		return
	}

	var input BillInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Data pembayaran tidak valid: " + err.Error()})
		return
	}

	paymentDate, err := time.Parse("2006-01-02", input.DueDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Format tanggal salah, gunakan YYYY-MM-DD."})
		return
	}

	var statusMsg string
	statusCode := http.StatusInternalServerError

	err = pc.DB.Transaction(func(tx *gorm.DB) error {
		var purchase struct {
			ID         uint
			Status     string
			Total      float64
			PaidAmount float64
			DueDate    string
			Notes      string
		}
		if err := tx.Table("purchases").Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id, status, COALESCE(total, 0) AS total, COALESCE(paid_amount, 0) AS paid_amount, COALESCE(DATE_FORMAT(due_date, '%Y-%m-%d'), '') AS due_date, COALESCE(notes, '') AS notes").
			Where("id = ?", id).First(&purchase).Error; err != nil {
			statusCode = http.StatusNotFound
			return errors.New("Data pembelian tidak ditemukan.")
		}

		if purchase.Status != "Pengiriman" && purchase.Status != "Dibayar Sebagian" {
			statusCode = http.StatusUnprocessableEntity
			return errors.New("Hanya dokumen berstatus Pengiriman atau Dibayar Sebagian yang dapat dibayar.")
		}

		remaining := math.Max(0, purchase.Total-purchase.PaidAmount)
		if remaining <= 0 {
			statusCode = http.StatusUnprocessableEntity
			return errors.New("Tagihan pembelian ini sudah lunas sepenuhnya.")
		}

		payAmount := remaining
		if input.Amount > 0 {
			payAmount = input.Amount
		}
		if payAmount > remaining+1 {
			statusCode = http.StatusUnprocessableEntity
			return errors.New("Nominal pembayaran melebihi sisa hutang.")
		}

		// apAcc := pc.findDetailAccount(tx, "31%", "3%")
		// var bankAcc models.Account
		// tx.Where("code = ? AND is_header = ?", input.PaymentAccount, false).First(&bankAcc)
		// if apAcc.Code == "" || bankAcc.Code == "" {
		// 	statusCode = http.StatusUnprocessableEntity
		// 	return errors.New("Akun Hutang Usaha atau Akun Bank tidak valid.")
		// }

		apAcc := pc.findDetailAccount(tx, "211%", "21%")
		var bankAcc models.Account
		tx.Where("code = ? AND is_header = ?", input.PaymentAccount, false).First(&bankAcc)
		if apAcc.Code == "" || bankAcc.Code == "" {
			statusCode = http.StatusUnprocessableEntity
			return errors.New("Akun Hutang Usaha (211%) atau Akun Kas/Bank tidak valid.")
		}

		journalCode := pc.generateDocNumber("PI", paymentDate)
		newPaidAmount := math.Min(purchase.Total, purchase.PaidAmount+payAmount)
		isFullyPaid := (purchase.Total - newPaidAmount) <= 1

		payType := input.PaymentType
		if payType == "" {
			if isFullyPaid {
				payType = "Pelunasan"
			} else if purchase.PaidAmount == 0 {
				payType = "DP"
			} else {
				payType = "Cicilan"
			}
		}

		payRow := map[string]interface{}{
			"purchase_id":          purchase.ID,
			"date":                 input.DueDate,
			"payment_account_code": input.PaymentAccount,
			"amount":               payAmount,
			"payment_type":         payType,
			"reference_no":         journalCode,
			"notes":                nullableTrimmedString(input.PaymentNotes),
			"created_at":           time.Now(),
			"updated_at":           time.Now(),
		}
		if err := tx.Table("purchase_payments").Create(&payRow).Error; err != nil {
			return err
		}

		noteTag := fmt.Sprintf("%s Rp %s tgl %s", payType, formatRupiahID(payAmount), paymentDate.Format("02/01/2006"))
		newStatus := "Dibayar Sebagian"
		newDueDate := purchase.DueDate
		if isFullyPaid {
			noteTag = fmt.Sprintf("Lunas tgl %s", paymentDate.Format("02/01/2006"))
			newStatus = "Tagihan"
			newDueDate = input.DueDate
		}

		newNotes := strings.TrimSpace(fmt.Sprintf("%s\n[%s | %s] Ref: %s", purchase.Notes, noteTag, bankAcc.Name, journalCode))
		if err := tx.Table("purchases").Where("id = ?", purchase.ID).Updates(map[string]interface{}{
			"status":               newStatus,
			"paid_amount":          newPaidAmount,
			"due_date":             newDueDate,
			"payment_account_code": input.PaymentAccount,
			"notes":                newNotes,
		}).Error; err != nil {
			return err
		}

		journal := models.Journal{
			Date:        paymentDate,
			Description: fmt.Sprintf("%s Hutang PO #%d (%s) - Ref: %s", payType, purchase.ID, bankAcc.Name, journalCode),
			ReferenceNo: journalCode,
		}
		if err := tx.Create(&journal).Error; err != nil {
			return err
		}

		entries := []models.JournalEntry{
			{JournalID: journal.ID, AccountCode: apAcc.Code, Debit: payAmount, Credit: 0},
			{JournalID: journal.ID, AccountCode: bankAcc.Code, Debit: 0, Credit: payAmount},
		}
		if err := tx.Create(&entries).Error; err != nil {
			return err
		}

		if isFullyPaid {
			statusMsg = fmt.Sprintf("Tagihan Pembelian LUNAS untuk tanggal %s! Ref: %s", paymentDate.Format("02/01/2006"), journalCode)
		} else {
			statusMsg = fmt.Sprintf("%s sebesar Rp %s dari %s berhasil dicatat!", payType, formatRupiahID(payAmount), bankAcc.Name)
		}
		return nil
	})

	if err != nil {
		c.JSON(statusCode, gin.H{"status": "error", "message": err.Error()})
		return
	}

	pc.clearRelatedCaches()
	c.JSON(http.StatusOK, gin.H{"status": "success", "message": statusMsg})
}

// =========================================================================
// 6. GET /api/purchases/deliveries
// =========================================================================
func (pc *PurchaseController) ShowDeliveries(c *gin.Context) {
	if pc.denyUnless(c, []string{"R"}, "Akses ditolak: Anda tidak memiliki izin melihat Penerimaan Pembelian.") {
		return
	}

	refresh := parseBoolQuery(c.Query("refresh"))
	var payload gin.H
	if cached, _, ok := pc.getCache("deliveries", refresh); ok {
		payload = cached
	} else {
		var delRows, pendRows []purchaseBaseRow
		pc.DB.Table("purchases p").Select(purchaseSelectJoinSQL).
			Joins("LEFT JOIN contacts c ON p.contact_id = c.id").
			Joins("LEFT JOIN accounts a ON p.payment_account_code = a.code").
			Where("p.status = ?", "Pengiriman").Order("p.date DESC").Scan(&delRows)

		pc.DB.Table("purchases p").Select(purchaseSelectJoinSQL).
			Joins("LEFT JOIN contacts c ON p.contact_id = c.id").
			Joins("LEFT JOIN accounts a ON p.payment_account_code = a.code").
			Where("p.status = ?", "Pesanan").Order("p.date DESC").Scan(&pendRows)

		var warehouses []struct {
			ID   uint   `json:"id"`
			Code string `json:"code"`
			Name string `json:"name"`
		}
		pc.DB.Table("warehouses").Select("id, code, name").Order("name ASC").Scan(&warehouses)

		payload = gin.H{
			"deliveries":    pc.hydratePurchases(delRows, false),
			"pendingOrders": pc.hydratePurchases(pendRows, false),
			"warehouses":    warehouses,
		}
		_, key, _ := pc.getCache("deliveries", true)
		pc.setCache(key, payload)
	}

	respData := gin.H{}
	for k, v := range payload {
		respData[k] = v
	}
	respData["permissions"] = pc.purchasePermissions(c)

	c.JSON(http.StatusOK, gin.H{"status": "success", "data": respData})
}

// =========================================================================
// 7. GET /api/purchases/bills
// =========================================================================
func (pc *PurchaseController) ShowBills(c *gin.Context) {
	if pc.denyUnless(c, []string{"R"}, "Akses ditolak: Anda tidak memiliki izin melihat Tagihan Pembelian.") {
		return
	}

	refresh := parseBoolQuery(c.Query("refresh"))
	var payload gin.H
	if cached, _, ok := pc.getCache("bills_v2", refresh); ok {
		payload = cached
	} else {
		var billRows, readyRows []purchaseBaseRow
		pc.DB.Table("purchases p").Select(purchaseSelectJoinSQL).
			Joins("LEFT JOIN contacts c ON p.contact_id = c.id").
			Joins("LEFT JOIN accounts a ON p.payment_account_code = a.code").
			Where("p.status = ?", "Tagihan").Order("p.due_date DESC").Scan(&billRows)

		pc.DB.Table("purchases p").Select(purchaseSelectJoinSQL).
			Joins("LEFT JOIN contacts c ON p.contact_id = c.id").
			Joins("LEFT JOIN accounts a ON p.payment_account_code = a.code").
			Where("p.status IN ?", []string{"Pengiriman", "Dibayar Sebagian"}).Order("p.due_date ASC").Scan(&readyRows)

		// var banks []struct {
		// 	Code string `json:"code"`
		// 	Name string `json:"name"`
		// }
		// pc.DB.Table("accounts").Select("code, name").
		// 	Where("(code LIKE '10%' OR code LIKE '11%') AND is_header = ?", false).
		// 	Order("code ASC").Scan(&banks)

		var banks []struct {
			Code string `json:"code"`
			Name string `json:"name"`
		}
		pc.DB.Table("accounts").Select("code, name").
			Where("(code LIKE '111%' OR code LIKE '112%') AND is_header = ?", false).
			Order("code ASC").Scan(&banks)

		payload = gin.H{
			"bills":           pc.hydratePurchases(billRows, true),
			"readyDeliveries": pc.hydratePurchases(readyRows, true),
			"banks":           banks,
		}
		_, key, _ := pc.getCache("bills_v2", true)
		pc.setCache(key, payload)
	}

	respData := gin.H{}
	for k, v := range payload {
		respData[k] = v
	}
	respData["permissions"] = pc.purchasePermissions(c)

	c.JSON(http.StatusOK, gin.H{"status": "success", "data": respData})
}

// =========================================================================
// 8. GET /api/purchases/overview
// =========================================================================
func (pc *PurchaseController) GetPurchasesOverview(c *gin.Context) {
	if pc.denyUnless(c, []string{"R"}, "Akses ditolak: Anda tidak memiliki izin melihat Overview Pembelian.") {
		return
	}

	refresh := parseBoolQuery(c.Query("refresh"))
	var payload gin.H
	if cached, _, ok := pc.getCache("overview", refresh); ok {
		payload = cached
	} else {
		var rows []purchaseBaseRow
		pc.DB.Table("purchases p").Select(purchaseSelectJoinSQL).
			Joins("LEFT JOIN contacts c ON p.contact_id = c.id").
			Joins("LEFT JOIN accounts a ON p.payment_account_code = a.code").
			Order("p.date DESC, p.id DESC").Scan(&rows)

		type topProdRow struct {
			ProductSKU   string  `json:"product_sku"`
			ProductName  string  `json:"product_name"`
			TotalQty     int     `json:"total_qty"`
			TotalRevenue float64 `json:"total_revenue"`
		}
		var topProducts []topProdRow
		pc.DB.Table("purchase_items pi").
			Select("pi.product_sku, COALESCE(MAX(p.name), pi.product_sku) AS product_name, COALESCE(SUM(pi.quantity), 0) AS total_qty, COALESCE(SUM(pi.sub_total), 0) AS total_revenue").
			Joins("LEFT JOIN products p ON pi.product_sku = p.sku").
			Group("pi.product_sku").
			Order("total_qty DESC").
			Limit(5).
			Scan(&topProducts)

		var predictions interface{}
		if len(topProducts) > 0 {
			now := time.Now()
			startMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
			sixMonthsStart := startMonth.AddDate(0, -5, 0).Format("2006-01-02")
			nextMonthStart := startMonth.AddDate(0, 1, 0).Format("2006-01-02")

			type ymQty struct {
				YM  string `gorm:"column:ym"`
				Qty int    `gorm:"column:qty"`
			}
			var ymRows []ymQty
			pc.DB.Table("purchase_items pi").
				Select("DATE_FORMAT(p.date, '%Y-%m') AS ym, COALESCE(SUM(pi.quantity), 0) AS qty").
				Joins("JOIN purchases p ON pi.purchase_id = p.id").
				Where("pi.product_sku = ? AND p.date >= ? AND p.date < ?", topProducts[0].ProductSKU, sixMonthsStart, nextMonthStart).
				Group("ym").Scan(&ymRows)

			ymMap := map[string]int{}
			for _, r := range ymRows {
				ymMap[r.YM] = r.Qty
			}

			history := make([]gin.H, 0, 6)
			var sumX, sumY, sumXY, sumX2 float64
			for i := 5; i >= 0; i-- {
				d := startMonth.AddDate(0, -i, 0)
				qty := ymMap[d.Format("2006-01")]
				history = append(history, gin.H{"month": d.Format("Jan 2006"), "qty": qty})
				x := float64(6 - i)
				y := float64(qty)
				sumX += x
				sumY += y
				sumXY += x * y
				sumX2 += x * x
			}

			n := 6.0
			denom := (n * sumX2) - (sumX * sumX)
			b := 0.0
			if denom != 0 {
				b = ((n * sumXY) - (sumX * sumY)) / denom
			}
			a := (sumY - (b * sumX)) / n
			predVal := math.Max(0, math.Round(a+(b*(n+1))))

			trend := "Cenderung Stabil ➖"
			if b > 0 {
				trend = "Meningkat Tajam 📈"
			} else if b < 0 {
				trend = "Menurun 📉"
			}

			predictions = gin.H{
				"product":               topProducts[0].ProductName,
				"history":               history,
				"next_month_prediction": int(predVal),
				"trend":                 trend,
			}
		}

		payload = gin.H{
			"purchases":   pc.hydratePurchases(rows, false),
			"topProducts": topProducts,
			"predictions": predictions,
		}
		_, key, _ := pc.getCache("overview", true)
		pc.setCache(key, payload)
	}

	respData := gin.H{}
	for k, v := range payload {
		respData[k] = v
	}
	respData["permissions"] = pc.purchasePermissions(c)

	c.JSON(http.StatusOK, gin.H{"status": "success", "data": respData})
}

// =========================================================================
// 9. APPROVE / REJECT / CONVERT / RETURN
// =========================================================================
func (pc *PurchaseController) ApprovePurchase(c *gin.Context) {
	if pc.denyUnless(c, []string{"U"}, "Akses Ditolak! Role Anda tidak memiliki izin Persetujuan (U) untuk menyetujui dokumen ini.", "Persetujuan") {
		return
	}
	id := c.Param("id")
	var purchase models.Purchase
	if err := pc.DB.First(&purchase, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Pesanan tidak ditemukan."})
		return
	}
	if purchase.Status != "Menunggu Persetujuan" {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Dokumen tidak dalam status Menunggu Persetujuan."})
		return
	}

	wib := time.FixedZone("WIB", 7*3600)
	approver := pc.getActorName(c)
	purchase.Status = "Pesanan"
	purchase.Notes = strings.TrimSpace(fmt.Sprintf("%s\n[DISETUJUI] Oleh: %s (%s)", purchase.Notes, approver, time.Now().In(wib).Format("02/01/2006 15:04")))
	pc.DB.Save(&purchase)
	pc.clearRelatedCaches()

	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Pesanan Pembelian (PO) berhasil DISETUJUI.", "data": purchase})
}

func (pc *PurchaseController) RejectPurchase(c *gin.Context) {
	if pc.denyUnless(c, []string{"U"}, "Akses Ditolak! Role Anda tidak memiliki izin Persetujuan (U) untuk menolak dokumen ini.", "Persetujuan") {
		return
	}
	id := c.Param("id")
	var purchase models.Purchase
	if err := pc.DB.First(&purchase, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Pesanan tidak ditemukan."})
		return
	}
	if purchase.Status != "Menunggu Persetujuan" {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Hanya dokumen berstatus Menunggu Persetujuan yang dapat ditolak."})
		return
	}

	wib := time.FixedZone("WIB", 7*3600)
	rejecter := pc.getActorName(c)
	purchase.Status = "Ditolak"
	purchase.Notes = strings.TrimSpace(fmt.Sprintf("%s\n[DITOLAK] Oleh: %s (%s)", purchase.Notes, rejecter, time.Now().In(wib).Format("02/01/2006 15:04")))
	pc.DB.Save(&purchase)
	pc.clearRelatedCaches()

	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Pesanan Pembelian (PO) telah DITOLAK secara permanen.", "data": purchase})
}

func (pc *PurchaseController) ConvertToPO(c *gin.Context) {
	if pc.denyUnless(c, []string{"U"}, "Akses ditolak: Anda tidak memiliki izin mengonversi RFQ menjadi PO.") {
		return
	}
	id := c.Param("id")
	var purchase models.Purchase
	if err := pc.DB.First(&purchase, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Dokumen tidak ditemukan."})
		return
	}
	if purchase.Status != "Penawaran" {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Hanya dokumen draf Penawaran (RFQ) yang dapat diubah ke PO."})
		return
	}

	refNo := pc.generateDocNumber("PO", time.Now())
	purchase.Status = "Menunggu Persetujuan"
	purchase.ReferenceNo = refNo
	purchase.Notes = strings.TrimSpace(purchase.Notes + "\n[Sistem] Harga disepakati Supplier. Diubah dari Draf RFQ ke PO pada " + time.Now().Format("02/01/2006"))
	pc.DB.Save(&purchase)
	pc.clearRelatedCaches()

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Penawaran disepakati! Draf berhasil diubah menjadi Pesanan Pembelian resmi (Menunggu Persetujuan).",
		"data":    purchase,
	})
}

func (pc *PurchaseController) ProcessReturn(c *gin.Context) {
	if pc.denyUnless(c, []string{"U"}, "Akses ditolak: Anda tidak memiliki izin memproses retur Pembelian.") {
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID pembelian tidak valid."})
		return
	}

	var input PurchaseReturnInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "warehouse_id dan reason wajib diisi."})
		return
	}

	statusCode := http.StatusInternalServerError
	err = pc.DB.Transaction(func(tx *gorm.DB) error {
		var purchase models.Purchase
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Preload("Items").First(&purchase, id).Error; err != nil {
			statusCode = http.StatusNotFound
			return errors.New("Pesanan tidak ditemukan.")
		}
		if purchase.Status != "Pengiriman" && purchase.Status != "Tagihan" && purchase.Status != "Selesai" && purchase.Status != "Dibayar Sebagian" {
			statusCode = http.StatusUnprocessableEntity
			return errors.New("Hanya pesanan yang sudah diterima di gudang yang dapat diretur.")
		}

		for _, item := range purchase.Items {
			var stock models.ProductStock
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("warehouse_id = ? AND product_sku = ?", input.WarehouseID, item.ProductSKU).
				First(&stock).Error; err != nil || stock.Quantity < item.Quantity {
				statusCode = http.StatusUnprocessableEntity
				return errors.New("Stok di gudang pilihan tidak mencukupi untuk diretur.")
			}
			stock.Quantity -= item.Quantity
			if err := tx.Save(&stock).Error; err != nil {
				return err
			}
		}

		// now := time.Now()
		// retCode := pc.generateDocNumber("RET", now)
		// apAcc := pc.findDetailAccount(tx, "31%", "3%")
		// invAcc := pc.findDetailAccount(tx, "13%", "16%")

		now := time.Now()
		retCode := pc.generateDocNumber("RET", now)
		apAcc := pc.findDetailAccount(tx, "211%", "21%")
		invAcc := pc.findDetailAccount(tx, "117%")

		if apAcc.Code != "" && invAcc.Code != "" {
			j1 := models.Journal{
				Date:        now,
				Description: fmt.Sprintf("Retur Pembelian (Debit Note) PO #%d - %s", purchase.ID, input.Reason),
				ReferenceNo: retCode,
			}
			if err := tx.Create(&j1).Error; err != nil {
				return err
			}
			entries := []models.JournalEntry{
				{JournalID: j1.ID, AccountCode: apAcc.Code, Debit: purchase.Total, Credit: 0},
				{JournalID: j1.ID, AccountCode: invAcc.Code, Debit: 0, Credit: purchase.Total},
			}
			if err := tx.Create(&entries).Error; err != nil {
				return err
			}
		}

		purchase.Status = "Diretur"
		purchase.Notes = strings.TrimSpace(fmt.Sprintf("%s\n[RETUR] %s (Surat Jalan Retur: %s)", purchase.Notes, input.Reason, retCode))
		return tx.Save(&purchase).Error
	})

	if err != nil {
		c.JSON(statusCode, gin.H{"status": "error", "message": err.Error()})
		return
	}

	pc.clearRelatedCaches()
	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Retur Pembelian (Debit Note) berhasil diproses!"})
}

// =========================================================================
// 10. GET /api/purchases/aging (Laporan Umur Hutang / AP Aging)
// =========================================================================
func (pc *PurchaseController) GetPayableAging(c *gin.Context) {
	if pc.denyUnless(c, []string{"R"}, "Akses ditolak: Anda tidak memiliki izin melihat Umur Hutang (AP).") {
		return
	}

	refresh := parseBoolQuery(c.Query("refresh"))
	if cached, _, ok := pc.getCache("aging", refresh); ok {
		c.JSON(http.StatusOK, gin.H{"status": "success", "data": cached})
		return
	}

	var rows []purchaseBaseRow
	pc.DB.Table("purchases p").Select(purchaseSelectJoinSQL).
		Joins("LEFT JOIN contacts c ON p.contact_id = c.id").
		Joins("LEFT JOIN accounts a ON p.payment_account_code = a.code").
		Where("p.status IN ?", []string{"Pengiriman", "Dibayar Sebagian"}).
		Order("p.due_date ASC").Scan(&rows)

	hydrated := pc.hydratePurchases(rows, false)
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	agingData := map[string]float64{
		"belum_jatuh_tempo": 0,
		"1_30_hari":         0,
		"31_60_hari":        0,
		"61_90_hari":        0,
		"lebih_90_hari":     0,
	}
	details := make([]gin.H, 0, len(rows))
	var totalHutang float64

	for idx, r := range rows {
		remaining := math.Max(0, r.Total-r.PaidAmount)
		if remaining <= 0 {
			continue
		}

		dueDt, err := time.Parse("2006-01-02", r.DueDate)
		if err != nil {
			dueDt = today
		}
		diffDays := int(today.Sub(dueDt).Hours() / 24)

		category := "belum_jatuh_tempo"
		daysOverdue := 0
		if diffDays <= 0 {
			agingData["belum_jatuh_tempo"] += remaining
		} else {
			daysOverdue = diffDays
			switch {
			case daysOverdue <= 30:
				category = "1_30_hari"
				agingData["1_30_hari"] += remaining
			case daysOverdue <= 60:
				category = "31_60_hari"
				agingData["31_60_hari"] += remaining
			case daysOverdue <= 90:
				category = "61_90_hari"
				agingData["61_90_hari"] += remaining
			default:
				category = "lebih_90_hari"
				agingData["lebih_90_hari"] += remaining
			}
		}

		totalHutang += remaining
		ref := r.ReferenceNo
		if ref == "" {
			ref = fmt.Sprintf("PO #%d", r.ID)
		}
		supplier := "-"
		if r.ContactName != nil && *r.ContactName != "" {
			supplier = *r.ContactName
		}
		phone := ""
		if r.ContactPhone != nil {
			phone = *r.ContactPhone
		}

		details = append(details, gin.H{
			"id":           r.ID,
			"reference_no": ref,
			"supplier":     supplier,
			"phone":        phone,
			"due_date":     r.DueDate,
			"total":        remaining,
			"category":     category,
			"days_overdue": daysOverdue,
			"items":        hydrated[idx]["items"],
		})
	}

	payload := gin.H{
		"agingData":   agingData,
		"details":     details,
		"totalHutang": totalHutang,
	}
	_, key, _ := pc.getCache("aging", true)
	pc.setCache(key, payload)

	c.JSON(http.StatusOK, gin.H{"status": "success", "data": payload})
}

// =========================================================================
// 11. UPDATE & DELETE PESANAN PEMBELIAN (PUT/DELETE /api/purchases/:id)
// =========================================================================
func (pc *PurchaseController) UpdatePurchase(c *gin.Context) {
	if pc.denyUnless(c, []string{"U"}, "Akses ditolak: Anda tidak memiliki izin mengubah dokumen Pembelian.") {
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID pembelian tidak valid."})
		return
	}

	var input PurchaseUpdateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Format data tidak valid: " + err.Error()})
		return
	}

	var refLabel string
	statusCode := http.StatusInternalServerError

	err = pc.DB.Transaction(func(tx *gorm.DB) error {
		var p struct {
			ID          uint
			ReferenceNo string
			ContactID   uint
			Status      string
			PaidAmount  float64
		}
		if err := tx.Table("purchases").Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id, COALESCE(reference_no, '') AS reference_no, contact_id, status, COALESCE(paid_amount, 0) AS paid_amount").
			Where("id = ?", id).First(&p).Error; err != nil {
			statusCode = http.StatusNotFound
			return errors.New("Dokumen pembelian tidak ditemukan.")
		}

		var payCount int64
		tx.Table("purchase_payments").Where("purchase_id = ?", p.ID).Count(&payCount)

		isReceived := p.Status == "Pengiriman" || p.Status == "Dibayar Sebagian" || p.Status == "Tagihan" || p.Status == "Selesai" || p.Status == "Diretur"
		hasPayments := payCount > 0 || p.PaidAmount > 0
		isEditingCore := len(input.Items) > 0 || (input.ContactID != nil && *input.ContactID != p.ContactID)

		if isEditingCore && (isReceived || hasPayments) {
			statusCode = http.StatusUnprocessableEntity
			return errors.New("Item atau supplier tidak dapat diubah karena barang sudah diterima di gudang / sudah ada pembayaran. Batalkan penerimaan barang terlebih dahulu di menu Pengiriman Pembelian.")
		}

		updates := map[string]interface{}{"updated_at": time.Now()}
		if input.Date != nil {
			updates["date"] = *input.Date
		}
		if input.DueDate != nil {
			updates["due_date"] = *input.DueDate
		}
		if input.ContactID != nil {
			updates["contact_id"] = *input.ContactID
		}
		if input.Notes != nil {
			updates["notes"] = *input.Notes
		}

		if len(input.Items) > 0 {
			if err := tx.Table("purchase_items").Where("purchase_id = ?", p.ID).Delete(nil).Error; err != nil {
				return err
			}
			var grandTotal, grandTax, grandDiscount float64
			itemRows := make([]map[string]interface{}, 0, len(input.Items))
			for _, item := range input.Items {
				bruto := float64(item.Quantity) * item.Price
				discount := math.Min(bruto, item.Discount)
				dpp := bruto - discount
				taxAmount := dpp * (float64(item.TaxRate) / 100.0)
				subTotal := dpp + taxAmount

				grandDiscount += discount
				grandTax += taxAmount
				grandTotal += subTotal

				itemRows = append(itemRows, map[string]interface{}{
					"purchase_id": p.ID,
					"product_sku": item.ProductSKU,
					"quantity":    item.Quantity,
					"price":       item.Price,
					"discount":    discount,
					"tax_rate":    item.TaxRate,
					"tax_amount":  taxAmount,
					"sub_total":   subTotal,
				})
			}
			if err := tx.Table("purchase_items").Create(&itemRows).Error; err != nil {
				return err
			}
			updates["total"] = grandTotal
			updates["total_tax"] = grandTax
			updates["total_discount"] = grandDiscount
		}

		refLabel = p.ReferenceNo
		if refLabel == "" {
			refLabel = fmt.Sprintf("PO #%d", p.ID)
		}
		return tx.Table("purchases").Where("id = ?", p.ID).Updates(updates).Error
	})

	if err != nil {
		c.JSON(statusCode, gin.H{"status": "error", "message": err.Error()})
		return
	}

	pc.clearRelatedCaches()
	c.JSON(http.StatusOK, gin.H{"status": "success", "message": fmt.Sprintf("Dokumen %s berhasil diperbarui.", refLabel)})
}

func (pc *PurchaseController) DeletePurchase(c *gin.Context) {
	if pc.denyUnless(c, []string{"D"}, "Akses ditolak: Anda tidak memiliki izin menghapus dokumen Pembelian.") {
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID pembelian tidak valid."})
		return
	}

	var refLabel string
	statusCode := http.StatusInternalServerError

	err = pc.DB.Transaction(func(tx *gorm.DB) error {
		var p struct {
			ID          uint
			ReferenceNo string
			Status      string
			PaidAmount  float64
		}
		if err := tx.Table("purchases").Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id, COALESCE(reference_no, '') AS reference_no, status, COALESCE(paid_amount, 0) AS paid_amount").
			Where("id = ?", id).First(&p).Error; err != nil {
			statusCode = http.StatusNotFound
			return errors.New("Dokumen pembelian tidak ditemukan.")
		}

		var payCount int64
		tx.Table("purchase_payments").Where("purchase_id = ?", p.ID).Count(&payCount)
		if payCount > 0 || p.PaidAmount > 0 {
			statusCode = http.StatusUnprocessableEntity
			return errors.New("Dokumen tidak dapat dihapus karena sudah memiliki riwayat pembayaran. Hapus pembayaran terkait terlebih dahulu di detail Tagihan Pembelian.")
		}
		if p.Status == "Pengiriman" || p.Status == "Dibayar Sebagian" || p.Status == "Tagihan" || p.Status == "Selesai" || p.Status == "Diretur" {
			statusCode = http.StatusUnprocessableEntity
			return errors.New("Dokumen tidak dapat dihapus karena barang sudah masuk gudang. Batalkan penerimaan barang terlebih dahulu di menu Pengiriman Pembelian agar stok dan jurnal dikembalikan.")
		}

		refLabel = p.ReferenceNo
		if refLabel == "" {
			refLabel = fmt.Sprintf("PO #%d", p.ID)
		}

		if err := tx.Table("purchase_items").Where("purchase_id = ?", p.ID).Delete(nil).Error; err != nil {
			return err
		}
		return tx.Table("purchases").Where("id = ?", p.ID).Delete(nil).Error
	})

	if err != nil {
		c.JSON(statusCode, gin.H{"status": "error", "message": err.Error()})
		return
	}

	pc.clearRelatedCaches()
	c.JSON(http.StatusOK, gin.H{"status": "success", "message": fmt.Sprintf("Dokumen %s berhasil dihapus.", refLabel)})
}

// =========================================================================
// 12. EDIT & BATALKAN PENERIMAAN (PUT /delivery & DELETE /receive)
// =========================================================================
func (pc *PurchaseController) UpdateDelivery(c *gin.Context) {
	if pc.denyUnless(c, []string{"U"}, "Akses ditolak: Anda tidak memiliki izin mengubah penerimaan barang Pembelian.") {
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID pembelian tidak valid."})
		return
	}

	var input UpdateDeliveryInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Data tidak valid: " + err.Error()})
		return
	}

	var refLabel string
	statusCode := http.StatusInternalServerError

	err = pc.DB.Transaction(func(tx *gorm.DB) error {
		var p struct {
			ID          uint
			ReferenceNo string
			Status      string
		}
		if err := tx.Table("purchases").Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id, COALESCE(reference_no, '') AS reference_no, status").
			Where("id = ?", id).First(&p).Error; err != nil {
			statusCode = http.StatusNotFound
			return errors.New("Dokumen tidak ditemukan.")
		}
		if p.Status != "Pengiriman" {
			statusCode = http.StatusUnprocessableEntity
			return errors.New("Hanya dokumen berstatus Diterima (Pengiriman) yang dapat diubah dari halaman ini.")
		}

		if err := tx.Table("purchases").Where("id = ?", p.ID).Updates(map[string]interface{}{
			"date":  input.Date,
			"notes": input.Notes,
		}).Error; err != nil {
			return err
		}

		tx.Table("journals").Where("reference_no LIKE ?", fmt.Sprintf("RCV-P-%%-%d", p.ID)).Update("date", input.Date)

		refLabel = p.ReferenceNo
		if refLabel == "" {
			refLabel = fmt.Sprintf("PO #%d", p.ID)
		}
		return nil
	})

	if err != nil {
		c.JSON(statusCode, gin.H{"status": "error", "message": err.Error()})
		return
	}

	pc.clearRelatedCaches()
	c.JSON(http.StatusOK, gin.H{"status": "success", "message": fmt.Sprintf("Data penerimaan %s berhasil diperbarui.", refLabel)})
}

func (pc *PurchaseController) CancelReceive(c *gin.Context) {
	if pc.denyUnless(c, []string{"D"}, "Akses ditolak: Anda tidak memiliki izin membatalkan penerimaan barang Pembelian.") {
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID pembelian tidak valid."})
		return
	}

	var refLabel string
	statusCode := http.StatusInternalServerError

	err = pc.DB.Transaction(func(tx *gorm.DB) error {
		var p struct {
			ID          uint
			ReferenceNo string
			Status      string
			PaidAmount  float64
			Notes       string
		}
		if err := tx.Table("purchases").Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id, COALESCE(reference_no, '') AS reference_no, status, COALESCE(paid_amount, 0) AS paid_amount, COALESCE(notes, '') AS notes").
			Where("id = ?", id).First(&p).Error; err != nil {
			statusCode = http.StatusNotFound
			return errors.New("Dokumen pembelian tidak ditemukan.")
		}

		var payCount int64
		tx.Table("purchase_payments").Where("purchase_id = ?", p.ID).Count(&payCount)
		if payCount > 0 || p.PaidAmount > 0 {
			statusCode = http.StatusUnprocessableEntity
			return errors.New("Penerimaan tidak dapat dibatalkan karena sudah memiliki pembayaran. Hapus riwayat pembayaran terlebih dahulu di menu Tagihan Pembelian.")
		}
		if p.Status != "Pengiriman" {
			statusCode = http.StatusUnprocessableEntity
			return errors.New("Hanya dokumen berstatus Pengiriman (Diterima) yang dapat dibatalkan penerimaannya.")
		}

		var targetWhID uint
		if m := reWhNote.FindStringSubmatch(p.Notes); len(m) == 2 {
			var wh models.Warehouse
			if err := tx.Select("id").Where("name = ?", strings.TrimSpace(m[1])).First(&wh).Error; err == nil {
				targetWhID = wh.ID
			}
		}

		var items []struct {
			ProductSKU string
			Quantity   int
			Price      float64
			Discount   float64
		}
		tx.Table("purchase_items").Select("product_sku, quantity, price, COALESCE(discount, 0) AS discount").
			Where("purchase_id = ?", p.ID).Scan(&items)

		for _, item := range items {
			var product models.Product
			tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("sku = ?", item.ProductSKU).First(&product)

			var stockRec models.ProductStock
			found := false
			if targetWhID > 0 {
				if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
					Where("warehouse_id = ? AND product_sku = ?", targetWhID, item.ProductSKU).
					First(&stockRec).Error; err == nil && stockRec.Quantity >= item.Quantity {
					found = true
				}
			}
			if !found {
				if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
					Where("product_sku = ? AND quantity >= ?", item.ProductSKU, item.Quantity).
					Order("quantity DESC").First(&stockRec).Error; err == nil {
					found = true
				}
			}
			if !found {
				statusCode = http.StatusUnprocessableEntity
				prodName := item.ProductSKU
				if product.Name != "" {
					prodName = product.Name
				}
				return fmt.Errorf("Gagal membatalkan penerimaan: Stok %s (%s) di gudang tidak mencukupi (kemungkinan sebagian stok sudah keluar/terjual).", prodName, item.ProductSKU)
			}

			var globalStockBefore int
			tx.Table("product_stocks").Select("COALESCE(SUM(quantity), 0)").Where("product_sku = ?", item.ProductSKU).Scan(&globalStockBefore)

			stockRec.Quantity -= item.Quantity
			if err := tx.Save(&stockRec).Error; err != nil {
				return err
			}

			if product.ID > 0 {
				bruto := float64(item.Quantity) * item.Price
				netIncoming := math.Max(0, bruto-item.Discount)
				remGlobal := globalStockBefore - item.Quantity
				if remGlobal > 0 {
					revertedVal := (float64(globalStockBefore) * product.HPP) - netIncoming
					tx.Model(&product).Update("hpp", math.Max(0, revertedVal/float64(remGlobal)))
				}
			}
		}

		var jIDs []uint
		tx.Table("journals").Where("reference_no LIKE ?", fmt.Sprintf("RCV-P-%%-%d", p.ID)).Pluck("id", &jIDs)
		if len(jIDs) > 0 {
			tx.Where("journal_id IN ?", jIDs).Delete(&models.JournalEntry{})
			tx.Where("id IN ?", jIDs).Delete(&models.Journal{})
		}

		cleanedNotes := strings.TrimSpace(reCleanWhNote.ReplaceAllString(p.Notes, ""))
		if err := tx.Table("purchases").Where("id = ?", p.ID).Updates(map[string]interface{}{
			"status": "Pesanan",
			"notes":  cleanedNotes,
		}).Error; err != nil {
			return err
		}

		refLabel = p.ReferenceNo
		if refLabel == "" {
			refLabel = fmt.Sprintf("PO #%d", p.ID)
		}
		return nil
	})

	if err != nil {
		c.JSON(statusCode, gin.H{"status": "error", "message": err.Error()})
		return
	}

	pc.clearRelatedCaches()
	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": fmt.Sprintf("Penerimaan %s berhasil dibatalkan! Stok gudang & jurnal telah dikembalikan, dokumen kini dapat diedit atau dihapus di menu Pesanan Pembelian.", refLabel),
	})
}

// =========================================================================
// 13. EDIT & HAPUS PEMBAYARAN (PUT/DELETE /api/purchases/payments/:paymentId)
// =========================================================================
func (pc *PurchaseController) UpdatePayment(c *gin.Context) {
	if pc.denyUnless(c, []string{"U"}, "Akses ditolak: Anda tidak memiliki izin mengubah pembayaran Pembelian.") {
		return
	}
	paymentID, err := strconv.ParseUint(c.Param("paymentId"), 10, 64)
	if err != nil || paymentID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID pembayaran tidak valid."})
		return
	}

	var input UpdatePaymentInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Data pembayaran tidak valid: " + err.Error()})
		return
	}

	statusCode := http.StatusInternalServerError
	err = pc.DB.Transaction(func(tx *gorm.DB) error {
		var pay struct {
			ID          uint
			PurchaseID  uint
			ReferenceNo string
		}
		if err := tx.Table("purchase_payments").Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id, purchase_id, COALESCE(reference_no, '') AS reference_no").
			Where("id = ?", paymentID).First(&pay).Error; err != nil {
			statusCode = http.StatusNotFound
			return errors.New("Pembayaran tidak ditemukan.")
		}

		var purchase struct {
			ID    uint
			Total float64
		}
		if err := tx.Table("purchases").Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id, COALESCE(total, 0) AS total").
			Where("id = ?", pay.PurchaseID).First(&purchase).Error; err != nil {
			statusCode = http.StatusNotFound
			return errors.New("Dokumen pembelian tidak ditemukan.")
		}

		var otherPaid float64
		tx.Table("purchase_payments").Select("COALESCE(SUM(amount), 0)").
			Where("purchase_id = ? AND id != ?", purchase.ID, pay.ID).Scan(&otherPaid)

		if otherPaid+input.Amount > purchase.Total+1 {
			statusCode = http.StatusUnprocessableEntity
			maxAllowed := math.Max(0, purchase.Total-otherPaid)
			return fmt.Errorf("Nominal melebihi sisa hutang. Maksimal yang dapat diinput: Rp %s", formatRupiahID(maxAllowed))
		}

		// apAcc := pc.findDetailAccount(tx, "31%", "3%")
		// var bankAcc models.Account
		// tx.Where("code = ? AND is_header = ?", input.PaymentAccount, false).First(&bankAcc)
		// if apAcc.Code == "" || bankAcc.Code == "" {
		// 	statusCode = http.StatusUnprocessableEntity
		// 	return errors.New("Akun Hutang Usaha atau Akun Kas/Bank tidak valid.")
		// }

		apAcc := pc.findDetailAccount(tx, "211%", "21%")
		var bankAcc models.Account
		tx.Where("code = ? AND is_header = ?", input.PaymentAccount, false).First(&bankAcc)
		if apAcc.Code == "" || bankAcc.Code == "" {
			statusCode = http.StatusUnprocessableEntity
			return errors.New("Akun Hutang Usaha (211%) atau Akun Kas/Bank tidak valid.")
		}

		if err := tx.Table("purchase_payments").Where("id = ?", pay.ID).Updates(map[string]interface{}{
			"date":                 input.Date,
			"payment_account_code": input.PaymentAccount,
			"amount":               input.Amount,
			"payment_type":         input.PaymentType,
			"notes":                nullableTrimmedString(input.Notes),
			"updated_at":           time.Now(),
		}).Error; err != nil {
			return err
		}

		if pay.ReferenceNo != "" {
			var journal models.Journal
			if err := tx.Where("reference_no = ?", pay.ReferenceNo).First(&journal).Error; err == nil {
				parsedDate, _ := time.Parse("2006-01-02", input.Date)
				tx.Model(&journal).Updates(map[string]interface{}{
					"date":        parsedDate,
					"description": fmt.Sprintf("%s Hutang PO #%d (%s) - Ref: %s", input.PaymentType, purchase.ID, bankAcc.Name, pay.ReferenceNo),
				})
				tx.Where("journal_id = ?", journal.ID).Delete(&models.JournalEntry{})
				entries := []models.JournalEntry{
					{JournalID: journal.ID, AccountCode: apAcc.Code, Debit: input.Amount, Credit: 0},
					{JournalID: journal.ID, AccountCode: bankAcc.Code, Debit: 0, Credit: input.Amount},
				}
				tx.Create(&entries)
			}
		}

		totalPaidNow := math.Min(purchase.Total, otherPaid+input.Amount)
		newStatus := "Pengiriman"
		if purchase.Total-totalPaidNow <= 1 {
			newStatus = "Tagihan"
		} else if totalPaidNow > 0 {
			newStatus = "Dibayar Sebagian"
		}

		var latestAcc *string
		tx.Table("purchase_payments").Select("payment_account_code").
			Where("purchase_id = ?", purchase.ID).Order("date DESC, id DESC").Limit(1).Scan(&latestAcc)

		return tx.Table("purchases").Where("id = ?", purchase.ID).Updates(map[string]interface{}{
			"status":               newStatus,
			"paid_amount":          totalPaidNow,
			"payment_account_code": latestAcc,
		}).Error
	})

	if err != nil {
		c.JSON(statusCode, gin.H{"status": "error", "message": err.Error()})
		return
	}

	pc.clearRelatedCaches()
	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Pembayaran hutang dan jurnal kas/bank berhasil diperbarui."})
}

func (pc *PurchaseController) DestroyPayment(c *gin.Context) {
	if pc.denyUnless(c, []string{"D"}, "Akses ditolak: Anda tidak memiliki izin menghapus pembayaran Pembelian.") {
		return
	}
	paymentID, err := strconv.ParseUint(c.Param("paymentId"), 10, 64)
	if err != nil || paymentID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID pembayaran tidak valid."})
		return
	}

	statusCode := http.StatusInternalServerError
	err = pc.DB.Transaction(func(tx *gorm.DB) error {
		var pay struct {
			ID          uint
			PurchaseID  uint
			ReferenceNo string
		}
		if err := tx.Table("purchase_payments").Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id, purchase_id, COALESCE(reference_no, '') AS reference_no").
			Where("id = ?", paymentID).First(&pay).Error; err != nil {
			statusCode = http.StatusNotFound
			return errors.New("Pembayaran tidak ditemukan.")
		}

		if pay.ReferenceNo != "" {
			var jIDs []uint
			tx.Table("journals").Where("reference_no = ?", pay.ReferenceNo).Pluck("id", &jIDs)
			if len(jIDs) > 0 {
				tx.Where("journal_id IN ?", jIDs).Delete(&models.JournalEntry{})
				tx.Where("id IN ?", jIDs).Delete(&models.Journal{})
			}
		}

		if err := tx.Table("purchase_payments").Where("id = ?", pay.ID).Delete(nil).Error; err != nil {
			return err
		}

		var remainingPaid float64
		tx.Table("purchase_payments").Select("COALESCE(SUM(amount), 0)").Where("purchase_id = ?", pay.PurchaseID).Scan(&remainingPaid)

		var latestAcc *string
		tx.Table("purchase_payments").Select("payment_account_code").
			Where("purchase_id = ?", pay.PurchaseID).Order("date DESC, id DESC").Limit(1).Scan(&latestAcc)

		newStatus := "Pengiriman"
		if remainingPaid > 0 {
			newStatus = "Dibayar Sebagian"
		}

		return tx.Table("purchases").Where("id = ?", pay.PurchaseID).Updates(map[string]interface{}{
			"status":               newStatus,
			"paid_amount":          remainingPaid,
			"payment_account_code": latestAcc,
		}).Error
	})

	if err != nil {
		c.JSON(statusCode, gin.H{"status": "error", "message": err.Error()})
		return
	}

	pc.clearRelatedCaches()
	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Pembayaran dan jurnal kas/bank terkait berhasil dihapus. Status hutang telah disesuaikan kembali."})
}