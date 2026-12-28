// // controllers/dashboard_controller.go
// package controllers

// import (
// 	"math"
// 	"net/http"
// 	"time"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"
// )

// type DashboardController struct {
// 	DB *gorm.DB
// }

// type AlertRow struct {
// 	ID          uint    `json:"id"`
// 	ReferenceNo string  `json:"reference_no"`
// 	ContactName string  `json:"contact_name"`
// 	DueDate     string  `json:"due_date"`
// 	Total       float64 `json:"total"`
// }

// type BankDetail struct {
// 	Name    string  `json:"name"`
// 	Code    string  `json:"code"`
// 	Balance float64 `json:"balance"`
// }

// type LowStockRow struct {
// 	ID         uint    `json:"id"`
// 	Name       string  `json:"name"`
// 	SKU        string  `json:"sku"`
// 	TotalStock float64 `json:"total_stock"`
// }

// type TopProductRow struct {
// 	ProductSKU  string  `json:"product_sku"`
// 	ProductName string  `json:"product_name"`
// 	TotalQty    float64 `json:"total_qty"`
// }

// type TopCustomerRow struct {
// 	ContactID   uint    `json:"contact_id"`
// 	ContactName string  `json:"contact_name"`
// 	TotalSpent  float64 `json:"total_spent"`
// }

// type RecentActivityRow struct {
// 	ID          uint   `json:"id"`
// 	ReferenceNo string `json:"reference_no"`
// 	Description string `json:"description"`
// 	Date        string `json:"date"`
// }

// func (dc *DashboardController) GetDashboard(c *gin.Context) {
// 	now := time.Now()
// 	currentMonth := int(now.Month())
// 	currentYear := now.Year()

// 	today := now.Format("2006-01-02")
// 	sevenDays := now.AddDate(0, 0, 7).Format("2006-01-02")

// 	// 1. SISTEM PERINGATAN DINI (KLASIFIKASI 3 LEVEL)
// 	var poAlertsRaw, soAlertsRaw []AlertRow

// 	dc.DB.Table("purchases").
// 		Select("purchases.id, purchases.reference_no, COALESCE(contacts.name, '-') AS contact_name, DATE_FORMAT(purchases.due_date, '%Y-%m-%d') AS due_date, purchases.total").
// 		Joins("LEFT JOIN contacts ON contacts.id = purchases.contact_id").
// 		Where("purchases.status IN ? AND DATE(purchases.due_date) <= ?", []string{"Pesanan", "Pengiriman"}, sevenDays).
// 		Order("purchases.due_date ASC").
// 		Scan(&poAlertsRaw)

// 	dc.DB.Table("sales").
// 		Select("sales.id, sales.reference_no, COALESCE(contacts.name, '-') AS contact_name, DATE_FORMAT(sales.due_date, '%Y-%m-%d') AS due_date, sales.total").
// 		Joins("LEFT JOIN contacts ON contacts.id = sales.contact_id").
// 		Where("sales.status IN ? AND DATE(sales.due_date) <= ?", []string{"Pesanan", "Pengiriman"}, sevenDays).
// 		Order("sales.due_date ASC").
// 		Scan(&soAlertsRaw)

// 	poOverdue, poToday, poUpcoming := []AlertRow{}, []AlertRow{}, []AlertRow{}
// 	for _, item := range poAlertsRaw {
// 		if item.DueDate < today {
// 			poOverdue = append(poOverdue, item)
// 		} else if item.DueDate == today {
// 			poToday = append(poToday, item)
// 		} else {
// 			poUpcoming = append(poUpcoming, item)
// 		}
// 	}

// 	soOverdue, soToday, soUpcoming := []AlertRow{}, []AlertRow{}, []AlertRow{}
// 	for _, item := range soAlertsRaw {
// 		if item.DueDate < today {
// 			soOverdue = append(soOverdue, item)
// 		} else if item.DueDate == today {
// 			soToday = append(soToday, item)
// 		} else {
// 			soUpcoming = append(soUpcoming, item)
// 		}
// 	}

// 	totalOverdue := len(poOverdue) + len(soOverdue)
// 	totalToday := len(poToday) + len(soToday)
// 	totalUpcoming := len(poUpcoming) + len(soUpcoming)
// 	totalAlerts := totalOverdue + totalToday + totalUpcoming

// 	// 2. PENDAPATAN, PENGELUARAN, LABA BERSIH
// 	var pendapatanBulanIni, pembelianBulanIni, biayaBulanIni float64

// 	dc.DB.Table("sales").
// 		Select("COALESCE(SUM(total), 0)").
// 		Where("status IN ? AND MONTH(date) = ? AND YEAR(date) = ?", []string{"Pengiriman", "Tagihan"}, currentMonth, currentYear).
// 		Scan(&pendapatanBulanIni)

// 	dc.DB.Table("purchases").
// 		Select("COALESCE(SUM(total), 0)").
// 		Where("status IN ? AND MONTH(date) = ? AND YEAR(date) = ?", []string{"Pengiriman", "Tagihan"}, currentMonth, currentYear).
// 		Scan(&pembelianBulanIni)

