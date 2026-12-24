// // controllers/product_controller.go
// package controllers

// import (
// 	"net/http"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"

// 	"accounting-be/models"
// )

// type ProductController struct {
// 	DB *gorm.DB
// }

// // GET /api/products
// func (pc *ProductController) GetProducts(c *gin.Context) {
// 	var products []models.Product
// 	if err := pc.DB.Order("id desc").Find(&products).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data produk"})
// 		return
// 	}
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "data": products})
// }

// // POST /api/products
// func (pc *ProductController) CreateProduct(c *gin.Context) {
// 	var product models.Product
// 	if err := c.ShouldBindJSON(&product); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid"})
// 		return
// 	}

// 	if err := pc.DB.Create(&product).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan produk. Pastikan SKU unik."})
// 		return
// 	}
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Produk berhasil ditambahkan", "data": product})
// }

// // PUT /api/products/:id
// func (pc *ProductController) UpdateProduct(c *gin.Context) {
// 	id := c.Param("id")
// 	var product models.Product
	
// 	if err := pc.DB.First(&product, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Produk tidak ditemukan"})
// 		return
// 	}

// 	if err := c.ShouldBindJSON(&product); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid"})
// 		return
// 	}

// 	if err := pc.DB.Save(&product).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengupdate produk"})
// 		return
// 	}
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Produk berhasil diupdate"})
// }

// // DELETE /api/products/:id
// func (pc *ProductController) DeleteProduct(c *gin.Context) {
// 	id := c.Param("id")
// 	if err := pc.DB.Delete(&models.Product{}, id).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus produk"})
// 		return
// 	}
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Produk berhasil dihapus"})
// }

// // controllers/product_controller.go
// package controllers

// import (
// 	"fmt"
// 	"net/http"
// 	"sort"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"

// 	"accounting-be/models"
// )

// type ProductController struct {
// 	DB *gorm.DB
// }

// type ProductInput struct {
// 	SKU      string `json:"sku" binding:"required"`
// 	Name     string `json:"name" binding:"required"`
// 	Category string `json:"category"`
// 	Unit     string `json:"unit"`
// }

// // GET /api/products?search=...
// func (pc *ProductController) GetProducts(c *gin.Context) {
// 	search := c.Query("search")
// 	query := pc.DB.Model(&models.Product{})

// 	if search != "" {
// 		like := "%" + search + "%"
// 		query = query.Where("name LIKE ? OR sku LIKE ? OR category LIKE ?", like, like, like)
// 	}

// 	var products []models.Product
// 	if err := query.Order("id desc").Find(&products).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data produk"})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{"status": "success", "data": products})
// }

// // GET /api/products/:id (Detail Kartu Stok / Bin Card)
// func (pc *ProductController) GetProductDetail(c *gin.Context) {
// 	id := c.Param("id")
// 	var product models.Product
// 	if err := pc.DB.First(&product, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Produk tidak ditemukan"})
// 		return
// 	}

// 	type TxRow struct {
// 		ID          uint    `json:"id"`
// 		Date        string  `json:"date"`
// 		ReferenceNo string  `json:"reference_no"`
// 		ContactName string  `json:"contact_name"`
// 		Quantity    int     `json:"quantity"`
// 		Price       float64 `json:"price"`
// 	}

// 	// 1. Riwayat Pembelian (Barang Masuk)
// 	purchaseHistory := []TxRow{}
// 	pc.DB.Table("purchase_items").
// 		Select("purchase_items.id, DATE_FORMAT(purchases.date, '%Y-%m-%d') AS date, COALESCE(purchases.reference_no, CONCAT('PO #', purchases.id)) AS reference_no, COALESCE(contacts.name, '-') AS contact_name, purchase_items.quantity, purchase_items.price").
// 		Joins("JOIN purchases ON purchases.id = purchase_items.purchase_id").
// 		Joins("LEFT JOIN contacts ON contacts.id = purchases.contact_id").
// 		Where("purchase_items.product_sku = ?", product.SKU).
// 		Order("purchases.date DESC, purchase_items.id DESC").
// 		Scan(&purchaseHistory)

// 	// 2. Riwayat Penjualan (Barang Keluar)
// 	saleHistory := []TxRow{}
// 	pc.DB.Table("sale_items").
// 		Select("sale_items.id, DATE_FORMAT(sales.date, '%Y-%m-%d') AS date, COALESCE(sales.reference_no, CONCAT('SO #', sales.id)) AS reference_no, COALESCE(contacts.name, '-') AS contact_name, sale_items.quantity, sale_items.price").
// 		Joins("JOIN sales ON sales.id = sale_items.sale_id").
// 		Joins("LEFT JOIN contacts ON contacts.id = sales.contact_id").
// 		Where("sale_items.product_sku = ?", product.SKU).
// 		Order("sales.date DESC, sale_items.id DESC").
// 		Scan(&saleHistory)

// 	// 3. Riwayat Penyesuaian Stok (Stock Opname)
// 	type AdjRow struct {
// 		ID       uint   `json:"id"`
// 		Date     string `json:"date"`
// 		Type     string `json:"type"`
// 		Quantity int    `json:"quantity"`
// 		Reason   string `json:"reason"`
// 	}
// 	adjustments := []AdjRow{}
// 	pc.DB.Table("stock_adjustments").
// 		Select("id, DATE_FORMAT(date, '%Y-%m-%d') AS date, type, quantity, reason").
// 		Where("product_sku = ?", product.SKU).
// 		Order("date DESC, id DESC").
// 		Scan(&adjustments)

// 	// 4. Gabungkan menjadi Kartu Stok (Bin Card) dengan Running Balance
// 	type LedgerRow struct {
// 		Date    string  `json:"date"`
// 		Type    string  `json:"type"`
// 		Ref     string  `json:"ref"`
// 		Contact string  `json:"contact"`
// 		QtyIn   int     `json:"qty_in"`
// 		QtyOut  int     `json:"qty_out"`
// 		Balance int     `json:"balance"`
// 		Price   float64 `json:"price"`
// 	}
// 	ledger := make([]LedgerRow, 0, len(purchaseHistory)+len(saleHistory)+len(adjustments))

// 	for _, p := range purchaseHistory {
// 		ledger = append(ledger, LedgerRow{
// 			Date: p.Date, Type: "Barang Masuk (PO)", Ref: p.ReferenceNo,
// 			Contact: p.ContactName, QtyIn: p.Quantity, QtyOut: 0, Price: p.Price,
// 		})
// 	}
// 	for _, s := range saleHistory {
// 		ledger = append(ledger, LedgerRow{
// 			Date: s.Date, Type: "Barang Keluar (SO)", Ref: s.ReferenceNo,
// 			Contact: s.ContactName, QtyIn: 0, QtyOut: s.Quantity, Price: s.Price,
// 		})
// 	}
// 	for _, a := range adjustments {
// 		isAdd := a.Type == "Penambahan"
// 		qtyIn, qtyOut := 0, 0
// 		if isAdd {
// 			qtyIn = a.Quantity
// 		} else {
// 			qtyOut = a.Quantity
// 		}
// 		ledger = append(ledger, LedgerRow{
// 			Date: a.Date, Type: "Stock Opname", Ref: fmt.Sprintf("ADJ-%04d", a.ID),
// 			Contact: "Gudang Utama", QtyIn: qtyIn, QtyOut: qtyOut, Price: 0,
// 		})
// 	}

// 	sort.Slice(ledger, func(i, j int) bool {
// 		return ledger[i].Date < ledger[j].Date
// 	})

// 	runningBalance := 0
// 	for i := range ledger {
// 		runningBalance += ledger[i].QtyIn - ledger[i].QtyOut
// 		ledger[i].Balance = runningBalance
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":          "success",
// 		"product":         product,
// 		"purchaseHistory": purchaseHistory,
// 		"saleHistory":     saleHistory,
// 		"adjustments":     adjustments,
// 		"ledger":          ledger,
// 	})
// }

// // POST /api/products
// func (pc *ProductController) CreateProduct(c *gin.Context) {
// 	var input ProductInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "SKU dan Nama Produk wajib diisi"})
// 		return
// 	}

// 	unit := input.Unit
// 	if unit == "" {
// 		unit = "Pcs"
// 	}

// 	product := models.Product{
// 		SKU:       input.SKU,
// 		Name:      input.Name,
// 		Category:  input.Category,
// 		Unit:      unit,
// 		BuyPrice:  0,
// 		SellPrice: 0,
// 		HPP:       0,
// 		Stock:     0,
// 	}

// 	if err := pc.DB.Create(&product).Error; err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menyimpan produk. Pastikan SKU unik."})
// 		return
// 	}
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Master Produk berhasil ditambahkan.", "data": product})
// }

// // PUT /api/products/:id
// func (pc *ProductController) UpdateProduct(c *gin.Context) {
// 	id := c.Param("id")
// 	var product models.Product
// 	if err := pc.DB.First(&product, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Produk tidak ditemukan"})
// 		return
// 	}

// 	var input ProductInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid"})
// 		return
// 	}

// 	product.SKU = input.SKU
// 	product.Name = input.Name
// 	product.Category = input.Category
// 	product.Unit = input.Unit

// 	if err := pc.DB.Save(&product).Error; err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal mengupdate produk. Pastikan SKU unik."})
// 		return
// 	}
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Master Produk berhasil diperbarui.", "data": product})
// }

