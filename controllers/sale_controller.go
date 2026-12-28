// // controllers/sale_controller.go
// package controllers

// import (
// 	"net/http"
// 	"time"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"

// 	"accounting-be/models"
// )

// type SaleController struct {
// 	DB *gorm.DB
// }

// type SaleItemInput struct {
// 	ProductSKU string  `json:"product_sku" binding:"required"`
// 	Quantity   int     `json:"quantity" binding:"required,min=1"`
// 	Price      float64 `json:"price" binding:"required,min=0"`
// }

// type SaleInput struct {
// 	Date        string          `json:"date" binding:"required"`
// 	DueDate     string          `json:"due_date"`
// 	ReferenceNo string          `json:"reference_no"`
// 	ContactID   uint            `json:"contact_id" binding:"required"`
// 	Notes       string          `json:"notes"`
// 	Items       []SaleItemInput `json:"items" binding:"required,min=1"`
// }

// // GET /api/sales
// func (sc *SaleController) GetSales(c *gin.Context) {
// 	var sales []models.Sale
// 	query := sc.DB.Preload("Contact").
// 		Preload("Items").
// 		Preload("Items.Product").
// 		Order("date desc, id desc")

// 	status := c.Query("status")
// 	if status != "" {
// 		query = query.Where("status = ?", status)
// 	}

// 	if err := query.Find(&sales).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data penjualan"})
// 		return
// 	}
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "data": sales})
// }

// // POST /api/sales (Buat Pesanan Penjualan / SO)
// func (sc *SaleController) CreateSale(c *gin.Context) {
// 	var input SaleInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
// 		return
// 	}

// 	parsedDate, _ := time.Parse("2006-01-02", input.Date)
// 	parsedDueDate, _ := time.Parse("2006-01-02", input.DueDate)
// 	if input.DueDate == "" { parsedDueDate = parsedDate }

// 	tx := sc.DB.Begin()

// 	sale := models.Sale{
// 		Date:        parsedDate,
// 		DueDate:     parsedDueDate,
// 		ReferenceNo: input.ReferenceNo,
// 		ContactID:   input.ContactID,
// 		Status:      "Pesanan",
// 		Notes:       input.Notes,
// 		Total:       0,
// 	}

// 	if err := tx.Create(&sale).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan pesanan penjualan"})
// 		return
// 	}

// 	var grandTotal float64
// 	for _, itemInput := range input.Items {
// 		subTotal := float64(itemInput.Quantity) * itemInput.Price
// 		grandTotal += subTotal

// 		saleItem := models.SaleItem{
// 			SaleID:     sale.ID,
// 			ProductSKU: itemInput.ProductSKU,
// 			Quantity:   itemInput.Quantity,
// 			Price:      itemInput.Price,
// 			SubTotal:   subTotal,
// 		}
// 		if err := tx.Create(&saleItem).Error; err != nil {
// 			tx.Rollback()
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan detail item penjualan"})
// 			return
// 		}
// 	}

// 	if err := tx.Model(&sale).Update("Total", grandTotal).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui total penjualan"})
// 		return
// 	}

// 	tx.Commit()
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Pesanan Penjualan berhasil dibuat"})
// }

// // PUT /api/sales/:id/deliver (Pengiriman: Otomatis Kurangi Stok Gudang)
// func (sc *SaleController) DeliverSale(c *gin.Context) {
// 	id := c.Param("id")
// 	var sale models.Sale
// 	if err := sc.DB.Preload("Items").First(&sale, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Pesanan tidak ditemukan"})
// 		return
// 	}

// 	if sale.Status != "Pesanan" {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Status pesanan tidak valid untuk dikirim"})
// 		return
// 	}

// 	tx := sc.DB.Begin()
// 	sale.Status = "Pengiriman"
// 	if err := tx.Save(&sale).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengupdate status pengiriman"})
// 		return
// 	}

// 	// Kurangi Stok Produk
// 	for _, item := range sale.Items {
// 		var product models.Product
// 		if err := tx.Where("sku = ?", item.ProductSKU).First(&product).Error; err != nil {
// 			tx.Rollback()
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Produk tidak ditemukan: " + item.ProductSKU})
// 			return
// 		}

// 		if product.Stock < item.Quantity {
// 			tx.Rollback()
// 			c.JSON(http.StatusBadRequest, gin.H{"error": "Stok tidak mencukupi untuk produk: " + product.Name})
// 			return
// 		}

// 		product.Stock -= item.Quantity
// 		if err := tx.Save(&product).Error; err != nil {
// 			tx.Rollback()
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengurangi stok produk"})
// 			return
// 		}
// 	}

// 	tx.Commit()
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Barang berhasil dikirim dan stok gudang dikurangi!"})
// }

// // PUT /api/sales/:id/invoice (Tagihan: Otomatis Buat Jurnal Piutang, Pendapatan, dan HPP)
// func (sc *SaleController) CreateInvoice(c *gin.Context) {
// 	id := c.Param("id")
// 	var sale models.Sale
// 	if err := sc.DB.Preload("Items").First(&sale, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Data pengiriman tidak ditemukan"})
// 		return
// 	}

// 	if sale.Status != "Pengiriman" {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Hanya dokumen dengan status 'Pengiriman' yang dapat ditagih"})
// 		return
// 	}

// 	tx := sc.DB.Begin()
// 	sale.Status = "Tagihan"
// 	if err := tx.Save(&sale).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengupdate status tagihan"})
// 		return
// 	}

// 	// Hitung Total HPP dari item yang terjual
// 	var totalHPP float64
// 	for _, item := range sale.Items {
// 		var prod models.Product
// 		tx.Where("sku = ?", item.ProductSKU).First(&prod)
// 		totalHPP += float64(item.Quantity) * prod.HPP
// 	}

// 	// Cari Akun Akuntansi (Piutang Usaha '112', Pendapatan '411', HPP '511', Persediaan '113')
// 	var arAcc, revAcc, cogsAcc, invAcc models.Account
// 	tx.Where("code LIKE ?", "112%").First(&arAcc)   // Piutang Usaha
// 	tx.Where("code LIKE ?", "411%").First(&revAcc)   // Pendapatan Penjualan
// 	tx.Where("code LIKE ?", "511%").First(&cogsAcc)  // Beban Pokok Penjualan (HPP)
// 	tx.Where("code LIKE ?", "113%").First(&invAcc)   // Persediaan

// 	if arAcc.Code == "" || revAcc.Code == "" {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Konfigurasi Akun Piutang atau Pendapatan di CoA belum lengkap"})
// 		return
// 	}

// 	// // 1. Buat Jurnal Piutang & Pendapatan
// 	// j1 := models.Journal{Date: time.Now(), Description: "Tagihan Penjualan SO #" + id, Reference: "INV-S-" + id}
// 	// tx.Create(&j1)
// 	// tx.Create(&models.JournalEntry{JournalID: j1.ID, AccountCode: arAcc.Code, Debit: sale.Total, Credit: 0})
// 	// tx.Create(&models.JournalEntry{JournalID: j1.ID, AccountCode: revAcc.Code, Debit: 0, Credit: sale.Total})

// 	// // 2. Buat Jurnal HPP & Persediaan (Jika akun HPP & Persediaan tersedia)
// 	// if cogsAcc.Code != "" && invAcc.Code != "" && totalHPP > 0 {
// 	// 	j2 := models.Journal{Date: time.Now(), Description: "HPP Penjualan SO #" + id, Reference: "COGS-S-" + id}
// 	// 	tx.Create(&j2)
// 	// 	tx.Create(&models.JournalEntry{JournalID: j2.ID, AccountCode: cogsAcc.Code, Debit: totalHPP, Credit: 0})
// 	// 	tx.Create(&models.JournalEntry{JournalID: j2.ID, AccountCode: invAcc.Code, Debit: 0, Credit: totalHPP})
// 	// }
	
// 	// 1. Buat Jurnal Piutang & Pendapatan
// 	j1 := models.Journal{Date: time.Now(), Description: "Tagihan Penjualan SO #" + id + " (INV-S-" + id + ")"}
// 	tx.Create(&j1)
// 	tx.Create(&models.JournalEntry{JournalID: j1.ID, AccountCode: arAcc.Code, Debit: sale.Total, Credit: 0})
// 	tx.Create(&models.JournalEntry{JournalID: j1.ID, AccountCode: revAcc.Code, Debit: 0, Credit: sale.Total})

// 	// 2. Buat Jurnal HPP & Persediaan (Jika akun HPP & Persediaan tersedia)
// 	if cogsAcc.Code != "" && invAcc.Code != "" && totalHPP > 0 {
// 		j2 := models.Journal{Date: time.Now(), Description: "HPP Penjualan SO #" + id + " (COGS-S-" + id + ")"}
// 		tx.Create(&j2)
// 		tx.Create(&models.JournalEntry{JournalID: j2.ID, AccountCode: cogsAcc.Code, Debit: totalHPP, Credit: 0})
// 		tx.Create(&models.JournalEntry{JournalID: j2.ID, AccountCode: invAcc.Code, Debit: 0, Credit: totalHPP})
// 	}

// 	tx.Commit()
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Tagihan Penjualan & Jurnal Akuntansi berhasil diterbitkan!"})
// }

// // controllers/sale_controller.go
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

// type SaleController struct {
// 	DB *gorm.DB
// }

// var romanMonths = map[time.Month]string{
// 	time.January: "I", time.February: "II", time.March: "III", time.April: "IV",
// 	time.May: "V", time.June: "VI", time.July: "VII", time.August: "VIII",
// 	time.September: "IX", time.October: "X", time.November: "XI", time.December: "XII",
// }

// func (sc *SaleController) generateDocNumber(docType string, date time.Time) string {
// 	month := int(date.Month())
// 	year := date.Year()
// 	suffix := fmt.Sprintf("/%s/MPM/%s/%d", docType, romanMonths[date.Month()], year)

// 	var latestRef string
// 	if docType == "SO" || docType == "QT" {
// 		sc.DB.Model(&models.Sale{}).
// 			Select("reference_no").
// 			Where("YEAR(date) = ? AND MONTH(date) = ? AND reference_no LIKE ?", year, month, "%"+suffix).
// 			Order("id DESC").
// 			Limit(1).
// 			Scan(&latestRef)
// 	} else {
// 		sc.DB.Model(&models.Journal{}).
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

// func (sc *SaleController) findDetailAccount(tx *gorm.DB, prefixes ...string) models.Account {
// 	var acc models.Account
// 	for _, p := range prefixes {
// 		if err := tx.Where("code LIKE ? AND is_header = ?", p, false).First(&acc).Error; err == nil && acc.Code != "" {
// 			return acc
// 		}
// 	}
// 	return acc
// }

// // GET /api/sales
// func (sc *SaleController) GetSales(c *gin.Context) {
// 	var sales []models.Sale
// 	query := sc.DB.Preload("Contact").
// 		Preload("Items").
// 		Preload("Items.Product").
// 		Preload("PaymentAccount").
// 		Order("date desc, id desc")

// 	if status := c.Query("status"); status != "" {
// 		query = query.Where("status = ?", status)
// 	}

// 	if err := query.Find(&sales).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data penjualan"})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":        "success",
// 		"data":          sales,
// 		"nextDocNumber": sc.generateDocNumber("SO", time.Now()),
// 	})
// }

// type SaleItemInput struct {
// 	ProductSKU string  `json:"product_sku" binding:"required"`
// 	Quantity   int     `json:"quantity" binding:"required,min=1"`
// 	Price      float64 `json:"price" binding:"required,min=0"`
// 	TaxRate    int     `json:"tax_rate"`
// }

// type SaleInput struct {
// 	Date      string          `json:"date" binding:"required"`
// 	DueDate   string          `json:"due_date"`
// 	ContactID uint            `json:"contact_id" binding:"required"`
// 	Notes     string          `json:"notes"`
// 	Action    string          `json:"action"` // "quotation" atau "so"
// 	Items     []SaleItemInput `json:"items" binding:"required,min=1"`
// }

// // POST /api/sales
// func (sc *SaleController) CreateSale(c *gin.Context) {
// 	var input SaleInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
// 		return
// 	}

// 	parsedDate, err := time.Parse("2006-01-02", input.Date)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format tanggal tidak valid"})
// 		return
// 	}
// 	parsedDueDate := parsedDate
// 	if input.DueDate != "" {
// 		if d, err := time.Parse("2006-01-02", input.DueDate); err == nil {
// 			parsedDueDate = d
// 		}
// 	}

// 	prefix := "SO"
// 	status := "Menunggu Persetujuan"
// 	if input.Action == "quotation" {
// 		prefix = "QT"
// 		status = "Penawaran"
// 	}

// 	refNo := sc.generateDocNumber(prefix, parsedDate)
// 	tx := sc.DB.Begin()

// 	sale := models.Sale{
// 		Date:        parsedDate,
// 		DueDate:     parsedDueDate,
// 		ReferenceNo: refNo,
// 		ContactID:   input.ContactID,
// 		Status:      status,
// 		Notes:       input.Notes,
// 	}

// 	if err := tx.Create(&sale).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan dokumen penjualan"})
// 		return
// 	}

// 	var grandTotal, grandTax float64
// 	for _, item := range input.Items {
// 		dpp := float64(item.Quantity) * item.Price
// 		taxAmount := dpp * (float64(item.TaxRate) / 100.0)
// 		subTotal := dpp + taxAmount

// 		grandTax += taxAmount
// 		grandTotal += subTotal

// 		saleItem := models.SaleItem{
// 			SaleID:     sale.ID,
// 			ProductSKU: item.ProductSKU,
// 			Quantity:   item.Quantity,
// 			Price:      item.Price,
// 			TaxRate:    item.TaxRate,
// 			TaxAmount:  taxAmount,
// 			SubTotal:   subTotal,
// 		}
// 		if err := tx.Create(&saleItem).Error; err != nil {
// 			tx.Rollback()
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan item penjualan"})
// 			return
// 		}

// 		// Update harga jual produk terbaru
// 		tx.Model(&models.Product{}).Where("sku = ?", item.ProductSKU).Update("sell_price", item.Price)
// 	}

// 	if err := tx.Model(&sale).Updates(map[string]interface{}{
// 		"total":     grandTotal,
// 		"total_tax": grandTax,
// 	}).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui total penjualan"})
// 		return
// 	}

// 	tx.Commit()
// 	msg := "Pesanan Penjualan (SO)"
// 	if input.Action == "quotation" {
// 		msg = "Draf Penawaran (Quotation)"
// 	}
// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": fmt.Sprintf("Dokumen %s berhasil dibuat dengan nomor: %s", msg, refNo),
// 		"data":    sale,
// 	})
// }

// // POST /api/sales/:id/convert (Penawaran -> Menunggu Persetujuan)
// func (sc *SaleController) ConvertToSO(c *gin.Context) {
// 	id := c.Param("id")
// 	var sale models.Sale
// 	if err := sc.DB.First(&sale, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Dokumen tidak ditemukan"})
// 		return
// 	}
// 	if sale.Status != "Penawaran" {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Hanya dokumen draf Penawaran yang dapat diubah ke SO"})
// 		return
// 	}

// 	refNo := sc.generateDocNumber("SO", time.Now())
// 	sale.Status = "Menunggu Persetujuan"
// 	sale.ReferenceNo = refNo
// 	sale.Notes = strings.TrimSpace(sale.Notes + "\n[Sistem] Klien Setuju. Diubah dari Draf Penawaran ke SO pada " + time.Now().Format("02/01/2006"))

// 	sc.DB.Save(&sale)
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Penawaran berhasil diubah menjadi Pesanan Penjualan (SO): " + refNo})
// }

// // POST /api/sales/:id/approve
// func (sc *SaleController) ApproveSale(c *gin.Context) {
// 	id := c.Param("id")
// 	var sale models.Sale
// 	if err := sc.DB.First(&sale, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Pesanan tidak ditemukan"})
// 		return
// 	}
// 	if sale.Status != "Menunggu Persetujuan" {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Dokumen tidak dalam status Menunggu Persetujuan"})
// 		return
// 	}

// 	sale.Status = "Pesanan"
// 	sale.Notes = strings.TrimSpace(sale.Notes + "\n[DISETUJUI] (" + time.Now().Format("02/01/2006 15:04") + ")")
// 	sc.DB.Save(&sale)
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Pesanan Penjualan (SO) berhasil disetujui dan siap dikirim."})
// }