// 	dc.DB.Table("expenses").
// 		Select("COALESCE(SUM(amount), 0)").
// 		Where("MONTH(date) = ? AND YEAR(date) = ?", currentMonth, currentYear).
// 		Scan(&biayaBulanIni)

// 	pengeluaranBulanIni := pembelianBulanIni + biayaBulanIni
// 	labaBersih := pendapatanBulanIni - pengeluaranBulanIni

// 	// 3. SALDO KAS & BANK
// 	type bankAccount struct {
// 		Code string `json:"code"`
// 		Name string `json:"name"`
// 	}
// 	var bankAccounts []bankAccount
// 	dc.DB.Table("accounts").
// 		Select("code, name").
// 		Where("(code LIKE '10%' OR code LIKE '11%') AND is_header = ?", false).
// 		Scan(&bankAccounts)

// 	var bankCodes []string
// 	for _, b := range bankAccounts {
// 		bankCodes = append(bankCodes, b.Code)
// 	}

// 	var totalKasBank float64
// 	rekeningDetails := []BankDetail{}

// 	if len(bankCodes) > 0 {
// 		dc.DB.Table("journal_entries").
// 			Select("COALESCE(SUM(debit) - SUM(credit), 0)").
// 			Where("account_code IN ?", bankCodes).
// 			Scan(&totalKasBank)

// 		for _, b := range bankAccounts {
// 			var bal float64
// 			dc.DB.Table("journal_entries").
// 				Select("COALESCE(SUM(debit) - SUM(credit), 0)").
// 				Where("account_code = ?", b.Code).
// 				Scan(&bal)
// 			if bal != 0 {
// 				rekeningDetails = append(rekeningDetails, BankDetail{
// 					Name:    b.Name,
// 					Code:    b.Code,
// 					Balance: bal,
// 				})
// 			}
// 		}
// 	}

// 	// 4. PIUTANG & HUTANG
// 	piutangList := []AlertRow{}
// 	dc.DB.Table("sales").
// 		Select("sales.id, sales.reference_no, COALESCE(contacts.name, '-') AS contact_name, DATE_FORMAT(sales.due_date, '%Y-%m-%d') AS due_date, sales.total").
// 		Joins("LEFT JOIN contacts ON contacts.id = sales.contact_id").
// 		Where("sales.status = ?", "Pengiriman").
// 		Order("sales.due_date ASC").
// 		Scan(&piutangList)

// 	var totalPiutang float64
// 	for _, p := range piutangList {
// 		totalPiutang += p.Total
// 	}

// 	hutangList := []AlertRow{}
// 	dc.DB.Table("purchases").
// 		Select("purchases.id, purchases.reference_no, COALESCE(contacts.name, '-') AS contact_name, DATE_FORMAT(purchases.due_date, '%Y-%m-%d') AS due_date, purchases.total").
// 		Joins("LEFT JOIN contacts ON contacts.id = purchases.contact_id").
// 		Where("purchases.status = ?", "Pengiriman").
// 		Order("purchases.due_date ASC").
// 		Scan(&hutangList)

// 	var totalHutang float64
// 	for _, h := range hutangList {
// 		totalHutang += h.Total
// 	}

// 	// 5. GRAFIK ARUS KAS (6 BULAN TERAKHIR)
// 	chartLabels := make([]string, 0, 6)
// 	chartInflows := make([]float64, 0, 6)
// 	chartOutflows := make([]float64, 0, 6)

// 	for i := 5; i >= 0; i-- {
// 		d := now.AddDate(0, -i, 0)
// 		chartLabels = append(chartLabels, d.Format("Jan 2006"))

// 		var inflow, outflow float64
// 		if len(bankCodes) > 0 {
// 			dc.DB.Table("journal_entries").
// 				Select("COALESCE(SUM(journal_entries.debit), 0)").
// 				Joins("JOIN journals ON journals.id = journal_entries.journal_id").
// 				Where("journal_entries.account_code IN ? AND MONTH(journals.date) = ? AND YEAR(journals.date) = ?", bankCodes, int(d.Month()), d.Year()).
// 				Scan(&inflow)

// 			dc.DB.Table("journal_entries").
// 				Select("COALESCE(SUM(journal_entries.credit), 0)").
// 				Joins("JOIN journals ON journals.id = journal_entries.journal_id").
// 				Where("journal_entries.account_code IN ? AND MONTH(journals.date) = ? AND YEAR(journals.date) = ?", bankCodes, int(d.Month()), d.Year()).
// 				Scan(&outflow)
// 		}

// 		chartInflows = append(chartInflows, inflow)
// 		chartOutflows = append(chartOutflows, outflow)
// 	}