// // DELETE /api/products/:id
// func (pc *ProductController) DeleteProduct(c *gin.Context) {
// 	id := c.Param("id")
// 	if err := pc.DB.Delete(&models.Product{}, id).Error; err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menghapus produk. Produk mungkin sudah dipakai di transaksi."})
// 		return
// 	}
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Produk berhasil dihapus."})
// }

// controllers/product_controller.go
// package controllers

// import (
// 	"fmt"
// 	"net/http"
// 	"sort"
// 	"strings"
// 	"time"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"

// 	"accounting-be/models"
// )

// type ProductController struct {
// 	DB *gorm.DB
// }

// type ProductInput struct {
// 	SKU      string `json:"sku" binding:"required,max=50"`
// 	Name     string `json:"name" binding:"required,max=150"`
// 	Category string `json:"category" binding:"max=50"`
// 	Unit     string `json:"unit" binding:"max=20"`
// }

// type WarehouseHeader struct {
// 	ID   uint   `json:"id"`
// 	Name string `json:"name"`
// }

// func formatProductExportTimeID(t time.Time) string {
// 	months := map[time.Month]string{
// 		time.January:   "Januari",
// 		time.February:  "Februari",
// 		time.March:     "Maret",
// 		time.April:     "April",
// 		time.May:       "Mei",
// 		time.June:      "Juni",
// 		time.July:      "Juli",
// 		time.August:    "Agustus",
// 		time.September: "September",
// 		time.October:   "Oktober",
// 		time.November:  "November",
// 		time.December:  "Desember",
// 	}
// 	return fmt.Sprintf("%02d %s %d %02d:%02d", t.Day(), months[t.Month()], t.Year(), t.Hour(), t.Minute())
// }

// // GET /api/products?search=...
// func (pc *ProductController) GetProducts(c *gin.Context) {
// 	search := strings.TrimSpace(c.Query("search"))
// 	query := pc.DB.Model(&models.Product{})

// 	if search != "" {
// 		like := "%" + search + "%"
// 		query = query.Where("name LIKE ? OR sku LIKE ? OR category LIKE ?", like, like, like)
// 	}

// 	var products []models.Product
// 	if err := query.Order("id desc").Find(&products).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data produk: " + err.Error()})
// 		return
// 	}

// 	// Tarik daftar gudang untuk header matriks ekspor Excel/PDF
// 	warehouses := []WarehouseHeader{}
// 	pc.DB.Table("warehouses").
// 		Select("id, name").
// 		Order("id asc").
// 		Scan(&warehouses)

// 	// Tarik seluruh stok fisik per gudang untuk SKU yang tampil (menghindari N+1 query)
// 	if len(products) > 0 {
// 		skus := make([]string, 0, len(products))
// 		for _, p := range products {
// 			skus = append(skus, p.SKU)
// 		}

// 		stockRows := []models.ProductWarehouseStock{}
// 		pc.DB.Table("product_stocks").
// 			Select("product_stocks.id, product_stocks.product_sku, product_stocks.warehouse_id, COALESCE(warehouses.name, 'Gudang Utama') AS warehouse_name, product_stocks.quantity").
// 			Joins("LEFT JOIN warehouses ON warehouses.id = product_stocks.warehouse_id").
// 			Where("product_stocks.product_sku IN ?", skus).
// 			Order("product_stocks.warehouse_id asc").
// 			Scan(&stockRows)

// 		stockMap := make(map[string][]models.ProductWarehouseStock)
// 		totalMap := make(map[string]int)
// 		for _, row := range stockRows {
// 			stockMap[row.ProductSKU] = append(stockMap[row.ProductSKU], row)
// 			totalMap[row.ProductSKU] += row.Quantity
// 		}

// 		for i := range products {
// 			sku := products[i].SKU
// 			if rows, ok := stockMap[sku]; ok {
// 				products[i].Stocks = rows
// 				products[i].TotalStock = totalMap[sku]
// 			} else {
// 				products[i].Stocks = []models.ProductWarehouseStock{}
// 				products[i].TotalStock = 0
// 			}
// 		}
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":     "success",
// 		"data":       products,
// 		"warehouses": warehouses,
// 	})
// }

// // GET /api/products/:id (Detail Kartu Stok / Bin Card + Sebaran Gudang)
// func (pc *ProductController) GetProductDetail(c *gin.Context) {
// 	id := c.Param("id")
// 	var product models.Product
// 	if err := pc.DB.First(&product, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Produk tidak ditemukan"})
// 		return
// 	}

// 	// 1. Sebaran stok per gudang (Peta Lokasi Gudang)
// 	stocks := []models.ProductWarehouseStock{}
// 	pc.DB.Table("product_stocks").
// 		Select("product_stocks.id, product_stocks.product_sku, product_stocks.warehouse_id, COALESCE(warehouses.name, 'Gudang Utama') AS warehouse_name, product_stocks.quantity").
// 		Joins("LEFT JOIN warehouses ON warehouses.id = product_stocks.warehouse_id").
// 		Where("product_stocks.product_sku = ?", product.SKU).
// 		Order("product_stocks.warehouse_id asc").
// 		Scan(&stocks)

// 	totalStock := 0
// 	for _, st := range stocks {
// 		totalStock += st.Quantity
// 	}
// 	product.TotalStock = totalStock
// 	product.Stocks = stocks

// 	type TxRow struct {
// 		ID          uint    `json:"id"`
// 		Date        string  `json:"date"`
// 		ReferenceNo string  `json:"reference_no"`
// 		ContactName string  `json:"contact_name"`
// 		Quantity    int     `json:"quantity"`
// 		Price       float64 `json:"price"`
// 	}

// 	// 2. Riwayat Pembelian (PO) - Barang Masuk
// 	purchaseHistory := []TxRow{}
// 	pc.DB.Table("purchase_items").
// 		Select("purchase_items.id, DATE_FORMAT(purchases.date, '%Y-%m-%d') AS date, COALESCE(NULLIF(purchases.reference_no, ''), CONCAT('PO #', purchases.id)) AS reference_no, COALESCE(contacts.name, '-') AS contact_name, purchase_items.quantity, purchase_items.price").
// 		Joins("JOIN purchases ON purchases.id = purchase_items.purchase_id").
// 		Joins("LEFT JOIN contacts ON contacts.id = purchases.contact_id").
// 		Where("purchase_items.product_sku = ?", product.SKU).
// 		Order("purchases.date DESC, purchase_items.id DESC").
// 		Scan(&purchaseHistory)

// 	// 3. Riwayat Penjualan (SO) - Barang Keluar
// 	saleHistory := []TxRow{}
// 	pc.DB.Table("sale_items").
// 		Select("sale_items.id, DATE_FORMAT(sales.date, '%Y-%m-%d') AS date, COALESCE(NULLIF(sales.reference_no, ''), CONCAT('SO #', sales.id)) AS reference_no, COALESCE(contacts.name, '-') AS contact_name, sale_items.quantity, sale_items.price").
// 		Joins("JOIN sales ON sales.id = sale_items.sale_id").
// 		Joins("LEFT JOIN contacts ON contacts.id = sales.contact_id").
// 		Where("sale_items.product_sku = ?", product.SKU).
// 		Order("sales.date DESC, sale_items.id DESC").
// 		Scan(&saleHistory)

// 	// 4. Riwayat Penyesuaian Stok (Stock Opname) beserta nama Gudang
// 	type AdjRow struct {
// 		ID            uint   `json:"id"`
// 		Date          string `json:"date"`
// 		WarehouseID   *uint  `json:"warehouse_id"`
// 		WarehouseName string `json:"warehouse_name"`
// 		Type          string `json:"type"`
// 		Quantity      int    `json:"quantity"`
// 		Reason        string `json:"reason"`
// 	}
// 	adjustments := []AdjRow{}
// 	pc.DB.Table("stock_adjustments").
// 		Select("stock_adjustments.id, DATE_FORMAT(stock_adjustments.date, '%Y-%m-%d') AS date, stock_adjustments.warehouse_id, COALESCE(warehouses.name, '-') AS warehouse_name, stock_adjustments.type, stock_adjustments.quantity, stock_adjustments.reason").
// 		Joins("LEFT JOIN warehouses ON warehouses.id = stock_adjustments.warehouse_id").
// 		Where("stock_adjustments.product_sku = ?", product.SKU).
// 		Order("stock_adjustments.date DESC, stock_adjustments.id DESC").
// 		Scan(&adjustments)

// 	// 5. Gabungkan menjadi Kartu Stok (Bin Card) dengan Running Balance
// 	type LedgerRow struct {
// 		Date    string  `json:"date"`
// 		Type    string  `json:"type"`
// 		Ref     string  `json:"ref"`
// 		Contact string  `json:"contact"`
// 		QtyIn   int     `json:"qty_in"`
// 		QtyOut  int     `json:"qty_out"`
// 		Balance int     `json:"balance"`
// 		Price   float64 `json:"price"`
// 	}
// 	ledger := make([]LedgerRow, 0, len(purchaseHistory)+len(saleHistory)+len(adjustments))