// // POST /api/sales/:id/reject
// func (sc *SaleController) RejectSale(c *gin.Context) {
// 	id := c.Param("id")
// 	var sale models.Sale
// 	if err := sc.DB.First(&sale, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Pesanan tidak ditemukan"})
// 		return
// 	}

// 	sale.Status = "Ditolak"
// 	sale.Notes = strings.TrimSpace(sale.Notes + "\n[DITOLAK] (" + time.Now().Format("02/01/2006 15:04") + ")")
// 	sc.DB.Save(&sale)
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Pesanan Penjualan (SO) telah ditolak."})
// }

// // PUT /api/sales/:id/deliver (Pengiriman: Kurangi Stok + Jurnal Piutang/Pendapatan & HPP/Persediaan)
// func (sc *SaleController) DeliverSale(c *gin.Context) {
// 	id := c.Param("id")
// 	var sale models.Sale
// 	if err := sc.DB.Preload("Items").First(&sale, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Pesanan tidak ditemukan"})
// 		return
// 	}
// 	if sale.Status != "Pesanan" {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Status pesanan tidak valid untuk dikirim"})
// 		return
// 	}

// 	tx := sc.DB.Begin()
// 	var totalHPP float64
// 	var deliveryLogs []string

// 	for _, item := range sale.Items {
// 		var product models.Product
// 		if err := tx.Where("sku = ?", item.ProductSKU).First(&product).Error; err != nil {
// 			tx.Rollback()
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Produk tidak ditemukan: " + item.ProductSKU})
// 			return
// 		}
// 		if product.Stock < item.Quantity {
// 			tx.Rollback()
// 			c.JSON(http.StatusBadRequest, gin.H{"error": "Stok tidak mencukupi untuk produk: " + product.Name})
// 			return
// 		}

// 		product.Stock -= item.Quantity
// 		if err := tx.Save(&product).Error; err != nil {
// 			tx.Rollback()
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengurangi stok produk"})
// 			return
// 		}

// 		totalHPP += float64(item.Quantity) * product.HPP
// 		deliveryLogs = append(deliveryLogs, fmt.Sprintf("%s (%d unit)", product.Name, item.Quantity))
// 	}

// 	arAcc := sc.findDetailAccount(tx, "12%")
// 	revAcc := sc.findDetailAccount(tx, "50%", "4%")
// 	cogsAcc := sc.findDetailAccount(tx, "60%", "5%")
// 	invAcc := sc.findDetailAccount(tx, "13%", "16%")

// 	if arAcc.Code == "" || revAcc.Code == "" || cogsAcc.Code == "" || invAcc.Code == "" {
// 		tx.Rollback()
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Konfigurasi Akun (Piutang 12%, Persediaan 13%, Pendapatan 50%, HPP 60%) belum lengkap di CoA!"})
// 		return
// 	}

// 	now := time.Now()
// 	journalCode := sc.generateDocNumber("SJ", now)

// 	sale.Status = "Pengiriman"
// 	sale.Notes = strings.TrimSpace(sale.Notes + fmt.Sprintf("\n[No. SJ: %s] %s", journalCode, strings.Join(deliveryLogs, " | ")))
// 	if err := tx.Save(&sale).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui status pengiriman"})
// 		return
// 	}

// 	// Jurnal 1: Piutang (D) vs Pendapatan (K)
// 	j1 := models.Journal{
// 		Date:        now,
// 		Description: fmt.Sprintf("Pengiriman Penjualan SO #%d - Surat Jalan: %s", sale.ID, journalCode),
// 		ReferenceNo: journalCode,
// 	}
// 	tx.Create(&j1)
// 	tx.Create(&models.JournalEntry{JournalID: j1.ID, AccountCode: arAcc.Code, Debit: sale.Total, Credit: 0})
// 	tx.Create(&models.JournalEntry{JournalID: j1.ID, AccountCode: revAcc.Code, Debit: 0, Credit: sale.Total})

// 	// Jurnal 2: HPP (D) vs Persediaan (K)
// 	if totalHPP > 0 {
// 		j2 := models.Journal{
// 			Date:        now,
// 			Description: fmt.Sprintf("HPP Pengiriman SO #%d (Surat Jalan: %s)", sale.ID, journalCode),
// 			ReferenceNo: journalCode,
// 		}
// 		tx.Create(&j2)
// 		tx.Create(&models.JournalEntry{JournalID: j2.ID, AccountCode: cogsAcc.Code, Debit: totalHPP, Credit: 0})
// 		tx.Create(&models.JournalEntry{JournalID: j2.ID, AccountCode: invAcc.Code, Debit: 0, Credit: totalHPP})
// 	}

// 	tx.Commit()
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Barang berhasil dikirim dengan Surat Jalan: " + journalCode})
// }

// type InvoiceInput struct {
// 	PaymentAccount string `json:"payment_account" binding:"required"`
// }

// // PUT /api/sales/:id/invoice (Pelunasan Piutang: Kas/Bank (D) vs Piutang (K))
// func (sc *SaleController) CreateInvoice(c *gin.Context) {
// 	id := c.Param("id")
// 	var input InvoiceInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Harap pilih rekening Kas/Bank penerima dana"})
// 		return
// 	}

// 	var sale models.Sale
// 	if err := sc.DB.Preload("Items").First(&sale, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Data pengiriman tidak ditemukan"})
// 		return
// 	}
// 	if sale.Status != "Pengiriman" {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Hanya dokumen berstatus Pengiriman yang dapat dilunasi"})
// 		return
// 	}

// 	tx := sc.DB.Begin()
// 	var bankAcc models.Account
// 	tx.Where("code = ? AND is_header = ?", input.PaymentAccount, false).First(&bankAcc)
// 	arAcc := sc.findDetailAccount(tx, "12%")

// 	if bankAcc.Code == "" || arAcc.Code == "" {
// 		tx.Rollback()
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Akun Kas/Bank atau Piutang Usaha (12%) tidak ditemukan di CoA"})
// 		return
// 	}

// 	now := time.Now()
// 	journalCode := sc.generateDocNumber("GKP", now)

// 	sale.Status = "Tagihan"
// 	sale.PaymentAccountCode = &input.PaymentAccount
// 	sale.Notes = strings.TrimSpace(sale.Notes + "\n[Lunas] Diterbitkan Invoice Nomor: " + journalCode)
// 	if err := tx.Save(&sale).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui status tagihan"})
// 		return
// 	}

// 	j1 := models.Journal{
// 		Date:        now,
// 		Description: fmt.Sprintf("Pelunasan Piutang SO #%d - Invoice: %s", sale.ID, journalCode),
// 		ReferenceNo: journalCode,
// 	}
// 	tx.Create(&j1)
// 	tx.Create(&models.JournalEntry{JournalID: j1.ID, AccountCode: bankAcc.Code, Debit: sale.Total, Credit: 0})
// 	tx.Create(&models.JournalEntry{JournalID: j1.ID, AccountCode: arAcc.Code, Debit: 0, Credit: sale.Total})

// 	tx.Commit()
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Pembayaran berhasil! Invoice bernomor " + journalCode + " telah diterbitkan."})
// }

// type ReturnInput struct {
// 	Reason string `json:"reason" binding:"required"`
// }

// // POST /api/sales/:id/return (Retur Penjualan / Credit Note)
// func (sc *SaleController) ProcessReturn(c *gin.Context) {
// 	id := c.Param("id")
// 	var input ReturnInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Alasan retur wajib diisi"})
// 		return
// 	}

// 	var sale models.Sale
// 	if err := sc.DB.Preload("Items").First(&sale, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Pesanan tidak ditemukan"})
// 		return
// 	}
// 	if sale.Status != "Pengiriman" && sale.Status != "Tagihan" && sale.Status != "Selesai" {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Hanya pesanan yang sudah terkirim yang dapat diproses retur"})
// 		return
// 	}

// 	tx := sc.DB.Begin()
// 	var totalHPP float64
// 	for _, item := range sale.Items {
// 		var product models.Product
// 		if err := tx.Where("sku = ?", item.ProductSKU).First(&product).Error; err == nil {
// 			product.Stock += item.Quantity
// 			tx.Save(&product)
// 			totalHPP += float64(item.Quantity) * product.HPP
// 		}
// 	}

// 	arAcc := sc.findDetailAccount(tx, "12%")
// 	revAcc := sc.findDetailAccount(tx, "50%", "4%")
// 	cogsAcc := sc.findDetailAccount(tx, "60%", "5%")
// 	invAcc := sc.findDetailAccount(tx, "13%", "16%")

// 	now := time.Now()
// 	retCode := sc.generateDocNumber("RET", now)

// 	if revAcc.Code != "" && arAcc.Code != "" {
// 		j1 := models.Journal{
// 			Date:        now,
// 			Description: fmt.Sprintf("Retur Penjualan (Credit Note) SO #%d - %s", sale.ID, input.Reason),
// 			ReferenceNo: retCode,
// 		}
// 		tx.Create(&j1)
// 		tx.Create(&models.JournalEntry{JournalID: j1.ID, AccountCode: revAcc.Code, Debit: sale.Total, Credit: 0})
// 		tx.Create(&models.JournalEntry{JournalID: j1.ID, AccountCode: arAcc.Code, Debit: 0, Credit: sale.Total})
// 	}

// 	if totalHPP > 0 && invAcc.Code != "" && cogsAcc.Code != "" {
// 		j2 := models.Journal{
// 			Date:        now,
// 			Description: fmt.Sprintf("Pembalikan HPP Retur SO #%d", sale.ID),
// 			ReferenceNo: retCode,
// 		}
// 		tx.Create(&j2)
// 		tx.Create(&models.JournalEntry{JournalID: j2.ID, AccountCode: invAcc.Code, Debit: totalHPP, Credit: 0})
// 		tx.Create(&models.JournalEntry{JournalID: j2.ID, AccountCode: cogsAcc.Code, Debit: 0, Credit: totalHPP})
// 	}

// 	sale.Status = "Diretur"
// 	sale.Notes = strings.TrimSpace(sale.Notes + fmt.Sprintf("\n[RETUR] %s (No. Dokumen: %s)", input.Reason, retCode))
// 	tx.Save(&sale)

// 	tx.Commit()
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Retur Penjualan (Credit Note) berhasil diproses: " + retCode})
// }

// // GET /api/sales/aging (Laporan Umur Piutang / AR Aging)
// func (sc *SaleController) GetReceivableAging(c *gin.Context) {
// 	var unpaidSales []models.Sale
// 	sc.DB.Preload("Contact").
// 		Where("status = ?", "Pengiriman").
// 		Order("due_date asc").
// 		Find(&unpaidSales)

// 	now := time.Now().Truncate(24 * time.Hour)
// 	agingData := map[string]float64{
// 		"belum_jatuh_tempo": 0,
// 		"1_30_hari":         0,
// 		"31_60_hari":        0,
// 		"61_90_hari":        0,
// 		"lebih_90_hari":     0,
// 	}

// 	details := make([]map[string]interface{}, 0, len(unpaidSales))
// 	var totalPiutang float64

// 	for _, sale := range unpaidSales {
// 		due := sale.DueDate.Truncate(24 * time.Hour)
// 		diffDays := int(now.Sub(due).Hours() / 24)

// 		category := "belum_jatuh_tempo"
// 		daysOverdue := 0

// 		if diffDays <= 0 {
// 			agingData["belum_jatuh_tempo"] += sale.Total
// 		} else {
// 			daysOverdue = diffDays
// 			switch {
// 			case daysOverdue <= 30:
// 				category = "1_30_hari"
// 				agingData["1_30_hari"] += sale.Total
// 			case daysOverdue <= 60:
// 				category = "31_60_hari"
// 				agingData["31_60_hari"] += sale.Total
// 			case daysOverdue <= 90:
// 				category = "61_90_hari"
// 				agingData["61_90_hari"] += sale.Total
// 			default:
// 				category = "lebih_90_hari"
// 				agingData["lebih_90_hari"] += sale.Total
// 			}
// 		}

// 		totalPiutang += sale.Total
// 		ref := sale.ReferenceNo
// 		if ref == "" {
// 			ref = fmt.Sprintf("SO #%d", sale.ID)
// 		}

// 		details = append(details, map[string]interface{}{
// 			"id":           sale.ID,
// 			"reference_no": ref,
// 			"customer":     sale.Contact.Name,
// 			"phone":        sale.Contact.Phone,
// 			"due_date":     sale.DueDate.Format("2006-01-02"),
// 			"total":        sale.Total,
// 			"category":     category,
// 			"days_overdue": daysOverdue,
// 		})
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":       "success",
// 		"agingData":    agingData,
// 		"details":      details,
// 		"totalPiutang": totalPiutang,
// 	})
// }

// // GET /api/sales/overview
// func (sc *SaleController) GetSalesOverview(c *gin.Context) {
// 	var sales []models.Sale
// 	sc.DB.Preload("Contact").Preload("Items.Product").Order("date desc, id desc").Find(&sales)

// 	type TopProduct struct {
// 		ProductSKU   string  `json:"product_sku"`
// 		ProductName  string  `json:"product_name"`
// 		TotalQty     float64 `json:"total_qty"`
// 		TotalRevenue float64 `json:"total_revenue"`
// 	}
// 	topProducts := []TopProduct{}
// 	sc.DB.Table("sale_items").
// 		Select("sale_items.product_sku, COALESCE(products.name, sale_items.product_sku) AS product_name, SUM(sale_items.quantity) AS total_qty, SUM(sale_items.sub_total) AS total_revenue").
// 		Joins("LEFT JOIN products ON products.sku = sale_items.product_sku").
// 		Group("sale_items.product_sku, products.name").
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
// 			sc.DB.Table("sale_items").
// 				Select("COALESCE(SUM(sale_items.quantity), 0)").
// 				Joins("JOIN sales ON sales.id = sale_items.sale_id").
// 				Where("sale_items.product_sku = ? AND MONTH(sales.date) = ? AND YEAR(sales.date) = ?", topSKU, int(d.Month()), d.Year()).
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
// 		"sales":       sales,
// 		"topProducts": topProducts,
// 		"predictions": predictions,
// 	})
// }

// controllers/sale_controller.go
package controllers