// 	// 6. TOP 5 PRODUK TERLARIS BULAN INI
// 	topProducts := []TopProductRow{}
// 	dc.DB.Table("sale_items").
// 		Select("sale_items.product_sku, COALESCE(products.name, sale_items.product_sku) AS product_name, SUM(sale_items.quantity) AS total_qty").
// 		Joins("JOIN sales ON sales.id = sale_items.sale_id").
// 		Joins("LEFT JOIN products ON products.sku = sale_items.product_sku").
// 		Where("MONTH(sales.date) = ? AND YEAR(sales.date) = ?", currentMonth, currentYear).
// 		Group("sale_items.product_sku, products.name").
// 		Order("total_qty DESC").
// 		Limit(5).
// 		Scan(&topProducts)

// 	// 7. AKTIVITAS JURNAL TERAKHIR
// 	recentActivities := []RecentActivityRow{}
// 	dc.DB.Table("journals").
// 		Select("id, reference_no, description, DATE_FORMAT(date, '%Y-%m-%d') AS date").
// 		Order("id DESC").
// 		Limit(5).
// 		Scan(&recentActivities)

// 	// 8. KPI BISNIS: PROFIT MARGIN & TARGET PENJUALAN
// 	var profitMargin float64
// 	if pendapatanBulanIni > 0 {
// 		profitMargin = math.Round((labaBersih/pendapatanBulanIni)*1000) / 10
// 	}
// 	targetPenjualan := 250000000.0
// 	var persentaseTarget float64
// 	if pendapatanBulanIni > 0 {
// 		persentaseTarget = math.Min(100, math.Round((pendapatanBulanIni/targetPenjualan)*1000)/10)
// 	}

// 	// 9. PERINGATAN STOK MENIPIS (<= 10)
// 	// Sesuaikan nama tabel "stocks" jika di DB Anda bernama "product_stocks" atau "inventories"
// 	lowStocks := []LowStockRow{}
// 	dc.DB.Table("products").
// 		Select("products.id, products.name, products.sku, COALESCE(SUM(stocks.quantity), 0) AS total_stock").
// 		Joins("LEFT JOIN stocks ON stocks.product_id = products.id").
// 		Group("products.id, products.name, products.sku").
// 		Having("COALESCE(SUM(stocks.quantity), 0) <= 10").
// 		Order("total_stock ASC").
// 		Limit(4).
// 		Scan(&lowStocks)

// 	// 10. TOP 5 KLIEN (TOP SPENDER)
// 	topCustomers := []TopCustomerRow{}
// 	dc.DB.Table("sales").
// 		Select("sales.contact_id, COALESCE(contacts.name, 'Pelanggan Umum') AS contact_name, SUM(sales.total) AS total_spent").
// 		Joins("LEFT JOIN contacts ON contacts.id = sales.contact_id").
// 		Where("MONTH(sales.date) = ? AND YEAR(sales.date) = ? AND sales.status IN ?", currentMonth, currentYear, []string{"Pengiriman", "Tagihan"}).
// 		Group("sales.contact_id, contacts.name").
// 		Order("total_spent DESC").
// 		Limit(5).
// 		Scan(&topCustomers)

// 	c.JSON(http.StatusOK, gin.H{
// 		"pendapatanBulanIni":  pendapatanBulanIni,
// 		"pengeluaranBulanIni": pengeluaranBulanIni,
// 		"pembelianBulanIni":   pembelianBulanIni,
// 		"biayaBulanIni":       biayaBulanIni,
// 		"labaBersih":          labaBersih,
// 		"totalKasBank":        totalKasBank,
// 		"rekeningDetails":     rekeningDetails,
// 		"bankAccounts":        bankAccounts,
// 		"piutangList":         piutangList,
// 		"totalPiutang":        totalPiutang,
// 		"hutangList":          hutangList,
// 		"totalHutang":         totalHutang,
// 		"chartLabels":         chartLabels,
// 		"chartInflows":        chartInflows,
// 		"chartOutflows":       chartOutflows,
// 		"poOverdue":           poOverdue,
// 		"poToday":             poToday,
// 		"poUpcoming":          poUpcoming,
// 		"soOverdue":           soOverdue,
// 		"soToday":             soToday,
// 		"soUpcoming":          soUpcoming,
// 		"totalOverdue":        totalOverdue,
// 		"totalToday":          totalToday,
// 		"totalUpcoming":       totalUpcoming,
// 		"totalAlerts":         totalAlerts,
// 		"topProducts":         topProducts,
// 		"recentActivities":    recentActivities,
// 		"profitMargin":        profitMargin,
// 		"targetPenjualan":     targetPenjualan,
// 		"persentaseTarget":    persentaseTarget,
// 		"lowStocks":           lowStocks,
// 		"topCustomers":        topCustomers,
// 	})
// }

// controllers/dashboard_controller.go
package controllers