// 	for _, p := range purchaseHistory {
// 		ledger = append(ledger, LedgerRow{
// 			Date:    p.Date,
// 			Type:    "Barang Masuk (PO)",
// 			Ref:     p.ReferenceNo,
// 			Contact: p.ContactName,
// 			QtyIn:   p.Quantity,
// 			QtyOut:  0,
// 			Price:   p.Price,
// 		})
// 	}
// 	for _, s := range saleHistory {
// 		ledger = append(ledger, LedgerRow{
// 			Date:    s.Date,
// 			Type:    "Barang Keluar (SO)",
// 			Ref:     s.ReferenceNo,
// 			Contact: s.ContactName,
// 			QtyIn:   0,
// 			QtyOut:  s.Quantity,
// 			Price:   s.Price,
// 		})
// 	}
// 	for _, a := range adjustments {
// 		isAdd := a.Type == "Penambahan"
// 		qtyIn, qtyOut := 0, 0
// 		if isAdd {
// 			qtyIn = a.Quantity
// 		} else {
// 			qtyOut = a.Quantity
// 		}
// 		whLabel := a.WarehouseName
// 		if whLabel == "" || whLabel == "-" {
// 			whLabel = "Gudang"
// 		}
// 		ledger = append(ledger, LedgerRow{
// 			Date:    a.Date,
// 			Type:    "Stock Opname",
// 			Ref:     fmt.Sprintf("ADJ-%04d", a.ID),
// 			Contact: whLabel,
// 			QtyIn:   qtyIn,
// 			QtyOut:  qtyOut,
// 			Price:   0,
// 		})
// 	}

// 	sort.SliceStable(ledger, func(i, j int) bool {
// 		return ledger[i].Date < ledger[j].Date
// 	})

// 	runningBalance := 0
// 	for i := range ledger {
// 		runningBalance += ledger[i].QtyIn - ledger[i].QtyOut
// 		ledger[i].Balance = runningBalance
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":          "success",
// 		"product":         product,
// 		"stocks":          stocks,
// 		"purchaseHistory": purchaseHistory,
// 		"saleHistory":     saleHistory,
// 		"adjustments":     adjustments,
// 		"ledger":          ledger,
// 		"date_export":     formatProductExportTimeID(time.Now()),
// 	})
// }

// // POST /api/products
// func (pc *ProductController) CreateProduct(c *gin.Context) {
// 	var input ProductInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "SKU dan Nama Produk wajib diisi dengan format yang benar."})
// 		return
// 	}

// 	sku := strings.ToUpper(strings.TrimSpace(input.SKU))
// 	name := strings.TrimSpace(input.Name)
// 	category := strings.TrimSpace(input.Category)
// 	unit := strings.TrimSpace(input.Unit)
// 	if unit == "" {
// 		unit = "Pcs"
// 	}

// 	var existingCount int64
// 	pc.DB.Model(&models.Product{}).Where("sku = ?", sku).Count(&existingCount)
// 	if existingCount > 0 {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "Gagal menyimpan produk. Pastikan SKU unik."})
// 		return
// 	}

// 	product := models.Product{
// 		SKU:       sku,
// 		Name:      name,
// 		Category:  category,
// 		Unit:      unit,
// 		BuyPrice:  0,
// 		SellPrice: 0,
// 		HPP:       0,
// 		Stock:     0,
// 	}

// 	if err := pc.DB.Create(&product).Error; err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menyimpan produk. Pastikan SKU unik."})
// 		return
// 	}

// 	c.JSON(http.StatusCreated, gin.H{
// 		"status":  "success",
// 		"message": "Master Produk berhasil ditambahkan.",
// 		"data":    product,
// 	})
// }

// // PUT /api/products/:id
// func (pc *ProductController) UpdateProduct(c *gin.Context) {
// 	id := c.Param("id")
// 	var product models.Product
// 	if err := pc.DB.First(&product, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Produk tidak ditemukan"})
// 		return
// 	}

// 	var input ProductInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid"})
// 		return
// 	}

// 	sku := strings.ToUpper(strings.TrimSpace(input.SKU))
// 	name := strings.TrimSpace(input.Name)
// 	category := strings.TrimSpace(input.Category)
// 	unit := strings.TrimSpace(input.Unit)
// 	if unit == "" {
// 		unit = "Pcs"
// 	}

// 	var dupCount int64
// 	pc.DB.Model(&models.Product{}).Where("sku = ? AND id != ?", sku, product.ID).Count(&dupCount)
// 	if dupCount > 0 {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "Gagal mengupdate produk. SKU sudah digunakan oleh produk lain."})
// 		return
// 	}

// 	product.SKU = sku
// 	product.Name = name
// 	product.Category = category
// 	product.Unit = unit

// 	if err := pc.DB.Save(&product).Error; err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal mengupdate produk."})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "Master Produk berhasil diperbarui.",
// 		"data":    product,
// 	})
// }

// // DELETE /api/products/:id
// func (pc *ProductController) DeleteProduct(c *gin.Context) {
// 	id := c.Param("id")
// 	var product models.Product
// 	if err := pc.DB.First(&product, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Produk tidak ditemukan"})
// 		return
// 	}

// 	// Cek apakah produk masih memiliki sisa stok di gudang
// 	var activeStockCount int64
// 	pc.DB.Table("product_stocks").
// 		Where("product_sku = ? AND quantity != 0", product.SKU).
// 		Count(&activeStockCount)

// 	if activeStockCount > 0 {
// 		c.JSON(http.StatusBadRequest, gin.H{
// 			"error": "Gagal menghapus produk. Mungkin produk ini sudah dipakai di transaksi atau masih memiliki sisa stok di Gudang.",
// 		})
// 		return
// 	}

// 	if err := pc.DB.Delete(&product).Error; err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{
// 			"error": "Gagal menghapus produk. Mungkin produk ini sudah dipakai di transaksi atau masih memiliki sisa stok di Gudang.",
// 		})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "Produk berhasil dihapus.",
// 	})
// }

// // controllers/product_controller.go
// package controllers

// import (
// 	"fmt"
// 	"net/http"
// 	"sort"
// 	"strings"
// 	"time"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"

// 	"accounting-be/models"
// )

// type ProductController struct {
// 	DB *gorm.DB
// }

// type ProductInput struct {
// 	SKU      string `json:"sku" binding:"required,max=50"`
// 	Name     string `json:"name" binding:"required,max=150"`
// 	Category string `json:"category" binding:"max=50"`
// 	Unit     string `json:"unit" binding:"max=20"`
// }

// type WarehouseHeader struct {
// 	ID   uint   `json:"id"`
// 	Name string `json:"name"`
// }

// func formatProductExportTimeID(t time.Time) string {
// 	months := map[time.Month]string{
// 		time.January:   "Januari",
// 		time.February:  "Februari",
// 		time.March:     "Maret",
// 		time.April:     "April",
// 		time.May:       "Mei",
// 		time.June:      "Juni",
// 		time.July:      "Juli",
// 		time.August:    "Agustus",
// 		time.September: "September",
// 		time.October:   "Oktober",
// 		time.November:  "November",
// 		time.December:  "Desember",
// 	}
// 	return fmt.Sprintf("%02d %s %d %02d:%02d", t.Day(), months[t.Month()], t.Year(), t.Hour(), t.Minute())
// }

// // GET /api/products?search=...
// func (pc *ProductController) GetProducts(c *gin.Context) {
// 	search := strings.TrimSpace(c.Query("search"))
// 	query := pc.DB.Model(&models.Product{})

// 	if search != "" {
// 		like := "%" + search + "%"
// 		query = query.Where("name LIKE ? OR sku LIKE ? OR category LIKE ?", like, like, like)
// 	}

// 	var products []models.Product
// 	if err := query.Order("id desc").Find(&products).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data produk: " + err.Error()})
// 		return
// 	}

// 	// Tarik daftar gudang untuk header matriks ekspor Excel/PDF
// 	warehouses := []WarehouseHeader{}
// 	pc.DB.Table("warehouses").
// 		Select("id, name").
// 		Order("id asc").
// 		Scan(&warehouses)

// 	// Tarik seluruh stok fisik per gudang untuk SKU yang tampil (menghindari N+1 query)
// 	if len(products) > 0 {
// 		skus := make([]string, 0, len(products))
// 		for _, p := range products {
// 			skus = append(skus, p.SKU)
// 		}

// 		stockRows := []models.ProductWarehouseStock{}
// 		pc.DB.Table("product_stocks").
// 			Select("product_stocks.id, product_stocks.product_sku, product_stocks.warehouse_id, COALESCE(warehouses.name, 'Gudang Utama') AS warehouse_name, product_stocks.quantity").
// 			Joins("LEFT JOIN warehouses ON warehouses.id = product_stocks.warehouse_id").
// 			Where("product_stocks.product_sku IN ?", skus).
// 			Order("product_stocks.warehouse_id asc").
// 			Scan(&stockRows)

// 		stockMap := make(map[string][]models.ProductWarehouseStock)
// 		totalMap := make(map[string]int)
// 		for _, row := range stockRows {
// 			stockMap[row.ProductSKU] = append(stockMap[row.ProductSKU], row)
// 			totalMap[row.ProductSKU] += row.Quantity
// 		}

// 		for i := range products {
// 			sku := products[i].SKU
// 			if rows, ok := stockMap[sku]; ok {
// 				products[i].Stocks = rows
// 				products[i].TotalStock = totalMap[sku]
// 			} else {
// 				products[i].Stocks = []models.ProductWarehouseStock{}
// 				products[i].TotalStock = 0
// 			}
// 		}
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":     "success",
// 		"data":       products,
// 		"warehouses": warehouses,
// 	})
// }