import (
	"bytes"
	"crypto/md5"
	"encoding/csv"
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

type SaleController struct {
	DB *gorm.DB

	cacheMu  sync.RWMutex
	cacheVer int64
	cacheMap map[string]*saleCacheEntry
}

const saleModuleName = "Penjualan"

var romanMonths = map[time.Month]string{
	time.January: "I", time.February: "II", time.March: "III", time.April: "IV",
	time.May: "V", time.June: "VI", time.July: "VII", time.August: "VIII",
	time.September: "IX", time.October: "X", time.November: "XI", time.December: "XII",
}

var (
	reInvSlashSO = regexp.MustCompile(`(?i)/SO(/|$)`)
	reInvStartSO = regexp.MustCompile(`(?i)^SO\b`)
	reFifoWhLog  = regexp.MustCompile(`(?i)(\d+)\s+unit\s+dari\s+([^,)]+)`)
	reReturRef   = regexp.MustCompile(`(?i)No\.\s*Retur:\s*([^\s)]+)`)
)

type saleCacheEntry struct {
	data      gin.H
	expiresAt time.Time
}

type SaleItemInput struct {
	ProductSKU string  `json:"product_sku" binding:"required"`
	Quantity   int     `json:"quantity" binding:"required,min=1"`
	Price      float64 `json:"price" binding:"required,min=0"`
	Discount   float64 `json:"discount" binding:"gte=0"`
	TaxRate    int     `json:"tax_rate" binding:"oneof=0 11 12"`
}

type SaleInput struct {
	Date      string          `json:"date" binding:"required"`
	DueDate   string          `json:"due_date"`
	ContactID uint            `json:"contact_id" binding:"required"`
	Notes     string          `json:"notes"`
	Action    string          `json:"action" binding:"omitempty,oneof=so quotation"`
	Items     []SaleItemInput `json:"items" binding:"required,min=1,dive"`
}

type SaleUpdateInput struct {
	Date      *string         `json:"date"`
	DueDate   *string         `json:"due_date"`
	ContactID *uint           `json:"contact_id"`
	Notes     *string         `json:"notes"`
	Items     []SaleItemInput `json:"items"`
}

type DeliverItemInput struct {
	SaleID     uint `json:"sale_id" binding:"required,gte=1"`
	SaleItemID uint `json:"sale_item_id" binding:"required,gte=1"`
	Quantity   int  `json:"quantity" binding:"required,min=1"`
}

type DeliverSaleInput struct {
	ContactID    uint               `json:"contact_id" binding:"required,gte=1"`
	DeliveryDate string             `json:"delivery_date"`
	DriverInfo   string             `json:"driver_info" binding:"omitempty,max=150"`
	Notes        string             `json:"notes" binding:"omitempty,max=500"`
	Items        []DeliverItemInput `json:"items" binding:"required,min=1,dive"`
}

type UpdateSaleDeliveryInput struct {
	DeliveryDate string `json:"delivery_date" binding:"required"`
	DriverInfo   string `json:"driver_info" binding:"omitempty,max=150"`
	Notes        string `json:"notes" binding:"omitempty,max=500"`
}

type SaleReturnInput struct {
	WarehouseID uint   `json:"warehouse_id" binding:"required,gte=1"`
	Reason      string `json:"reason" binding:"required,max=255"`
}

type InvoicePaymentInput struct {
	DueDate        string  `json:"due_date" binding:"required"`
	PaymentAccount string  `json:"payment_account" binding:"required"`
	Amount         float64 `json:"amount" binding:"omitempty,gte=1"`
	PaymentType    string  `json:"payment_type" binding:"omitempty,oneof=DP Cicilan Pelunasan"`
	PaymentNotes   string  `json:"payment_notes" binding:"omitempty,max=255"`
}

func (sc *SaleController) clearRelatedCaches() {
	sc.cacheMu.Lock()
	sc.cacheVer++
	sc.cacheMap = make(map[string]*saleCacheEntry)
	sc.cacheMu.Unlock()
}

func (sc *SaleController) getCache(suffix string, refresh bool) (gin.H, string, bool) {
	sc.cacheMu.RLock()
	key := fmt.Sprintf("api_web_sales_v%d_%s", sc.cacheVer, suffix)
	if !refresh && sc.cacheMap != nil {
		if entry, ok := sc.cacheMap[key]; ok && time.Now().Before(entry.expiresAt) {
			data := entry.data
			sc.cacheMu.RUnlock()
			return data, key, true
		}
	}
	sc.cacheMu.RUnlock()
	return nil, key, false
}

func (sc *SaleController) setCache(key string, data gin.H) {
	sc.cacheMu.Lock()
	if sc.cacheMap == nil {
		sc.cacheMap = make(map[string]*saleCacheEntry)
	}
	sc.cacheMap[key] = &saleCacheEntry{
		data:      data,
		expiresAt: time.Now().Add(60 * time.Second),
	}
	sc.cacheMu.Unlock()
}

func (sc *SaleController) canAction(c *gin.Context, action, module string) bool {
	role := ""
	if r, exists := c.Get("role"); exists {
		role = fmt.Sprint(r)
	}
	if role == "" {
		return true
	}
	rolePerms := getCachedRolePermissions(sc.DB, false)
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

func (sc *SaleController) denyUnless(c *gin.Context, actions []string, msg string, module ...string) bool {
	mod := saleModuleName
	if len(module) > 0 && module[0] != "" {
		mod = module[0]
	}
	for _, a := range actions {
		if sc.canAction(c, a, mod) {
			return false
		}
	}
	c.JSON(http.StatusForbidden, gin.H{"status": "error", "message": msg})
	return true
}

func (sc *SaleController) salePermissions(c *gin.Context) gin.H {
	return gin.H{
		"can_create":  sc.canAction(c, "C", saleModuleName),
		"can_read":    sc.canAction(c, "R", saleModuleName),
		"can_update":  sc.canAction(c, "U", saleModuleName),
		"can_delete":  sc.canAction(c, "D", saleModuleName),
		"can_approve": sc.canAction(c, "U", "Persetujuan"),
	}
}

func (sc *SaleController) getActorName(c *gin.Context) string {
	if uidVal, exists := c.Get("user_id"); exists {
		var u models.User
		if err := sc.DB.Select("full_name, name").Where("id = ?", uidVal).First(&u).Error; err == nil {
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

func (sc *SaleController) generateDocNumber(docType string, date time.Time) string {
	startOfMonth := time.Date(date.Year(), date.Month(), 1, 0, 0, 0, 0, date.Location()).Format("2006-01-02")
	nextMonthStart := time.Date(date.Year(), date.Month()+1, 1, 0, 0, 0, 0, date.Location()).Format("2006-01-02")
	suffix := fmt.Sprintf("/%s/MPM/%s/%d", docType, romanMonths[date.Month()], date.Year())

	var latestRef string
	switch docType {
	case "SO", "QT":
		sc.DB.Table("sales").
			Select("reference_no").
			Where("date >= ? AND date < ? AND reference_no LIKE ?", startOfMonth, nextMonthStart, "%"+suffix).
			Order("id DESC").Limit(1).Scan(&latestRef)
	case "SJ":
		sc.DB.Table("sale_deliveries").
			Select("sj_number").
			Where("delivery_date >= ? AND delivery_date < ? AND sj_number LIKE ?", startOfMonth, nextMonthStart, "%"+suffix).
			Order("id DESC").Limit(1).Scan(&latestRef)
	default:
		sc.DB.Table("journals").
			Select("reference_no").
			Where("date >= ? AND date < ? AND reference_no LIKE ?", startOfMonth, nextMonthStart, "%"+suffix).
			Order("id DESC").Limit(1).Scan(&latestRef)
	}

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

func (sc *SaleController) findDetailAccount(tx *gorm.DB, prefixes ...string) models.Account {
	var acc models.Account
	for _, p := range prefixes {
		if err := tx.Where("code LIKE ? AND is_header = ?", p, false).First(&acc).Error; err == nil && acc.Code != "" {
			return acc
		}
	}
	return acc
}

func formatInvoiceNumber(refNo string, id uint) string {
	raw := strings.TrimSpace(refNo)
	if raw == "" {
		return fmt.Sprintf("INV #%d", id)
	}
	if reInvSlashSO.MatchString(raw) {
		return reInvSlashSO.ReplaceAllString(raw, "/INV$1")
	}
	if reInvStartSO.MatchString(raw) {
		return reInvStartSO.ReplaceAllString(raw, "INV")
	}
	return raw
}

func (sc *SaleController) syncSaleStatuses(tx *gorm.DB, saleID uint) error {
	var s struct {
		Status     string
		Total      float64
		PaidAmount float64
	}
	if err := tx.Table("sales").
		Select("COALESCE(status, '') AS status, COALESCE(total, 0) AS total, COALESCE(paid_amount, 0) AS paid_amount").
		Where("id = ?", saleID).First(&s).Error; err != nil {
		return err
	}

	var qtyAgg struct {
		TotalOrdered   int `gorm:"column:total_ordered"`
		TotalDelivered int `gorm:"column:total_delivered"`
	}
	tx.Table("sale_items").
		Select("COALESCE(SUM(quantity), 0) AS total_ordered, COALESCE(SUM(delivered_qty), 0) AS total_delivered").
		Where("sale_id = ?", saleID).Scan(&qtyAgg)

	deliveryStatus := "Belum Dikirim"
	if qtyAgg.TotalDelivered > 0 && qtyAgg.TotalDelivered < qtyAgg.TotalOrdered {
		deliveryStatus = "Dikirim Sebagian"
	} else if qtyAgg.TotalDelivered >= qtyAgg.TotalOrdered && qtyAgg.TotalOrdered > 0 {
		deliveryStatus = "Terkirim Penuh"
	}

	remainingPay := math.Max(0, s.Total-s.PaidAmount)
	paymentStatus := "Belum Dibayar"
	if remainingPay <= 1 && s.Total > 0 {
		paymentStatus = "Lunas"
	} else if s.PaidAmount > 0 {
		paymentStatus = "Dibayar Sebagian"
	}

	mainStatus := s.Status
	if s.Status != "Diretur" && s.Status != "Ditolak" {
		if paymentStatus == "Lunas" && deliveryStatus == "Terkirim Penuh" {
			mainStatus = "Selesai"
		} else if paymentStatus == "Lunas" {
			mainStatus = "Tagihan"
		} else if paymentStatus == "Dibayar Sebagian" {
			mainStatus = "Dibayar Sebagian"
		} else if deliveryStatus != "Belum Dikirim" {
			mainStatus = "Pengiriman"
		} else {
			mainStatus = "Pesanan"
		}
	}

	return tx.Table("sales").Where("id = ?", saleID).Updates(map[string]interface{}{
		"status":          mainStatus,
		"payment_status":  paymentStatus,
		"delivery_status": deliveryStatus,
	}).Error
}

func (sc *SaleController) validateStockAvailability(tx *gorm.DB, items []SaleItemInput, prefixMsg string) error {
	reqBySku := map[string]int{}
	for _, it := range items {
		reqBySku[it.ProductSKU] += it.Quantity
	}
	for sku, reqQty := range reqBySku {
		var prod models.Product
		tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("sku, name").Where("sku = ?", sku).First(&prod)
		var avail int
		tx.Table("product_stocks").Select("COALESCE(SUM(quantity), 0)").Where("product_sku = ?", sku).Scan(&avail)

		prodName := sku
		if prod.Name != "" {
			prodName = prod.Name
		}
		if avail <= 0 {
			return fmt.Errorf("%s: Stok produk %s (%s) sedang kosong (0)!", prefixMsg, prodName, sku)
		}
		if reqQty > avail {
			return fmt.Errorf("%s: Stok produk %s (%s) tidak mencukupi (Tersedia: %d, Diminta: %d).", prefixMsg, prodName, sku, avail, reqQty)
		}
	}
	return nil
}

// Helper: hydrate sales + relasi secara batch (tanpa N+1)
type saleBaseRow struct {
	ID                 uint    `gorm:"column:id"`
	Date               string  `gorm:"column:date"`
	DueDate            string  `gorm:"column:due_date"`
	ReferenceNo        string  `gorm:"column:reference_no"`
	ContactID          uint    `gorm:"column:contact_id"`
	PaymentAccountCode *string `gorm:"column:payment_account_code"`
	Total              float64 `gorm:"column:total"`
	TotalTax           float64 `gorm:"column:total_tax"`
	TotalDiscount      float64 `gorm:"column:total_discount"`
	PaidAmount         float64 `gorm:"column:paid_amount"`
	Status             string  `gorm:"column:status"`
	PaymentStatus      string  `gorm:"column:payment_status"`
	DeliveryStatus     string  `gorm:"column:delivery_status"`
	Notes              string  `gorm:"column:notes"`
	ContactName        *string `gorm:"column:contact_name"`
	ContactPhone       *string `gorm:"column:contact_phone"`
	ContactAddress     *string `gorm:"column:contact_address"`
	ContactTaxType     *string `gorm:"column:contact_tax_type"`
	ContactTaxNum      *string `gorm:"column:contact_tax_num"`
	PayAccName         *string `gorm:"column:pay_acc_name"`
}

const saleSelectJoinSQL = `
	s.id,
	COALESCE(DATE_FORMAT(s.date, '%Y-%m-%d'), '') AS date,
	COALESCE(DATE_FORMAT(s.due_date, '%Y-%m-%d'), '') AS due_date,
	COALESCE(s.reference_no, '') AS reference_no,
	s.contact_id,
	s.payment_account_code,
	COALESCE(s.total, 0) AS total,
	COALESCE(s.total_tax, 0) AS total_tax,
	COALESCE(s.total_discount, 0) AS total_discount,
	COALESCE(s.paid_amount, 0) AS paid_amount,
	COALESCE(s.status, '') AS status,
	COALESCE(s.payment_status, 'Belum Dibayar') AS payment_status,
	COALESCE(s.delivery_status, 'Belum Dikirim') AS delivery_status,
	COALESCE(s.notes, '') AS notes,
	c.name AS contact_name,
	c.phone AS contact_phone,
	c.address AS contact_address,
	c.tax_id_type AS contact_tax_type,
	c.tax_id_number AS contact_tax_num,
	a.name AS pay_acc_name
`

func (sc *SaleController) hydrateSales(rows []saleBaseRow, includePayments, includeDeliveries, includeInvoiceNo bool) []gin.H {
	if len(rows) == 0 {
		return []gin.H{}
	}

	ids := make([]uint, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.ID)
	}

	type itemRow struct {
		ID           uint    `gorm:"column:id"`
		SaleID       uint    `gorm:"column:sale_id"`
		ProductSKU   string  `gorm:"column:product_sku"`
		Quantity     int     `gorm:"column:quantity"`
		DeliveredQty int     `gorm:"column:delivered_qty"`
		Price        float64 `gorm:"column:price"`
		Discount     float64 `gorm:"column:discount"`
		TaxRate      int     `gorm:"column:tax_rate"`
		TaxAmount    float64 `gorm:"column:tax_amount"`
		SubTotal     float64 `gorm:"column:sub_total"`
		ProductName  *string `gorm:"column:product_name"`
		ProductUnit  *string `gorm:"column:product_unit"`
	}
	var iRows []itemRow
	sc.DB.Table("sale_items si").
		Select("si.id, si.sale_id, si.product_sku, si.quantity, COALESCE(si.delivered_qty, 0) AS delivered_qty, si.price, COALESCE(si.discount, 0) AS discount, COALESCE(si.tax_rate, 0) AS tax_rate, COALESCE(si.tax_amount, 0) AS tax_amount, si.sub_total, p.name AS product_name, p.unit AS product_unit").
		Joins("LEFT JOIN products p ON si.product_sku = p.sku").
		Where("si.sale_id IN ?", ids).Scan(&iRows)

	itemsMap := map[uint][]gin.H{}
	for _, it := range iRows {
		var prodObj interface{}
		if it.ProductName != nil {
			prodObj = gin.H{"sku": it.ProductSKU, "name": *it.ProductName, "unit": it.ProductUnit}
		}
		itemsMap[it.SaleID] = append(itemsMap[it.SaleID], gin.H{
			"id":            it.ID,
			"sale_id":       it.SaleID,
			"product_sku":   it.ProductSKU,
			"quantity":      it.Quantity,
			"delivered_qty": it.DeliveredQty,
			"price":         it.Price,
			"discount":      it.Discount,
			"tax_rate":      it.TaxRate,
			"tax_amount":    it.TaxAmount,
			"sub_total":     it.SubTotal,
			"product":       prodObj,
		})
	}

	paymentsMap := map[uint][]gin.H{}
	if includePayments {
		type payRow struct {
			ID                 uint    `gorm:"column:id"`
			SaleID             uint    `gorm:"column:sale_id"`
			Date               string  `gorm:"column:date"`
			PaymentType        string  `gorm:"column:payment_type"`
			PaymentAccountCode string  `gorm:"column:payment_account_code"`
			Amount             float64 `gorm:"column:amount"`
			ReferenceNo        *string `gorm:"column:reference_no"`
			Notes              *string `gorm:"column:notes"`
			AccName            *string `gorm:"column:acc_name"`
		}
		var pRows []payRow
		sc.DB.Table("sale_payments sp").
			Select("sp.id, sp.sale_id, COALESCE(DATE_FORMAT(sp.date, '%Y-%m-%d'), '') AS date, sp.payment_type, sp.payment_account_code, sp.amount, sp.reference_no, sp.notes, a.name AS acc_name").
			Joins("LEFT JOIN accounts a ON sp.payment_account_code = a.code").
			Where("sp.sale_id IN ?", ids).Order("sp.date ASC, sp.id ASC").Scan(&pRows)

		for _, pr := range pRows {
			var accObj interface{}
			if pr.AccName != nil {
				accObj = gin.H{"code": pr.PaymentAccountCode, "name": *pr.AccName}
			}
			paymentsMap[pr.SaleID] = append(paymentsMap[pr.SaleID], gin.H{
				"id":                   pr.ID,
				"sale_id":              pr.SaleID,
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

	delivItemsMap := map[uint][]gin.H{}
	if includeDeliveries {
		type dRow struct {
			ID             uint    `gorm:"column:id"`
			SaleID         uint    `gorm:"column:sale_id"`
			SaleDeliveryID uint    `gorm:"column:sale_delivery_id"`
			SJNumber       string  `gorm:"column:sj_number"`
			DeliveryDate   string  `gorm:"column:delivery_date"`
			DriverInfo     *string `gorm:"column:driver_info"`
			Status         string  `gorm:"column:status"`
		}
		var dRows []dRow
		sc.DB.Table("sale_delivery_items sdi").
			Select("sdi.id, sdi.sale_id, sdi.sale_delivery_id, sd.sj_number, COALESCE(DATE_FORMAT(sd.delivery_date, '%Y-%m-%d'), '') AS delivery_date, sd.driver_info, sd.status").
			Joins("LEFT JOIN sale_deliveries sd ON sdi.sale_delivery_id = sd.id").
			Where("sdi.sale_id IN ?", ids).Scan(&dRows)

		for _, dr := range dRows {
			delivItemsMap[dr.SaleID] = append(delivItemsMap[dr.SaleID], gin.H{
				"id":               dr.ID,
				"sale_id":          dr.SaleID,
				"sale_delivery_id": dr.SaleDeliveryID,
				"delivery": gin.H{
					"id":            dr.SaleDeliveryID,
					"sj_number":     dr.SJNumber,
					"delivery_date": dr.DeliveryDate,
					"driver_info":   dr.DriverInfo,
					"status":        dr.Status,
				},
			})
		}
	}

	out := make([]gin.H, 0, len(rows))
	for _, r := range rows {
		var contactObj interface{}
		if r.ContactName != nil {
			contactObj = gin.H{
				"id":            r.ContactID,
				"name":          *r.ContactName,
				"phone":         r.ContactPhone,
				"address":       r.ContactAddress,
				"tax_id_type":   r.ContactTaxType,
				"tax_id_number": r.ContactTaxNum,
			}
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
			"total_tax":            r.TotalTax,
			"total_discount":       r.TotalDiscount,
			"paid_amount":          r.PaidAmount,
			"status":               r.Status,
			"payment_status":       r.PaymentStatus,
			"delivery_status":      r.DeliveryStatus,
			"notes":                r.Notes,
			"contact":              contactObj,
			"payment_account":      payAccObj,
			"items":                items,
		}
		if includeInvoiceNo {
			obj["invoice_no"] = formatInvoiceNumber(r.ReferenceNo, r.ID)
		}
		if includePayments {
			p := paymentsMap[r.ID]
			if p == nil {
				p = []gin.H{}
			}
			obj["payments"] = p
		}
		if includeDeliveries {
			d := delivItemsMap[r.ID]
			if d == nil {
				d = []gin.H{}
			}
			obj["delivery_items"] = d
		}
		out = append(out, obj)
	}
	return out
}

// =========================================================================
// 1. GET /api/sales
// =========================================================================
func (sc *SaleController) GetSales(c *gin.Context) {
	if sc.denyUnless(c, []string{"R"}, "Akses ditolak: Anda tidak memiliki izin melihat data Penjualan.") {
		return
	}

	status := strings.TrimSpace(c.Query("status"))
	refresh := parseBoolQuery(c.Query("refresh"))

	suffix := "index_all"
	if status != "" {
		sum := md5.Sum([]byte(status))
		suffix = "index_" + hex.EncodeToString(sum[:])
	}

	var payload gin.H
	if cached, _, ok := sc.getCache(suffix, refresh); ok {
		payload = cached
	} else {
		q := sc.DB.Table("sales s").Select(saleSelectJoinSQL).
			Joins("LEFT JOIN contacts c ON s.contact_id = c.id").
			Joins("LEFT JOIN accounts a ON s.payment_account_code = a.code")
		if status != "" {
			q = q.Where("s.status = ?", status)
		}

		var rows []saleBaseRow
		if err := q.Order("s.date DESC, s.id DESC").Scan(&rows).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal mengambil data penjualan."})
			return
		}

		var customers []struct {
			ID   uint   `json:"id"`
			Name string `json:"name"`
		}
		sc.DB.Table("contacts").Select("id, name").Where("type = ?", "Customer").Order("name ASC").Scan(&customers)

		var products []struct {
			SKU        string  `json:"sku"`
			Name       string  `json:"name"`
			Unit       string  `json:"unit"`
			SellPrice  float64 `json:"sell_price"`
			TotalStock int     `json:"total_stock"`
		}
		sc.DB.Table("products").
			Select("products.sku, products.name, COALESCE(products.unit, '') AS unit, COALESCE(products.sell_price, 0) AS sell_price, COALESCE(SUM(product_stocks.quantity), 0) AS total_stock").
			Joins("LEFT JOIN product_stocks ON products.sku = product_stocks.product_sku").
			Where("products.deleted_at IS NULL").
			Group("products.sku, products.name, products.unit, products.sell_price").
			Order("products.name ASC").Scan(&products)

		payload = gin.H{
			"sales":         sc.hydrateSales(rows, false, false, false),
			"nextDocNumber": sc.generateDocNumber("SO", time.Now()),
			"customers":     customers,
			"products":      products,
		}
		_, key, _ := sc.getCache(suffix, true)
		sc.setCache(key, payload)
	}

	respData := gin.H{}
	for k, v := range payload {
		respData[k] = v
	}
	respData["permissions"] = sc.salePermissions(c)
	c.JSON(http.StatusOK, gin.H{"status": "success", "data": respData})
}

// =========================================================================
// 2. GET /api/sales/:id
// =========================================================================
func (sc *SaleController) ShowSale(c *gin.Context) {
	if sc.denyUnless(c, []string{"R"}, "Akses ditolak: Anda tidak memiliki izin melihat detail Penjualan.") {
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID penjualan tidak valid."})
		return
	}

	var rows []saleBaseRow
	sc.DB.Table("sales s").Select(saleSelectJoinSQL).
		Joins("LEFT JOIN contacts c ON s.contact_id = c.id").
		Joins("LEFT JOIN accounts a ON s.payment_account_code = a.code").
		Where("s.id = ?", id).Scan(&rows)

	if len(rows) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Dokumen penjualan tidak ditemukan."})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   sc.hydrateSales(rows, true, true, true)[0],
	})
}

// =========================================================================
// 3. POST /api/sales
// =========================================================================
func (sc *SaleController) CreateSale(c *gin.Context) {
	if sc.denyUnless(c, []string{"C"}, "Akses ditolak: Anda tidak memiliki izin membuat dokumen Penjualan.") {
		return
	}

	var input SaleInput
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
		action = "so"
	}
	prefix := "SO"
	status := "Menunggu Persetujuan"
	if action == "quotation" {
		prefix = "QT"
		status = "Penawaran"
	}

	var createdID uint
	var refNo string
	statusCode := http.StatusInternalServerError

	err = sc.DB.Transaction(func(tx *gorm.DB) error {
		if action == "so" {
			if err := sc.validateStockAvailability(tx, input.Items, "Gagal membuat SO"); err != nil {
				statusCode = http.StatusUnprocessableEntity
				return err
			}
		}

		refNo = sc.generateDocNumber(prefix, parsedDate)
		header := map[string]interface{}{
			"date":            input.Date,
			"due_date":        dueDateStr,
			"reference_no":    refNo,
			"contact_id":      input.ContactID,
			"status":          status,
			"payment_status":  "Belum Dibayar",
			"delivery_status": "Belum Dikirim",
			"notes":           input.Notes,
			"total":           0,
			"paid_amount":     0,
			"total_tax":       0,
			"total_discount":  0,
			"created_at":      time.Now(),
			"updated_at":      time.Now(),
		}
		if err := tx.Table("sales").Create(&header).Error; err != nil {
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
				"sale_id":       createdID,
				"product_sku":   item.ProductSKU,
				"quantity":      item.Quantity,
				"delivered_qty": 0,
				"price":         item.Price,
				"discount":      discount,
				"tax_rate":      item.TaxRate,
				"tax_amount":    taxAmount,
				"sub_total":     subTotal,
			})

			tx.Table("products").Where("sku = ?", item.ProductSKU).Update("sell_price", item.Price)
		}

		if err := tx.Table("sale_items").Create(&itemRows).Error; err != nil {
			return err
		}

		return tx.Table("sales").Where("id = ?", createdID).Updates(map[string]interface{}{
			"total":          grandTotal,
			"total_tax":      grandTax,
			"total_discount": grandDiscount,
		}).Error
	})

	if err != nil {
		c.JSON(statusCode, gin.H{"status": "error", "message": err.Error()})
		return
	}

	sc.clearRelatedCaches()

	var rows []saleBaseRow
	sc.DB.Table("sales s").Select(saleSelectJoinSQL).
		Joins("LEFT JOIN contacts c ON s.contact_id = c.id").
		Joins("LEFT JOIN accounts a ON s.payment_account_code = a.code").
		Where("s.id = ?", createdID).Scan(&rows)

	msg := "Pesanan Penjualan (SO)"
	if action == "quotation" {
		msg = "Draf Penawaran (Quotation)"
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": fmt.Sprintf("Dokumen %s berhasil dibuat dengan nomor: %s", msg, refNo),
		"data":    sc.hydrateSales(rows, false, false, false)[0],
	})
}

// =========================================================================
// 4. POST /api/sales/deliveries (Multi-Invoice Partial Delivery + FIFO)
// =========================================================================
func (sc *SaleController) executeDeliver(c *gin.Context, input DeliverSaleInput) {
	deliveryDateStr := strings.TrimSpace(input.DeliveryDate)
	if deliveryDateStr == "" {
		deliveryDateStr = time.Now().Format("2006-01-02")
	}
	parsedDate, err := time.Parse("2006-01-02", deliveryDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Format delivery_date tidak valid (YYYY-MM-DD)."})
		return
	}

	sjNumber := sc.generateDocNumber("SJ", parsedDate)
	var deliveryID uint
	var invSummary string
	statusCode := http.StatusInternalServerError

	var createdBy interface{}
	if uidVal, exists := c.Get("user_id"); exists {
		createdBy = uidVal
	}

	err = sc.DB.Transaction(func(tx *gorm.DB) error {
		// arAcc := sc.findDetailAccount(tx, "12%")
		// revAcc := sc.findDetailAccount(tx, "50%", "4%")
		// cogsAcc := sc.findDetailAccount(tx, "60%", "5%")
		// invAcc := sc.findDetailAccount(tx, "13%", "16%")

		// if arAcc.Code == "" || revAcc.Code == "" || cogsAcc.Code == "" || invAcc.Code == "" {
		// 	statusCode = http.StatusUnprocessableEntity
		// 	return errors.New("Konfigurasi Akun (Piutang 12%, Persediaan 13%, Pendapatan 50%, HPP 60%) belum lengkap di CoA!")
		// }

		arAcc := sc.findDetailAccount(tx, "114.1%", "114%")
		revAcc := sc.findDetailAccount(tx, "411%", "4%")
		cogsAcc := sc.findDetailAccount(tx, "511%")
		invAcc := sc.findDetailAccount(tx, "117%")

		if arAcc.Code == "" || revAcc.Code == "" || cogsAcc.Code == "" || invAcc.Code == "" {
			statusCode = http.StatusUnprocessableEntity
			return errors.New("Konfigurasi Akun (Piutang 114%, Persediaan 117%, Pendapatan 411%, HPP 511%) belum lengkap di CoA!")
		}

		delivRow := map[string]interface{}{
			"sj_number":     sjNumber,
			"contact_id":    input.ContactID,
			"delivery_date": deliveryDateStr,
			"driver_info":   nullableTrimmedString(input.DriverInfo),
			"notes":         nullableTrimmedString(input.Notes),
			"status":        "Terkirim",
			"created_by":    createdBy,
			"created_at":    time.Now(),
			"updated_at":    time.Now(),
		}
		if err := tx.Table("sale_deliveries").Create(&delivRow).Error; err != nil {
			return err
		}
		tx.Raw("SELECT LAST_INSERT_ID()").Scan(&deliveryID)

		var totalDeliveredRev, totalDeliveredHpp float64
		touchedSaleIDs := map[uint]bool{}
		logsBySale := map[uint][]string{}

		for _, reqItem := range input.Items {
			var sale struct {
				ID          uint
				ContactID   uint
				Status      string
				ReferenceNo string
			}
			if err := tx.Table("sales").Clauses(clause.Locking{Strength: "UPDATE"}).
				Select("id, contact_id, status, COALESCE(reference_no, '') AS reference_no").
				Where("id = ?", reqItem.SaleID).First(&sale).Error; err != nil {
				statusCode = http.StatusNotFound
				return errors.New("Dokumen penjualan tidak ditemukan.")
			}

			if sale.ContactID != input.ContactID {
				statusCode = http.StatusUnprocessableEntity
				return errors.New("1 Surat Jalan hanya dapat menampung Invoice dari 1 Pelanggan yang sama.")
			}
			if sale.Status == "Penawaran" || sale.Status == "Menunggu Persetujuan" || sale.Status == "Ditolak" || sale.Status == "Diretur" {
				statusCode = http.StatusUnprocessableEntity
				return fmt.Errorf("Dokumen %s tidak valid untuk dikirim.", sale.ReferenceNo)
			}

			var sItem struct {
				ID           uint
				ProductSKU   string
				Quantity     int
				DeliveredQty int
				SubTotal     float64
			}
			if err := tx.Table("sale_items").Clauses(clause.Locking{Strength: "UPDATE"}).
				Select("id, product_sku, quantity, COALESCE(delivered_qty, 0) AS delivered_qty, sub_total").
				Where("id = ? AND sale_id = ?", reqItem.SaleItemID, reqItem.SaleID).First(&sItem).Error; err != nil {
				statusCode = http.StatusNotFound
				return errors.New("Item penjualan tidak ditemukan.")
			}

			remQty := sItem.Quantity - sItem.DeliveredQty
			if reqItem.Quantity > remQty {
				statusCode = http.StatusUnprocessableEntity
				return fmt.Errorf("Kuantitas kirim (%d) melebihi sisa item (%d) pada %s", reqItem.Quantity, remQty, sale.ReferenceNo)
			}

			var product models.Product
			if err := tx.Unscoped().Clauses(clause.Locking{Strength: "UPDATE"}).Where("sku = ?", sItem.ProductSKU).First(&product).Error; err != nil {
				statusCode = http.StatusUnprocessableEntity
				return fmt.Errorf("Master produk %s tidak ditemukan.", sItem.ProductSKU)
			}

			type whStockRow struct {
				ID            uint
				WarehouseID   uint
				Quantity      int
				WarehouseName string
			}
			var availStocks []whStockRow
			tx.Table("product_stocks ps").Clauses(clause.Locking{Strength: "UPDATE"}).
				Select("ps.id, ps.warehouse_id, ps.quantity, COALESCE(w.name, 'Gudang Utama') AS warehouse_name").
				Joins("LEFT JOIN warehouses w ON ps.warehouse_id = w.id").
				Where("ps.product_sku = ? AND ps.quantity > 0", sItem.ProductSKU).
				Order("ps.id ASC").Scan(&availStocks)

			sumAvail := 0
			for _, st := range availStocks {
				sumAvail += st.Quantity
			}
			if sumAvail < reqItem.Quantity {
				statusCode = http.StatusUnprocessableEntity
				return fmt.Errorf("Stok gabungan seluruh gudang tidak mencukupi untuk produk: %s", product.Name)
			}

			needed := reqItem.Quantity
			takenNotes := []string{}
			for _, st := range availStocks {
				if needed <= 0 {
					break
				}
				take := st.Quantity
				if needed < take {
					take = needed
				}
				if err := tx.Table("product_stocks").Where("id = ?", st.ID).Update("quantity", st.Quantity-take).Error; err != nil {
					return err
				}
				needed -= take
				takenNotes = append(takenNotes, fmt.Sprintf("%d unit dari %s", take, st.WarehouseName))
			}

			whLog := fmt.Sprintf("%s (%s)", product.Name, strings.Join(takenNotes, ", "))
			itemHpp := float64(reqItem.Quantity) * product.HPP
			newDeliv := sItem.DeliveredQty + reqItem.Quantity

			prevRev := 0.0
			if sItem.Quantity > 0 {
				prevRev = math.Round((float64(sItem.DeliveredQty)/float64(sItem.Quantity))*sItem.SubTotal*100) / 100
			}
			var itemRev float64
			if newDeliv >= sItem.Quantity {
				itemRev = math.Max(0, sItem.SubTotal-prevRev)
			} else {
				itemRev = math.Round((float64(reqItem.Quantity)/float64(sItem.Quantity))*sItem.SubTotal*100) / 100
			}

			totalDeliveredHpp += itemHpp
			totalDeliveredRev += itemRev

			dItemRow := map[string]interface{}{
				"sale_delivery_id": deliveryID,
				"sale_id":          reqItem.SaleID,
				"sale_item_id":     reqItem.SaleItemID,
				"product_sku":      sItem.ProductSKU,
				"quantity":         reqItem.Quantity,
				"hpp_unit":         product.HPP,
				"warehouse_log":    whLog,
				"created_at":       time.Now(),
				"updated_at":       time.Now(),
			}
			if err := tx.Table("sale_delivery_items").Create(&dItemRow).Error; err != nil {
				return err
			}

			if err := tx.Table("sale_items").Where("id = ?", sItem.ID).Update("delivered_qty", newDeliv).Error; err != nil {
				return err
			}

			touchedSaleIDs[reqItem.SaleID] = true
			logsBySale[reqItem.SaleID] = append(logsBySale[reqItem.SaleID], whLog)
		}

		invoiceRefs := []string{}
		for sID := range touchedSaleIDs {
			var s struct {
				ReferenceNo string
				Notes       string
			}
			tx.Table("sales").Select("COALESCE(reference_no, '') AS reference_no, COALESCE(notes, '') AS notes").Where("id = ?", sID).First(&s)
			newNotes := strings.TrimSpace(fmt.Sprintf("%s\n[No. SJ: %s] [AUTO-FIFO] %s", s.Notes, sjNumber, strings.Join(logsBySale[sID], " | ")))
			tx.Table("sales").Where("id = ?", sID).Update("notes", newNotes)
			if err := sc.syncSaleStatuses(tx, sID); err != nil {
				return err
			}
			ref := s.ReferenceNo
			if ref == "" {
				ref = fmt.Sprintf("SO #%d", sID)
			}
			invoiceRefs = append(invoiceRefs, ref)
		}
		invSummary = strings.Join(invoiceRefs, ", ")

		entries := []models.JournalEntry{}
		if totalDeliveredRev > 0 {
			j1 := models.Journal{
				Date:        parsedDate,
				Description: fmt.Sprintf("Pengiriman Surat Jalan %s (%s)", sjNumber, invSummary),
				ReferenceNo: sjNumber,
			}
			if err := tx.Create(&j1).Error; err != nil {
				return err
			}
			entries = append(entries,
				models.JournalEntry{JournalID: j1.ID, AccountCode: arAcc.Code, Debit: totalDeliveredRev, Credit: 0},
				models.JournalEntry{JournalID: j1.ID, AccountCode: revAcc.Code, Debit: 0, Credit: totalDeliveredRev},
			)
		}
		if totalDeliveredHpp > 0 {
			j2 := models.Journal{
				Date:        parsedDate,
				Description: fmt.Sprintf("HPP Pengiriman Surat Jalan %s (%s)", sjNumber, invSummary),
				ReferenceNo: sjNumber,
			}
			if err := tx.Create(&j2).Error; err != nil {
				return err
			}
			entries = append(entries,
				models.JournalEntry{JournalID: j2.ID, AccountCode: cogsAcc.Code, Debit: totalDeliveredHpp, Credit: 0},
				models.JournalEntry{JournalID: j2.ID, AccountCode: invAcc.Code, Debit: 0, Credit: totalDeliveredHpp},
			)
		}
		if len(entries) > 0 {
			return tx.Create(&entries).Error
		}
		return nil
	})

	if err != nil {
		c.JSON(statusCode, gin.H{"status": "error", "message": err.Error()})
		return
	}

	sc.clearRelatedCaches()
	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": fmt.Sprintf("Surat Jalan %s berhasil dibuat untuk %s!", sjNumber, invSummary),
		"data":    gin.H{"id": deliveryID, "sj_number": sjNumber},
	})
}