import (
	"fmt"
	"math"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type DashboardController struct {
	DB *gorm.DB

	cacheMu        sync.RWMutex
	dashCache      gin.H
	dashExpiresAt  time.Time
	notifCache     gin.H
	notifExpiresAt time.Time
}

type AlertRow struct {
	ID          uint    `json:"id"`
	ReferenceNo string  `json:"reference_no"`
	ContactName string  `json:"contact_name"`
	DueDate     string  `json:"due_date"`
	Total       float64 `json:"total"`
}

type BankAccountRow struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type BankDetail struct {
	Name    string  `json:"name"`
	Code    string  `json:"code"`
	Balance float64 `json:"balance"`
}

type LowStockRow struct {
	ID         uint   `json:"id"`
	Name       string `json:"name"`
	SKU        string `json:"sku"`
	TotalStock int    `json:"total_stock"`
}

type TopProductRow struct {
	ProductSKU  string `json:"product_sku"`
	ProductName string `json:"product_name"`
	TotalQty    int    `json:"total_qty"`
}

type TopCustomerRow struct {
	ContactID   uint    `json:"contact_id"`
	ContactName string  `json:"contact_name"`
	TotalSpent  float64 `json:"total_spent"`
}

type RecentActivityRow struct {
	ID          uint   `json:"id"`
	ReferenceNo string `json:"reference_no"`
	Description string `json:"description"`
	Date        string `json:"date"`
}

type openDocRow struct {
	ID          uint
	ReferenceNo string
	DueDate     string
	Total       float64
	PaidAmount  float64
	Status      string
	ContactName string
}

type masterStatsRow struct {
	TotalProduk    int `gorm:"column:total_produk"`
	TotalKategori  int `gorm:"column:total_kategori"`
	TotalPelanggan int `gorm:"column:total_pelanggan"`
	TotalPemasok   int `gorm:"column:total_pemasok"`
	TotalSO        int `gorm:"column:total_so"`
	TotalPO        int `gorm:"column:total_po"`
	TotalExpense   int `gorm:"column:total_expense"`
}

func (dc *DashboardController) ClearCache() {
	dc.cacheMu.Lock()
	dc.dashCache = nil
	dc.dashExpiresAt = time.Time{}
	dc.notifCache = nil
	dc.notifExpiresAt = time.Time{}
	dc.cacheMu.Unlock()
}

func mapOpenDocToAlert(item openDocRow) AlertRow {
	ref := strings.TrimSpace(item.ReferenceNo)
	if ref == "" {
		ref = fmt.Sprintf("#%d", item.ID)
	}
	contact := strings.TrimSpace(item.ContactName)
	if contact == "" {
		contact = "-"
	}
	rem := item.Total - item.PaidAmount
	if rem < 0 {
		rem = 0
	}
	return AlertRow{
		ID:          item.ID,
		ReferenceNo: ref,
		ContactName: contact,
		DueDate:     item.DueDate,
		Total:       rem,
	}
}

func formatRupiahID(val float64) string {
	n := int64(math.Round(val))
	sign := ""
	if n < 0 {
		sign = "-"
		n = -n
	}
	s := fmt.Sprintf("%d", n)
	var out []byte
	for i, ch := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, '.')
		}
		out = append(out, byte(ch))
	}
	return sign + string(out)
}