// // GET /api/products/:id (Detail Kartu Stok / Bin Card + Sebaran Gudang)
// func (pc *ProductController) GetProductDetail(c *gin.Context) {
// 	id := c.Param("id")
// 	var product models.Product
// 	if err := pc.DB.First(&product, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Produk tidak ditemukan"})
// 		return
// 	}

// 	// 1. Sebaran stok per gudang (Peta Lokasi Gudang)
// 	stocks := []models.ProductWarehouseStock{}
// 	pc.DB.Table("product_stocks").
// 		Select("product_stocks.id, product_stocks.product_sku, product_stocks.warehouse_id, COALESCE(warehouses.name, 'Gudang Utama') AS warehouse_name, product_stocks.quantity").
// 		Joins("LEFT JOIN warehouses ON warehouses.id = product_stocks.warehouse_id").
// 		Where("product_stocks.product_sku = ?", product.SKU).
// 		Order("product_stocks.warehouse_id asc").
// 		Scan(&stocks)

// 	totalStock := 0
// 	for _, st := range stocks {
// 		totalStock += st.Quantity
// 	}
// 	product.TotalStock = totalStock
// 	product.Stocks = stocks

// 	type TxRow struct {
// 		ID          uint    `json:"id"`
// 		Date        string  `json:"date"`
// 		ReferenceNo string  `json:"reference_no"`
// 		ContactName string  `json:"contact_name"`
// 		Quantity    int     `json:"quantity"`
// 		Price       float64 `json:"price"`
// 	}

// 	// 2. Riwayat Pembelian (PO) - Barang Masuk
// 	purchaseHistory := []TxRow{}
// 	pc.DB.Table("purchase_items").
// 		Select("purchase_items.id, DATE_FORMAT(purchases.date, '%Y-%m-%d') AS date, COALESCE(NULLIF(purchases.reference_no, ''), CONCAT('PO #', purchases.id)) AS reference_no, COALESCE(contacts.name, '-') AS contact_name, purchase_items.quantity, purchase_items.price").
// 		Joins("JOIN purchases ON purchases.id = purchase_items.purchase_id").
// 		Joins("LEFT JOIN contacts ON contacts.id = purchases.contact_id").
// 		Where("purchase_items.product_sku = ?", product.SKU).
// 		Order("purchases.date DESC, purchase_items.id DESC").
// 		Scan(&purchaseHistory)

// 	// 3. Riwayat Penjualan (SO) - Barang Keluar
// 	saleHistory := []TxRow{}
// 	pc.DB.Table("sale_items").
// 		Select("sale_items.id, DATE_FORMAT(sales.date, '%Y-%m-%d') AS date, COALESCE(NULLIF(sales.reference_no, ''), CONCAT('SO #', sales.id)) AS reference_no, COALESCE(contacts.name, '-') AS contact_name, sale_items.quantity, sale_items.price").
// 		Joins("JOIN sales ON sales.id = sale_items.sale_id").
// 		Joins("LEFT JOIN contacts ON contacts.id = sales.contact_id").
// 		Where("sale_items.product_sku = ?", product.SKU).
// 		Order("sales.date DESC, sale_items.id DESC").
// 		Scan(&saleHistory)

// 	// 4. Riwayat Penyesuaian Stok (Stock Opname) beserta nama Gudang
// 	type AdjRow struct {
// 		ID            uint   `json:"id"`
// 		Date          string `json:"date"`
// 		WarehouseID   *uint  `json:"warehouse_id"`
// 		WarehouseName string `json:"warehouse_name"`
// 		Type          string `json:"type"`
// 		Quantity      int    `json:"quantity"`
// 		Reason        string `json:"reason"`
// 	}
// 	adjustments := []AdjRow{}
// 	pc.DB.Table("stock_adjustments").
// 		Select("stock_adjustments.id, DATE_FORMAT(stock_adjustments.date, '%Y-%m-%d') AS date, stock_adjustments.warehouse_id, COALESCE(warehouses.name, '-') AS warehouse_name, stock_adjustments.type, stock_adjustments.quantity, stock_adjustments.reason").
// 		Joins("LEFT JOIN warehouses ON warehouses.id = stock_adjustments.warehouse_id").
// 		Where("stock_adjustments.product_sku = ?", product.SKU).
// 		Order("stock_adjustments.date DESC, stock_adjustments.id DESC").
// 		Scan(&adjustments)

// 	// 5. Gabungkan menjadi Kartu Stok (Bin Card) dengan Running Balance
// 	type LedgerRow struct {
// 		Date    string  `json:"date"`
// 		Type    string  `json:"type"`
// 		Ref     string  `json:"ref"`
// 		Contact string  `json:"contact"`
// 		QtyIn   int     `json:"qty_in"`
// 		QtyOut  int     `json:"qty_out"`
// 		Balance int     `json:"balance"`
// 		Price   float64 `json:"price"`
// 	}
// 	ledger := make([]LedgerRow, 0, len(purchaseHistory)+len(saleHistory)+len(adjustments))

// 	for _, p := range purchaseHistory {
// 		ledger = append(ledger, LedgerRow{
// 			Date:    p.Date,
// 			Type:    "Barang Masuk (PO)",
// 			Ref:     p.ReferenceNo,
// 			Contact: p.ContactName,
// 			QtyIn:   p.Quantity,
// 			QtyOut:  0,
// 			Price:   p.Price,
// 		})
// 	}
// 	for _, s := range saleHistory {
// 		ledger = append(ledger, LedgerRow{
// 			Date:    s.Date,
// 			Type:    "Barang Keluar (SO)",
// 			Ref:     s.ReferenceNo,
// 			Contact: s.ContactName,
// 			QtyIn:   0,
// 			QtyOut:  s.Quantity,
// 			Price:   s.Price,
// 		})
// 	}
// 	for _, a := range adjustments {
// 		isAdd := a.Type == "Penambahan"
// 		qtyIn, qtyOut := 0, 0
// 		if isAdd {
// 			qtyIn = a.Quantity
// 		} else {
// 			qtyOut = a.Quantity
// 		}
// 		whLabel := a.WarehouseName
// 		if whLabel == "" || whLabel == "-" {
// 			whLabel = "Gudang"
// 		}
// 		ledger = append(ledger, LedgerRow{
// 			Date:    a.Date,
// 			Type:    "Stock Opname",
// 			Ref:     fmt.Sprintf("ADJ-%04d", a.ID),
// 			Contact: whLabel,
// 			QtyIn:   qtyIn,
// 			QtyOut:  qtyOut,
// 			Price:   0,
// 		})
// 	}

// 	sort.SliceStable(ledger, func(i, j int) bool {
// 		return ledger[i].Date < ledger[j].Date
// 	})

// 	runningBalance := 0
// 	for i := range ledger {
// 		runningBalance += ledger[i].QtyIn - ledger[i].QtyOut
// 		ledger[i].Balance = runningBalance
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":          "success",
// 		"product":         product,
// 		"stocks":          stocks,
// 		"purchaseHistory": purchaseHistory,
// 		"saleHistory":     saleHistory,
// 		"adjustments":     adjustments,
// 		"ledger":          ledger,
// 		"date_export":     formatProductExportTimeID(time.Now()),
// 	})
// }

// // POST /api/products
// func (pc *ProductController) CreateProduct(c *gin.Context) {
// 	var input ProductInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "SKU dan Nama Produk wajib diisi dengan format yang benar."})
// 		return
// 	}

// 	sku := strings.ToUpper(strings.TrimSpace(input.SKU))
// 	name := strings.TrimSpace(input.Name)
// 	category := strings.TrimSpace(input.Category)
// 	unit := strings.TrimSpace(input.Unit)
// 	if unit == "" {
// 		unit = "Pcs"
// 	}

// 	var existingCount int64
// 	pc.DB.Model(&models.Product{}).Where("sku = ?", sku).Count(&existingCount)
// 	if existingCount > 0 {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "Gagal menyimpan produk. Pastikan SKU unik."})
// 		return
// 	}

// 	product := models.Product{
// 		SKU:       sku,
// 		Name:      name,
// 		Category:  category,
// 		Unit:      unit,
// 		BuyPrice:  0,
// 		SellPrice: 0,
// 		HPP:       0,
// 		Stock:     0,
// 	}

// 	if err := pc.DB.Create(&product).Error; err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menyimpan produk. Pastikan SKU unik."})
// 		return
// 	}

// 	c.JSON(http.StatusCreated, gin.H{
// 		"status":  "success",
// 		"message": "Master Produk berhasil ditambahkan.",
// 		"data":    product,
// 	})
// }

// // PUT /api/products/:id
// func (pc *ProductController) UpdateProduct(c *gin.Context) {
// 	id := c.Param("id")
// 	var product models.Product
// 	if err := pc.DB.First(&product, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Produk tidak ditemukan"})
// 		return
// 	}

// 	var input ProductInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid"})
// 		return
// 	}

// 	sku := strings.ToUpper(strings.TrimSpace(input.SKU))
// 	name := strings.TrimSpace(input.Name)
// 	category := strings.TrimSpace(input.Category)
// 	unit := strings.TrimSpace(input.Unit)
// 	if unit == "" {
// 		unit = "Pcs"
// 	}