func (sc *SaleController) Deliver(c *gin.Context) {
	if sc.denyUnless(c, []string{"C"}, "Akses ditolak: Anda tidak memiliki izin membuat Surat Jalan Penjualan.") {
		return
	}
	var input DeliverSaleInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Data Surat Jalan tidak valid: " + err.Error()})
		return
	}
	sc.executeDeliver(c, input)
}

// Legacy PUT /api/sales/:id/deliver
func (sc *SaleController) DeliverSale(c *gin.Context) {
	if sc.denyUnless(c, []string{"C"}, "Akses ditolak: Anda tidak memiliki izin membuat Surat Jalan Penjualan.") {
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID penjualan tidak valid."})
		return
	}

	var sale struct {
		ID        uint
		ContactID uint
	}
	if err := sc.DB.Table("sales").Select("id, contact_id").Where("id = ?", id).First(&sale).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Pesanan tidak ditemukan."})
		return
	}

	var sItems []struct {
		ID           uint
		Quantity     int
		DeliveredQty int
	}
	sc.DB.Table("sale_items").Select("id, quantity, COALESCE(delivered_qty, 0) AS delivered_qty").Where("sale_id = ?", sale.ID).Scan(&sItems)

	itemsPayload := []DeliverItemInput{}
	for _, it := range sItems {
		rem := it.Quantity - it.DeliveredQty
		if rem > 0 {
			itemsPayload = append(itemsPayload, DeliverItemInput{
				SaleID:     sale.ID,
				SaleItemID: it.ID,
				Quantity:   rem,
			})
		}
	}
	if len(itemsPayload) == 0 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Semua item pada pesanan ini sudah terkirim."})
		return
	}

	sc.executeDeliver(c, DeliverSaleInput{
		ContactID: sale.ContactID,
		Items:     itemsPayload,
	})
}