// GET /api/dashboard
func (dc *DashboardController) GetDashboard(c *gin.Context) {
	refresh := parseBoolQuery(c.Query("refresh"))

	if !refresh {
		dc.cacheMu.RLock()
		if dc.dashCache != nil && time.Now().Before(dc.dashExpiresAt) {
			cached := dc.dashCache
			dc.cacheMu.RUnlock()
			c.JSON(http.StatusOK, cached)
			return
		}
		dc.cacheMu.RUnlock()
	}

	now := time.Now()
	startOfMonthTime := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	nextMonthStartTime := startOfMonthTime.AddDate(0, 1, 0)

	startOfMonth := startOfMonthTime.Format("2006-01-02")
	nextMonthStart := nextMonthStartTime.Format("2006-01-02")
	today := now.Format("2006-01-02")
	sevenDays := now.AddDate(0, 0, 7).Format("2006-01-02")

	openStatuses := []string{"Pesanan", "Pengiriman", "Dibayar Sebagian"}
	billableStatuses := []string{"Pengiriman", "Dibayar Sebagian", "Tagihan"}

	// 1. SATU QUERY UNTUK SEMUA PO BELUM LUNAS (Dipakai bersama untuk Alert & Hutang)
	var openPurchases []openDocRow
	dc.DB.Table("purchases").
		Select(`
			purchases.id,
			COALESCE(purchases.reference_no, '') AS reference_no,
			COALESCE(DATE_FORMAT(purchases.due_date, '%Y-%m-%d'), '') AS due_date,
			COALESCE(purchases.total, 0) AS total,
			COALESCE(purchases.paid_amount, 0) AS paid_amount,
			COALESCE(purchases.status, '') AS status,
			COALESCE(contacts.name, '-') AS contact_name
		`).
		Joins("LEFT JOIN contacts ON purchases.contact_id = contacts.id").
		Where("purchases.status IN ?", openStatuses).
		Order("purchases.due_date ASC").
		Scan(&openPurchases)

	// 2. SATU QUERY UNTUK SEMUA SO BELUM LUNAS (Dipakai bersama untuk Alert & Piutang)
	var openSales []openDocRow
	dc.DB.Table("sales").
		Select(`
			sales.id,
			COALESCE(sales.reference_no, '') AS reference_no,
			COALESCE(DATE_FORMAT(sales.due_date, '%Y-%m-%d'), '') AS due_date,
			COALESCE(sales.total, 0) AS total,
			COALESCE(sales.paid_amount, 0) AS paid_amount,
			COALESCE(sales.status, '') AS status,
			COALESCE(contacts.name, '-') AS contact_name
		`).
		Joins("LEFT JOIN contacts ON sales.contact_id = contacts.id").
		Where("sales.status IN ?", openStatuses).
		Order("sales.due_date ASC").
		Scan(&openSales)

	poOverdue, poToday, poUpcoming := []AlertRow{}, []AlertRow{}, []AlertRow{}
	hutangList := []AlertRow{}
	var totalHutang float64

	for _, item := range openPurchases {
		mapped := mapOpenDocToAlert(item)
		if item.DueDate != "" && item.DueDate <= sevenDays {
			if item.DueDate < today {
				poOverdue = append(poOverdue, mapped)
			} else if item.DueDate == today {
				poToday = append(poToday, mapped)
			} else {
				poUpcoming = append(poUpcoming, mapped)
			}
		}
		if item.Status == "Pengiriman" || item.Status == "Dibayar Sebagian" {
			hutangList = append(hutangList, mapped)
			totalHutang += mapped.Total
		}
	}

	soOverdue, soToday, soUpcoming := []AlertRow{}, []AlertRow{}, []AlertRow{}
	piutangList := []AlertRow{}
	var totalPiutang float64

	for _, item := range openSales {
		mapped := mapOpenDocToAlert(item)
		if item.DueDate != "" && item.DueDate <= sevenDays {
			if item.DueDate < today {
				soOverdue = append(soOverdue, mapped)
			} else if item.DueDate == today {
				soToday = append(soToday, mapped)
			} else {
				soUpcoming = append(soUpcoming, mapped)
			}
		}
		if item.Status == "Pengiriman" || item.Status == "Dibayar Sebagian" {
			piutangList = append(piutangList, mapped)
			totalPiutang += mapped.Total
		}
	}

	totalOverdue := len(poOverdue) + len(soOverdue)
	totalToday := len(poToday) + len(soToday)
	totalUpcoming := len(poUpcoming) + len(soUpcoming)
	totalAlerts := totalOverdue + totalToday + totalUpcoming

	// 3. RINGKASAN BULAN INI (Range scan, ramah Index MySQL)
	var pendapatanBulanIni, pembelianBulanIni, biayaBulanIni float64

	dc.DB.Table("sales").
		Select("COALESCE(SUM(total), 0)").
		Where("status IN ? AND date >= ? AND date < ?", billableStatuses, startOfMonth, nextMonthStart).
		Scan(&pendapatanBulanIni)

	dc.DB.Table("purchases").
		Select("COALESCE(SUM(total), 0)").
		Where("status IN ? AND date >= ? AND date < ?", billableStatuses, startOfMonth, nextMonthStart).
		Scan(&pembelianBulanIni)

	dc.DB.Table("expenses").
		Select("COALESCE(SUM(amount), 0)").
		Where("date >= ? AND date < ?", startOfMonth, nextMonthStart).
		Scan(&biayaBulanIni)

	pengeluaranBulanIni := pembelianBulanIni + biayaBulanIni
	labaBersih := pendapatanBulanIni - pengeluaranBulanIni

	// 4. SALDO KAS & BANK (1 Query GROUP BY, hilangkan N+1 loop)
	// bankAccounts := []BankAccountRow{}
	// dc.DB.Table("accounts").
	// 	Select("code, name").
	// 	Where("(code LIKE '10%' OR code LIKE '11%') AND is_header = ?", false).
	// 	Order("code ASC").
	// 	Scan(&bankAccounts)

	bankAccounts := []BankAccountRow{}
	dc.DB.Table("accounts").
		Select("code, name").
		Where("(code LIKE '111%' OR code LIKE '112%') AND is_header = ?", false).
		Order("code ASC").
		Scan(&bankAccounts)

	bankCodes := make([]string, 0, len(bankAccounts))
	for _, b := range bankAccounts {
		bankCodes = append(bankCodes, b.Code)
	}

	var totalKasBank float64
	rekeningDetails := []BankDetail{}

	if len(bankCodes) > 0 {
		type bankBalRow struct {
			AccountCode string
			Balance     float64
		}
		var balRows []bankBalRow
		dc.DB.Table("journal_entries").
			Select("account_code, COALESCE(SUM(debit) - SUM(credit), 0) AS balance").
			Where("account_code IN ?", bankCodes).
			Group("account_code").
			Scan(&balRows)

		balMap := make(map[string]float64, len(balRows))
		for _, r := range balRows {
			balMap[r.AccountCode] = r.Balance
		}

		for _, b := range bankAccounts {
			bal := balMap[b.Code]
			totalKasBank += bal
			if bal != 0 {
				rekeningDetails = append(rekeningDetails, BankDetail{
					Name:    b.Name,
					Code:    b.Code,
					Balance: bal,
				})
			}
		}
	}

	// 5. GRAFIK ARUS KAS 6 BULAN (1 Query JOIN + GROUP BY, menggantikan 12 query)
	sixMonthsStart := startOfMonthTime.AddDate(0, -5, 0).Format("2006-01-02")
	type monthlyCashRow struct {
		YM       string
		TotalIn  float64
		TotalOut float64
	}
	monthlyMap := make(map[string]monthlyCashRow)

	if len(bankCodes) > 0 {
		var mRows []monthlyCashRow
		dc.DB.Table("journal_entries").
			Select(`
				DATE_FORMAT(journals.date, '%Y-%m') AS ym,
				COALESCE(SUM(journal_entries.debit), 0) AS total_in,
				COALESCE(SUM(journal_entries.credit), 0) AS total_out
			`).
			Joins("JOIN journals ON journal_entries.journal_id = journals.id").
			Where("journal_entries.account_code IN ? AND journals.date >= ? AND journals.date < ?", bankCodes, sixMonthsStart, nextMonthStart).
			Group("ym").
			Scan(&mRows)

		for _, r := range mRows {
			monthlyMap[r.YM] = r
		}
	}

	chartLabels := make([]string, 0, 6)
	chartInflows := make([]float64, 0, 6)
	chartOutflows := make([]float64, 0, 6)

	for i := 5; i >= 0; i-- {
		d := startOfMonthTime.AddDate(0, -i, 0)
		ymKey := d.Format("2006-01")
		row := monthlyMap[ymKey]
		chartLabels = append(chartLabels, d.Format("Jan 2006"))
		chartInflows = append(chartInflows, row.TotalIn)
		chartOutflows = append(chartOutflows, row.TotalOut)
	}

	// 6. TOP 5 PRODUK TERLARIS BULAN INI (1 Query JOIN + Range scan)
	topProducts := []TopProductRow{}
	dc.DB.Table("sale_items").
		Select("sale_items.product_sku, COALESCE(MAX(products.name), sale_items.product_sku) AS product_name, COALESCE(SUM(sale_items.quantity), 0) AS total_qty").
		Joins("JOIN sales ON sale_items.sale_id = sales.id").
		Joins("LEFT JOIN products ON sale_items.product_sku = products.sku").
		Where("sales.date >= ? AND sales.date < ?", startOfMonth, nextMonthStart).
		Group("sale_items.product_sku").
		Order("total_qty DESC").
		Limit(5).
		Scan(&topProducts)

	// 7. AKTIVITAS JURNAL TERAKHIR
	recentActivities := []RecentActivityRow{}
	dc.DB.Table("journals").
		Select("id, COALESCE(NULLIF(reference_no, ''), CONCAT('#', id)) AS reference_no, description, COALESCE(DATE_FORMAT(date, '%Y-%m-%d'), '') AS date").
		Order("id DESC").
		Limit(5).
		Scan(&recentActivities)

	// 8. KPI BISNIS
	var profitMargin float64
	if pendapatanBulanIni > 0 {
		profitMargin = math.Round((labaBersih/pendapatanBulanIni)*1000) / 10
	}
	targetPenjualan := 250000000.0
	var persentaseTarget float64
	if pendapatanBulanIni > 0 {
		persentaseTarget = math.Min(100, math.Round((pendapatanBulanIni/targetPenjualan)*1000)/10)
	}

	// 9. PERINGATAN STOK MENIPIS (<= 10) menggunakan product_stocks
	lowStocks := []LowStockRow{}
	dc.DB.Table("products").
		Select("products.id, products.name, products.sku, COALESCE(SUM(product_stocks.quantity), 0) AS total_stock").
		Joins("LEFT JOIN product_stocks ON products.sku = product_stocks.product_sku").
		Group("products.id, products.name, products.sku").
		Having("COALESCE(SUM(product_stocks.quantity), 0) <= 10").
		Order("total_stock ASC").
		Limit(4).
		Scan(&lowStocks)

	// 10. TOP 5 KLIEN BULAN INI (1 Query JOIN + Range scan)
	topCustomers := []TopCustomerRow{}
	dc.DB.Table("sales").
		Select("sales.contact_id, COALESCE(MAX(contacts.name), 'Pelanggan Umum') AS contact_name, COALESCE(SUM(sales.total), 0) AS total_spent").
		Joins("LEFT JOIN contacts ON sales.contact_id = contacts.id").
		Where("sales.date >= ? AND sales.date < ? AND sales.status IN ?", startOfMonth, nextMonthStart, billableStatuses).
		Group("sales.contact_id").
		Order("total_spent DESC").
		Limit(5).
		Scan(&topCustomers)

	// 11. STATISTIK MASTER (Digabung dalam 1 query tunggal)
	var stats masterStatsRow
	dc.DB.Raw(`
		SELECT
			(SELECT COUNT(*) FROM products WHERE deleted_at IS NULL) AS total_produk,
			(SELECT COUNT(*) FROM categories) AS total_kategori,
			(SELECT COUNT(*) FROM contacts WHERE type = 'Customer') AS total_pelanggan,
			(SELECT COUNT(*) FROM contacts WHERE type = 'Supplier') AS total_pemasok,
			(SELECT COUNT(*) FROM sales) AS total_so,
			(SELECT COUNT(*) FROM purchases) AS total_po,
			(SELECT COUNT(*) FROM expenses) AS total_expense
	`).Scan(&stats)

	payload := gin.H{
		"pendapatanBulanIni":  pendapatanBulanIni,
		"pengeluaranBulanIni": pengeluaranBulanIni,
		"pembelianBulanIni":   pembelianBulanIni,
		"biayaBulanIni":       biayaBulanIni,
		"labaBersih":          labaBersih,
		"totalKasBank":        totalKasBank,
		"rekeningDetails":     rekeningDetails,
		"bankAccounts":        bankAccounts,
		"piutangList":         piutangList,
		"totalPiutang":        totalPiutang,
		"hutangList":          hutangList,
		"totalHutang":         totalHutang,
		"chartLabels":         chartLabels,
		"chartInflows":        chartInflows,
		"chartOutflows":       chartOutflows,
		"poOverdue":           poOverdue,
		"poToday":             poToday,
		"poUpcoming":          poUpcoming,
		"soOverdue":           soOverdue,
		"soToday":             soToday,
		"soUpcoming":          soUpcoming,
		"totalOverdue":        totalOverdue,
		"totalToday":          totalToday,
		"totalUpcoming":       totalUpcoming,
		"totalAlerts":         totalAlerts,
		"totalProduk":         stats.TotalProduk,
		"totalKategori":       stats.TotalKategori,
		"totalPelanggan":      stats.TotalPelanggan,
		"totalPemasok":        stats.TotalPemasok,
		"totalSO":             stats.TotalSO,
		"totalPO":             stats.TotalPO,
		"totalExpense":        stats.TotalExpense,
		"topProducts":         topProducts,
		"recentActivities":    recentActivities,
		"profitMargin":        profitMargin,
		"targetPenjualan":     targetPenjualan,
		"persentaseTarget":    persentaseTarget,
		"lowStocks":           lowStocks,
		"topCustomers":        topCustomers,
	}

	dc.cacheMu.Lock()
	dc.dashCache = payload
	dc.dashExpiresAt = time.Now().Add(60 * time.Second)
	dc.cacheMu.Unlock()

	c.JSON(http.StatusOK, payload)
}