// 	var dupCount int64
// 	pc.DB.Model(&models.Product{}).Where("sku = ? AND id != ?", sku, product.ID).Count(&dupCount)
// 	if dupCount > 0 {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "Gagal mengupdate produk. SKU sudah digunakan oleh produk lain."})
// 		return
// 	}

// 	product.SKU = sku
// 	product.Name = name
// 	product.Category = category
// 	product.Unit = unit

// 	if err := pc.DB.Save(&product).Error; err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal mengupdate produk."})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "Master Produk berhasil diperbarui.",
// 		"data":    product,
// 	})
// }

// // DELETE /api/products/:id
// func (pc *ProductController) DeleteProduct(c *gin.Context) {
// 	id := c.Param("id")
// 	var product models.Product
// 	if err := pc.DB.First(&product, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Produk tidak ditemukan"})
// 		return
// 	}

// 	// Cek apakah produk masih memiliki sisa stok di gudang
// 	var activeStockCount int64
// 	pc.DB.Table("product_stocks").
// 		Where("product_sku = ? AND quantity != 0", product.SKU).
// 		Count(&activeStockCount)

// 	if activeStockCount > 0 {
// 		c.JSON(http.StatusBadRequest, gin.H{
// 			"error": "Gagal menghapus produk. Mungkin produk ini sudah dipakai di transaksi atau masih memiliki sisa stok di Gudang.",
// 		})
// 		return
// 	}

// 	if err := pc.DB.Delete(&product).Error; err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{
// 			"error": "Gagal menghapus produk. Mungkin produk ini sudah dipakai di transaksi atau masih memiliki sisa stok di Gudang.",
// 		})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "Produk berhasil dihapus.",
// 	})
// }

// controllers/product_controller.go
package controllers

import (
	"bytes"
	"crypto/md5"
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"html"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"accounting-be/models"
)

type ProductController struct {
	DB *gorm.DB

	cacheMu  sync.RWMutex
	cacheVer int64
	cacheMap map[string]*productCacheEntry
}

type productCacheEntry struct {
	data      gin.H
	expiresAt time.Time
}

type ProductInput struct {
	SKU      string `json:"sku" form:"sku" binding:"required,max=50"`
	Name     string `json:"name" form:"name" binding:"required,max=150"`
	Category string `json:"category" form:"category" binding:"omitempty,max=50"`
	Unit     string `json:"unit" form:"unit" binding:"omitempty,max=20"`
	MinStock int    `json:"min_stock" form:"min_stock" binding:"gte=0"`
}

var reBrgSku = regexp.MustCompile(`(?i)^BRG(\d+)$`)

func (pc *ProductController) clearRelatedCaches() {
	pc.cacheMu.Lock()
	pc.cacheVer++
	pc.cacheMap = make(map[string]*productCacheEntry)
	pc.cacheMu.Unlock()
}

func (pc *ProductController) getCache(suffix string, refresh bool) (gin.H, string, bool) {
	pc.cacheMu.RLock()
	key := fmt.Sprintf("api_web_products_v%d_%s", pc.cacheVer, suffix)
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

func (pc *ProductController) setCache(key string, data gin.H) {
	pc.cacheMu.Lock()
	if pc.cacheMap == nil {
		pc.cacheMap = make(map[string]*productCacheEntry)
	}
	pc.cacheMap[key] = &productCacheEntry{
		data:      data,
		expiresAt: time.Now().Add(60 * time.Second),
	}
	pc.cacheMu.Unlock()
}

func (pc *ProductController) generateNextSku() string {
	var lastSku string
	pc.DB.Unscoped().Table("products").
		Select("sku").
		Where("sku LIKE ?", "BRG%").
		Order("LENGTH(sku) DESC, sku DESC").
		Limit(1).
		Scan(&lastSku)

	nextNumber := 1
	if matches := reBrgSku.FindStringSubmatch(strings.TrimSpace(lastSku)); len(matches) == 2 {
		if n, err := strconv.Atoi(matches[1]); err == nil {
			nextNumber = n + 1
		}
	} else {
		var count int64
		pc.DB.Unscoped().Table("products").Count(&count)
		nextNumber = int(count) + 1
	}

	return fmt.Sprintf("BRG%03d", nextNumber)
}

func resolveProductImageURL(path *string) *string {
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

func saveProductImageFile(c *gin.Context) (*string, error) {
	file, err := c.FormFile("image")
	if err != nil {
		return nil, nil // opsional
	}
	if file.Size > 2*1024*1024 {
		return nil, fmt.Errorf("ukuran gambar produk maksimal 2 MB")
	}
	ext := strings.ToLower(filepath.Ext(file.Filename))
	allowed := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true}
	if !allowed[ext] {
		return nil, fmt.Errorf("format gambar harus jpg, jpeg, png, atau webp")
	}

	uploadDir := filepath.Join("uploads", "products")
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return nil, err
	}
	filename := fmt.Sprintf("prod_%d%s", time.Now().UnixNano(), ext)
	fullPath := filepath.Join(uploadDir, filename)
	if err := c.SaveUploadedFile(file, fullPath); err != nil {
		return nil, err
	}
	rel := filepath.ToSlash(filepath.Join("products", filename))
	return &rel, nil
}

// =========================================================================
// 1. GET /api/products?search=...
// =========================================================================
func (pc *ProductController) GetProducts(c *gin.Context) {
	search := strings.TrimSpace(c.Query("search"))
	refresh := parseBoolQuery(c.Query("refresh"))

	suffix := "index_all"
	if search != "" {
		sum := md5.Sum([]byte(strings.ToLower(search)))
		suffix = "index_" + hex.EncodeToString(sum[:])
	}

	if cached, _, ok := pc.getCache(suffix, refresh); ok {
		c.JSON(http.StatusOK, gin.H{"status": "success", "data": cached})
		return
	}

	type productIndexRow struct {
		ID         uint    `gorm:"column:id"`
		SKU        string  `gorm:"column:sku"`
		Name       string  `gorm:"column:name"`
		Category   *string `gorm:"column:category"`
		Unit       *string `gorm:"column:unit"`
		BuyPrice   float64 `gorm:"column:buy_price"`
		SellPrice  float64 `gorm:"column:sell_price"`
		HPP        float64 `gorm:"column:hpp"`
		MinStock   int     `gorm:"column:min_stock"`
		Image      *string `gorm:"column:image"`
		TotalStock int     `gorm:"column:total_stock"`
	}

	q := pc.DB.Table("products").
		Select(`
			products.id,
			products.sku,
			products.name,
			products.category,
			products.unit,
			COALESCE(products.buy_price, 0) AS buy_price,
			COALESCE(products.sell_price, 0) AS sell_price,
			COALESCE(products.hpp, 0) AS hpp,
			COALESCE(products.min_stock, 0) AS min_stock,
			products.image,
			COALESCE(SUM(product_stocks.quantity), 0) AS total_stock
		`).
		Joins("LEFT JOIN product_stocks ON products.sku = product_stocks.product_sku").
		Where("products.deleted_at IS NULL").
		Group("products.id, products.sku, products.name, products.category, products.unit, products.buy_price, products.sell_price, products.hpp, products.min_stock, products.image")

	if search != "" {
		like := "%" + search + "%"
		q = q.Where("(products.name LIKE ? OR products.sku LIKE ? OR products.category LIKE ?)", like, like, like)
	}

	var rows []productIndexRow
	if err := q.Order("products.id DESC").Scan(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal mengambil data produk: " + err.Error()})
		return
	}

	products := make([]gin.H, 0, len(rows))
	for _, p := range rows {
		products = append(products, gin.H{
			"id":          p.ID,
			"sku":         p.SKU,
			"name":        p.Name,
			"category":    p.Category,
			"unit":        p.Unit,
			"buy_price":   p.BuyPrice,
			"sell_price":  p.SellPrice,
			"hpp":         p.HPP,
			"min_stock":   p.MinStock,
			"total_stock": p.TotalStock,
			"image":       p.Image,
			"image_url":   resolveProductImageURL(p.Image),
		})
	}

	type catOpt struct {
		ID   uint   `json:"id"`
		Name string `json:"name"`
	}
	var categories []catOpt
	pc.DB.Table("categories").Select("id, name").Order("name ASC").Scan(&categories)

	var searchOut interface{}
	if search != "" {
		searchOut = search
	}

	payload := gin.H{
		"products":   products,
		"categories": categories,
		"search":     searchOut,
		"nextSku":    pc.generateNextSku(),
	}

	_, key, _ := pc.getCache(suffix, true)
	pc.setCache(key, payload)

	c.JSON(http.StatusOK, gin.H{"status": "success", "data": payload})
}