// =========================================================================
// 5. POST /api/sales/deliveries/:id/return (Retur per Surat Jalan)
// =========================================================================
func (sc *SaleController) ReturnDelivery(c *gin.Context) {
	if sc.denyUnless(c, []string{"U"}, "Akses ditolak: Anda tidak memiliki izin memproses retur Surat Jalan Penjualan.") {
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID Surat Jalan tidak valid."})
		return
	}

	var input SaleReturnInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "warehouse_id dan reason wajib diisi."})
		return
	}

	var sjNumber string
	statusCode := http.StatusInternalServerError

	err = sc.DB.Transaction(func(tx *gorm.DB) error {
		var deliv struct {
			ID       uint
			SJNumber string
			Status   string
			Notes    string
		}
		if err := tx.Table("sale_deliveries").Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id, sj_number, status, COALESCE(notes, '') AS notes").
			Where("id = ?", id).First(&deliv).Error; err != nil {
			statusCode = http.StatusNotFound
			return errors.New("Surat Jalan tidak ditemukan.")
		}
		sjNumber = deliv.SJNumber
		if deliv.Status == "Diretur" {
			statusCode = http.StatusUnprocessableEntity
			return errors.New("Surat Jalan ini sudah pernah diretur.")
		}

		// arAcc := sc.findDetailAccount(tx, "12%")
		// revAcc := sc.findDetailAccount(tx, "50%", "4%")
		// cogsAcc := sc.findDetailAccount(tx, "60%", "5%")
		// invAcc := sc.findDetailAccount(tx, "13%", "16%")
		// if arAcc.Code == "" || revAcc.Code == "" || cogsAcc.Code == "" || invAcc.Code == "" {
		// 	statusCode = http.StatusUnprocessableEntity
		// 	return errors.New("Konfigurasi Akun (Piutang 12%, Persediaan 13%, Pendapatan 50%, HPP 60%) belum lengkap di CoA!")
		// }

		arAcc := sc.findDetailAccount(tx, "114.1%", "114%")
		revAcc := sc.findDetailAccount(tx, "412%", "411%", "4%")
		cogsAcc := sc.findDetailAccount(tx, "511%")
		invAcc := sc.findDetailAccount(tx, "117%")
		if arAcc.Code == "" || revAcc.Code == "" || cogsAcc.Code == "" || invAcc.Code == "" {
			statusCode = http.StatusUnprocessableEntity
			return errors.New("Konfigurasi Akun (Piutang 114%, Persediaan 117%, Retur/Pendapatan 412%/411%, HPP 511%) belum lengkap di CoA!")
		}

		var dItems []struct {
			SaleID     uint
			SaleItemID uint
			ProductSKU string
			Quantity   int
			HppUnit    float64
		}
		tx.Table("sale_delivery_items").Select("sale_id, sale_item_id, product_sku, quantity, COALESCE(hpp_unit, 0) AS hpp_unit").
			Where("sale_delivery_id = ?", deliv.ID).Scan(&dItems)

		var totalRevRet, totalHppRet float64
		touchedSaleIDs := map[uint]bool{}

		for _, di := range dItems {
			var st models.ProductStock
			errSt := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("warehouse_id = ? AND product_sku = ?", input.WarehouseID, di.ProductSKU).First(&st).Error
			if errors.Is(errSt, gorm.ErrRecordNotFound) {
				tx.Create(&models.ProductStock{WarehouseID: input.WarehouseID, ProductSKU: di.ProductSKU, Quantity: di.Quantity})
			} else if errSt == nil {
				tx.Model(&st).Update("quantity", st.Quantity+di.Quantity)
			}

			totalHppRet += float64(di.Quantity) * di.HppUnit

			var sItem struct {
				Quantity     int
				DeliveredQty int
				SubTotal     float64
			}
			if err := tx.Table("sale_items").Clauses(clause.Locking{Strength: "UPDATE"}).
				Select("quantity, COALESCE(delivered_qty, 0) AS delivered_qty, sub_total").
				Where("id = ?", di.SaleItemID).First(&sItem).Error; err == nil {
				if sItem.Quantity > 0 {
					totalRevRet += math.Round((float64(di.Quantity)/float64(sItem.Quantity))*sItem.SubTotal*100) / 100
				}
				newDeliv := sItem.DeliveredQty - di.Quantity
				if newDeliv < 0 {
					newDeliv = 0
				}
				tx.Table("sale_items").Where("id = ?", di.SaleItemID).Update("delivered_qty", newDeliv)
			}
			touchedSaleIDs[di.SaleID] = true
		}

		now := time.Now()
		retCode := sc.generateDocNumber("RET", now)
		entries := []models.JournalEntry{}

		if totalRevRet > 0 {
			j1 := models.Journal{Date: now, Description: fmt.Sprintf("Retur Surat Jalan %s - %s", sjNumber, input.Reason), ReferenceNo: retCode}
			tx.Create(&j1)
			entries = append(entries,
				models.JournalEntry{JournalID: j1.ID, AccountCode: revAcc.Code, Debit: totalRevRet, Credit: 0},
				models.JournalEntry{JournalID: j1.ID, AccountCode: arAcc.Code, Debit: 0, Credit: totalRevRet},
			)
		}
		if totalHppRet > 0 {
			j2 := models.Journal{Date: now, Description: fmt.Sprintf("Pembalikan HPP Retur %s", sjNumber), ReferenceNo: retCode}
			tx.Create(&j2)
			entries = append(entries,
				models.JournalEntry{JournalID: j2.ID, AccountCode: invAcc.Code, Debit: totalHppRet, Credit: 0},
				models.JournalEntry{JournalID: j2.ID, AccountCode: cogsAcc.Code, Debit: 0, Credit: totalHppRet},
			)
		}
		if len(entries) > 0 {
			tx.Create(&entries)
		}

		newDelivNotes := strings.TrimSpace(fmt.Sprintf("%s\n[RETUR] %s (No. Retur: %s)", deliv.Notes, input.Reason, retCode))
		tx.Table("sale_deliveries").Where("id = ?", deliv.ID).Updates(map[string]interface{}{
			"status": "Diretur",
			"notes":  newDelivNotes,
		})

		for sID := range touchedSaleIDs {
			var sNotes string
			tx.Table("sales").Select("COALESCE(notes, '')").Where("id = ?", sID).Scan(&sNotes)
			tx.Table("sales").Where("id = ?", sID).Update("notes", strings.TrimSpace(fmt.Sprintf("%s\n[RETUR SJ %s] %s (%s)", sNotes, sjNumber, input.Reason, retCode)))
			_ = sc.syncSaleStatuses(tx, sID)
		}
		return nil
	})

	if err != nil {
		c.JSON(statusCode, gin.H{"status": "error", "message": err.Error()})
		return
	}

	sc.clearRelatedCaches()
	c.JSON(http.StatusOK, gin.H{"status": "success", "message": fmt.Sprintf("Retur Surat Jalan %s berhasil diproses!", sjNumber)})
}

// =========================================================================
// 6. POST /api/sales/:id/invoice (DP / Cicilan / Pelunasan Multi-Bank)
// =========================================================================
func (sc *SaleController) CreateInvoice(c *gin.Context) {
	if sc.denyUnless(c, []string{"C", "U"}, "Akses ditolak: Anda tidak memiliki izin mencatat pembayaran tagihan Penjualan.") {
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID penjualan tidak valid."})
		return
	}

	var input InvoicePaymentInput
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

	err = sc.DB.Transaction(func(tx *gorm.DB) error {
		var sale struct {
			ID            uint
			ReferenceNo   string
			Status        string
			PaymentStatus string
			Total         float64
			PaidAmount    float64
			DueDate       string
			Notes         string
		}
		if err := tx.Table("sales").Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id, COALESCE(reference_no, '') AS reference_no, status, COALESCE(payment_status, 'Belum Dibayar') AS payment_status, COALESCE(total, 0) AS total, COALESCE(paid_amount, 0) AS paid_amount, COALESCE(DATE_FORMAT(due_date, '%Y-%m-%d'), '') AS due_date, COALESCE(notes, '') AS notes").
			Where("id = ?", id).First(&sale).Error; err != nil {
			statusCode = http.StatusNotFound
			return errors.New("Dokumen penjualan tidak ditemukan.")
		}

		if sale.Status == "Penawaran" || sale.Status == "Menunggu Persetujuan" || sale.Status == "Ditolak" || sale.Status == "Diretur" {
			statusCode = http.StatusUnprocessableEntity
			return errors.New("Dokumen belum disetujui atau sudah dibatalkan.")
		}

		remaining := math.Max(0, sale.Total-sale.PaidAmount)
		if remaining <= 0 || sale.PaymentStatus == "Lunas" {
			statusCode = http.StatusUnprocessableEntity
			return errors.New("Tagihan ini sudah lunas sepenuhnya.")
		}

		payAmount := remaining
		if input.Amount > 0 {
			payAmount = input.Amount
		}
		if payAmount > remaining+1 {
			statusCode = http.StatusUnprocessableEntity
			return errors.New("Nominal pembayaran melebihi sisa tagihan.")
		}

		// var bankAcc models.Account
		// tx.Where("code = ? AND is_header = ?", input.PaymentAccount, false).First(&bankAcc)
		// arAcc := sc.findDetailAccount(tx, "12%")
		// if bankAcc.Code == "" || arAcc.Code == "" {
		// 	statusCode = http.StatusUnprocessableEntity
		// 	return errors.New("Akun Kas/Bank atau Akun Piutang Usaha (12%) tidak ditemukan di CoA.")
		// }

		var bankAcc models.Account
		tx.Where("code = ? AND is_header = ?", input.PaymentAccount, false).First(&bankAcc)
		arAcc := sc.findDetailAccount(tx, "114.1%", "114%")
		if bankAcc.Code == "" || arAcc.Code == "" {
			statusCode = http.StatusUnprocessableEntity
			return errors.New("Akun Kas/Bank atau Akun Piutang Usaha (114%) tidak ditemukan di CoA.")
		}

		journalCode := sc.generateDocNumber("GKP", paymentDate)
		newPaidAmount := math.Min(sale.Total, sale.PaidAmount+payAmount)
		isFullyPaid := (sale.Total - newPaidAmount) <= 1

		payType := input.PaymentType
		if payType == "" {
			if isFullyPaid {
				payType = "Pelunasan"
			} else if sale.PaidAmount == 0 {
				payType = "DP"
			} else {
				payType = "Cicilan"
			}
		}

		payRow := map[string]interface{}{
			"sale_id":              sale.ID,
			"date":                 input.DueDate,
			"payment_account_code": input.PaymentAccount,
			"amount":               payAmount,
			"payment_type":         payType,
			"reference_no":         journalCode,
			"notes":                nullableTrimmedString(input.PaymentNotes),
			"created_at":           time.Now(),
			"updated_at":           time.Now(),
		}
		if err := tx.Table("sale_payments").Create(&payRow).Error; err != nil {
			return err
		}

		noteTag := fmt.Sprintf("%s Rp %s tgl %s", payType, formatRupiahID(payAmount), paymentDate.Format("02/01/2006"))
		newDueDate := sale.DueDate
		if isFullyPaid {
			noteTag = fmt.Sprintf("Lunas tgl %s", paymentDate.Format("02/01/2006"))
			newDueDate = input.DueDate
		}

		newNotes := strings.TrimSpace(fmt.Sprintf("%s\n[%s | %s] Ref: %s", sale.Notes, noteTag, bankAcc.Name, journalCode))
		if err := tx.Table("sales").Where("id = ?", sale.ID).Updates(map[string]interface{}{
			"paid_amount":          newPaidAmount,
			"due_date":             newDueDate,
			"payment_account_code": input.PaymentAccount,
			"notes":                newNotes,
		}).Error; err != nil {
			return err
		}

		if err := sc.syncSaleStatuses(tx, sale.ID); err != nil {
			return err
		}

		refLabel := sale.ReferenceNo
		if refLabel == "" {
			refLabel = fmt.Sprintf("SO #%d", sale.ID)
		}
		j1 := models.Journal{
			Date:        paymentDate,
			Description: fmt.Sprintf("%s Invoice %s (%s) - Ref: %s", payType, refLabel, bankAcc.Name, journalCode),
			ReferenceNo: journalCode,
		}
		if err := tx.Create(&j1).Error; err != nil {
			return err
		}
		entries := []models.JournalEntry{
			{JournalID: j1.ID, AccountCode: bankAcc.Code, Debit: payAmount, Credit: 0},
			{JournalID: j1.ID, AccountCode: arAcc.Code, Debit: 0, Credit: payAmount},
		}
		if err := tx.Create(&entries).Error; err != nil {
			return err
		}

		if isFullyPaid {
			statusMsg = fmt.Sprintf("Tagihan LUNAS untuk tanggal %s! Ref: %s", paymentDate.Format("02/01/2006"), journalCode)
		} else {
			statusMsg = fmt.Sprintf("%s sebesar Rp %s ke %s berhasil dicatat!", payType, formatRupiahID(payAmount), bankAcc.Name)
		}
		return nil
	})

	if err != nil {
		c.JSON(statusCode, gin.H{"status": "error", "message": err.Error()})
		return
	}

	sc.clearRelatedCaches()
	c.JSON(http.StatusOK, gin.H{"status": "success", "message": statusMsg})
}