// GET /api/global-notifications (LEFT JOIN + Cache 30 detik)
func (dc *DashboardController) GlobalNotifications(c *gin.Context) {
	refresh := parseBoolQuery(c.Query("refresh"))

	if !refresh {
		dc.cacheMu.RLock()
		if dc.notifCache != nil && time.Now().Before(dc.notifExpiresAt) {
			cached := dc.notifCache
			dc.cacheMu.RUnlock()
			c.JSON(http.StatusOK, gin.H{"status": "success", "data": cached})
			return
		}
		dc.cacheMu.RUnlock()
	}

	sevenDays := time.Now().AddDate(0, 0, 7).Format("2006-01-02")
	openStatuses := []string{"Pesanan", "Pengiriman", "Dibayar Sebagian"}

	var poRaw, soRaw []openDocRow
	dc.DB.Table("purchases").
		Select(`
			purchases.id,
			COALESCE(purchases.reference_no, '') AS reference_no,
			COALESCE(DATE_FORMAT(purchases.due_date, '%Y-%m-%d'), '') AS due_date,
			COALESCE(purchases.total, 0) AS total,
			COALESCE(purchases.paid_amount, 0) AS paid_amount,
			COALESCE(contacts.name, '-') AS contact_name
		`).
		Joins("LEFT JOIN contacts ON purchases.contact_id = contacts.id").
		Where("purchases.status IN ? AND purchases.due_date IS NOT NULL AND DATE(purchases.due_date) <= ?", openStatuses, sevenDays).
		Order("purchases.due_date ASC").
		Scan(&poRaw)

	dc.DB.Table("sales").
		Select(`
			sales.id,
			COALESCE(sales.reference_no, '') AS reference_no,
			COALESCE(DATE_FORMAT(sales.due_date, '%Y-%m-%d'), '') AS due_date,
			COALESCE(sales.total, 0) AS total,
			COALESCE(sales.paid_amount, 0) AS paid_amount,
			COALESCE(contacts.name, '-') AS contact_name
		`).
		Joins("LEFT JOIN contacts ON sales.contact_id = contacts.id").
		Where("sales.status IN ? AND sales.due_date IS NOT NULL AND DATE(sales.due_date) <= ?", openStatuses, sevenDays).
		Order("sales.due_date ASC").
		Scan(&soRaw)

	poAlerts := make([]AlertRow, 0, len(poRaw))
	for _, r := range poRaw {
		poAlerts = append(poAlerts, mapOpenDocToAlert(r))
	}

	soAlerts := make([]AlertRow, 0, len(soRaw))
	for _, r := range soRaw {
		soAlerts = append(soAlerts, mapOpenDocToAlert(r))
	}

	bankAccounts := []BankAccountRow{}
	dc.DB.Table("accounts").
		Select("code, name").
		Where("(code LIKE '10%' OR code LIKE '11%') AND is_header = ?", false).
		Order("code ASC").
		Scan(&bankAccounts)

	data := gin.H{
		"poAlerts":     poAlerts,
		"soAlerts":     soAlerts,
		"bankAccounts": bankAccounts,
	}

	dc.cacheMu.Lock()
	dc.notifCache = data
	dc.notifExpiresAt = time.Now().Add(30 * time.Second)
	dc.cacheMu.Unlock()

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   data,
	})
}