// =========================================================================
// 2. GET /api/products/:id
// =========================================================================
func (pc *ProductController) GetProductDetail(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID produk tidak valid."})
		return
	}

	refresh := parseBoolQuery(c.Query("refresh"))
	suffix := fmt.Sprintf("show_%d", id)
	if cached, _, ok := pc.getCache(suffix, refresh); ok {
		c.JSON(http.StatusOK, gin.H{"status": "success", "data": cached})
		return
	}

	type productDetailRow struct {
		ID        uint    `gorm:"column:id"`
		SKU       string  `gorm:"column:sku"`
		Name      string  `gorm:"column:name"`
		Category  *string `gorm:"column:category"`
		Unit      *string `gorm:"column:unit"`
		BuyPrice  float64 `gorm:"column:buy_price"`
		SellPrice float64 `gorm:"column:sell_price"`
		HPP       float64 `gorm:"column:hpp"`
		MinStock  int     `gorm:"column:min_stock"`
		Image     *string `gorm:"column:image"`
	}
	var product productDetailRow
	if err := pc.DB.Table("products").
		Select("id, sku, name, category, unit, COALESCE(buy_price, 0) AS buy_price, COALESCE(sell_price, 0) AS sell_price, COALESCE(hpp, 0) AS hpp, COALESCE(min_stock, 0) AS min_stock, image").
		Where("id = ? AND deleted_at IS NULL", id).
		First(&product).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Produk tidak ditemukan."})
		return
	}

	// 1. Sebaran stok per gudang
	type stockRow struct {
		ID            uint    `gorm:"column:id"`
		WarehouseID   uint    `gorm:"column:warehouse_id"`
		ProductSKU    string  `gorm:"column:product_sku"`
		Quantity      int     `gorm:"column:quantity"`
		WarehouseCode *string `gorm:"column:warehouse_code"`
		WarehouseName *string `gorm:"column:warehouse_name"`
	}
	var stockRows []stockRow
	pc.DB.Table("product_stocks").
		Select("product_stocks.id, product_stocks.warehouse_id, product_stocks.product_sku, product_stocks.quantity, warehouses.code AS warehouse_code, warehouses.name AS warehouse_name").
		Joins("LEFT JOIN warehouses ON product_stocks.warehouse_id = warehouses.id").
		Where("product_stocks.product_sku = ?", product.SKU).
		Order("product_stocks.warehouse_id ASC").
		Scan(&stockRows)

	totalStock := 0
	stocks := make([]gin.H, 0, len(stockRows))
	for _, st := range stockRows {
		totalStock += st.Quantity
		whName := "Gudang Utama"
		if st.WarehouseName != nil && *st.WarehouseName != "" {
			whName = *st.WarehouseName
		}
		stocks = append(stocks, gin.H{
			"id":           st.ID,
			"warehouse_id": st.WarehouseID,
			"product_sku":  st.ProductSKU,
			"quantity":     st.Quantity,
			"warehouse": gin.H{
				"id":   st.WarehouseID,
				"code": st.WarehouseCode,
				"name": whName,
			},
		})
	}

	productData := gin.H{
		"id":          product.ID,
		"sku":         product.SKU,
		"name":        product.Name,
		"category":    product.Category,
		"unit":        product.Unit,
		"total_stock": totalStock,
		"min_stock":   product.MinStock,
		"buy_price":   product.BuyPrice,
		"sell_price":  product.SellPrice,
		"hpp":         product.HPP,
		"image":       product.Image,
		"image_url":   resolveProductImageURL(product.Image),
	}

	// 2. Riwayat Pembelian (PO)
	type poHistRow struct {
		ID           uint    `gorm:"column:id"`
		PurchaseID   uint    `gorm:"column:purchase_id"`
		ProductSKU   string  `gorm:"column:product_sku"`
		Quantity     int     `gorm:"column:quantity"`
		Price        float64 `gorm:"column:price"`
		PurchaseDate string  `gorm:"column:purchase_date"`
		PurchaseRef  *string `gorm:"column:purchase_ref"`
		ContactName  *string `gorm:"column:contact_name"`
	}
	var poRows []poHistRow
	pc.DB.Table("purchase_items").
		Select("purchase_items.id, purchase_items.purchase_id, purchase_items.product_sku, purchase_items.quantity, purchase_items.price, COALESCE(DATE_FORMAT(purchases.date, '%Y-%m-%d'), '') AS purchase_date, purchases.reference_no AS purchase_ref, contacts.name AS contact_name").
		Joins("LEFT JOIN purchases ON purchase_items.purchase_id = purchases.id").
		Joins("LEFT JOIN contacts ON purchases.contact_id = contacts.id").
		Where("purchase_items.product_sku = ?", product.SKU).
		Order("purchases.date DESC, purchase_items.id DESC").
		Scan(&poRows)

	purchaseHistory := make([]gin.H, 0, len(poRows))
	for _, r := range poRows {
		cName := "-"
		if r.ContactName != nil && *r.ContactName != "" {
			cName = *r.ContactName
		}
		purchaseHistory = append(purchaseHistory, gin.H{
			"id":          r.ID,
			"purchase_id": r.PurchaseID,
			"product_sku": r.ProductSKU,
			"quantity":    r.Quantity,
			"price":       r.Price,
			"purchase": gin.H{
				"id":           r.PurchaseID,
				"date":         r.PurchaseDate,
				"reference_no": r.PurchaseRef,
				"contact":      gin.H{"name": cName},
			},
		})
	}

	// 3. Riwayat Penjualan (SO)
	type soHistRow struct {
		ID          uint    `gorm:"column:id"`
		SaleID      uint    `gorm:"column:sale_id"`
		ProductSKU  string  `gorm:"column:product_sku"`
		Quantity    int     `gorm:"column:quantity"`
		Price       float64 `gorm:"column:price"`
		SaleDate    string  `gorm:"column:sale_date"`
		SaleRef     *string `gorm:"column:sale_ref"`
		ContactName *string `gorm:"column:contact_name"`
	}
	var soRows []soHistRow
	pc.DB.Table("sale_items").
		Select("sale_items.id, sale_items.sale_id, sale_items.product_sku, sale_items.quantity, sale_items.price, COALESCE(DATE_FORMAT(sales.date, '%Y-%m-%d'), '') AS sale_date, sales.reference_no AS sale_ref, contacts.name AS contact_name").
		Joins("LEFT JOIN sales ON sale_items.sale_id = sales.id").
		Joins("LEFT JOIN contacts ON sales.contact_id = contacts.id").
		Where("sale_items.product_sku = ?", product.SKU).
		Order("sales.date DESC, sale_items.id DESC").
		Scan(&soRows)

	saleHistory := make([]gin.H, 0, len(soRows))
	for _, r := range soRows {
		cName := "-"
		if r.ContactName != nil && *r.ContactName != "" {
			cName = *r.ContactName
		}
		saleHistory = append(saleHistory, gin.H{
			"id":          r.ID,
			"sale_id":     r.SaleID,
			"product_sku": r.ProductSKU,
			"quantity":    r.Quantity,
			"price":       r.Price,
			"sale": gin.H{
				"id":           r.SaleID,
				"date":         r.SaleDate,
				"reference_no": r.SaleRef,
				"contact":      gin.H{"name": cName},
			},
		})
	}

	// 4. Riwayat Penyesuaian Stok (Stock Opname)
	type adjHistRow struct {
		ID            uint    `gorm:"column:id"`
		Date          string  `gorm:"column:date"`
		Type          string  `gorm:"column:type"`
		Quantity      int     `gorm:"column:quantity"`
		Reason        *string `gorm:"column:reason"`
		WarehouseName *string `gorm:"column:warehouse_name"`
	}
	var adjRows []adjHistRow
	pc.DB.Table("stock_adjustments").
		Select("stock_adjustments.id, COALESCE(DATE_FORMAT(stock_adjustments.date, '%Y-%m-%d'), '') AS date, stock_adjustments.type, stock_adjustments.quantity, stock_adjustments.reason, warehouses.name AS warehouse_name").
		Joins("LEFT JOIN warehouses ON stock_adjustments.warehouse_id = warehouses.id").
		Where("stock_adjustments.product_sku = ?", product.SKU).
		Order("stock_adjustments.date DESC, stock_adjustments.id DESC").
		Scan(&adjRows)

	adjustments := make([]gin.H, 0, len(adjRows))
	for _, a := range adjRows {
		whName := "-"
		if a.WarehouseName != nil && *a.WarehouseName != "" {
			whName = *a.WarehouseName
		}
		adjustments = append(adjustments, gin.H{
			"id":        a.ID,
			"date":      a.Date,
			"type":      a.Type,
			"quantity":  a.Quantity,
			"reason":    a.Reason,
			"warehouse": gin.H{"name": whName},
		})
	}

	payload := gin.H{
		"product":         productData,
		"stocks":          stocks,
		"purchaseHistory": purchaseHistory,
		"saleHistory":     saleHistory,
		"adjustments":     adjustments,
	}

	_, key, _ := pc.getCache(suffix, true)
	pc.setCache(key, payload)

	c.JSON(http.StatusOK, gin.H{"status": "success", "data": payload})
}

// =========================================================================
// 3. POST /api/products (Mendukung JSON & multipart/form-data)
// =========================================================================
func (pc *ProductController) CreateProduct(c *gin.Context) {
	var input ProductInput
	if err := c.ShouldBind(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "SKU dan Nama Produk wajib diisi dengan format yang benar."})
		return
	}

	sku := strings.ToUpper(strings.TrimSpace(input.SKU))
	name := strings.TrimSpace(input.Name)

	var existingCount int64
	pc.DB.Unscoped().Table("products").Where("sku = ?", sku).Count(&existingCount)
	if existingCount > 0 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "SKU sudah digunakan oleh produk lain."})
		return
	}

	imgPath, upErr := saveProductImageFile(c)
	if upErr != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": upErr.Error()})
		return
	}

	record := map[string]interface{}{
		"sku":        sku,
		"name":       name,
		"category":   nullableTrimmedString(input.Category),
		"unit":       nullableTrimmedString(input.Unit),
		"min_stock":  input.MinStock,
		"buy_price":  0,
		"sell_price": 0,
		"hpp":        0,
		"stock":      0,
		"image":      imgPath,
		"created_at": time.Now(),
		"updated_at": time.Now(),
	}

	if err := pc.DB.Table("products").Create(&record).Error; err != nil {
		if imgPath != nil {
			_ = os.Remove(filepath.Join("uploads", filepath.FromSlash(*imgPath)))
		}
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal menyimpan produk: " + err.Error()})
		return
	}

	var lastID uint
	pc.DB.Raw("SELECT LAST_INSERT_ID()").Scan(&lastID)
	record["id"] = lastID
	record["image_url"] = resolveProductImageURL(imgPath)

	pc.clearRelatedCaches()

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": "Master Produk berhasil ditambahkan.",
		"data":    record,
	})
}