// =========================================================================
// 7. GET /api/sales/deliveries & GET /api/sales/invoices
// =========================================================================
func (sc *SaleController) ShowDeliveries(c *gin.Context) {
	if sc.denyUnless(c, []string{"R"}, "Akses ditolak: Anda tidak memiliki izin melihat Pengiriman Penjualan.") {
		return
	}
	refresh := parseBoolQuery(c.Query("refresh"))
	var payload gin.H
	if cached, _, ok := sc.getCache("deliveries_v2", refresh); ok {
		payload = cached
	} else {
		type delivHead struct {
			ID           uint    `gorm:"column:id"`
			SJNumber     string  `gorm:"column:sj_number"`
			ContactID    uint    `gorm:"column:contact_id"`
			DeliveryDate string  `gorm:"column:delivery_date"`
			DriverInfo   *string `gorm:"column:driver_info"`
			Notes        *string `gorm:"column:notes"`
			Status       string  `gorm:"column:status"`
			ContactName  *string `gorm:"column:contact_name"`
			ContactAddr  *string `gorm:"column:contact_addr"`
			ContactPhone *string `gorm:"column:contact_phone"`
		}
		var dHeads []delivHead
		sc.DB.Table("sale_deliveries sd").
			Select("sd.id, sd.sj_number, sd.contact_id, COALESCE(DATE_FORMAT(sd.delivery_date, '%Y-%m-%d'), '') AS delivery_date, sd.driver_info, sd.notes, sd.status, c.name AS contact_name, c.address AS contact_addr, c.phone AS contact_phone").
			Joins("LEFT JOIN contacts c ON sd.contact_id = c.id").
			Order("sd.delivery_date DESC, sd.id DESC").Scan(&dHeads)

		dIDs := make([]uint, 0, len(dHeads))
		for _, h := range dHeads {
			dIDs = append(dIDs, h.ID)
		}
		dItemsMap := map[uint][]gin.H{}
		if len(dIDs) > 0 {
			type dItemRow struct {
				ID             uint    `gorm:"column:id"`
				SaleDeliveryID uint    `gorm:"column:sale_delivery_id"`
				SaleID         uint    `gorm:"column:sale_id"`
				SaleItemID     uint    `gorm:"column:sale_item_id"`
				ProductSKU     string  `gorm:"column:product_sku"`
				Quantity       int     `gorm:"column:quantity"`
				WarehouseLog   *string `gorm:"column:warehouse_log"`
				ProdName       *string `gorm:"column:prod_name"`
				ProdUnit       *string `gorm:"column:prod_unit"`
				SaleRef        *string `gorm:"column:sale_ref"`
				SaleDate       string  `gorm:"column:sale_date"`
				SalePayStatus  *string `gorm:"column:sale_pay_status"`
			}
			var diRows []dItemRow
			sc.DB.Table("sale_delivery_items sdi").
				Select("sdi.id, sdi.sale_delivery_id, sdi.sale_id, sdi.sale_item_id, sdi.product_sku, sdi.quantity, sdi.warehouse_log, p.name AS prod_name, p.unit AS prod_unit, s.reference_no AS sale_ref, COALESCE(DATE_FORMAT(s.date, '%Y-%m-%d'), '') AS sale_date, s.payment_status AS sale_pay_status").
				Joins("LEFT JOIN products p ON sdi.product_sku = p.sku").
				Joins("LEFT JOIN sales s ON sdi.sale_id = s.id").
				Where("sdi.sale_delivery_id IN ?", dIDs).Scan(&diRows)

			for _, di := range diRows {
				dItemsMap[di.SaleDeliveryID] = append(dItemsMap[di.SaleDeliveryID], gin.H{
					"id":               di.ID,
					"sale_delivery_id": di.SaleDeliveryID,
					"sale_id":          di.SaleID,
					"sale_item_id":     di.SaleItemID,
					"product_sku":      di.ProductSKU,
					"quantity":         di.Quantity,
					"warehouse_log":    di.WarehouseLog,
					"product":          gin.H{"sku": di.ProductSKU, "name": di.ProdName, "unit": di.ProdUnit},
					"sale":             gin.H{"id": di.SaleID, "reference_no": di.SaleRef, "date": di.SaleDate, "payment_status": di.SalePayStatus},
				})
			}
		}

		deliveries := make([]gin.H, 0, len(dHeads))
		for _, h := range dHeads {
			its := dItemsMap[h.ID]
			if its == nil {
				its = []gin.H{}
			}
			deliveries = append(deliveries, gin.H{
				"id":            h.ID,
				"sj_number":     h.SJNumber,
				"contact_id":    h.ContactID,
				"delivery_date": h.DeliveryDate,
				"driver_info":   h.DriverInfo,
				"notes":         h.Notes,
				"status":        h.Status,
				"contact":       gin.H{"id": h.ContactID, "name": h.ContactName, "address": h.ContactAddr, "phone": h.ContactPhone},
				"items":         its,
			})
		}

		var eligRows []saleBaseRow
		sc.DB.Table("sales s").Select(saleSelectJoinSQL).
			Joins("LEFT JOIN contacts c ON s.contact_id = c.id").
			Joins("LEFT JOIN accounts a ON s.payment_account_code = a.code").
			Where("s.status NOT IN ? AND COALESCE(s.delivery_status, 'Belum Dikirim') != 'Terkirim Penuh'", []string{"Penawaran", "Menunggu Persetujuan", "Ditolak", "Diretur"}).
			Order("s.date ASC, s.id ASC").Scan(&eligRows)

		var warehouses []struct {
			ID   uint   `json:"id"`
			Code string `json:"code"`
			Name string `json:"name"`
		}
		sc.DB.Table("warehouses").Select("id, code, name").Order("name ASC").Scan(&warehouses)

		var company struct {
			Name    string `json:"name"`
			Address string `json:"address"`
			Phone   string `json:"phone"`
			Email   string `json:"email"`
		}
		sc.DB.Table("company_settings").Select("name, address, phone, email").Order("id ASC").Limit(1).Scan(&company)

		payload = gin.H{
			"deliveries":       deliveries,
			"eligibleInvoices": sc.hydrateSales(eligRows, false, false, false),
			"warehouses":       warehouses,
			"company":          company,
		}
		_, key, _ := sc.getCache("deliveries_v2", true)
		sc.setCache(key, payload)
	}

	respData := gin.H{}
	for k, v := range payload {
		respData[k] = v
	}
	respData["permissions"] = sc.salePermissions(c)
	c.JSON(http.StatusOK, gin.H{"status": "success", "data": respData})
}

func (sc *SaleController) ShowInvoices(c *gin.Context) {
	if sc.denyUnless(c, []string{"R"}, "Akses ditolak: Anda tidak memiliki izin melihat Tagihan Penjualan.") {
		return
	}
	refresh := parseBoolQuery(c.Query("refresh"))
	var payload gin.H
	if cached, _, ok := sc.getCache("invoices_v5", refresh); ok {
		payload = cached
	} else {
		excluded := []string{"Penawaran", "Menunggu Persetujuan", "Ditolak", "Diretur"}
		var invRows, readyRows []saleBaseRow

		sc.DB.Table("sales s").Select(saleSelectJoinSQL).
			Joins("LEFT JOIN contacts c ON s.contact_id = c.id").
			Joins("LEFT JOIN accounts a ON s.payment_account_code = a.code").
			Where("s.status NOT IN ? AND s.payment_status = 'Lunas'", excluded).
			Order("s.due_date DESC, s.id DESC").Scan(&invRows)

		sc.DB.Table("sales s").Select(saleSelectJoinSQL).
			Joins("LEFT JOIN contacts c ON s.contact_id = c.id").
			Joins("LEFT JOIN accounts a ON s.payment_account_code = a.code").
			Where("s.status NOT IN ? AND COALESCE(s.payment_status, 'Belum Dibayar') != 'Lunas'", excluded).
			Order("s.due_date ASC, s.id ASC").Scan(&readyRows)

		// var banks []struct {
		// 	Code string `json:"code"`
		// 	Name string `json:"name"`
		// }
		// sc.DB.Table("accounts").Select("code, name").
		// 	Where("(code LIKE '10%' OR code LIKE '11%') AND is_header = ?", false).
		// 	Order("code ASC").Scan(&banks)

		var banks []struct {
			Code string `json:"code"`
			Name string `json:"name"`
		}
		sc.DB.Table("accounts").Select("code, name").
			Where("(code LIKE '111%' OR code LIKE '112%') AND is_header = ?", false).
			Order("code ASC").Scan(&banks)

		var company struct {
			Name    string `json:"name"`
			Address string `json:"address"`
			Phone   string `json:"phone"`
			Email   string `json:"email"`
		}
		sc.DB.Table("company_settings").Select("name, address, phone, email").Order("id ASC").Limit(1).Scan(&company)

		payload = gin.H{
			"invoices":        sc.hydrateSales(invRows, true, true, true),
			"readyDeliveries": sc.hydrateSales(readyRows, true, true, true),
			"banks":           banks,
			"company":         company,
		}
		_, key, _ := sc.getCache("invoices_v5", true)
		sc.setCache(key, payload)
	}

	respData := gin.H{}
	for k, v := range payload {
		respData[k] = v
	}
	respData["permissions"] = sc.salePermissions(c)
	c.JSON(http.StatusOK, gin.H{"status": "success", "data": respData})
}

// =========================================================================
// 8. OVERVIEW, E-FAKTUR & AGING
// =========================================================================
func (sc *SaleController) GetSalesOverview(c *gin.Context) {
	if sc.denyUnless(c, []string{"R"}, "Akses ditolak: Anda tidak memiliki izin melihat Overview Penjualan.") {
		return
	}
	refresh := parseBoolQuery(c.Query("refresh"))
	var payload gin.H
	if cached, _, ok := sc.getCache("overview", refresh); ok {
		payload = cached
	} else {
		var rows []saleBaseRow
		sc.DB.Table("sales s").Select(saleSelectJoinSQL).
			Joins("LEFT JOIN contacts c ON s.contact_id = c.id").
			Joins("LEFT JOIN accounts a ON s.payment_account_code = a.code").
			Order("s.date DESC, s.id DESC").Scan(&rows)

		type topProdRow struct {
			ProductSKU   string  `json:"product_sku"`
			ProductName  string  `json:"product_name"`
			TotalQty     int     `json:"total_qty"`
			TotalRevenue float64 `json:"total_revenue"`
		}
		var topProducts []topProdRow
		sc.DB.Table("sale_items si").
			Select("si.product_sku, COALESCE(MAX(p.name), si.product_sku) AS product_name, COALESCE(SUM(si.quantity), 0) AS total_qty, COALESCE(SUM(si.sub_total), 0) AS total_revenue").
			Joins("LEFT JOIN products p ON si.product_sku = p.sku").
			Group("si.product_sku").Order("total_qty DESC").Limit(5).Scan(&topProducts)

		var predictions interface{}
		if len(topProducts) > 0 {
			now := time.Now()
			startMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
			sixMonthsStart := startMonth.AddDate(0, -5, 0).Format("2006-01-02")
			nextMonthStart := startMonth.AddDate(0, 1, 0).Format("2006-01-02")

			var ymRows []struct {
				YM  string `gorm:"column:ym"`
				Qty int    `gorm:"column:qty"`
			}
			sc.DB.Table("sale_items si").
				Select("DATE_FORMAT(s.date, '%Y-%m') AS ym, COALESCE(SUM(si.quantity), 0) AS qty").
				Joins("JOIN sales s ON si.sale_id = s.id").
				Where("si.product_sku = ? AND s.date >= ? AND s.date < ?", topProducts[0].ProductSKU, sixMonthsStart, nextMonthStart).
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
			"sales":       sc.hydrateSales(rows, false, false, false),
			"topProducts": topProducts,
			"predictions": predictions,
		}
		_, key, _ := sc.getCache("overview", true)
		sc.setCache(key, payload)
	}

	respData := gin.H{}
	for k, v := range payload {
		respData[k] = v
	}
	respData["permissions"] = sc.salePermissions(c)
	c.JSON(http.StatusOK, gin.H{"status": "success", "data": respData})
}

func (sc *SaleController) ExportEfaktur(c *gin.Context) {
	if sc.denyUnless(c, []string{"R"}, "Akses ditolak: Anda tidak memiliki izin mengekspor e-Faktur Penjualan.") {
		return
	}

	var rows []saleBaseRow
	sc.DB.Table("sales s").Select(saleSelectJoinSQL).
		Joins("LEFT JOIN contacts c ON s.contact_id = c.id").
		Joins("LEFT JOIN accounts a ON s.payment_account_code = a.code").
		Where("s.status NOT IN ? AND COALESCE(s.total_tax, 0) > 0", []string{"Penawaran", "Menunggu Persetujuan", "Ditolak", "Diretur"}).
		Order("s.date DESC").Scan(&rows)

	hydrated := sc.hydrateSales(rows, false, false, false)

	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{"FK", "KD_JENIS_TRANSAKSI", "FG_PENGGANTI", "NOMOR_FAKTUR", "MASA_PAJAK", "TAHUN_PAJAK", "TANGGAL_FAKTUR", "NPWP", "NAMA", "ALAMAT_LENGKAP", "JUMLAH_DPP", "JUMLAH_PPN", "JUMLAH_PPNBM", "ID_KETERANGAN_TAMBAHAN", "FG_UANG_MUKA", "UANG_MUKA_DPP", "UANG_MUKA_PPN", "UANG_MUKA_PPNBM", "REFERENSI"})
	_ = w.Write([]string{"OF", "KODE_OBJEK", "NAMA", "HARGA_SATUAN", "JUMLAH_BARANG", "TOTAL_HARGA", "DISKON", "DPP", "PPN", "TARIF_PPNBM", "PPNBM"})

	for idx, r := range rows {
		dt, _ := time.Parse("2006-01-02", r.Date)
		dppTotal := r.Total - r.TotalTax
		cName, cAddr := "-", "-"
		if r.ContactName != nil && *r.ContactName != "" {
			cName = *r.ContactName
		}
		if r.ContactAddress != nil && *r.ContactAddress != "" {
			cAddr = *r.ContactAddress
		}
		_ = w.Write([]string{
			"FK", "01", "0", strings.ReplaceAll(r.ReferenceNo, "/", ""),
			strconv.Itoa(int(dt.Month())), strconv.Itoa(dt.Year()), dt.Format("02/01/2006"),
			"00.000.000.0-000.000", cName, cAddr,
			fmt.Sprintf("%.0f", dppTotal), fmt.Sprintf("%.0f", r.TotalTax), "0", "", "0", "0", "0", "0", r.ReferenceNo,
		})

		for _, it := range hydrated[idx]["items"].([]gin.H) {
			if it["tax_rate"].(int) > 0 {
				qty := it["quantity"].(int)
				price := it["price"].(float64)
				disc := it["discount"].(float64)
				bruto := float64(qty) * price
				sku := fmt.Sprint(it["product_sku"])
				pName := sku
				if pMap, ok := it["product"].(gin.H); ok && pMap != nil && pMap["name"] != nil {
					pName = fmt.Sprint(pMap["name"])
				}
				_ = w.Write([]string{
					"OF", sku, pName, fmt.Sprintf("%.0f", price), strconv.Itoa(qty),
					fmt.Sprintf("%.0f", bruto), fmt.Sprintf("%.0f", disc),
					fmt.Sprintf("%.0f", bruto-disc), fmt.Sprintf("%.0f", it["tax_amount"].(float64)), "0", "0",
				})
			}
		}
	}
	w.Flush()

	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=eFaktur_Keluaran_%s.csv", time.Now().Format("20060102")))
	c.Data(http.StatusOK, "text/csv; charset=utf-8", buf.Bytes())
}