// GET /api/calendar/feed.ics (Download File Kalender Tagihan .ics)
func (dc *DashboardController) CalendarFeed(c *gin.Context) {
	openStatuses := []string{"Pesanan", "Pengiriman", "Dibayar Sebagian"}

	var purchases, sales []openDocRow
	dc.DB.Table("purchases").
		Select(`
			purchases.id,
			COALESCE(purchases.reference_no, '') AS reference_no,
			COALESCE(DATE_FORMAT(purchases.due_date, '%Y%m%d'), '') AS due_date,
			COALESCE(purchases.total, 0) AS total,
			COALESCE(purchases.paid_amount, 0) AS paid_amount,
			COALESCE(contacts.name, 'Supplier') AS contact_name
		`).
		Joins("LEFT JOIN contacts ON purchases.contact_id = contacts.id").
		Where("purchases.status IN ? AND purchases.due_date IS NOT NULL", openStatuses).
		Scan(&purchases)

	dc.DB.Table("sales").
		Select(`
			sales.id,
			COALESCE(sales.reference_no, '') AS reference_no,
			COALESCE(DATE_FORMAT(sales.due_date, '%Y%m%d'), '') AS due_date,
			COALESCE(sales.total, 0) AS total,
			COALESCE(sales.paid_amount, 0) AS paid_amount,
			COALESCE(contacts.name, 'Customer') AS contact_name
		`).
		Joins("LEFT JOIN contacts ON sales.contact_id = contacts.id").
		Where("sales.status IN ? AND sales.due_date IS NOT NULL", openStatuses).
		Scan(&sales)

	dtStamp := time.Now().UTC().Format("20060102T150405Z")

	lines := []string{
		"BEGIN:VCALENDAR",
		"VERSION:2.0",
		"PRODID:-//PT Mekatata Perkasa Makmur//ERP Finance//ID",
		"CALSCALE:GREGORIAN",
		"X-WR-CALNAME:Jadwal Tagihan PT Mekatata Perkasa Makmur",
	}

	for _, po := range purchases {
		if po.DueDate == "" {
			continue
		}
		ref := strings.TrimSpace(po.ReferenceNo)
		if ref == "" {
			ref = fmt.Sprintf("PO #%d", po.ID)
		}
		rem := po.Total - po.PaidAmount
		if rem < 0 {
			rem = 0
		}
		totalStr := formatRupiahID(rem)

		lines = append(lines,
			"BEGIN:VEVENT",
			fmt.Sprintf("UID:po-%d@mpm-erp.local", po.ID),
			fmt.Sprintf("DTSTAMP:%s", dtStamp),
			fmt.Sprintf("DTSTART;VALUE=DATE:%s", po.DueDate),
			fmt.Sprintf("SUMMARY:[HUTANG] %s - %s (Rp %s)", ref, po.ContactName, totalStr),
			fmt.Sprintf("DESCRIPTION:Jatuh tempo pembayaran tagihan pembelian %s kepada %s sebesar Rp %s.", ref, po.ContactName, totalStr),
			"END:VEVENT",
		)
	}

	for _, so := range sales {
		if so.DueDate == "" {
			continue
		}
		ref := strings.TrimSpace(so.ReferenceNo)
		if ref == "" {
			ref = fmt.Sprintf("SO #%d", so.ID)
		}
		rem := so.Total - so.PaidAmount
		if rem < 0 {
			rem = 0
		}
		totalStr := formatRupiahID(rem)

		lines = append(lines,
			"BEGIN:VEVENT",
			fmt.Sprintf("UID:so-%d@mpm-erp.local", so.ID),
			fmt.Sprintf("DTSTAMP:%s", dtStamp),
			fmt.Sprintf("DTSTART;VALUE=DATE:%s", so.DueDate),
			fmt.Sprintf("SUMMARY:[PIUTANG] %s - %s (Rp %s)", ref, so.ContactName, totalStr),
			fmt.Sprintf("DESCRIPTION:Jatuh tempo penagihan piutang penjualan %s dari %s sebesar Rp %s.", ref, so.ContactName, totalStr),
			"END:VEVENT",
		)
	}

	lines = append(lines, "END:VCALENDAR")

	c.Header("Content-Disposition", `attachment; filename="jadwal_tagihan_mpm.ics"`)
	c.Header("Cache-Control", "no-cache, must-revalidate")
	c.Data(http.StatusOK, "text/calendar; charset=utf-8", []byte(strings.Join(lines, "\r\n")))
}