// =========================================================================
// 4. PUT /api/products/:id (Mendukung JSON & multipart/form-data)
// =========================================================================
func (pc *ProductController) UpdateProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID produk tidak valid."})
		return
	}

	var existing struct {
		ID    uint    `gorm:"column:id"`
		Image *string `gorm:"column:image"`
	}
	if err := pc.DB.Table("products").Select("id, image").Where("id = ? AND deleted_at IS NULL", id).First(&existing).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Produk tidak ditemukan."})
		return
	}

	var input ProductInput
	if err := c.ShouldBind(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Format data tidak valid: " + err.Error()})
		return
	}

	sku := strings.ToUpper(strings.TrimSpace(input.SKU))
	var dupCount int64
	pc.DB.Unscoped().Table("products").Where("sku = ? AND id != ?", sku, id).Count(&dupCount)
	if dupCount > 0 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Gagal memperbarui produk. SKU sudah digunakan oleh produk lain."})
		return
	}

	imgPath, upErr := saveProductImageFile(c)
	if upErr != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": upErr.Error()})
		return
	}

	updates := map[string]interface{}{
		"sku":        sku,
		"name":       strings.TrimSpace(input.Name),
		"category":   nullableTrimmedString(input.Category),
		"unit":       nullableTrimmedString(input.Unit),
		"min_stock":  input.MinStock,
		"updated_at": time.Now(),
	}
	if imgPath != nil {
		updates["image"] = *imgPath
	}

	if err := pc.DB.Table("products").Where("id = ?", id).Updates(updates).Error; err != nil {
		if imgPath != nil {
			_ = os.Remove(filepath.Join("uploads", filepath.FromSlash(*imgPath)))
		}
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal memperbarui produk: " + err.Error()})
		return
	}

	// Hapus foto lama jika diganti dengan foto baru
	if imgPath != nil && existing.Image != nil && *existing.Image != "" && *existing.Image != *imgPath {
		_ = os.Remove(filepath.Join("uploads", filepath.FromSlash(*existing.Image)))
	}

	pc.clearRelatedCaches()

	finalImg := existing.Image
	if imgPath != nil {
		finalImg = imgPath
	}
	updates["id"] = id
	updates["image"] = finalImg
	updates["image_url"] = resolveProductImageURL(finalImg)

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Master Produk berhasil diperbarui.",
		"data":    updates,
	})
}

// =========================================================================
// 5. DELETE /api/products/:id (Soft Delete)
// =========================================================================
func (pc *ProductController) DeleteProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID produk tidak valid."})
		return
	}

	var product models.Product
	if err := pc.DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Produk tidak ditemukan."})
		return
	}

	if err := pc.DB.Delete(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal menghapus produk. Mungkin produk masih dipakai transaksi atau memiliki sisa stok.",
		})
		return
	}

	pc.clearRelatedCaches()

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Produk berhasil dihapus.",
	})
}

// =========================================================================
// 6. GET /api/products/export?search=...&type=internal|pajak&format=csv|json
// =========================================================================
func (pc *ProductController) ExportProducts(c *gin.Context) {
	search := strings.TrimSpace(c.Query("search"))
	reportType := c.DefaultQuery("type", "internal")
	format := c.DefaultQuery("format", "json")

	type whOpt struct {
		ID   uint   `json:"id"`
		Name string `json:"name"`
	}
	var warehouses []whOpt
	pc.DB.Table("warehouses").Select("id, name").Order("id ASC").Scan(&warehouses)

	type prodExportRow struct {
		ID       uint    `gorm:"column:id"`
		SKU      string  `gorm:"column:sku"`
		Name     string  `gorm:"column:name"`
		Category *string `gorm:"column:category"`
		Unit     *string `gorm:"column:unit"`
		HPP      float64 `gorm:"column:hpp"`
	}
	q := pc.DB.Table("products").Select("id, sku, name, category, unit, COALESCE(hpp, 0) AS hpp").Where("deleted_at IS NULL")
	if search != "" {
		like := "%" + search + "%"
		q = q.Where("(name LIKE ? OR sku LIKE ? OR category LIKE ?)", like, like, like)
	}
	var products []prodExportRow
	q.Order("name ASC").Scan(&products)

	// Batch load seluruh stok per gudang
	stockMap := make(map[string]map[uint]int)
	if len(products) > 0 {
		skus := make([]string, 0, len(products))
		for _, p := range products {
			skus = append(skus, p.SKU)
		}
		var sRows []struct {
			ProductSKU  string `gorm:"column:product_sku"`
			WarehouseID uint   `gorm:"column:warehouse_id"`
			Quantity    int    `gorm:"column:quantity"`
		}
		pc.DB.Table("product_stocks").Select("product_sku, warehouse_id, quantity").Where("product_sku IN ?", skus).Scan(&sRows)
		for _, r := range sRows {
			if stockMap[r.ProductSKU] == nil {
				stockMap[r.ProductSKU] = make(map[uint]int)
			}
			stockMap[r.ProductSKU][r.WarehouseID] = r.Quantity
		}
	}

	reportName := "DAFTAR MASTER PRODUK (INTERNAL)"
	if reportType == "pajak" {
		reportName = "DAFTAR MASTER PRODUK (PAJAK)"
	}
	if search != "" {
		reportName += " (Pencarian: " + strings.ToUpper(search) + ")"
	}

	if format == "csv" {
		colspan := 7 + len(warehouses)
		var sb strings.Builder
		sb.WriteString(`<html xmlns:x="urn:schemas-microsoft-com:office:excel"><head><meta http-equiv="Content-Type" content="text/html; charset=utf-8"></head><body>`)
		sb.WriteString(`<table border="0" style="font-family: Arial, sans-serif;">`)
		sb.WriteString(fmt.Sprintf(`<tr><th colspan="%d" style="font-size:16px; font-weight:bold; text-align:center;">PT. MEKATATA PERKASA MAKMUR</th></tr>`, colspan))
		sb.WriteString(fmt.Sprintf(`<tr><th colspan="%d" style="font-size:14px; font-weight:bold; text-align:center;">%s</th></tr>`, colspan, html.EscapeString(reportName)))
		sb.WriteString(fmt.Sprintf(`<tr><td colspan="%d"></td></tr></table>`, colspan))

		sb.WriteString(`<table border="1" style="font-family: Arial, sans-serif; font-size: 12px; border-collapse: collapse;">`)
		sb.WriteString(`<thead style="background-color: #e2e8f0;"><tr>`)
		sb.WriteString(`<th style="padding:8px; text-align:center;">No.</th>`)
		sb.WriteString(`<th style="padding:8px; text-align:center;">SKU</th>`)
		sb.WriteString(`<th style="padding:8px; text-align:center;">Nama Produk</th>`)
		sb.WriteString(`<th style="padding:8px; text-align:center;">Kategori</th>`)
		sb.WriteString(`<th style="padding:8px; text-align:center;">Satuan</th>`)
		sb.WriteString(`<th style="padding:8px; text-align:center;">HPP Berjalan</th>`)
		sb.WriteString(`<th style="padding:8px; text-align:center;">Total Stok</th>`)
		for _, wh := range warehouses {
			sb.WriteString(`<th style="padding:8px; text-align:center;">` + html.EscapeString(wh.Name) + `</th>`)
		}
		sb.WriteString(`</tr></thead><tbody>`)

		for i, p := range products {
			whStocks := stockMap[p.SKU]
			totalStok := 0
			for _, q := range whStocks {
				totalStok += q
			}
			cat := "-"
			if p.Category != nil && *p.Category != "" {
				cat = *p.Category
			}
			unit := "-"
			if p.Unit != nil && *p.Unit != "" {
				unit = *p.Unit
			}

			sb.WriteString("<tr>")
			sb.WriteString(fmt.Sprintf(`<td style="padding:8px; text-align:center;">%d</td>`, i+1))
			sb.WriteString(`<td style="padding:8px; font-weight:bold;">` + html.EscapeString(p.SKU) + `</td>`)
			sb.WriteString(`<td style="padding:8px; font-weight:bold;">` + html.EscapeString(p.Name) + `</td>`)
			sb.WriteString(`<td style="padding:8px; text-align:center;">` + html.EscapeString(cat) + `</td>`)
			sb.WriteString(`<td style="padding:8px; text-align:center;">` + html.EscapeString(unit) + `</td>`)
			sb.WriteString(`<td style="padding:8px; text-align:right;">Rp ` + formatRupiahID(p.HPP) + `</td>`)
			sb.WriteString(fmt.Sprintf(`<td style="padding:8px; text-align:center; font-weight:bold;">%d</td>`, totalStok))
			for _, wh := range warehouses {
				sb.WriteString(fmt.Sprintf(`<td style="padding:8px; text-align:center;">%d</td>`, whStocks[wh.ID]))
			}
			sb.WriteString("</tr>")
		}

		sb.WriteString(`</tbody></table></body></html>`)
		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=Produk_%s.xls", reportType))
		c.Header("Pragma", "no-cache")
		c.Header("Cache-Control", "must-revalidate, post-check=0, pre-check=0")
		c.Header("Expires", "0")
		c.Data(http.StatusOK, "application/vnd.ms-excel; charset=utf-8", []byte(sb.String()))
		return
	}

	formatted := make([]gin.H, 0, len(products))
	for _, p := range products {
		whStocks := stockMap[p.SKU]
		totalStok := 0
		whOut := make(map[uint]int, len(warehouses))
		for _, wh := range warehouses {
			qty := whStocks[wh.ID]
			whOut[wh.ID] = qty
			totalStok += qty
		}
		formatted = append(formatted, gin.H{
			"id":               p.ID,
			"sku":              p.SKU,
			"name":             p.Name,
			"category":         p.Category,
			"unit":             p.Unit,
			"hpp":              p.HPP,
			"total_stock":      totalStok,
			"warehouse_stocks": whOut,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"reportName": reportName,
			"warehouses": warehouses,
			"products":   formatted,
		},
	})
}