func (sc *SaleController) GetReceivableAging(c *gin.Context) {
	if sc.denyUnless(c, []string{"R"}, "Akses ditolak: Anda tidak memiliki izin melihat Umur Piutang (AR).") {
		return
	}
	refresh := parseBoolQuery(c.Query("refresh"))
	if cached, _, ok := sc.getCache("aging", refresh); ok {
		c.JSON(http.StatusOK, gin.H{"status": "success", "data": cached})
		return
	}

	var rows []saleBaseRow
	sc.DB.Table("sales s").Select(saleSelectJoinSQL).
		Joins("LEFT JOIN contacts c ON s.contact_id = c.id").
		Joins("LEFT JOIN accounts a ON s.payment_account_code = a.code").
		Where("s.status NOT IN ? AND COALESCE(s.payment_status, 'Belum Dibayar') != 'Lunas'", []string{"Penawaran", "Menunggu Persetujuan", "Ditolak", "Diretur"}).
		Order("s.due_date ASC").Scan(&rows)

	hydrated := sc.hydrateSales(rows, false, false, false)
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	agingData := map[string]float64{
		"belum_jatuh_tempo": 0, "1_30_hari": 0, "31_60_hari": 0, "61_90_hari": 0, "lebih_90_hari": 0,
	}
	details := make([]gin.H, 0, len(rows))
	var totalPiutang float64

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

		totalPiutang += remaining
		ref := r.ReferenceNo
		if ref == "" {
			ref = fmt.Sprintf("SO #%d", r.ID)
		}
		cust := "-"
		if r.ContactName != nil && *r.ContactName != "" {
			cust = *r.ContactName
		}
		phone := ""
		if r.ContactPhone != nil {
			phone = *r.ContactPhone
		}

		details = append(details, gin.H{
			"id": r.ID, "reference_no": ref, "customer": cust, "phone": phone,
			"due_date": r.DueDate, "total": remaining, "category": category,
			"days_overdue": daysOverdue, "items": hydrated[idx]["items"],
		})
	}

	payload := gin.H{"agingData": agingData, "details": details, "totalPiutang": totalPiutang}
	_, key, _ := sc.getCache("aging", true)
	sc.setCache(key, payload)
	c.JSON(http.StatusOK, gin.H{"status": "success", "data": payload})
}

// =========================================================================
// 9. APPROVE / REJECT / CONVERT / FULL RETURN
// =========================================================================
func (sc *SaleController) ApproveSale(c *gin.Context) {
	if sc.denyUnless(c, []string{"U"}, "Akses Ditolak! Role Anda tidak memiliki izin Persetujuan (U) untuk menyetujui dokumen ini.", "Persetujuan") {
		return
	}
	id := c.Param("id")
	var sale models.Sale
	if err := sc.DB.First(&sale, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Pesanan tidak ditemukan."})
		return
	}
	if sale.Status != "Menunggu Persetujuan" {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Dokumen tidak dalam status Menunggu Persetujuan."})
		return
	}

	wib := time.FixedZone("WIB", 7*3600)
	newNotes := strings.TrimSpace(fmt.Sprintf("%s\n[DISETUJUI] Oleh: %s (%s)", sale.Notes, sc.getActorName(c), time.Now().In(wib).Format("02/01/2006 15:04")))
	sc.DB.Table("sales").Where("id = ?", sale.ID).Updates(map[string]interface{}{
		"status": "Pesanan", "payment_status": "Belum Dibayar", "delivery_status": "Belum Dikirim", "notes": newNotes,
	})
	sc.clearRelatedCaches()
	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Pesanan Penjualan (SO) berhasil DISETUJUI dan siap diproses Invoice / Pengiriman."})
}

func (sc *SaleController) RejectSale(c *gin.Context) {
	if sc.denyUnless(c, []string{"U"}, "Akses Ditolak! Role Anda tidak memiliki izin Persetujuan (U) untuk menolak dokumen ini.", "Persetujuan") {
		return
	}
	id := c.Param("id")
	var sale models.Sale
	if err := sc.DB.First(&sale, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Pesanan tidak ditemukan."})
		return
	}
	if sale.Status != "Menunggu Persetujuan" {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Hanya dokumen berstatus Menunggu Persetujuan yang dapat ditolak."})
		return
	}

	wib := time.FixedZone("WIB", 7*3600)
	newNotes := strings.TrimSpace(fmt.Sprintf("%s\n[DITOLAK] Oleh: %s (%s)", sale.Notes, sc.getActorName(c), time.Now().In(wib).Format("02/01/2006 15:04")))
	sc.DB.Table("sales").Where("id = ?", sale.ID).Updates(map[string]interface{}{"status": "Ditolak", "notes": newNotes})
	sc.clearRelatedCaches()
	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Pesanan Penjualan (SO) telah DITOLAK secara permanen."})
}

func (sc *SaleController) ConvertToSO(c *gin.Context) {
	if sc.denyUnless(c, []string{"U"}, "Akses ditolak: Anda tidak memiliki izin mengonversi Penawaran ke SO.") {
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID penjualan tidak valid."})
		return
	}

	statusCode := http.StatusInternalServerError
	err = sc.DB.Transaction(func(tx *gorm.DB) error {
		var s struct {
			ID     uint
			Status string
			Notes  string
		}
		if err := tx.Table("sales").Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id, status, COALESCE(notes, '') AS notes").Where("id = ?", id).First(&s).Error; err != nil {
			statusCode = http.StatusNotFound
			return errors.New("Dokumen tidak ditemukan.")
		}
		if s.Status != "Penawaran" {
			statusCode = http.StatusUnprocessableEntity
			return errors.New("Hanya dokumen draf Penawaran yang dapat diubah ke SO.")
		}

		var items []SaleItemInput
		tx.Table("sale_items").Select("product_sku, quantity").Where("sale_id = ?", s.ID).Scan(&items)
		if err := sc.validateStockAvailability(tx, items, "Gagal konversi ke SO"); err != nil {
			statusCode = http.StatusUnprocessableEntity
			return err
		}

		refNo := sc.generateDocNumber("SO", time.Now())
		newNotes := strings.TrimSpace(s.Notes + "\n[Sistem] Klien Setuju. Diubah dari Draf Penawaran ke SO pada " + time.Now().Format("02/01/2006"))
		return tx.Table("sales").Where("id = ?", s.ID).Updates(map[string]interface{}{
			"status": "Menunggu Persetujuan", "payment_status": "Belum Dibayar", "delivery_status": "Belum Dikirim",
			"reference_no": refNo, "notes": newNotes,
		}).Error
	})

	if err != nil {
		c.JSON(statusCode, gin.H{"status": "error", "message": err.Error()})
		return
	}
	sc.clearRelatedCaches()
	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Penawaran berhasil diubah menjadi Pesanan Penjualan resmi (Menunggu Persetujuan)."})
}

func (sc *SaleController) ProcessReturn(c *gin.Context) {
	if sc.denyUnless(c, []string{"U"}, "Akses ditolak: Anda tidak memiliki izin memproses retur Penjualan.") {
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID penjualan tidak valid."})
		return
	}

	var input SaleReturnInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "warehouse_id dan reason wajib diisi."})
		return
	}

	statusCode := http.StatusInternalServerError
	err = sc.DB.Transaction(func(tx *gorm.DB) error {
		var sale struct {
			ID             uint
			DeliveryStatus string
			Total          float64
			Notes          string
		}
		if err := tx.Table("sales").Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id, COALESCE(delivery_status, 'Belum Dikirim') AS delivery_status, total, COALESCE(notes, '') AS notes").
			Where("id = ?", id).First(&sale).Error; err != nil {
			statusCode = http.StatusNotFound
			return errors.New("Pesanan tidak ditemukan.")
		}
		if sale.DeliveryStatus == "Belum Dikirim" {
			statusCode = http.StatusUnprocessableEntity
			return errors.New("Belum ada barang yang dikirim pada dokumen ini.")
		}

		// arAcc := sc.findDetailAccount(tx, "12%")
		// revAcc := sc.findDetailAccount(tx, "50%", "4%")
		// cogsAcc := sc.findDetailAccount(tx, "60%", "5%")
		// invAcc := sc.findDetailAccount(tx, "13%", "16%")
		// if arAcc.Code == "" || revAcc.Code == "" || cogsAcc.Code == "" || invAcc.Code == "" {
		// 	statusCode = http.StatusUnprocessableEntity
		// 	return errors.New("Konfigurasi Akun (Piutang 12%, Persediaan 13%, Pendapatan 50%, HPP 60%) belum lengkap di CoA!")
		// }

		arAcc := sc.findDetailAccount(tx, "114.1%", "114%")
		revAcc := sc.findDetailAccount(tx, "412%", "411%", "4%")
		cogsAcc := sc.findDetailAccount(tx, "511%")
		invAcc := sc.findDetailAccount(tx, "117%")
		if arAcc.Code == "" || revAcc.Code == "" || cogsAcc.Code == "" || invAcc.Code == "" {
			statusCode = http.StatusUnprocessableEntity
			return errors.New("Konfigurasi Akun (Piutang 114%, Persediaan 117%, Retur/Pendapatan 412%/411%, HPP 511%) belum lengkap di CoA!")
		}

		var items []struct {
			ID           uint
			ProductSKU   string
			Quantity     int
			DeliveredQty int
		}
		tx.Table("sale_items").Select("id, product_sku, quantity, COALESCE(delivered_qty, 0) AS delivered_qty").
			Where("sale_id = ?", sale.ID).Scan(&items)

		var totalHPP float64
		for _, it := range items {
			qtyRet := it.DeliveredQty
			if qtyRet <= 0 {
				qtyRet = it.Quantity
			}
			if qtyRet <= 0 {
				continue
			}

			var prod models.Product
			tx.Unscoped().Clauses(clause.Locking{Strength: "UPDATE"}).Where("sku = ?", it.ProductSKU).First(&prod)

			var st models.ProductStock
			errSt := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("warehouse_id = ? AND product_sku = ?", input.WarehouseID, it.ProductSKU).First(&st).Error
			if errors.Is(errSt, gorm.ErrRecordNotFound) {
				tx.Create(&models.ProductStock{WarehouseID: input.WarehouseID, ProductSKU: it.ProductSKU, Quantity: qtyRet})
			} else if errSt == nil {
				tx.Model(&st).Update("quantity", st.Quantity+qtyRet)
			}

			totalHPP += float64(qtyRet) * prod.HPP
			tx.Table("sale_items").Where("id = ?", it.ID).Update("delivered_qty", 0)
		}

		now := time.Now()
		retCode := sc.generateDocNumber("RET", now)
		j1 := models.Journal{Date: now, Description: fmt.Sprintf("Retur Penjualan (Credit Note) SO #%d - %s", sale.ID, input.Reason), ReferenceNo: retCode}
		tx.Create(&j1)
		entries := []models.JournalEntry{
			{JournalID: j1.ID, AccountCode: revAcc.Code, Debit: sale.Total, Credit: 0},
			{JournalID: j1.ID, AccountCode: arAcc.Code, Debit: 0, Credit: sale.Total},
		}
		if totalHPP > 0 {
			j2 := models.Journal{Date: now, Description: fmt.Sprintf("Pembalikan HPP Retur SO #%d", sale.ID), ReferenceNo: retCode}
			tx.Create(&j2)
			entries = append(entries,
				models.JournalEntry{JournalID: j2.ID, AccountCode: invAcc.Code, Debit: totalHPP, Credit: 0},
				models.JournalEntry{JournalID: j2.ID, AccountCode: cogsAcc.Code, Debit: 0, Credit: totalHPP},
			)
		}
		tx.Create(&entries)

		return tx.Table("sales").Where("id = ?", sale.ID).Updates(map[string]interface{}{
			"status":          "Diretur",
			"delivery_status": "Belum Dikirim",
			"notes":           strings.TrimSpace(fmt.Sprintf("%s\n[RETUR] %s (No. Dokumen: %s)", sale.Notes, input.Reason, retCode)),
		}).Error
	})

	if err != nil {
		c.JSON(statusCode, gin.H{"status": "error", "message": err.Error()})
		return
	}
	sc.clearRelatedCaches()
	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Retur Penjualan (Credit Note) berhasil diproses!"})
}

// =========================================================================
// 10. EDIT & HAPUS SO / SURAT JALAN / PEMBAYARAN
// =========================================================================
func (sc *SaleController) UpdateSale(c *gin.Context) {
	if sc.denyUnless(c, []string{"U"}, "Akses ditolak: Anda tidak memiliki izin mengubah dokumen Penjualan.") {
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID penjualan tidak valid."})
		return
	}

	var input SaleUpdateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Format data tidak valid: " + err.Error()})
		return
	}

	var refLabel string
	statusCode := http.StatusInternalServerError

	err = sc.DB.Transaction(func(tx *gorm.DB) error {
		var s struct {
			ID          uint
			ReferenceNo string
			ContactID   uint
			Status      string
			PaidAmount  float64
		}
		if err := tx.Table("sales").Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id, COALESCE(reference_no, '') AS reference_no, contact_id, status, COALESCE(paid_amount, 0) AS paid_amount").
			Where("id = ?", id).First(&s).Error; err != nil {
			statusCode = http.StatusNotFound
			return errors.New("Dokumen penjualan tidak ditemukan.")
		}

		var delivCount, payCount int64
		var sumDelivered int
		tx.Table("sale_delivery_items").Where("sale_id = ?", s.ID).Count(&delivCount)
		tx.Table("sale_items").Select("COALESCE(SUM(delivered_qty), 0)").Where("sale_id = ?", s.ID).Scan(&sumDelivered)
		tx.Table("sale_payments").Where("sale_id = ?", s.ID).Count(&payCount)

		hasDeliveries := delivCount > 0 || sumDelivered > 0
		hasPayments := payCount > 0 || s.PaidAmount > 0
		isEditingCore := len(input.Items) > 0 || (input.ContactID != nil && *input.ContactID != s.ContactID)

		if isEditingCore && (hasDeliveries || hasPayments) {
			statusCode = http.StatusUnprocessableEntity
			return errors.New("Item atau pelanggan tidak dapat diubah karena dokumen sudah memiliki Surat Jalan atau Pembayaran. Hapus Surat Jalan / Pembayaran terkait terlebih dahulu.")
		}

		if len(input.Items) > 0 && s.Status != "Penawaran" && s.Status != "Ditolak" && s.Status != "Diretur" {
			if err := sc.validateStockAvailability(tx, input.Items, "Gagal menyimpan perubahan"); err != nil {
				statusCode = http.StatusUnprocessableEntity
				return err
			}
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
			tx.Table("sale_items").Where("sale_id = ?", s.ID).Delete(nil)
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
					"sale_id": s.ID, "product_sku": item.ProductSKU, "quantity": item.Quantity,
					"delivered_qty": 0, "price": item.Price, "discount": discount,
					"tax_rate": item.TaxRate, "tax_amount": taxAmount, "sub_total": subTotal,
				})
				tx.Table("products").Where("sku = ?", item.ProductSKU).Update("sell_price", item.Price)
			}
			tx.Table("sale_items").Create(&itemRows)
			updates["total"] = grandTotal
			updates["total_tax"] = grandTax
			updates["total_discount"] = grandDiscount
		}

		refLabel = s.ReferenceNo
		if refLabel == "" {
			refLabel = fmt.Sprintf("SO #%d", s.ID)
		}
		return tx.Table("sales").Where("id = ?", s.ID).Updates(updates).Error
	})

	if err != nil {
		c.JSON(statusCode, gin.H{"status": "error", "message": err.Error()})
		return
	}
	sc.clearRelatedCaches()
	c.JSON(http.StatusOK, gin.H{"status": "success", "message": fmt.Sprintf("Dokumen %s berhasil diperbarui.", refLabel)})
}

func (sc *SaleController) DeleteSale(c *gin.Context) {
	if sc.denyUnless(c, []string{"D"}, "Akses ditolak: Anda tidak memiliki izin menghapus dokumen Penjualan.") {
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID penjualan tidak valid."})
		return
	}

	var refLabel string
	statusCode := http.StatusInternalServerError

	err = sc.DB.Transaction(func(tx *gorm.DB) error {
		var s struct {
			ID          uint
			ReferenceNo string
			PaidAmount  float64
		}
		if err := tx.Table("sales").Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id, COALESCE(reference_no, '') AS reference_no, COALESCE(paid_amount, 0) AS paid_amount").
			Where("id = ?", id).First(&s).Error; err != nil {
			statusCode = http.StatusNotFound
			return errors.New("Dokumen penjualan tidak ditemukan.")
		}

		var sjNums []string
		tx.Table("sale_delivery_items sdi").
			Joins("JOIN sale_deliveries sd ON sdi.sale_delivery_id = sd.id").
			Where("sdi.sale_id = ?", s.ID).Distinct("sd.sj_number").Pluck("sd.sj_number", &sjNums)

		var sumDeliv int
		tx.Table("sale_items").Select("COALESCE(SUM(delivered_qty), 0)").Where("sale_id = ?", s.ID).Scan(&sumDeliv)
		if len(sjNums) > 0 || sumDeliv > 0 {
			statusCode = http.StatusUnprocessableEntity
			return fmt.Errorf("Dokumen tidak dapat dihapus karena masih terhubung dengan Surat Jalan (%s). Hapus Surat Jalan terkait terlebih dahulu di menu Pengiriman Penjualan.", strings.Join(sjNums, ", "))
		}

		var payCount int64
		tx.Table("sale_payments").Where("sale_id = ?", s.ID).Count(&payCount)
		if payCount > 0 || s.PaidAmount > 0 {
			statusCode = http.StatusUnprocessableEntity
			return errors.New("Dokumen tidak dapat dihapus karena sudah memiliki riwayat pembayaran. Hapus pembayaran terkait terlebih dahulu di detail Tagihan Penjualan.")
		}

		refLabel = s.ReferenceNo
		if refLabel == "" {
			refLabel = fmt.Sprintf("SO #%d", s.ID)
		}
		tx.Table("sale_items").Where("sale_id = ?", s.ID).Delete(nil)
		return tx.Table("sales").Where("id = ?", s.ID).Delete(nil).Error
	})

	if err != nil {
		c.JSON(statusCode, gin.H{"status": "error", "message": err.Error()})
		return
	}
	sc.clearRelatedCaches()
	c.JSON(http.StatusOK, gin.H{"status": "success", "message": fmt.Sprintf("Dokumen %s berhasil dihapus.", refLabel)})
}

func (sc *SaleController) UpdateDelivery(c *gin.Context) {
	if sc.denyUnless(c, []string{"U"}, "Akses ditolak: Anda tidak memiliki izin mengubah Surat Jalan Penjualan.") {
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID Surat Jalan tidak valid."})
		return
	}
	var input UpdateSaleDeliveryInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Data tidak valid: " + err.Error()})
		return
	}

	var sjNum string
	err = sc.DB.Transaction(func(tx *gorm.DB) error {
		var d struct {
			ID       uint
			SJNumber string
		}
		if err := tx.Table("sale_deliveries").Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id, sj_number").Where("id = ?", id).First(&d).Error; err != nil {
			return errors.New("Surat Jalan tidak ditemukan.")
		}
		sjNum = d.SJNumber
		if err := tx.Table("sale_deliveries").Where("id = ?", d.ID).Updates(map[string]interface{}{
			"delivery_date": input.DeliveryDate,
			"driver_info":   nullableTrimmedString(input.DriverInfo),
			"notes":         nullableTrimmedString(input.Notes),
		}).Error; err != nil {
			return err
		}
		tx.Table("journals").Where("reference_no = ?", d.SJNumber).Update("date", input.DeliveryDate)
		return nil
	})

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": err.Error()})
		return
	}
	sc.clearRelatedCaches()
	c.JSON(http.StatusOK, gin.H{"status": "success", "message": fmt.Sprintf("Surat Jalan %s berhasil diperbarui.", sjNum)})
}

func (sc *SaleController) restoreStockFromDeliveryItem(tx *gorm.DB, sku string, qty int, whLog string) {
	rem := qty
	if rem <= 0 {
		return
	}
	if whLog != "" {
		matches := reFifoWhLog.FindAllStringSubmatch(whLog, -1)
		for _, m := range matches {
			if rem <= 0 {
				break
			}
			take, _ := strconv.Atoi(m[1])
			if take > rem {
				take = rem
			}
			whName := strings.TrimSpace(m[2])
			if take <= 0 {
				continue
			}
			var wh models.Warehouse
			if err := tx.Select("id").Where("name = ?", whName).First(&wh).Error; err == nil {
				var st models.ProductStock
				errSt := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
					Where("warehouse_id = ? AND product_sku = ?", wh.ID, sku).First(&st).Error
				if errors.Is(errSt, gorm.ErrRecordNotFound) {
					tx.Create(&models.ProductStock{WarehouseID: wh.ID, ProductSKU: sku, Quantity: take})
				} else if errSt == nil {
					tx.Model(&st).Update("quantity", st.Quantity+take)
				}
				rem -= take
			}
		}
	}
	if rem > 0 {
		var fb models.ProductStock
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("product_sku = ?", sku).Order("id ASC").First(&fb).Error; err == nil {
			tx.Model(&fb).Update("quantity", fb.Quantity+rem)
		} else {
			var firstWh models.Warehouse
			if err := tx.Select("id").Order("id ASC").First(&firstWh).Error; err == nil {
				tx.Create(&models.ProductStock{WarehouseID: firstWh.ID, ProductSKU: sku, Quantity: rem})
			}
		}
	}
}

func (sc *SaleController) DestroyDelivery(c *gin.Context) {
	if sc.denyUnless(c, []string{"D"}, "Akses ditolak: Anda tidak memiliki izin menghapus Surat Jalan Penjualan.") {
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID Surat Jalan tidak valid."})
		return
	}

	var sjNum string
	err = sc.DB.Transaction(func(tx *gorm.DB) error {
		var d struct {
			ID       uint
			SJNumber string
			Status   string
			Notes    string
		}
		if err := tx.Table("sale_deliveries").Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id, sj_number, status, COALESCE(notes, '') AS notes").Where("id = ?", id).First(&d).Error; err != nil {
			return errors.New("Surat Jalan tidak ditemukan.")
		}
		sjNum = d.SJNumber
		wasReturned := d.Status == "Diretur"

		var dItems []struct {
			SaleID       uint
			SaleItemID   uint
			ProductSKU   string
			Quantity     int
			WarehouseLog string
		}
		tx.Table("sale_delivery_items").Select("sale_id, sale_item_id, product_sku, quantity, COALESCE(warehouse_log, '') AS warehouse_log").
			Where("sale_delivery_id = ?", d.ID).Scan(&dItems)

		touchedSaleIDs := map[uint]bool{}
		for _, di := range dItems {
			if !wasReturned {
				sc.restoreStockFromDeliveryItem(tx, di.ProductSKU, di.Quantity, di.WarehouseLog)
				if di.SaleItemID > 0 {
					var curDeliv int
					tx.Table("sale_items").Select("COALESCE(delivered_qty, 0)").Where("id = ?", di.SaleItemID).Scan(&curDeliv)
					newDeliv := curDeliv - di.Quantity
					if newDeliv < 0 {
						newDeliv = 0
					}
					tx.Table("sale_items").Where("id = ?", di.SaleItemID).Update("delivered_qty", newDeliv)
				}
			}
			touchedSaleIDs[di.SaleID] = true
		}

		refs := []string{sjNum}
		if wasReturned {
			for _, m := range reReturRef.FindAllStringSubmatch(d.Notes, -1) {
				if len(m) == 2 {
					refs = append(refs, strings.TrimSpace(m[1]))
				}
			}
		}

		var jIDs []uint
		tx.Table("journals").Where("reference_no IN ?", refs).Pluck("id", &jIDs)
		if len(jIDs) > 0 {
			tx.Where("journal_id IN ?", jIDs).Delete(&models.JournalEntry{})
			tx.Where("id IN ?", jIDs).Delete(&models.Journal{})
		}

		tx.Table("sale_delivery_items").Where("sale_delivery_id = ?", d.ID).Delete(nil)
		tx.Table("sale_deliveries").Where("id = ?", d.ID).Delete(nil)

		for sID := range touchedSaleIDs {
			_ = sc.syncSaleStatuses(tx, sID)
		}
		return nil
	})

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": err.Error()})
		return
	}
	sc.clearRelatedCaches()
	c.JSON(http.StatusOK, gin.H{"status": "success", "message": fmt.Sprintf("Surat Jalan %s berhasil dihapus. Stok gudang, jurnal, dan status pengiriman Invoice telah dikembalikan.", sjNum)})
}

func (sc *SaleController) UpdatePayment(c *gin.Context) {
	if sc.denyUnless(c, []string{"U"}, "Akses ditolak: Anda tidak memiliki izin mengubah pembayaran Penjualan.") {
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
	err = sc.DB.Transaction(func(tx *gorm.DB) error {
		var pay struct {
			ID          uint
			SaleID      uint
			ReferenceNo string
		}
		if err := tx.Table("sale_payments").Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id, sale_id, COALESCE(reference_no, '') AS reference_no").
			Where("id = ?", paymentID).First(&pay).Error; err != nil {
			statusCode = http.StatusNotFound
			return errors.New("Pembayaran tidak ditemukan.")
		}

		var sale struct {
			ID          uint
			ReferenceNo string
			Total       float64
		}
		if err := tx.Table("sales").Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id, COALESCE(reference_no, '') AS reference_no, COALESCE(total, 0) AS total").
			Where("id = ?", pay.SaleID).First(&sale).Error; err != nil {
			statusCode = http.StatusNotFound
			return errors.New("Dokumen penjualan tidak ditemukan.")
		}

		var otherPaid float64
		tx.Table("sale_payments").Select("COALESCE(SUM(amount), 0)").Where("sale_id = ? AND id != ?", sale.ID, pay.ID).Scan(&otherPaid)
		if otherPaid+input.Amount > sale.Total+1 {
			statusCode = http.StatusUnprocessableEntity
			return fmt.Errorf("Nominal melebihi sisa tagihan. Maksimal yang dapat diinput: Rp %s", formatRupiahID(math.Max(0, sale.Total-otherPaid)))
		}

		// var bankAcc models.Account
		// tx.Where("code = ? AND is_header = ?", input.PaymentAccount, false).First(&bankAcc)
		// arAcc := sc.findDetailAccount(tx, "12%")
		// if bankAcc.Code == "" || arAcc.Code == "" {
		// 	statusCode = http.StatusUnprocessableEntity
		// 	return errors.New("Akun Kas/Bank atau Akun Piutang Usaha (12%) tidak ditemukan di CoA.")
		// }

		var bankAcc models.Account
		tx.Where("code = ? AND is_header = ?", input.PaymentAccount, false).First(&bankAcc)
		arAcc := sc.findDetailAccount(tx, "114.1%", "114%")
		if bankAcc.Code == "" || arAcc.Code == "" {
			statusCode = http.StatusUnprocessableEntity
			return errors.New("Akun Kas/Bank atau Akun Piutang Usaha (114%) tidak ditemukan di CoA.")
		}

		tx.Table("sale_payments").Where("id = ?", pay.ID).Updates(map[string]interface{}{
			"date": input.Date, "payment_account_code": input.PaymentAccount,
			"amount": input.Amount, "payment_type": input.PaymentType,
			"notes": nullableTrimmedString(input.Notes), "updated_at": time.Now(),
		})

		if pay.ReferenceNo != "" {
			var journal models.Journal
			if err := tx.Where("reference_no = ?", pay.ReferenceNo).First(&journal).Error; err == nil {
				parsedDate, _ := time.Parse("2006-01-02", input.Date)
				refLabel := sale.ReferenceNo
				if refLabel == "" {
					refLabel = fmt.Sprintf("SO #%d", sale.ID)
				}
				tx.Model(&journal).Updates(map[string]interface{}{
					"date":        parsedDate,
					"description": fmt.Sprintf("%s Invoice %s (%s) - Ref: %s", input.PaymentType, refLabel, bankAcc.Name, pay.ReferenceNo),
				})
				tx.Where("journal_id = ?", journal.ID).Delete(&models.JournalEntry{})
				entries := []models.JournalEntry{
					{JournalID: journal.ID, AccountCode: bankAcc.Code, Debit: input.Amount, Credit: 0},
					{JournalID: journal.ID, AccountCode: arAcc.Code, Debit: 0, Credit: input.Amount},
				}
				tx.Create(&entries)
			}
		}

		totalPaidNow := math.Min(sale.Total, otherPaid+input.Amount)
		var latestAcc *string
		tx.Table("sale_payments").Select("payment_account_code").Where("sale_id = ?", sale.ID).Order("date DESC, id DESC").Limit(1).Scan(&latestAcc)

		tx.Table("sales").Where("id = ?", sale.ID).Updates(map[string]interface{}{
			"paid_amount": totalPaidNow, "payment_account_code": latestAcc,
		})
		return sc.syncSaleStatuses(tx, sale.ID)
	})

	if err != nil {
		c.JSON(statusCode, gin.H{"status": "error", "message": err.Error()})
		return
	}
	sc.clearRelatedCaches()
	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Data pembayaran dan jurnal kas/bank berhasil diperbarui."})
}

func (sc *SaleController) DestroyPayment(c *gin.Context) {
	if sc.denyUnless(c, []string{"D"}, "Akses ditolak: Anda tidak memiliki izin menghapus pembayaran Penjualan.") {
		return
	}
	paymentID, err := strconv.ParseUint(c.Param("paymentId"), 10, 64)
	if err != nil || paymentID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID pembayaran tidak valid."})
		return
	}

	statusCode := http.StatusInternalServerError
	err = sc.DB.Transaction(func(tx *gorm.DB) error {
		var pay struct {
			ID          uint
			SaleID      uint
			ReferenceNo string
		}
		if err := tx.Table("sale_payments").Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id, sale_id, COALESCE(reference_no, '') AS reference_no").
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

		tx.Table("sale_payments").Where("id = ?", pay.ID).Delete(nil)

		var remainingPaid float64
		tx.Table("sale_payments").Select("COALESCE(SUM(amount), 0)").Where("sale_id = ?", pay.SaleID).Scan(&remainingPaid)

		var latestAcc *string
		tx.Table("sale_payments").Select("payment_account_code").Where("sale_id = ?", pay.SaleID).Order("date DESC, id DESC").Limit(1).Scan(&latestAcc)

		tx.Table("sales").Where("id = ?", pay.SaleID).Updates(map[string]interface{}{
			"paid_amount": remainingPaid, "payment_account_code": latestAcc,
		})
		return sc.syncSaleStatuses(tx, pay.SaleID)
	})

	if err != nil {
		c.JSON(statusCode, gin.H{"status": "error", "message": err.Error()})
		return
	}
	sc.clearRelatedCaches()
	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Pembayaran dan jurnal terkait berhasil dihapus. Status tagihan telah disesuaikan kembali."})
}