// =========================================================================
// 7. GET /api/products/:id/export-ledger?format=csv|json
// =========================================================================
func (pc *ProductController) ExportLedger(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID produk tidak valid."})
		return
	}

	var product models.Product
	if err := pc.DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Produk tidak ditemukan."})
		return
	}

	format := c.DefaultQuery("format", "json")
	todayStr := time.Now().Format("2006-01-02")

	type rawMovement struct {
		Date    string
		Order   int
		SortID  uint
		Type    string
		Ref     string
		Contact string
		QtyIn   int
		QtyOut  int
		Price   float64
	}
	var rawHistory []rawMovement

	// 1. PO (Masuk)
	var poRows []struct {
		SortID      uint    `gorm:"column:sort_id"`
		Quantity    int     `gorm:"column:quantity"`
		Price       float64 `gorm:"column:price"`
		DocID       uint    `gorm:"column:doc_id"`
		DocDate     string  `gorm:"column:doc_date"`
		ReferenceNo string  `gorm:"column:reference_no"`
		ContactName string  `gorm:"column:contact_name"`
	}
	pc.DB.Table("purchase_items").
		Select("purchase_items.id AS sort_id, purchase_items.quantity, purchase_items.price, purchases.id AS doc_id, COALESCE(DATE_FORMAT(purchases.date, '%Y-%m-%d'), '') AS doc_date, COALESCE(purchases.reference_no, '') AS reference_no, COALESCE(contacts.name, '') AS contact_name").
		Joins("LEFT JOIN purchases ON purchase_items.purchase_id = purchases.id").
		Joins("LEFT JOIN contacts ON purchases.contact_id = contacts.id").
		Where("purchase_items.product_sku = ?", product.SKU).
		Scan(&poRows)

	for _, p := range poRows {
		d := p.DocDate
		if d == "" {
			d = todayStr
		}
		ref := p.ReferenceNo
		if ref == "" {
			ref = fmt.Sprintf("PO #%d", p.DocID)
		}
		contact := p.ContactName
		if contact == "" {
			contact = "Supplier"
		}
		rawHistory = append(rawHistory, rawMovement{
			Date: d, Order: 1, SortID: p.SortID, Type: "Barang Masuk (PO)",
			Ref: ref, Contact: contact, QtyIn: p.Quantity, QtyOut: 0, Price: p.Price,
		})
	}

	// 2. SO (Keluar)
	var soRows []struct {
		SortID      uint    `gorm:"column:sort_id"`
		Quantity    int     `gorm:"column:quantity"`
		Price       float64 `gorm:"column:price"`
		DocID       uint    `gorm:"column:doc_id"`
		DocDate     string  `gorm:"column:doc_date"`
		ReferenceNo string  `gorm:"column:reference_no"`
		ContactName string  `gorm:"column:contact_name"`
	}
	pc.DB.Table("sale_items").
		Select("sale_items.id AS sort_id, sale_items.quantity, sale_items.price, sales.id AS doc_id, COALESCE(DATE_FORMAT(sales.date, '%Y-%m-%d'), '') AS doc_date, COALESCE(sales.reference_no, '') AS reference_no, COALESCE(contacts.name, '') AS contact_name").
		Joins("LEFT JOIN sales ON sale_items.sale_id = sales.id").
		Joins("LEFT JOIN contacts ON sales.contact_id = contacts.id").
		Where("sale_items.product_sku = ?", product.SKU).
		Scan(&soRows)

	for _, s := range soRows {
		d := s.DocDate
		if d == "" {
			d = todayStr
		}
		ref := s.ReferenceNo
		if ref == "" {
			ref = fmt.Sprintf("SO #%d", s.DocID)
		}
		contact := s.ContactName
		if contact == "" {
			contact = "Customer"
		}
		rawHistory = append(rawHistory, rawMovement{
			Date: d, Order: 2, SortID: s.SortID, Type: "Barang Keluar (SO)",
			Ref: ref, Contact: contact, QtyIn: 0, QtyOut: s.Quantity, Price: s.Price,
		})
	}

	// 3. Stock Adjustments
	var adjRows []struct {
		SortID        uint   `gorm:"column:sort_id"`
		DocDate       string `gorm:"column:doc_date"`
		Type          string `gorm:"column:type"`
		Quantity      int    `gorm:"column:quantity"`
		Reason        string `gorm:"column:reason"`
		WarehouseName string `gorm:"column:warehouse_name"`
	}
	pc.DB.Table("stock_adjustments").
		Select("stock_adjustments.id AS sort_id, COALESCE(DATE_FORMAT(stock_adjustments.date, '%Y-%m-%d'), '') AS doc_date, stock_adjustments.type, stock_adjustments.quantity, COALESCE(stock_adjustments.reason, '') AS reason, COALESCE(warehouses.name, '') AS warehouse_name").
		Joins("LEFT JOIN warehouses ON stock_adjustments.warehouse_id = warehouses.id").
		Where("stock_adjustments.product_sku = ?", product.SKU).
		Scan(&adjRows)

	for _, a := range adjRows {
		d := a.DocDate
		if d == "" {
			d = todayStr
		}
		wh := a.WarehouseName
		if wh == "" {
			wh = "Gudang"
		}
		note := wh
		if a.Reason != "" {
			note = fmt.Sprintf("%s - %s", wh, a.Reason)
		}
		qtyIn, qtyOut := 0, a.Quantity
		if a.Type == "Penambahan" {
			qtyIn, qtyOut = a.Quantity, 0
		}
		rawHistory = append(rawHistory, rawMovement{
			Date: d, Order: 3, SortID: a.SortID, Type: fmt.Sprintf("Stock Opname (%s)", a.Type),
			Ref: fmt.Sprintf("ADJ #%d", a.SortID), Contact: note, QtyIn: qtyIn, QtyOut: qtyOut, Price: 0,
		})
	}

	// Urutkan kronologis: tanggal -> jenis -> id
	sort.Slice(rawHistory, func(i, j int) bool {
		if rawHistory[i].Date != rawHistory[j].Date {
			return rawHistory[i].Date < rawHistory[j].Date
		}
		if rawHistory[i].Order != rawHistory[j].Order {
			return rawHistory[i].Order < rawHistory[j].Order
		}
		return rawHistory[i].SortID < rawHistory[j].SortID
	})

	runningBalance := 0
	history := make([]gin.H, 0, len(rawHistory))
	for _, r := range rawHistory {
		runningBalance += r.QtyIn - r.QtyOut
		history = append(history, gin.H{
			"date":    r.Date,
			"type":    r.Type,
			"ref":     r.Ref,
			"contact": r.Contact,
			"qty_in":  r.QtyIn,
			"qty_out": r.QtyOut,
			"balance": runningBalance,
			"price":   r.Price,
		})
	}

	if format == "csv" {
		var buf bytes.Buffer
		w := csv.NewWriter(&buf)
		_ = w.Write([]string{"Tanggal", "No. Dokumen", "Jenis Mutasi", "Keterangan / Relasi", "Masuk", "Keluar", "Saldo Sisa", "Harga Satuan"})
		for _, row := range history {
			_ = w.Write([]string{
				fmt.Sprint(row["date"]),
				fmt.Sprint(row["ref"]),
				fmt.Sprint(row["type"]),
				fmt.Sprint(row["contact"]),
				strconv.Itoa(row["qty_in"].(int)),
				strconv.Itoa(row["qty_out"].(int)),
				strconv.Itoa(row["balance"].(int)),
				fmt.Sprintf("%.0f", row["price"].(float64)),
			})
		}
		w.Flush()

		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=Kartu_Stok_%s.csv", product.SKU))
		c.Data(http.StatusOK, "text/csv; charset=utf-8", buf.Bytes())
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"product":     product,
			"reportTitle": "KARTU STOK (BIN CARD)",
			"dateExport":  time.Now().Format("02/01/2006 15:04"),
			"history":     history,
		},
	})
}