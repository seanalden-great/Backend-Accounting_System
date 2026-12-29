// // controllers/report_controller.go
// package controllers

// import (
// 	"net/http"
// 	"strings"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"

// 	"accounting-be/models"
// )

// type ReportController struct {
// 	DB *gorm.DB
// }

// type AccountBalance struct {
// 	Code    string  `json:"code"`
// 	Name    string  `json:"name"`
// 	Type    string  `json:"type"`
// 	Balance float64 `json:"balance"`
// }

// // GET /api/reports
// func (rc *ReportController) GetFinancialReport(c *gin.Context) {
// 	var accounts []models.Account
// 	if err := rc.DB.Find(&accounts).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data akun"})
// 		return
// 	}

// 	// Agregasi total debit dan kredit per akun dari tabel journal_entries
// 	type JournalSummary struct {
// 		AccountCode string
// 		TotalDebit  float64
// 		TotalCredit float64
// 	}
// 	var summaries []JournalSummary
// 	rc.DB.Table("journal_entries").
// 		Select("account_code, COALESCE(SUM(debit), 0) as total_debit, COALESCE(SUM(credit), 0) as total_credit").
// 		Group("account_code").
// 		Scan(&summaries)

// 	summaryMap := make(map[string]JournalSummary)
// 	for _, s := range summaries {
// 		summaryMap[s.AccountCode] = s
// 	}

// 	var reportData []AccountBalance
// 	var netProfit float64

// 	for _, acc := range accounts {
// 		sum := summaryMap[acc.Code]
// 		var balance float64
// 		accType := ""

// 		// Logika Saldo Normal berdasarkan Digit Pertama Kode Akun
// 		if strings.HasPrefix(acc.Code, "1") {
// 			accType = "Harta"
// 			balance = sum.TotalDebit - sum.TotalCredit
// 		} else if strings.HasPrefix(acc.Code, "2") {
// 			accType = "Kewajiban"
// 			balance = sum.TotalCredit - sum.TotalDebit
// 		} else if strings.HasPrefix(acc.Code, "3") {
// 			accType = "Modal"
// 			balance = sum.TotalCredit - sum.TotalDebit
// 		} else if strings.HasPrefix(acc.Code, "4") {
// 			accType = "Pendapatan"
// 			balance = sum.TotalCredit - sum.TotalDebit
// 			netProfit += balance
// 		} else if strings.HasPrefix(acc.Code, "5") {
// 			accType = "HPP"
// 			balance = sum.TotalDebit - sum.TotalCredit
// 			netProfit -= balance
// 		} else if strings.HasPrefix(acc.Code, "6") {
// 			accType = "Beban"
// 			balance = sum.TotalDebit - sum.TotalCredit
// 			netProfit -= balance
// 		}

// 		if balance != 0 || accType != "" {
// 			reportData = append(reportData, AccountBalance{
// 				Code:    acc.Code,
// 				Name:    acc.Name,
// 				Type:    accType,
// 				Balance: balance,
// 			})
// 		}
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":     "success",
// 		"data":       reportData,
// 		"net_profit": netProfit,
// 	})
// }

// // controllers/report_controller.go
// package controllers

// import (
// 	"math"
// 	"net/http"
// 	"strings"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"

// 	"accounting-be/models"
// )

// type ReportController struct {
// 	DB *gorm.DB
// }

// type AccountBalance struct {
// 	Code    string  `json:"code"`
// 	Name    string  `json:"name"`
// 	Type    string  `json:"type"`
// 	Balance float64 `json:"balance"`
// }

// type CashFlowSummary struct {
// 	OperatingIn  float64 `json:"operating_in"`
// 	OperatingOut float64 `json:"operating_out"`
// 	InvestingIn  float64 `json:"investing_in"`
// 	InvestingOut float64 `json:"investing_out"`
// 	FinancingIn  float64 `json:"financing_in"`
// 	FinancingOut float64 `json:"financing_out"`
// }

// type ReportDetailItem struct {
// 	ID          uint    `json:"id"`
// 	JournalID   uint    `json:"journal_id"`
// 	Date        string  `json:"date"`
// 	Description string  `json:"description"`
// 	ReferenceNo string  `json:"reference_no"`
// 	AccountCode string  `json:"account_code"`
// 	AccountName string  `json:"account_name"`
// 	Debit       float64 `json:"debit"`
// 	Credit      float64 `json:"credit"`
// }

// func roundReportAmount(v float64) float64 {
// 	return math.Round(v*100) / 100
// }

// // GET /api/reports
// func (rc *ReportController) GetFinancialReport(c *gin.Context) {
// 	var accounts []models.Account
// 	if err := rc.DB.Order("code ASC").Find(&accounts).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data akun: " + err.Error()})
// 		return
// 	}

// 	// 1. Agregasi mutasi debit dan kredit per akun dari tabel journal_entries
// 	type JournalSummary struct {
// 		AccountCode string
// 		TotalDebit  float64
// 		TotalCredit float64
// 	}
// 	var summaries []JournalSummary
// 	if err := rc.DB.Table("journal_entries").
// 		Select("account_code, COALESCE(SUM(debit), 0) AS total_debit, COALESCE(SUM(credit), 0) AS total_credit").
// 		Group("account_code").
// 		Scan(&summaries).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengagregasi mutasi jurnal: " + err.Error()})
// 		return
// 	}

// 	summaryMap := make(map[string]JournalSummary, len(summaries))
// 	for _, s := range summaries {
// 		summaryMap[s.AccountCode] = s
// 	}

// 	reportData := make([]AccountBalance, 0)
// 	var netProfit float64

// 	// 2. Kalkulasi saldo sesuai pemetaan CoA Excel baru (persis seperti ReportController.php)
// 	for _, acc := range accounts {
// 		if acc.IsHeader {
// 			continue
// 		}

// 		sum, exists := summaryMap[acc.Code]
// 		if !exists {
// 			continue
// 		}

// 		totalDebit := sum.TotalDebit
// 		totalCredit := sum.TotalCredit
// 		var balance float64
// 		accType := ""

// 		if strings.HasPrefix(acc.Code, "1") || strings.HasPrefix(acc.Code, "2") {
// 			// 1 = Aktiva Lancar, 2 = Aktiva Tetap & Akumulasi Penyusutan
// 			accType = "Harta"
// 			if strings.HasPrefix(acc.Code, "21") {
// 				balance = totalCredit - totalDebit
// 			} else {
// 				balance = totalDebit - totalCredit
// 			}
// 		} else if strings.HasPrefix(acc.Code, "3") {
// 			accType = "Kewajiban"
// 			balance = totalCredit - totalDebit
// 		} else if strings.HasPrefix(acc.Code, "4") {
// 			accType = "Modal"
// 			balance = totalCredit - totalDebit
// 		} else if strings.HasPrefix(acc.Code, "5") {
// 			accType = "Pendapatan"
// 			balance = totalCredit - totalDebit
// 			netProfit += balance
// 		} else if strings.HasPrefix(acc.Code, "6") {
// 			accType = "HPP"
// 			balance = totalDebit - totalCredit
// 			netProfit -= balance
// 		} else if strings.HasPrefix(acc.Code, "7") {
// 			accType = "Beban"
// 			balance = totalDebit - totalCredit
// 			netProfit -= balance
// 		}

// 		balance = roundReportAmount(balance)
// 		if balance != 0 && accType != "" {
// 			reportData = append(reportData, AccountBalance{
// 				Code:    acc.Code,
// 				Name:    acc.Name,
// 				Type:    accType,
// 				Balance: balance,
// 			})
// 		}
// 	}

// 	// ==============================================================
// 	// 3. ALGORITMA LAPORAN ARUS KAS (CASH FLOW - DIRECT METHOD)
// 	// ==============================================================
// 	cashFlowData := CashFlowSummary{}

// 	var bankCodes []string
// 	rc.DB.Model(&models.Account{}).
// 		Where("code LIKE ? OR code LIKE ?", "10%", "11%").
// 		Pluck("code", &bankCodes)

// 	bankCodeSet := make(map[string]bool, len(bankCodes))
// 	for _, code := range bankCodes {
// 		bankCodeSet[code] = true
// 	}

// 	if len(bankCodes) > 0 {
// 		var bankEntries []models.JournalEntry
// 		rc.DB.
// 			Preload("Journal").
// 			Preload("Journal.Entries", func(db *gorm.DB) *gorm.DB {
// 				return db.Order("id ASC")
// 			}).
// 			Where("account_code IN ?", bankCodes).
// 			Find(&bankEntries)

// 		for _, bankEntry := range bankEntries {
// 			if bankEntry.Journal == nil {
// 				continue
// 			}

// 			// Intip akun lawan pertama (yang bukan Kas/Bank) untuk menentukan kategori aktivitas
// 			var lawanEntry *models.JournalEntry
// 			for i := range bankEntry.Journal.Entries {
// 				e := &bankEntry.Journal.Entries[i]
// 				if !bankCodeSet[e.AccountCode] {
// 					lawanEntry = e
// 					break
// 				}
// 			}

// 			if lawanEntry != nil {
// 				lawanCode := lawanEntry.AccountCode
// 				isCashIn := bankEntry.Debit > 0
// 				amount := bankEntry.Credit
// 				if isCashIn {
// 					amount = bankEntry.Debit
// 				}

// 				if strings.HasPrefix(lawanCode, "20") {
// 					// Aset Tetap (20x) -> Aktivitas Investasi
// 					if isCashIn {
// 						cashFlowData.InvestingIn += amount
// 					} else {
// 						cashFlowData.InvestingOut += amount
// 					}
// 				} else if strings.HasPrefix(lawanCode, "4") || (strings.HasPrefix(lawanCode, "3") && !strings.HasPrefix(lawanCode, "31")) {
// 					// Modal (4x) atau Hutang non-usaha (3x selain 31x) -> Aktivitas Pendanaan
// 					if isCashIn {
// 						cashFlowData.FinancingIn += amount
// 					} else {
// 						cashFlowData.FinancingOut += amount
// 					}
// 				} else {
// 					// Sisanya (Piutang 12x, Hutang Usaha 31x, Pendapatan 5x, HPP 6x, Beban 7x) -> Aktivitas Operasi
// 					if isCashIn {
// 						cashFlowData.OperatingIn += amount
// 					} else {
// 						cashFlowData.OperatingOut += amount
// 					}
// 				}
// 			}
// 		}
// 	}

// 	cashFlowData.OperatingIn = roundReportAmount(cashFlowData.OperatingIn)
// 	cashFlowData.OperatingOut = roundReportAmount(cashFlowData.OperatingOut)
// 	cashFlowData.InvestingIn = roundReportAmount(cashFlowData.InvestingIn)
// 	cashFlowData.InvestingOut = roundReportAmount(cashFlowData.InvestingOut)
// 	cashFlowData.FinancingIn = roundReportAmount(cashFlowData.FinancingIn)
// 	cashFlowData.FinancingOut = roundReportAmount(cashFlowData.FinancingOut)

// 	// ==============================================================
// 	// 4. RINCIAN TRANSAKSI JURNAL UNTUK LABA RUGI (PENDAPATAN 5% & HPP 6%)
// 	// ==============================================================
// 	detailPendapatan := make([]ReportDetailItem, 0)
// 	rc.DB.Table("journal_entries").
// 		Select("journal_entries.id, journal_entries.journal_id, DATE_FORMAT(journals.date, '%Y-%m-%d') AS date, journals.description, COALESCE(journals.reference_no, '') AS reference_no, journal_entries.account_code, COALESCE(accounts.name, '') AS account_name, journal_entries.debit, journal_entries.credit").
// 		Joins("JOIN journals ON journals.id = journal_entries.journal_id").
// 		Joins("LEFT JOIN accounts ON accounts.code = journal_entries.account_code").
// 		Where("journal_entries.account_code LIKE ?", "5%").
// 		Order("journals.date DESC, journal_entries.id DESC").
// 		Scan(&detailPendapatan)

// 	detailHPP := make([]ReportDetailItem, 0)
// 	rc.DB.Table("journal_entries").
// 		Select("journal_entries.id, journal_entries.journal_id, DATE_FORMAT(journals.date, '%Y-%m-%d') AS date, journals.description, COALESCE(journals.reference_no, '') AS reference_no, journal_entries.account_code, COALESCE(accounts.name, '') AS account_name, journal_entries.debit, journal_entries.credit").
// 		Joins("JOIN journals ON journals.id = journal_entries.journal_id").
// 		Joins("LEFT JOIN accounts ON accounts.code = journal_entries.account_code").
// 		Where("journal_entries.account_code LIKE ?", "6%").
// 		Order("journals.date DESC, journal_entries.id DESC").
// 		Scan(&detailHPP)

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":            "success",
// 		"data":              reportData,
// 		"net_profit":        roundReportAmount(netProfit),
// 		"cash_flow":         cashFlowData,
// 		"detail_pendapatan": detailPendapatan,
// 		"detail_hpp":        detailHPP,
// 	})
// }

// // controllers/report_controller.go
// package controllers

// import (
// 	"crypto/md5"
// 	"encoding/hex"
// 	"fmt"
// 	"html"
// 	"math"
// 	"net/http"
// 	"strconv"
// 	"strings"
// 	"sync"
// 	"time"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"
// )

// type ReportController struct {
// 	DB *gorm.DB

// 	schemaOnce    sync.Once
// 	hasExcludeCol bool

// 	cacheMu  sync.RWMutex
// 	cacheVer int64
// 	cacheMap map[string]*reportCacheEntry
// }

// type reportCacheEntry struct {
// 	data      gin.H
// 	expiresAt time.Time
// }

// type AccountBalance struct {
// 	Code    string  `json:"code"`
// 	Name    string  `json:"name"`
// 	Type    string  `json:"type"`
// 	Balance float64 `json:"balance"`
// }

// type CashFlowSummary struct {
// 	OperatingIn  float64 `json:"operating_in"`
// 	OperatingOut float64 `json:"operating_out"`
// 	InvestingIn  float64 `json:"investing_in"`
// 	InvestingOut float64 `json:"investing_out"`
// 	FinancingIn  float64 `json:"financing_in"`
// 	FinancingOut float64 `json:"financing_out"`
// }

// type ExcludedAccountItem struct {
// 	Code string `json:"code"`
// 	Name string `json:"name"`
// }

// type ReportPeriodFilter struct {
// 	Period      string  `json:"period"`
// 	Date        string  `json:"date"`
// 	Month       string  `json:"month"`
// 	Year        string  `json:"year"`
// 	StartDate   string  `json:"start_date"`
// 	EndDate     string  `json:"end_date"`
// 	QueryStart  *string `json:"queryStart"`
// 	QueryEnd    *string `json:"queryEnd"`
// 	PeriodLabel string  `json:"periodLabel"`
// }

// func (rc *ReportController) ClearCache() {
// 	rc.cacheMu.Lock()
// 	rc.cacheVer++
// 	rc.cacheMap = make(map[string]*reportCacheEntry)
// 	rc.cacheMu.Unlock()
// }

// func (rc *ReportController) supportsExcludeReportColumn() bool {
// 	rc.schemaOnce.Do(func() {
// 		rc.hasExcludeCol = rc.DB.Migrator().HasColumn("accounts", "exclude_from_report")
// 	})
// 	return rc.hasExcludeCol
// }

// func (rc *ReportController) canManageExcluded(c *gin.Context) bool {
// 	role := ""
// 	if r, exists := c.Get("role"); exists {
// 		role = fmt.Sprint(r)
// 	}
// 	if role == "" {
// 		return true
// 	}
// 	rolePerms := getCachedRolePermissions(rc.DB, false)
// 	if len(rolePerms) == 0 {
// 		return true
// 	}
// 	modPerms, ok := rolePerms[role]
// 	if !ok {
// 		return false
// 	}
// 	actions, ok := modPerms["Akun CoA"]
// 	if !ok {
// 		return false
// 	}
// 	for _, a := range actions {
// 		if a == "U" {
// 			return true
// 		}
// 	}
// 	return false
// }

// func (rc *ReportController) getExcludedAccountsInfo() ([]string, []ExcludedAccountItem) {
// 	if !rc.supportsExcludeReportColumn() {
// 		return []string{}, []ExcludedAccountItem{}
// 	}

// 	items := make([]ExcludedAccountItem, 0)
// 	rc.DB.Table("accounts").
// 		Select("code, name").
// 		Where("is_header = ? AND exclude_from_report = ?", false, true).
// 		Order("code ASC").
// 		Scan(&items)

// 	codes := make([]string, 0, len(items))
// 	for _, it := range items {
// 		codes = append(codes, it.Code)
// 	}
// 	return codes, items
// }

// func formatMonthYearID(t time.Time) string {
// 	months := map[time.Month]string{
// 		time.January: "Januari", time.February: "Februari", time.March: "Maret",
// 		time.April: "April", time.May: "Mei", time.June: "Juni",
// 		time.July: "Juli", time.August: "Agustus", time.September: "September",
// 		time.October: "Oktober", time.November: "November", time.December: "Desember",
// 	}
// 	return fmt.Sprintf("%s %d", months[t.Month()], t.Year())
// }

// func formatShortDateID(t time.Time) string {
// 	shortMonths := map[time.Month]string{
// 		time.January: "Jan", time.February: "Feb", time.March: "Mar",
// 		time.April: "Apr", time.May: "Mei", time.June: "Jun",
// 		time.July: "Jul", time.August: "Agu", time.September: "Sep",
// 		time.October: "Okt", time.November: "Nov", time.December: "Des",
// 	}
// 	return fmt.Sprintf("%02d %s %d", t.Day(), shortMonths[t.Month()], t.Year())
// }

// func formatDateTimeID(t time.Time) string {
// 	return fmt.Sprintf("%s %02d:%02d", formatDateID(t), t.Hour(), t.Minute())
// }

// func formatReportMoney(val float64) string {
// 	if val < 0 {
// 		return "(Rp " + formatRupiahID(math.Abs(val)) + ")"
// 	}
// 	return "Rp " + formatRupiahID(val)
// }

// func nextDayStr(dateStr string) string {
// 	if dateStr == "" {
// 		return ""
// 	}
// 	if d, err := time.Parse("2006-01-02", dateStr); err == nil {
// 		return d.AddDate(0, 0, 1).Format("2006-01-02")
// 	}
// 	return ""
// }

// // Helper untuk menerjemahkan filter (Semua / Harian / Bulanan / Tahunan / Rentang)
// func (rc *ReportController) resolvePeriod(c *gin.Context) ReportPeriodFilter {
// 	now := time.Now()
// 	todayStr := now.Format("2006-01-02")
// 	startOfMonthStr := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02")

// 	period := strings.TrimSpace(c.DefaultQuery("period", "all"))
// 	dateStr := strings.TrimSpace(c.DefaultQuery("date", todayStr))
// 	monthStr := strings.TrimSpace(c.DefaultQuery("month", now.Format("2006-01")))
// 	yearStr := strings.TrimSpace(c.DefaultQuery("year", now.Format("2006")))
// 	customStart := strings.TrimSpace(c.DefaultQuery("start_date", startOfMonthStr))
// 	customEnd := strings.TrimSpace(c.DefaultQuery("end_date", todayStr))

// 	var qStart, qEnd *string
// 	periodLabel := "Semua Periode"

// 	switch period {
// 	case "daily":
// 		if d, err := time.Parse("2006-01-02", dateStr); err == nil {
// 			s := d.Format("2006-01-02")
// 			qStart = &s
// 			qEnd = &s
// 			periodLabel = "Harian: " + formatDateID(d)
// 		}
// 	case "monthly":
// 		if m, err := time.Parse("2006-01", monthStr); err == nil {
// 			s := time.Date(m.Year(), m.Month(), 1, 0, 0, 0, 0, time.Local).Format("2006-01-02")
// 			e := time.Date(m.Year(), m.Month()+1, 0, 0, 0, 0, 0, time.Local).Format("2006-01-02")
// 			qStart = &s
// 			qEnd = &e
// 			periodLabel = "Bulanan: " + formatMonthYearID(m)
// 		}
// 	case "yearly":
// 		if y, err := strconv.Atoi(yearStr); err == nil && y > 0 {
// 			s := fmt.Sprintf("%04d-01-01", y)
// 			e := fmt.Sprintf("%04d-12-31", y)
// 			qStart = &s
// 			qEnd = &e
// 			periodLabel = fmt.Sprintf("Tahunan: Tahun %d", y)
// 		}
// 	case "custom":
// 		sDt, errS := time.Parse("2006-01-02", customStart)
// 		eDt, errE := time.Parse("2006-01-02", customEnd)
// 		if errS == nil && errE == nil {
// 			if sDt.After(eDt) {
// 				sDt, eDt = eDt, sDt
// 			}
// 			s := sDt.Format("2006-01-02")
// 			e := eDt.Format("2006-01-02")
// 			qStart = &s
// 			qEnd = &e
// 			periodLabel = fmt.Sprintf("Periode: %s s/d %s", formatShortDateID(sDt), formatShortDateID(eDt))
// 		}
// 	}

// 	return ReportPeriodFilter{
// 		Period:      period,
// 		Date:        dateStr,
// 		Month:       monthStr,
// 		Year:        yearStr,
// 		StartDate:   customStart,
// 		EndDate:     customEnd,
// 		QueryStart:  qStart,
// 		QueryEnd:    qEnd,
// 		PeriodLabel: periodLabel,
// 	}
// }

// // Hitung saldo akun & laba bersih dalam 1 query SQL (khusus profit-loss & balance-sheet)
// func (rc *ReportController) buildAccountSummary(startDate, endDate *string, reportType string) ([]AccountBalance, float64) {
// 	var endNext string
// 	if endDate != nil && *endDate != "" {
// 		endNext = nextDayStr(*endDate)
// 	}

// 	q := rc.DB.Table("journal_entries").
// 		Select("accounts.code, accounts.name, COALESCE(SUM(journal_entries.debit), 0) AS total_debit, COALESCE(SUM(journal_entries.credit), 0) AS total_credit").
// 		Joins("JOIN journals ON journal_entries.journal_id = journals.id").
// 		Joins("JOIN accounts ON journal_entries.account_code = accounts.code").
// 		Where("accounts.is_header = ?", false)

// 	if rc.supportsExcludeReportColumn() {
// 		q = q.Where("accounts.exclude_from_report = ?", false)
// 	}

// 	if reportType == "profit-loss" {
// 		q = q.Where("(accounts.code LIKE '5%' OR accounts.code LIKE '6%' OR accounts.code LIKE '7%')")
// 	}

// 	// Neraca bersifat kumulatif s/d tanggal akhir; Laba Rugi sesuai rentang periode
// 	if reportType == "balance-sheet" {
// 		if endNext != "" {
// 			q = q.Where("journals.date < ?", endNext)
// 		}
// 	} else if startDate != nil && *startDate != "" && endNext != "" {
// 		q = q.Where("journals.date >= ? AND journals.date < ?", *startDate, endNext)
// 	}

// 	type aggRow struct {
// 		Code        string  `gorm:"column:code"`
// 		Name        string  `gorm:"column:name"`
// 		TotalDebit  float64 `gorm:"column:total_debit"`
// 		TotalCredit float64 `gorm:"column:total_credit"`
// 	}
// 	var rows []aggRow
// 	q.Group("accounts.code, accounts.name").Order("accounts.code ASC").Scan(&rows)

// 	reportData := make([]AccountBalance, 0, len(rows))
// 	netProfit := 0.0

// 	for _, r := range rows {
// 		code := r.Code
// 		balance := 0.0
// 		accType := ""

// 		switch {
// 		case strings.HasPrefix(code, "1") || strings.HasPrefix(code, "2"):
// 			accType = "Harta"
// 			if strings.HasPrefix(code, "21") {
// 				balance = r.TotalCredit - r.TotalDebit
// 			} else {
// 				balance = r.TotalDebit - r.TotalCredit
// 			}
// 		case strings.HasPrefix(code, "3"):
// 			accType = "Kewajiban"
// 			balance = r.TotalCredit - r.TotalDebit
// 		case strings.HasPrefix(code, "4") || strings.HasPrefix(code, "8"):
// 			accType = "Modal"
// 			balance = r.TotalCredit - r.TotalDebit
// 		case strings.HasPrefix(code, "5"):
// 			accType = "Pendapatan"
// 			balance = r.TotalCredit - r.TotalDebit
// 			netProfit += balance
// 		case strings.HasPrefix(code, "6"):
// 			accType = "HPP"
// 			balance = r.TotalDebit - r.TotalCredit
// 			netProfit -= balance
// 		case strings.HasPrefix(code, "7"):
// 			accType = "Beban"
// 			balance = r.TotalDebit - r.TotalCredit
// 			netProfit -= balance
// 		}

// 		if balance != 0 && accType != "" {
// 			reportData = append(reportData, AccountBalance{
// 				Code:    code,
// 				Name:    r.Name,
// 				Type:    accType,
// 				Balance: balance,
// 			})
// 		}
// 	}

// 	return reportData, netProfit
// }

// // Hitung Laporan Arus Kas (Direct Method) tanpa N+1 preload
// func (rc *ReportController) buildCashFlowData(startDate, endDate *string) CashFlowSummary {
// 	cf := CashFlowSummary{}

// 	excludedCodes, _ := rc.getExcludedAccountsInfo()
// 	excludedSet := make(map[string]bool, len(excludedCodes))
// 	for _, c := range excludedCodes {
// 		excludedSet[c] = true
// 	}

// 	bankQuery := rc.DB.Table("accounts").Where("(code LIKE '10%' OR code LIKE '11%')")
// 	if rc.supportsExcludeReportColumn() {
// 		bankQuery = bankQuery.Where("exclude_from_report = ?", false)
// 	}
// 	var bankCodes []string
// 	bankQuery.Pluck("code", &bankCodes)
// 	if len(bankCodes) == 0 {
// 		return cf
// 	}

// 	var endNext string
// 	if endDate != nil && *endDate != "" {
// 		endNext = nextDayStr(*endDate)
// 	}

// 	type bankEntryRow struct {
// 		JournalID uint    `gorm:"column:journal_id"`
// 		Debit     float64 `gorm:"column:debit"`
// 		Credit    float64 `gorm:"column:credit"`
// 	}
// 	beQuery := rc.DB.Table("journal_entries").
// 		Select("journal_entries.journal_id, journal_entries.debit, journal_entries.credit").
// 		Joins("JOIN journals ON journal_entries.journal_id = journals.id").
// 		Where("journal_entries.account_code IN ?", bankCodes)

// 	if startDate != nil && *startDate != "" && endNext != "" {
// 		beQuery = beQuery.Where("journals.date >= ? AND journals.date < ?", *startDate, endNext)
// 	}

// 	var bankEntries []bankEntryRow
// 	beQuery.Scan(&bankEntries)
// 	if len(bankEntries) == 0 {
// 		return cf
// 	}

// 	jIDSet := make(map[uint]bool, len(bankEntries))
// 	journalIDs := make([]uint, 0, len(bankEntries))
// 	for _, be := range bankEntries {
// 		if !jIDSet[be.JournalID] {
// 			jIDSet[be.JournalID] = true
// 			journalIDs = append(journalIDs, be.JournalID)
// 		}
// 	}

// 	// 1 query untuk akun lawan (non-bank) pertama pada tiap journal_id
// 	type lawanRow struct {
// 		JournalID   uint   `gorm:"column:journal_id"`
// 		AccountCode string `gorm:"column:account_code"`
// 	}
// 	var lawanRows []lawanRow
// 	rc.DB.Table("journal_entries").
// 		Select("journal_id, account_code").
// 		Where("journal_id IN ? AND account_code NOT IN ?", journalIDs, bankCodes).
// 		Order("id ASC").
// 		Scan(&lawanRows)

// 	lawanByJournal := make(map[uint]string, len(journalIDs))
// 	for _, lr := range lawanRows {
// 		if _, exists := lawanByJournal[lr.JournalID]; !exists {
// 			lawanByJournal[lr.JournalID] = lr.AccountCode
// 		}
// 	}

// 	for _, be := range bankEntries {
// 		lawanCode, ok := lawanByJournal[be.JournalID]
// 		if !ok || lawanCode == "" || excludedSet[lawanCode] {
// 			continue
// 		}

// 		isCashIn := be.Debit > 0
// 		amount := be.Credit
// 		if isCashIn {
// 			amount = be.Debit
// 		}

// 		if strings.HasPrefix(lawanCode, "20") {
// 			if isCashIn {
// 				cf.InvestingIn += amount
// 			} else {
// 				cf.InvestingOut += amount
// 			}
// 		} else if strings.HasPrefix(lawanCode, "4") ||
// 			strings.HasPrefix(lawanCode, "8") ||
// 			(strings.HasPrefix(lawanCode, "3") && !strings.HasPrefix(lawanCode, "31")) {
// 			if isCashIn {
// 				cf.FinancingIn += amount
// 			} else {
// 				cf.FinancingOut += amount
// 			}
// 		} else {
// 			if isCashIn {
// 				cf.OperatingIn += amount
// 			} else {
// 				cf.OperatingOut += amount
// 			}
// 		}
// 	}

// 	return cf
// }

// func (rc *ReportController) buildFinancialData(startDate, endDate *string, reportType string) ([]AccountBalance, float64, CashFlowSummary) {
// 	if reportType == "cash-flow" {
// 		return []AccountBalance{}, 0.0, rc.buildCashFlowData(startDate, endDate)
// 	}
// 	reportData, netProfit := rc.buildAccountSummary(startDate, endDate, reportType)
// 	return reportData, netProfit, CashFlowSummary{}
// }

// // =========================================================================
// // 1. GET /api/reports?type=profit-loss|balance-sheet|cash-flow&period=...
// // =========================================================================
// func (rc *ReportController) GetFinancialReport(c *gin.Context) {
// 	reportType := strings.TrimSpace(c.DefaultQuery("type", "profit-loss"))
// 	filter := rc.resolvePeriod(c)
// 	refresh := parseBoolQuery(c.Query("refresh"))

// 	qs, qe := "", ""
// 	if filter.QueryStart != nil {
// 		qs = *filter.QueryStart
// 	}
// 	if filter.QueryEnd != nil {
// 		qe = *filter.QueryEnd
// 	}

// 	rawKey := fmt.Sprintf("%s|%s|%s|%s", reportType, filter.Period, qs, qe)
// 	sum := md5.Sum([]byte(rawKey))

// 	rc.cacheMu.RLock()
// 	cacheKey := fmt.Sprintf("api_web_reports_v2_%d_index_%s", rc.cacheVer, hex.EncodeToString(sum[:]))
// 	var cached *reportCacheEntry
// 	if !refresh && rc.cacheMap != nil {
// 		if entry, ok := rc.cacheMap[cacheKey]; ok && time.Now().Before(entry.expiresAt) {
// 			cached = entry
// 		}
// 	}
// 	rc.cacheMu.RUnlock()

// 	var payload gin.H
// 	if cached != nil {
// 		payload = cached.data
// 	} else {
// 		excludedCodes, excludedItems := rc.getExcludedAccountsInfo()
// 		reportData, netProfit, cashFlowData := rc.buildFinancialData(filter.QueryStart, filter.QueryEnd, reportType)

// 		detailPendapatan := []gin.H{}
// 		detailHPP := []gin.H{}

// 		// Detail modal Pendapatan & HPP hanya ditarik saat tab Laba Rugi aktif (1 query gabungan)
// 		if reportType == "profit-loss" {
// 			endNext := nextDayStr(qe)
// 			dq := rc.DB.Table("journal_entries").
// 				Select(`
// 					journal_entries.id,
// 					journal_entries.account_code,
// 					journal_entries.debit,
// 					journal_entries.credit,
// 					COALESCE(DATE_FORMAT(journals.date, '%Y-%m-%d'), '') AS journal_date,
// 					COALESCE(journals.description, '') AS journal_description,
// 					COALESCE(journals.reference_no, '') AS journal_reference_no
// 				`).
// 				Joins("JOIN journals ON journal_entries.journal_id = journals.id").
// 				Where("(journal_entries.account_code LIKE '5%' OR journal_entries.account_code LIKE '6%')")

// 			if qs != "" && endNext != "" {
// 				dq = dq.Where("journals.date >= ? AND journals.date < ?", qs, endNext)
// 			}
// 			if len(excludedCodes) > 0 {
// 				dq = dq.Where("journal_entries.account_code NOT IN ?", excludedCodes)
// 			}

// 			type detRow struct {
// 				ID          uint    `gorm:"column:id"`
// 				AccountCode string  `gorm:"column:account_code"`
// 				Debit       float64 `gorm:"column:debit"`
// 				Credit      float64 `gorm:"column:credit"`
// 				JournalDate string  `gorm:"column:journal_date"`
// 				JournalDesc string  `gorm:"column:journal_description"`
// 				JournalRef  string  `gorm:"column:journal_reference_no"`
// 			}
// 			var dRows []detRow
// 			dq.Order("journals.date DESC, journal_entries.id DESC").Scan(&dRows)

// 			for _, r := range dRows {
// 				formatted := gin.H{
// 					"id":           r.ID,
// 					"account_code": r.AccountCode,
// 					"debit":        r.Debit,
// 					"credit":       r.Credit,
// 					"journal": gin.H{
// 						"date":         r.JournalDate,
// 						"description":  r.JournalDesc,
// 						"reference_no": r.JournalRef,
// 					},
// 				}
// 				if strings.HasPrefix(r.AccountCode, "5") {
// 					detailPendapatan = append(detailPendapatan, formatted)
// 				} else {
// 					detailHPP = append(detailHPP, formatted)
// 				}
// 			}
// 		}

// 		displayLabel := filter.PeriodLabel
// 		if reportType == "balance-sheet" && qe != "" {
// 			if endDt, err := time.Parse("2006-01-02", qe); err == nil {
// 				displayLabel = "Posisi Per Tanggal: " + formatDateID(endDt)
// 			}
// 		}

// 		payload = gin.H{
// 			"reportType":       reportType,
// 			"reportData":       reportData,
// 			"netProfit":        netProfit,
// 			"cashFlowData":     cashFlowData,
// 			"detailPendapatan": detailPendapatan,
// 			"detailHPP":        detailHPP,
// 			"filter": gin.H{
// 				"period":       filter.Period,
// 				"date":         filter.Date,
// 				"month":        filter.Month,
// 				"year":         filter.Year,
// 				"start_date":   filter.StartDate,
// 				"end_date":     filter.EndDate,
// 				"queryStart":   filter.QueryStart,
// 				"queryEnd":     filter.QueryEnd,
// 				"periodLabel":  filter.PeriodLabel,
// 				"displayLabel": displayLabel,
// 			},
// 			"excludedAccounts": excludedItems,
// 		}

// 		rc.cacheMu.Lock()
// 		if rc.cacheMap == nil {
// 			rc.cacheMap = make(map[string]*reportCacheEntry)
// 		}
// 		rc.cacheMap[cacheKey] = &reportCacheEntry{
// 			data:      payload,
// 			expiresAt: time.Now().Add(60 * time.Second),
// 		}
// 		rc.cacheMu.Unlock()
// 	}

// 	respData := gin.H{}
// 	for k, v := range payload {
// 		respData[k] = v
// 	}
// 	respData["canManageExcluded"] = rc.canManageExcluded(c)

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data":   respData,
// 	})
// }

// // =========================================================================
// // 2. GET /api/reports/export?type=profit-loss&format=excel|json&period=...
// // =========================================================================
// func (rc *ReportController) ExportReport(c *gin.Context) {
// 	_, excludedItems := rc.getExcludedAccountsInfo()

// 	reportType := strings.TrimSpace(c.DefaultQuery("type", "profit-loss"))
// 	format := strings.TrimSpace(c.DefaultQuery("format", "json"))
// 	filter := rc.resolvePeriod(c)

// 	reportData, netProfit, cf := rc.buildFinancialData(filter.QueryStart, filter.QueryEnd, reportType)

// 	revenues, cogs, expenses := []AccountBalance{}, []AccountBalance{}, []AccountBalance{}
// 	assets, liabilities, equities := []AccountBalance{}, []AccountBalance{}, []AccountBalance{}
// 	var totalRevenues, totalCogs, totalExpenses, totalAssets, totalLiabilities, totalEquities float64

// 	for _, item := range reportData {
// 		switch item.Type {
// 		case "Pendapatan":
// 			revenues = append(revenues, item)
// 			totalRevenues += item.Balance
// 		case "HPP":
// 			cogs = append(cogs, item)
// 			totalCogs += item.Balance
// 		case "Beban":
// 			expenses = append(expenses, item)
// 			totalExpenses += item.Balance
// 		case "Harta":
// 			assets = append(assets, item)
// 			totalAssets += item.Balance
// 		case "Kewajiban":
// 			liabilities = append(liabilities, item)
// 			totalLiabilities += item.Balance
// 		case "Modal":
// 			equities = append(equities, item)
// 			totalEquities += item.Balance
// 		}
// 	}

// 	grossProfit := totalRevenues - totalCogs
// 	liabilitiesAndEquity := totalLiabilities + totalEquities + netProfit

// 	netOperating := cf.OperatingIn - cf.OperatingOut
// 	netInvesting := cf.InvestingIn - cf.InvestingOut
// 	netFinancing := cf.FinancingIn - cf.FinancingOut
// 	netCashIncrease := netOperating + netInvesting + netFinancing

// 	titles := map[string]string{
// 		"profit-loss":   "LAPORAN LABA RUGI (PROFIT & LOSS)",
// 		"balance-sheet": "NERACA KEUANGAN (BALANCE SHEET)",
// 		"cash-flow":     "LAPORAN ARUS KAS (CASH FLOW)",
// 	}
// 	filePrefixes := map[string]string{
// 		"profit-loss":   "Laba_Rugi",
// 		"balance-sheet": "Neraca_Keuangan",
// 		"cash-flow":     "Arus_Kas",
// 	}

// 	reportTitle := titles[reportType]
// 	if reportTitle == "" {
// 		reportTitle = titles["profit-loss"]
// 	}
// 	filePrefix := filePrefixes[reportType]
// 	if filePrefix == "" {
// 		filePrefix = "Laporan_Keuangan"
// 	}

// 	now := time.Now()
// 	printDate := formatDateTimeID(now)
// 	periodLabel := filter.PeriodLabel
// 	if reportType == "balance-sheet" && filter.QueryEnd != nil && *filter.QueryEnd != "" {
// 		if endDt, err := time.Parse("2006-01-02", *filter.QueryEnd); err == nil {
// 			periodLabel = "Posisi Per Tanggal: " + formatDateID(endDt)
// 		}
// 	}

// 	// 1. EKSPOR EXCEL (.xls)
// 	if format == "excel" {
// 		suffix := now.Format("20060102")
// 		if filter.QueryEnd != nil && *filter.QueryEnd != "" {
// 			suffix = *filter.QueryEnd
// 		}
// 		filename := fmt.Sprintf("%s_%s.xls", filePrefix, suffix)

// 		var sb strings.Builder
// 		sb.WriteString(`<html xmlns:x="urn:schemas-microsoft-com:office:excel"><head><meta http-equiv="Content-Type" content="text/html; charset=utf-8"></head><body>`)
// 		sb.WriteString(`<table border="0" style="font-family: Arial, sans-serif;">`)
// 		sb.WriteString(`<tr><th colspan="3" style="font-size:16px; font-weight:bold; text-align:center;">PT. MEKATATA PERKASA MAKMUR</th></tr>`)
// 		sb.WriteString(`<tr><th colspan="3" style="font-size:13px; font-weight:bold; text-align:center;">` + html.EscapeString(reportTitle) + `</th></tr>`)
// 		sb.WriteString(`<tr><td colspan="3" style="font-size:11px; font-weight:bold; text-align:center;">` + html.EscapeString(periodLabel) + `</td></tr>`)
// 		sb.WriteString(`<tr><td colspan="3" style="font-size:10px; text-align:center;">Dicetak pada: ` + html.EscapeString(printDate) + `</td></tr>`)

// 		if len(excludedItems) > 0 {
// 			parts := make([]string, 0, len(excludedItems))
// 			for _, ex := range excludedItems {
// 				parts = append(parts, fmt.Sprintf("[%s] %s", ex.Code, ex.Name))
// 			}
// 			sb.WriteString(`<tr><td colspan="3" style="font-size:10px; text-align:center; color:#b45309;">Akun diabaikan: ` + html.EscapeString(strings.Join(parts, ", ")) + `</td></tr>`)
// 		}
// 		sb.WriteString(`<tr><td colspan="3"></td></tr></table>`)

// 		sb.WriteString(`<table border="1" style="font-family: Arial, sans-serif; font-size: 12px; border-collapse: collapse;">`)
// 		sb.WriteString(`<thead style="background-color:#e2e8f0;"><tr><th style="padding:8px; width:100px;">Kode</th><th style="padding:8px; width:360px;">Keterangan / Akun</th><th style="padding:8px; width:180px;">Jumlah</th></tr></thead><tbody>`)

// 		switch reportType {
// 		case "profit-loss":
// 			sb.WriteString(`<tr style="background-color:#f1f5f9; font-weight:bold;"><td colspan="3" style="padding:8px;">PENDAPATAN</td></tr>`)
// 			for _, a := range revenues {
// 				sb.WriteString(`<tr><td style="padding:6px; text-align:center;">` + html.EscapeString(a.Code) + `</td><td style="padding:6px;">` + html.EscapeString(a.Name) + `</td><td style="padding:6px; text-align:right;">` + formatReportMoney(a.Balance) + `</td></tr>`)
// 			}
// 			sb.WriteString(`<tr style="font-weight:bold; background-color:#eff6ff;"><td colspan="2" style="padding:8px;">Total Pendapatan</td><td style="padding:8px; text-align:right;">` + formatReportMoney(totalRevenues) + `</td></tr>`)

// 			sb.WriteString(`<tr style="background-color:#f1f5f9; font-weight:bold;"><td colspan="3" style="padding:8px;">HARGA POKOK PENJUALAN (HPP)</td></tr>`)
// 			for _, a := range cogs {
// 				sb.WriteString(`<tr><td style="padding:6px; text-align:center;">` + html.EscapeString(a.Code) + `</td><td style="padding:6px;">` + html.EscapeString(a.Name) + `</td><td style="padding:6px; text-align:right;">` + formatReportMoney(a.Balance) + `</td></tr>`)
// 			}
// 			sb.WriteString(`<tr style="font-weight:bold; background-color:#fff7ed;"><td colspan="2" style="padding:8px;">Total HPP</td><td style="padding:8px; text-align:right;">` + formatReportMoney(totalCogs) + `</td></tr>`)
// 			sb.WriteString(`<tr style="font-weight:bold; background-color:#e2e8f0;"><td colspan="2" style="padding:8px;">LABA KOTOR</td><td style="padding:8px; text-align:right;">` + formatReportMoney(grossProfit) + `</td></tr>`)

// 			sb.WriteString(`<tr style="background-color:#f1f5f9; font-weight:bold;"><td colspan="3" style="padding:8px;">BEBAN OPERASIONAL</td></tr>`)
// 			for _, a := range expenses {
// 				sb.WriteString(`<tr><td style="padding:6px; text-align:center;">` + html.EscapeString(a.Code) + `</td><td style="padding:6px;">` + html.EscapeString(a.Name) + `</td><td style="padding:6px; text-align:right;">` + formatReportMoney(a.Balance) + `</td></tr>`)
// 			}
// 			sb.WriteString(`<tr style="font-weight:bold; background-color:#fef2f2;"><td colspan="2" style="padding:8px;">Total Beban Operasional</td><td style="padding:8px; text-align:right;">` + formatReportMoney(totalExpenses) + `</td></tr>`)
// 			sb.WriteString(`<tr style="font-weight:bold; background-color:#d1fae5;"><td colspan="2" style="padding:10px;">LABA (RUGI) BERSIH</td><td style="padding:10px; text-align:right;">` + formatReportMoney(netProfit) + `</td></tr>`)

// 		case "balance-sheet":
// 			sb.WriteString(`<tr style="background-color:#f1f5f9; font-weight:bold;"><td colspan="3" style="padding:8px;">AKTIVA (HARTA)</td></tr>`)
// 			for _, a := range assets {
// 				sb.WriteString(`<tr><td style="padding:6px; text-align:center;">` + html.EscapeString(a.Code) + `</td><td style="padding:6px;">` + html.EscapeString(a.Name) + `</td><td style="padding:6px; text-align:right;">` + formatReportMoney(a.Balance) + `</td></tr>`)
// 			}
// 			sb.WriteString(`<tr style="font-weight:bold; background-color:#d1fae5;"><td colspan="2" style="padding:8px;">TOTAL AKTIVA</td><td style="padding:8px; text-align:right;">` + formatReportMoney(totalAssets) + `</td></tr>`)

// 			sb.WriteString(`<tr style="background-color:#f1f5f9; font-weight:bold;"><td colspan="3" style="padding:8px;">KEWAJIBAN (UTANG)</td></tr>`)
// 			for _, a := range liabilities {
// 				sb.WriteString(`<tr><td style="padding:6px; text-align:center;">` + html.EscapeString(a.Code) + `</td><td style="padding:6px;">` + html.EscapeString(a.Name) + `</td><td style="padding:6px; text-align:right;">` + formatReportMoney(a.Balance) + `</td></tr>`)
// 			}
// 			sb.WriteString(`<tr style="font-weight:bold;"><td colspan="2" style="padding:8px;">Total Kewajiban</td><td style="padding:8px; text-align:right;">` + formatReportMoney(totalLiabilities) + `</td></tr>`)

// 			sb.WriteString(`<tr style="background-color:#f1f5f9; font-weight:bold;"><td colspan="3" style="padding:8px;">MODAL EKUITAS</td></tr>`)
// 			for _, a := range equities {
// 				sb.WriteString(`<tr><td style="padding:6px; text-align:center;">` + html.EscapeString(a.Code) + `</td><td style="padding:6px;">` + html.EscapeString(a.Name) + `</td><td style="padding:6px; text-align:right;">` + formatReportMoney(a.Balance) + `</td></tr>`)
// 			}
// 			sb.WriteString(`<tr><td style="padding:6px; text-align:center;">-</td><td style="padding:6px; font-weight:bold;">Laba Berjalan</td><td style="padding:6px; text-align:right; font-weight:bold;">` + formatReportMoney(netProfit) + `</td></tr>`)
// 			sb.WriteString(`<tr style="font-weight:bold; background-color:#d1fae5;"><td colspan="2" style="padding:10px;">TOTAL PASIVA (KEWAJIBAN + MODAL)</td><td style="padding:10px; text-align:right;">` + formatReportMoney(liabilitiesAndEquity) + `</td></tr>`)

// 		case "cash-flow":
// 			sb.WriteString(`<tr style="background-color:#f1f5f9; font-weight:bold;"><td colspan="3" style="padding:8px;">ARUS KAS DARI AKTIVITAS OPERASI</td></tr>`)
// 			sb.WriteString(`<tr><td style="padding:6px; text-align:center;">IN</td><td style="padding:6px;">Penerimaan Kas dari Pelanggan &amp; Pendapatan Lain</td><td style="padding:6px; text-align:right;">` + formatReportMoney(cf.OperatingIn) + `</td></tr>`)
// 			sb.WriteString(`<tr><td style="padding:6px; text-align:center;">OUT</td><td style="padding:6px;">Pembayaran Kas ke Pemasok &amp; Biaya Operasional</td><td style="padding:6px; text-align:right;">` + formatReportMoney(-cf.OperatingOut) + `</td></tr>`)
// 			sb.WriteString(`<tr style="font-weight:bold; background-color:#eff6ff;"><td colspan="2" style="padding:8px;">Kas Bersih Aktivitas Operasi</td><td style="padding:8px; text-align:right;">` + formatReportMoney(netOperating) + `</td></tr>`)

// 			sb.WriteString(`<tr style="background-color:#f1f5f9; font-weight:bold;"><td colspan="3" style="padding:8px;">ARUS KAS DARI AKTIVITAS INVESTASI</td></tr>`)
// 			sb.WriteString(`<tr><td style="padding:6px; text-align:center;">IN</td><td style="padding:6px;">Penerimaan dari Penjualan Aset Tetap</td><td style="padding:6px; text-align:right;">` + formatReportMoney(cf.InvestingIn) + `</td></tr>`)
// 			sb.WriteString(`<tr><td style="padding:6px; text-align:center;">OUT</td><td style="padding:6px;">Pembayaran untuk Pembelian Aset Tetap Baru</td><td style="padding:6px; text-align:right;">` + formatReportMoney(-cf.InvestingOut) + `</td></tr>`)
// 			sb.WriteString(`<tr style="font-weight:bold; background-color:#eff6ff;"><td colspan="2" style="padding:8px;">Kas Bersih Aktivitas Investasi</td><td style="padding:8px; text-align:right;">` + formatReportMoney(netInvesting) + `</td></tr>`)

// 			sb.WriteString(`<tr style="background-color:#f1f5f9; font-weight:bold;"><td colspan="3" style="padding:8px;">ARUS KAS DARI AKTIVITAS PENDANAAN</td></tr>`)
// 			sb.WriteString(`<tr><td style="padding:6px; text-align:center;">IN</td><td style="padding:6px;">Penerimaan dari Setoran Modal / Pinjaman Bank</td><td style="padding:6px; text-align:right;">` + formatReportMoney(cf.FinancingIn) + `</td></tr>`)
// 			sb.WriteString(`<tr><td style="padding:6px; text-align:center;">OUT</td><td style="padding:6px;">Pembayaran Dividen / Pelunasan Hutang Bank</td><td style="padding:6px; text-align:right;">` + formatReportMoney(-cf.FinancingOut) + `</td></tr>`)
// 			sb.WriteString(`<tr style="font-weight:bold; background-color:#eff6ff;"><td colspan="2" style="padding:8px;">Kas Bersih Aktivitas Pendanaan</td><td style="padding:8px; text-align:right;">` + formatReportMoney(netFinancing) + `</td></tr>`)

// 			sb.WriteString(`<tr style="font-weight:bold; background-color:#f3e8ff;"><td colspan="2" style="padding:10px;">KENAIKAN (PENURUNAN) KAS BERSIH</td><td style="padding:10px; text-align:right;">` + formatReportMoney(netCashIncrease) + `</td></tr>`)
// 		}

// 		sb.WriteString(`</tbody></table></body></html>`)

// 		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
// 		c.Header("Pragma", "no-cache")
// 		c.Header("Cache-Control", "must-revalidate, post-check=0, pre-check=0")
// 		c.Header("Expires", "0")
// 		c.Data(http.StatusOK, "application/vnd.ms-excel; charset=utf-8", []byte(sb.String()))
// 		return
// 	}

// 	// 2. JSON UNTUK PRINT PREVIEW A4 PORTRAIT DI REACT
// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data": gin.H{
// 			"reportType":           reportType,
// 			"reportTitle":          reportTitle,
// 			"periodLabel":          periodLabel,
// 			"printDate":            printDate,
// 			"revenues":             revenues,
// 			"cogs":                 cogs,
// 			"expenses":             expenses,
// 			"totalRevenues":        totalRevenues,
// 			"totalCogs":            totalCogs,
// 			"totalExpenses":        totalExpenses,
// 			"grossProfit":          grossProfit,
// 			"netProfit":            netProfit,
// 			"assets":               assets,
// 			"liabilities":          liabilities,
// 			"equities":             equities,
// 			"totalAssets":          totalAssets,
// 			"totalLiabilities":     totalLiabilities,
// 			"totalEquities":        totalEquities,
// 			"liabilitiesAndEquity": liabilitiesAndEquity,
// 			"cashFlowData":         cf,
// 			"netOperating":         netOperating,
// 			"netInvesting":         netInvesting,
// 			"netFinancing":         netFinancing,
// 			"netCashIncrease":      netCashIncrease,
// 			"excludedAccounts":     excludedItems,
// 		},
// 	})
// }

// // controllers/report_controller.go
// package controllers

// import (
// 	"crypto/md5"
// 	"encoding/hex"
// 	"fmt"
// 	"html"
// 	"math"
// 	"net/http"
// 	"strconv"
// 	"strings"
// 	"sync"
// 	"time"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"
// )

// type ReportController struct {
// 	DB *gorm.DB

// 	schemaOnce    sync.Once
// 	hasExcludeCol bool

// 	cacheMu  sync.RWMutex
// 	cacheVer int64
// 	cacheMap map[string]*reportCacheEntry
// }

// type reportCacheEntry struct {
// 	data      gin.H
// 	expiresAt time.Time
// }

// type AccountBalance struct {
// 	Code    string  `json:"code"`
// 	Name    string  `json:"name"`
// 	Type    string  `json:"type"`
// 	Balance float64 `json:"balance"`
// }

// type CashFlowSummary struct {
// 	OperatingIn  float64 `json:"operating_in"`
// 	OperatingOut float64 `json:"operating_out"`
// 	InvestingIn  float64 `json:"investing_in"`
// 	InvestingOut float64 `json:"investing_out"`
// 	FinancingIn  float64 `json:"financing_in"`
// 	FinancingOut float64 `json:"financing_out"`
// }

// type ExcludedAccountItem struct {
// 	Code string `json:"code"`
// 	Name string `json:"name"`
// }

// type ReportPeriodFilter struct {
// 	Period      string  `json:"period"`
// 	Date        string  `json:"date"`
// 	Month       string  `json:"month"`
// 	Year        string  `json:"year"`
// 	StartDate   string  `json:"start_date"`
// 	EndDate     string  `json:"end_date"`
// 	QueryStart  *string `json:"queryStart"`
// 	QueryEnd    *string `json:"queryEnd"`
// 	PeriodLabel string  `json:"periodLabel"`
// }

// func (rc *ReportController) ClearCache() {
// 	rc.cacheMu.Lock()
// 	rc.cacheVer++
// 	rc.cacheMap = make(map[string]*reportCacheEntry)
// 	rc.cacheMu.Unlock()
// }

// func (rc *ReportController) supportsExcludeReportColumn() bool {
// 	rc.schemaOnce.Do(func() {
// 		rc.hasExcludeCol = rc.DB.Migrator().HasColumn("accounts", "exclude_from_report")
// 	})
// 	return rc.hasExcludeCol
// }

// func (rc *ReportController) canManageExcluded(c *gin.Context) bool {
// 	role := ""
// 	if r, exists := c.Get("role"); exists {
// 		role = fmt.Sprint(r)
// 	}
// 	if role == "" {
// 		return true
// 	}
// 	rolePerms := getCachedRolePermissions(rc.DB, false)
// 	if len(rolePerms) == 0 {
// 		return true
// 	}
// 	modPerms, ok := rolePerms[role]
// 	if !ok {
// 		return false
// 	}
// 	actions, ok := modPerms["Akun CoA"]
// 	if !ok {
// 		return false
// 	}
// 	for _, a := range actions {
// 		if a == "U" {
// 			return true
// 		}
// 	}
// 	return false
// }

// func (rc *ReportController) getExcludedAccountsInfo() ([]string, []ExcludedAccountItem) {
// 	if !rc.supportsExcludeReportColumn() {
// 		return []string{}, []ExcludedAccountItem{}
// 	}

// 	items := make([]ExcludedAccountItem, 0)
// 	rc.DB.Table("accounts").
// 		Select("code, name").
// 		Where("is_header = ? AND exclude_from_report = ?", false, true).
// 		Order("code ASC").
// 		Scan(&items)

// 	codes := make([]string, 0, len(items))
// 	for _, it := range items {
// 		codes = append(codes, it.Code)
// 	}
// 	return codes, items
// }

// func formatMonthYearID(t time.Time) string {
// 	months := map[time.Month]string{
// 		time.January: "Januari", time.February: "Februari", time.March: "Maret",
// 		time.April: "April", time.May: "Mei", time.June: "Juni",
// 		time.July: "Juli", time.August: "Agustus", time.September: "September",
// 		time.October: "Oktober", time.November: "November", time.December: "Desember",
// 	}
// 	return fmt.Sprintf("%s %d", months[t.Month()], t.Year())
// }

// func formatShortDateID(t time.Time) string {
// 	shortMonths := map[time.Month]string{
// 		time.January: "Jan", time.February: "Feb", time.March: "Mar",
// 		time.April: "Apr", time.May: "Mei", time.June: "Jun",
// 		time.July: "Jul", time.August: "Agu", time.September: "Sep",
// 		time.October: "Okt", time.November: "Nov", time.December: "Des",
// 	}
// 	return fmt.Sprintf("%02d %s %d", t.Day(), shortMonths[t.Month()], t.Year())
// }

// func formatDateTimeID(t time.Time) string {
// 	return fmt.Sprintf("%s %02d:%02d", formatDateID(t), t.Hour(), t.Minute())
// }

// func formatReportMoney(val float64) string {
// 	if val < 0 {
// 		return "(Rp " + formatRupiahID(math.Abs(val)) + ")"
// 	}
// 	return "Rp " + formatRupiahID(val)
// }

// func nextDayStr(dateStr string) string {
// 	if dateStr == "" {
// 		return ""
// 	}
// 	if d, err := time.Parse("2006-01-02", dateStr); err == nil {
// 		return d.AddDate(0, 0, 1).Format("2006-01-02")
// 	}
// 	return ""
// }

// // Helper untuk menerjemahkan filter (Semua / Harian / Bulanan / Tahunan / Rentang)
// func (rc *ReportController) resolvePeriod(c *gin.Context) ReportPeriodFilter {
// 	now := time.Now()
// 	todayStr := now.Format("2006-01-02")
// 	startOfMonthStr := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02")

// 	period := strings.TrimSpace(c.DefaultQuery("period", "all"))
// 	dateStr := strings.TrimSpace(c.DefaultQuery("date", todayStr))
// 	monthStr := strings.TrimSpace(c.DefaultQuery("month", now.Format("2006-01")))
// 	yearStr := strings.TrimSpace(c.DefaultQuery("year", now.Format("2006")))
// 	customStart := strings.TrimSpace(c.DefaultQuery("start_date", startOfMonthStr))
// 	customEnd := strings.TrimSpace(c.DefaultQuery("end_date", todayStr))

// 	var qStart, qEnd *string
// 	periodLabel := "Semua Periode"

// 	switch period {
// 	case "daily":
// 		if d, err := time.Parse("2006-01-02", dateStr); err == nil {
// 			s := d.Format("2006-01-02")
// 			qStart = &s
// 			qEnd = &s
// 			periodLabel = "Harian: " + formatDateID(d)
// 		}
// 	case "monthly":
// 		if m, err := time.Parse("2006-01", monthStr); err == nil {
// 			s := time.Date(m.Year(), m.Month(), 1, 0, 0, 0, 0, time.Local).Format("2006-01-02")
// 			e := time.Date(m.Year(), m.Month()+1, 0, 0, 0, 0, 0, time.Local).Format("2006-01-02")
// 			qStart = &s
// 			qEnd = &e
// 			periodLabel = "Bulanan: " + formatMonthYearID(m)
// 		}
// 	case "yearly":
// 		if y, err := strconv.Atoi(yearStr); err == nil && y > 0 {
// 			s := fmt.Sprintf("%04d-01-01", y)
// 			e := fmt.Sprintf("%04d-12-31", y)
// 			qStart = &s
// 			qEnd = &e
// 			periodLabel = fmt.Sprintf("Tahunan: Tahun %d", y)
// 		}
// 	case "custom":
// 		sDt, errS := time.Parse("2006-01-02", customStart)
// 		eDt, errE := time.Parse("2006-01-02", customEnd)
// 		if errS == nil && errE == nil {
// 			if sDt.After(eDt) {
// 				sDt, eDt = eDt, sDt
// 			}
// 			s := sDt.Format("2006-01-02")
// 			e := eDt.Format("2006-01-02")
// 			qStart = &s
// 			qEnd = &e
// 			periodLabel = fmt.Sprintf("Periode: %s s/d %s", formatShortDateID(sDt), formatShortDateID(eDt))
// 		}
// 	}

// 	return ReportPeriodFilter{
// 		Period:      period,
// 		Date:        dateStr,
// 		Month:       monthStr,
// 		Year:        yearStr,
// 		StartDate:   customStart,
// 		EndDate:     customEnd,
// 		QueryStart:  qStart,
// 		QueryEnd:    qEnd,
// 		PeriodLabel: periodLabel,
// 	}
// }

// // Hitung saldo akun & laba bersih dalam 1 query SQL (CoA baru: 1=Aset, 2=Liabilitas, 3=Modal, 4=Pendapatan, 511=HPP, 5=Beban)
// func (rc *ReportController) buildAccountSummary(startDate, endDate *string, reportType string) ([]AccountBalance, float64) {
// 	var endNext string
// 	if endDate != nil && *endDate != "" {
// 		endNext = nextDayStr(*endDate)
// 	}

// 	q := rc.DB.Table("journal_entries").
// 		Select("accounts.code, accounts.name, COALESCE(SUM(journal_entries.debit), 0) AS total_debit, COALESCE(SUM(journal_entries.credit), 0) AS total_credit").
// 		Joins("JOIN journals ON journal_entries.journal_id = journals.id").
// 		Joins("JOIN accounts ON journal_entries.account_code = accounts.code").
// 		Where("accounts.is_header = ?", false)

// 	if rc.supportsExcludeReportColumn() {
// 		q = q.Where("accounts.exclude_from_report = ?", false)
// 	}

// 	if reportType == "profit-loss" {
// 		q = q.Where("(accounts.code LIKE '4%' OR accounts.code LIKE '5%')")
// 	}

// 	// Neraca bersifat kumulatif s/d tanggal akhir; Laba Rugi sesuai rentang periode
// 	if reportType == "balance-sheet" {
// 		if endNext != "" {
// 			q = q.Where("journals.date < ?", endNext)
// 		}
// 	} else if startDate != nil && *startDate != "" && endNext != "" {
// 		q = q.Where("journals.date >= ? AND journals.date < ?", *startDate, endNext)
// 	}

// 	type aggRow struct {
// 		Code        string  `gorm:"column:code"`
// 		Name        string  `gorm:"column:name"`
// 		TotalDebit  float64 `gorm:"column:total_debit"`
// 		TotalCredit float64 `gorm:"column:total_credit"`
// 	}
// 	var rows []aggRow
// 	q.Group("accounts.code, accounts.name").Order("accounts.code ASC").Scan(&rows)

// 	reportData := make([]AccountBalance, 0, len(rows))
// 	netProfit := 0.0

// 	for _, r := range rows {
// 		code := r.Code
// 		balance := 0.0
// 		accType := ""

// 		switch {
// 		case strings.HasPrefix(code, "1"):
// 			// 1 = Aset Lancar & Tidak Lancar (121.2 Akum. Penyusutan bernilai negatif sebagai pengurang Aktiva)
// 			accType = "Harta"
// 			balance = r.TotalDebit - r.TotalCredit
// 		case strings.HasPrefix(code, "2"):
// 			accType = "Kewajiban"
// 			balance = r.TotalCredit - r.TotalDebit
// 		case strings.HasPrefix(code, "3"):
// 			accType = "Modal"
// 			balance = r.TotalCredit - r.TotalDebit
// 		case strings.HasPrefix(code, "4"):
// 			// 4 = Pendapatan (412 Retur Penjualan bernilai negatif sebagai pengurang Pendapatan)
// 			accType = "Pendapatan"
// 			balance = r.TotalCredit - r.TotalDebit
// 			netProfit += balance
// 		case strings.HasPrefix(code, "511"):
// 			accType = "HPP"
// 			balance = r.TotalDebit - r.TotalCredit
// 			netProfit -= balance
// 		case strings.HasPrefix(code, "5"):
// 			accType = "Beban"
// 			balance = r.TotalDebit - r.TotalCredit
// 			netProfit -= balance
// 		}

// 		if balance != 0 && accType != "" {
// 			reportData = append(reportData, AccountBalance{
// 				Code:    code,
// 				Name:    r.Name,
// 				Type:    accType,
// 				Balance: balance,
// 			})
// 		}
// 	}

// 	return reportData, netProfit
// }

// // Hitung Laporan Arus Kas (Direct Method) tanpa N+1 preload
// func (rc *ReportController) buildCashFlowData(startDate, endDate *string) CashFlowSummary {
// 	cf := CashFlowSummary{}

// 	excludedCodes, _ := rc.getExcludedAccountsInfo()
// 	excludedSet := make(map[string]bool, len(excludedCodes))
// 	for _, c := range excludedCodes {
// 		excludedSet[c] = true
// 	}

// 	// CoA baru: Kas (111%) & Bank (112%)
// 	bankQuery := rc.DB.Table("accounts").Where("(code LIKE '111%' OR code LIKE '112%')")
// 	if rc.supportsExcludeReportColumn() {
// 		bankQuery = bankQuery.Where("exclude_from_report = ?", false)
// 	}
// 	var bankCodes []string
// 	bankQuery.Pluck("code", &bankCodes)
// 	if len(bankCodes) == 0 {
// 		return cf
// 	}

// 	var endNext string
// 	if endDate != nil && *endDate != "" {
// 		endNext = nextDayStr(*endDate)
// 	}

// 	type bankEntryRow struct {
// 		JournalID uint    `gorm:"column:journal_id"`
// 		Debit     float64 `gorm:"column:debit"`
// 		Credit    float64 `gorm:"column:credit"`
// 	}
// 	beQuery := rc.DB.Table("journal_entries").
// 		Select("journal_entries.journal_id, journal_entries.debit, journal_entries.credit").
// 		Joins("JOIN journals ON journal_entries.journal_id = journals.id").
// 		Where("journal_entries.account_code IN ?", bankCodes)

// 	if startDate != nil && *startDate != "" && endNext != "" {
// 		beQuery = beQuery.Where("journals.date >= ? AND journals.date < ?", *startDate, endNext)
// 	}

// 	var bankEntries []bankEntryRow
// 	beQuery.Scan(&bankEntries)
// 	if len(bankEntries) == 0 {
// 		return cf
// 	}

// 	jIDSet := make(map[uint]bool, len(bankEntries))
// 	journalIDs := make([]uint, 0, len(bankEntries))
// 	for _, be := range bankEntries {
// 		if !jIDSet[be.JournalID] {
// 			jIDSet[be.JournalID] = true
// 			journalIDs = append(journalIDs, be.JournalID)
// 		}
// 	}

// 	// 1 query untuk akun lawan (non-bank) pertama pada tiap journal_id
// 	type lawanRow struct {
// 		JournalID   uint   `gorm:"column:journal_id"`
// 		AccountCode string `gorm:"column:account_code"`
// 	}
// 	var lawanRows []lawanRow
// 	rc.DB.Table("journal_entries").
// 		Select("journal_id, account_code").
// 		Where("journal_id IN ? AND account_code NOT IN ?", journalIDs, bankCodes).
// 		Order("id ASC").
// 		Scan(&lawanRows)

// 	lawanByJournal := make(map[uint]string, len(journalIDs))
// 	for _, lr := range lawanRows {
// 		if _, exists := lawanByJournal[lr.JournalID]; !exists {
// 			lawanByJournal[lr.JournalID] = lr.AccountCode
// 		}
// 	}

// 	for _, be := range bankEntries {
// 		lawanCode, ok := lawanByJournal[be.JournalID]
// 		if !ok || lawanCode == "" || excludedSet[lawanCode] {
// 			continue
// 		}

// 		isCashIn := be.Debit > 0
// 		amount := be.Credit
// 		if isCashIn {
// 			amount = be.Debit
// 		}

// 		if strings.HasPrefix(lawanCode, "12") {
// 			// Aset Tidak Lancar / Aset Tetap (12x) -> Aktivitas Investasi
// 			if isCashIn {
// 				cf.InvestingIn += amount
// 			} else {
// 				cf.InvestingOut += amount
// 			}
// 		} else if strings.HasPrefix(lawanCode, "3") ||
// 			(strings.HasPrefix(lawanCode, "2") && !strings.HasPrefix(lawanCode, "211") && !strings.HasPrefix(lawanCode, "212")) {
// 			// Modal (3x) atau Liabilitas non-usaha (2x selain Hutang Usaha 211 & Hutang Pajak 212) -> Aktivitas Pendanaan
// 			if isCashIn {
// 				cf.FinancingIn += amount
// 			} else {
// 				cf.FinancingOut += amount
// 			}
// 		} else {
// 			// Sisanya (Piutang 114, Persediaan 117, Hutang Usaha 211, Pendapatan 4x, Beban 5x) -> Aktivitas Operasi
// 			if isCashIn {
// 				cf.OperatingIn += amount
// 			} else {
// 				cf.OperatingOut += amount
// 			}
// 		}
// 	}

// 	return cf
// }

// func (rc *ReportController) buildFinancialData(startDate, endDate *string, reportType string) ([]AccountBalance, float64, CashFlowSummary) {
// 	if reportType == "cash-flow" {
// 		return []AccountBalance{}, 0.0, rc.buildCashFlowData(startDate, endDate)
// 	}
// 	reportData, netProfit := rc.buildAccountSummary(startDate, endDate, reportType)
// 	return reportData, netProfit, CashFlowSummary{}
// }

// // =========================================================================
// // 1. GET /api/reports?type=profit-loss|balance-sheet|cash-flow&period=...
// // =========================================================================
// func (rc *ReportController) GetFinancialReport(c *gin.Context) {
// 	reportType := strings.TrimSpace(c.DefaultQuery("type", "profit-loss"))
// 	filter := rc.resolvePeriod(c)
// 	refresh := parseBoolQuery(c.Query("refresh"))

// 	qs, qe := "", ""
// 	if filter.QueryStart != nil {
// 		qs = *filter.QueryStart
// 	}
// 	if filter.QueryEnd != nil {
// 		qe = *filter.QueryEnd
// 	}

// 	rawKey := fmt.Sprintf("%s|%s|%s|%s", reportType, filter.Period, qs, qe)
// 	sum := md5.Sum([]byte(rawKey))

// 	rc.cacheMu.RLock()
// 	cacheKey := fmt.Sprintf("api_web_reports_v2_%d_index_%s", rc.cacheVer, hex.EncodeToString(sum[:]))
// 	var cached *reportCacheEntry
// 	if !refresh && rc.cacheMap != nil {
// 		if entry, ok := rc.cacheMap[cacheKey]; ok && time.Now().Before(entry.expiresAt) {
// 			cached = entry
// 		}
// 	}
// 	rc.cacheMu.RUnlock()

// 	var payload gin.H
// 	if cached != nil {
// 		payload = cached.data
// 	} else {
// 		excludedCodes, excludedItems := rc.getExcludedAccountsInfo()
// 		reportData, netProfit, cashFlowData := rc.buildFinancialData(filter.QueryStart, filter.QueryEnd, reportType)

// 		detailPendapatan := []gin.H{}
// 		detailHPP := []gin.H{}

// 		// Detail modal Pendapatan (4%) & HPP (511%) hanya ditarik saat tab Laba Rugi aktif
// 		if reportType == "profit-loss" {
// 			endNext := nextDayStr(qe)
// 			dq := rc.DB.Table("journal_entries").
// 				Select(`
// 					journal_entries.id,
// 					journal_entries.account_code,
// 					journal_entries.debit,
// 					journal_entries.credit,
// 					COALESCE(DATE_FORMAT(journals.date, '%Y-%m-%d'), '') AS journal_date,
// 					COALESCE(journals.description, '') AS journal_description,
// 					COALESCE(journals.reference_no, '') AS journal_reference_no
// 				`).
// 				Joins("JOIN journals ON journal_entries.journal_id = journals.id").
// 				Where("(journal_entries.account_code LIKE '4%' OR journal_entries.account_code LIKE '511%')")

// 			if qs != "" && endNext != "" {
// 				dq = dq.Where("journals.date >= ? AND journals.date < ?", qs, endNext)
// 			}
// 			if len(excludedCodes) > 0 {
// 				dq = dq.Where("journal_entries.account_code NOT IN ?", excludedCodes)
// 			}

// 			type detRow struct {
// 				ID          uint    `gorm:"column:id"`
// 				AccountCode string  `gorm:"column:account_code"`
// 				Debit       float64 `gorm:"column:debit"`
// 				Credit      float64 `gorm:"column:credit"`
// 				JournalDate string  `gorm:"column:journal_date"`
// 				JournalDesc string  `gorm:"column:journal_description"`
// 				JournalRef  string  `gorm:"column:journal_reference_no"`
// 			}
// 			var dRows []detRow
// 			dq.Order("journals.date DESC, journal_entries.id DESC").Scan(&dRows)

// 			for _, r := range dRows {
// 				formatted := gin.H{
// 					"id":           r.ID,
// 					"account_code": r.AccountCode,
// 					"debit":        r.Debit,
// 					"credit":       r.Credit,
// 					"journal": gin.H{
// 						"date":         r.JournalDate,
// 						"description":  r.JournalDesc,
// 						"reference_no": r.JournalRef,
// 					},
// 				}
// 				if strings.HasPrefix(r.AccountCode, "4") {
// 					detailPendapatan = append(detailPendapatan, formatted)
// 				} else {
// 					detailHPP = append(detailHPP, formatted)
// 				}
// 			}
// 		}

// 		displayLabel := filter.PeriodLabel
// 		if reportType == "balance-sheet" && qe != "" {
// 			if endDt, err := time.Parse("2006-01-02", qe); err == nil {
// 				displayLabel = "Posisi Per Tanggal: " + formatDateID(endDt)
// 			}
// 		}

// 		payload = gin.H{
// 			"reportType":       reportType,
// 			"reportData":       reportData,
// 			"netProfit":        netProfit,
// 			"cashFlowData":     cashFlowData,
// 			"detailPendapatan": detailPendapatan,
// 			"detailHPP":        detailHPP,
// 			"filter": gin.H{
// 				"period":       filter.Period,
// 				"date":         filter.Date,
// 				"month":        filter.Month,
// 				"year":         filter.Year,
// 				"start_date":   filter.StartDate,
// 				"end_date":     filter.EndDate,
// 				"queryStart":   filter.QueryStart,
// 				"queryEnd":     filter.QueryEnd,
// 				"periodLabel":  filter.PeriodLabel,
// 				"displayLabel": displayLabel,
// 			},
// 			"excludedAccounts": excludedItems,
// 		}

// 		rc.cacheMu.Lock()
// 		if rc.cacheMap == nil {
// 			rc.cacheMap = make(map[string]*reportCacheEntry)
// 		}
// 		rc.cacheMap[cacheKey] = &reportCacheEntry{
// 			data:      payload,
// 			expiresAt: time.Now().Add(60 * time.Second),
// 		}
// 		rc.cacheMu.Unlock()
// 	}

// 	respData := gin.H{}
// 	for k, v := range payload {
// 		respData[k] = v
// 	}
// 	respData["canManageExcluded"] = rc.canManageExcluded(c)

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data":   respData,
// 	})
// }

// // =========================================================================
// // 2. GET /api/reports/export?type=profit-loss&format=excel|json&period=...
// // =========================================================================
// func (rc *ReportController) ExportReport(c *gin.Context) {
// 	_, excludedItems := rc.getExcludedAccountsInfo()

// 	reportType := strings.TrimSpace(c.DefaultQuery("type", "profit-loss"))
// 	format := strings.TrimSpace(c.DefaultQuery("format", "json"))
// 	filter := rc.resolvePeriod(c)

// 	reportData, netProfit, cf := rc.buildFinancialData(filter.QueryStart, filter.QueryEnd, reportType)

// 	revenues, cogs, expenses := []AccountBalance{}, []AccountBalance{}, []AccountBalance{}
// 	assets, liabilities, equities := []AccountBalance{}, []AccountBalance{}, []AccountBalance{}
// 	var totalRevenues, totalCogs, totalExpenses, totalAssets, totalLiabilities, totalEquities float64

// 	for _, item := range reportData {
// 		switch item.Type {
// 		case "Pendapatan":
// 			revenues = append(revenues, item)
// 			totalRevenues += item.Balance
// 		case "HPP":
// 			cogs = append(cogs, item)
// 			totalCogs += item.Balance
// 		case "Beban":
// 			expenses = append(expenses, item)
// 			totalExpenses += item.Balance
// 		case "Harta":
// 			assets = append(assets, item)
// 			totalAssets += item.Balance
// 		case "Kewajiban":
// 			liabilities = append(liabilities, item)
// 			totalLiabilities += item.Balance
// 		case "Modal":
// 			equities = append(equities, item)
// 			totalEquities += item.Balance
// 		}
// 	}

// 	grossProfit := totalRevenues - totalCogs
// 	liabilitiesAndEquity := totalLiabilities + totalEquities + netProfit

// 	netOperating := cf.OperatingIn - cf.OperatingOut
// 	netInvesting := cf.InvestingIn - cf.InvestingOut
// 	netFinancing := cf.FinancingIn - cf.FinancingOut
// 	netCashIncrease := netOperating + netInvesting + netFinancing

// 	titles := map[string]string{
// 		"profit-loss":   "LAPORAN LABA RUGI (PROFIT & LOSS)",
// 		"balance-sheet": "NERACA KEUANGAN (BALANCE SHEET)",
// 		"cash-flow":     "LAPORAN ARUS KAS (CASH FLOW)",
// 	}
// 	filePrefixes := map[string]string{
// 		"profit-loss":   "Laba_Rugi",
// 		"balance-sheet": "Neraca_Keuangan",
// 		"cash-flow":     "Arus_Kas",
// 	}

// 	reportTitle := titles[reportType]
// 	if reportTitle == "" {
// 		reportTitle = titles["profit-loss"]
// 	}
// 	filePrefix := filePrefixes[reportType]
// 	if filePrefix == "" {
// 		filePrefix = "Laporan_Keuangan"
// 	}

// 	now := time.Now()
// 	printDate := formatDateTimeID(now)
// 	periodLabel := filter.PeriodLabel
// 	if reportType == "balance-sheet" && filter.QueryEnd != nil && *filter.QueryEnd != "" {
// 		if endDt, err := time.Parse("2006-01-02", *filter.QueryEnd); err == nil {
// 			periodLabel = "Posisi Per Tanggal: " + formatDateID(endDt)
// 		}
// 	}

// 	// 1. EKSPOR EXCEL (.xls)
// 	if format == "excel" {
// 		suffix := now.Format("20060102")
// 		if filter.QueryEnd != nil && *filter.QueryEnd != "" {
// 			suffix = *filter.QueryEnd
// 		}
// 		filename := fmt.Sprintf("%s_%s.xls", filePrefix, suffix)

// 		var sb strings.Builder
// 		sb.WriteString(`<html xmlns:x="urn:schemas-microsoft-com:office:excel"><head><meta http-equiv="Content-Type" content="text/html; charset=utf-8"></head><body>`)
// 		sb.WriteString(`<table border="0" style="font-family: Arial, sans-serif;">`)
// 		sb.WriteString(`<tr><th colspan="3" style="font-size:16px; font-weight:bold; text-align:center;">PT. MEKATATA PERKASA MAKMUR</th></tr>`)
// 		sb.WriteString(`<tr><th colspan="3" style="font-size:13px; font-weight:bold; text-align:center;">` + html.EscapeString(reportTitle) + `</th></tr>`)
// 		sb.WriteString(`<tr><td colspan="3" style="font-size:11px; font-weight:bold; text-align:center;">` + html.EscapeString(periodLabel) + `</td></tr>`)
// 		sb.WriteString(`<tr><td colspan="3" style="font-size:10px; text-align:center;">Dicetak pada: ` + html.EscapeString(printDate) + `</td></tr>`)

// 		if len(excludedItems) > 0 {
// 			parts := make([]string, 0, len(excludedItems))
// 			for _, ex := range excludedItems {
// 				parts = append(parts, fmt.Sprintf("[%s] %s", ex.Code, ex.Name))
// 			}
// 			sb.WriteString(`<tr><td colspan="3" style="font-size:10px; text-align:center; color:#b45309;">Akun diabaikan: ` + html.EscapeString(strings.Join(parts, ", ")) + `</td></tr>`)
// 		}
// 		sb.WriteString(`<tr><td colspan="3"></td></tr></table>`)

// 		sb.WriteString(`<table border="1" style="font-family: Arial, sans-serif; font-size: 12px; border-collapse: collapse;">`)
// 		sb.WriteString(`<thead style="background-color:#e2e8f0;"><tr><th style="padding:8px; width:100px;">Kode</th><th style="padding:8px; width:360px;">Keterangan / Akun</th><th style="padding:8px; width:180px;">Jumlah</th></tr></thead><tbody>`)

// 		switch reportType {
// 		case "profit-loss":
// 			sb.WriteString(`<tr style="background-color:#f1f5f9; font-weight:bold;"><td colspan="3" style="padding:8px;">PENDAPATAN</td></tr>`)
// 			for _, a := range revenues {
// 				sb.WriteString(`<tr><td style="padding:6px; text-align:center;">` + html.EscapeString(a.Code) + `</td><td style="padding:6px;">` + html.EscapeString(a.Name) + `</td><td style="padding:6px; text-align:right;">` + formatReportMoney(a.Balance) + `</td></tr>`)
// 			}
// 			sb.WriteString(`<tr style="font-weight:bold; background-color:#eff6ff;"><td colspan="2" style="padding:8px;">Total Pendapatan</td><td style="padding:8px; text-align:right;">` + formatReportMoney(totalRevenues) + `</td></tr>`)

// 			sb.WriteString(`<tr style="background-color:#f1f5f9; font-weight:bold;"><td colspan="3" style="padding:8px;">HARGA POKOK PENJUALAN (HPP)</td></tr>`)
// 			for _, a := range cogs {
// 				sb.WriteString(`<tr><td style="padding:6px; text-align:center;">` + html.EscapeString(a.Code) + `</td><td style="padding:6px;">` + html.EscapeString(a.Name) + `</td><td style="padding:6px; text-align:right;">` + formatReportMoney(a.Balance) + `</td></tr>`)
// 			}
// 			sb.WriteString(`<tr style="font-weight:bold; background-color:#fff7ed;"><td colspan="2" style="padding:8px;">Total HPP</td><td style="padding:8px; text-align:right;">` + formatReportMoney(totalCogs) + `</td></tr>`)
// 			sb.WriteString(`<tr style="font-weight:bold; background-color:#e2e8f0;"><td colspan="2" style="padding:8px;">LABA KOTOR</td><td style="padding:8px; text-align:right;">` + formatReportMoney(grossProfit) + `</td></tr>`)

// 			sb.WriteString(`<tr style="background-color:#f1f5f9; font-weight:bold;"><td colspan="3" style="padding:8px;">BEBAN OPERASIONAL</td></tr>`)
// 			for _, a := range expenses {
// 				sb.WriteString(`<tr><td style="padding:6px; text-align:center;">` + html.EscapeString(a.Code) + `</td><td style="padding:6px;">` + html.EscapeString(a.Name) + `</td><td style="padding:6px; text-align:right;">` + formatReportMoney(a.Balance) + `</td></tr>`)
// 			}
// 			sb.WriteString(`<tr style="font-weight:bold; background-color:#fef2f2;"><td colspan="2" style="padding:8px;">Total Beban Operasional</td><td style="padding:8px; text-align:right;">` + formatReportMoney(totalExpenses) + `</td></tr>`)
// 			sb.WriteString(`<tr style="font-weight:bold; background-color:#d1fae5;"><td colspan="2" style="padding:10px;">LABA (RUGI) BERSIH</td><td style="padding:10px; text-align:right;">` + formatReportMoney(netProfit) + `</td></tr>`)

// 		case "balance-sheet":
// 			sb.WriteString(`<tr style="background-color:#f1f5f9; font-weight:bold;"><td colspan="3" style="padding:8px;">AKTIVA (HARTA)</td></tr>`)
// 			for _, a := range assets {
// 				sb.WriteString(`<tr><td style="padding:6px; text-align:center;">` + html.EscapeString(a.Code) + `</td><td style="padding:6px;">` + html.EscapeString(a.Name) + `</td><td style="padding:6px; text-align:right;">` + formatReportMoney(a.Balance) + `</td></tr>`)
// 			}
// 			sb.WriteString(`<tr style="font-weight:bold; background-color:#d1fae5;"><td colspan="2" style="padding:8px;">TOTAL AKTIVA</td><td style="padding:8px; text-align:right;">` + formatReportMoney(totalAssets) + `</td></tr>`)

// 			sb.WriteString(`<tr style="background-color:#f1f5f9; font-weight:bold;"><td colspan="3" style="padding:8px;">KEWAJIBAN (UTANG)</td></tr>`)
// 			for _, a := range liabilities {
// 				sb.WriteString(`<tr><td style="padding:6px; text-align:center;">` + html.EscapeString(a.Code) + `</td><td style="padding:6px;">` + html.EscapeString(a.Name) + `</td><td style="padding:6px; text-align:right;">` + formatReportMoney(a.Balance) + `</td></tr>`)
// 			}
// 			sb.WriteString(`<tr style="font-weight:bold;"><td colspan="2" style="padding:8px;">Total Kewajiban</td><td style="padding:8px; text-align:right;">` + formatReportMoney(totalLiabilities) + `</td></tr>`)

// 			sb.WriteString(`<tr style="background-color:#f1f5f9; font-weight:bold;"><td colspan="3" style="padding:8px;">MODAL EKUITAS</td></tr>`)
// 			for _, a := range equities {
// 				sb.WriteString(`<tr><td style="padding:6px; text-align:center;">` + html.EscapeString(a.Code) + `</td><td style="padding:6px;">` + html.EscapeString(a.Name) + `</td><td style="padding:6px; text-align:right;">` + formatReportMoney(a.Balance) + `</td></tr>`)
// 			}
// 			sb.WriteString(`<tr><td style="padding:6px; text-align:center;">-</td><td style="padding:6px; font-weight:bold;">Laba Berjalan</td><td style="padding:6px; text-align:right; font-weight:bold;">` + formatReportMoney(netProfit) + `</td></tr>`)
// 			sb.WriteString(`<tr style="font-weight:bold; background-color:#d1fae5;"><td colspan="2" style="padding:10px;">TOTAL PASIVA (KEWAJIBAN + MODAL)</td><td style="padding:10px; text-align:right;">` + formatReportMoney(liabilitiesAndEquity) + `</td></tr>`)

// 		case "cash-flow":
// 			sb.WriteString(`<tr style="background-color:#f1f5f9; font-weight:bold;"><td colspan="3" style="padding:8px;">ARUS KAS DARI AKTIVITAS OPERASI</td></tr>`)
// 			sb.WriteString(`<tr><td style="padding:6px; text-align:center;">IN</td><td style="padding:6px;">Penerimaan Kas dari Pelanggan &amp; Pendapatan Lain</td><td style="padding:6px; text-align:right;">` + formatReportMoney(cf.OperatingIn) + `</td></tr>`)
// 			sb.WriteString(`<tr><td style="padding:6px; text-align:center;">OUT</td><td style="padding:6px;">Pembayaran Kas ke Pemasok &amp; Biaya Operasional</td><td style="padding:6px; text-align:right;">` + formatReportMoney(-cf.OperatingOut) + `</td></tr>`)
// 			sb.WriteString(`<tr style="font-weight:bold; background-color:#eff6ff;"><td colspan="2" style="padding:8px;">Kas Bersih Aktivitas Operasi</td><td style="padding:8px; text-align:right;">` + formatReportMoney(netOperating) + `</td></tr>`)

// 			sb.WriteString(`<tr style="background-color:#f1f5f9; font-weight:bold;"><td colspan="3" style="padding:8px;">ARUS KAS DARI AKTIVITAS INVESTASI</td></tr>`)
// 			sb.WriteString(`<tr><td style="padding:6px; text-align:center;">IN</td><td style="padding:6px;">Penerimaan dari Penjualan Aset Tetap</td><td style="padding:6px; text-align:right;">` + formatReportMoney(cf.InvestingIn) + `</td></tr>`)
// 			sb.WriteString(`<tr><td style="padding:6px; text-align:center;">OUT</td><td style="padding:6px;">Pembayaran untuk Pembelian Aset Tetap Baru</td><td style="padding:6px; text-align:right;">` + formatReportMoney(-cf.InvestingOut) + `</td></tr>`)
// 			sb.WriteString(`<tr style="font-weight:bold; background-color:#eff6ff;"><td colspan="2" style="padding:8px;">Kas Bersih Aktivitas Investasi</td><td style="padding:8px; text-align:right;">` + formatReportMoney(netInvesting) + `</td></tr>`)

// 			sb.WriteString(`<tr style="background-color:#f1f5f9; font-weight:bold;"><td colspan="3" style="padding:8px;">ARUS KAS DARI AKTIVITAS PENDANAAN</td></tr>`)
// 			sb.WriteString(`<tr><td style="padding:6px; text-align:center;">IN</td><td style="padding:6px;">Penerimaan dari Setoran Modal / Pinjaman Bank</td><td style="padding:6px; text-align:right;">` + formatReportMoney(cf.FinancingIn) + `</td></tr>`)
// 			sb.WriteString(`<tr><td style="padding:6px; text-align:center;">OUT</td><td style="padding:6px;">Pembayaran Dividen / Pelunasan Hutang Bank</td><td style="padding:6px; text-align:right;">` + formatReportMoney(-cf.FinancingOut) + `</td></tr>`)
// 			sb.WriteString(`<tr style="font-weight:bold; background-color:#eff6ff;"><td colspan="2" style="padding:8px;">Kas Bersih Aktivitas Pendanaan</td><td style="padding:8px; text-align:right;">` + formatReportMoney(netFinancing) + `</td></tr>`)

// 			sb.WriteString(`<tr style="font-weight:bold; background-color:#f3e8ff;"><td colspan="2" style="padding:10px;">KENAIKAN (PENURUNAN) KAS BERSIH</td><td style="padding:10px; text-align:right;">` + formatReportMoney(netCashIncrease) + `</td></tr>`)
// 		}

// 		sb.WriteString(`</tbody></table></body></html>`)

// 		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
// 		c.Header("Pragma", "no-cache")
// 		c.Header("Cache-Control", "must-revalidate, post-check=0, pre-check=0")
// 		c.Header("Expires", "0")
// 		c.Data(http.StatusOK, "application/vnd.ms-excel; charset=utf-8", []byte(sb.String()))
// 		return
// 	}

// 	// 2. JSON UNTUK PRINT PREVIEW A4 PORTRAIT DI REACT
// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data": gin.H{
// 			"reportType":           reportType,
// 			"reportTitle":          reportTitle,
// 			"periodLabel":          periodLabel,
// 			"printDate":            printDate,
// 			"revenues":             revenues,
// 			"cogs":                 cogs,
// 			"expenses":             expenses,
// 			"totalRevenues":        totalRevenues,
// 			"totalCogs":            totalCogs,
// 			"totalExpenses":        totalExpenses,
// 			"grossProfit":          grossProfit,
// 			"netProfit":            netProfit,
// 			"assets":               assets,
// 			"liabilities":          liabilities,
// 			"equities":             equities,
// 			"totalAssets":          totalAssets,
// 			"totalLiabilities":     totalLiabilities,
// 			"totalEquities":        totalEquities,
// 			"liabilitiesAndEquity": liabilitiesAndEquity,
// 			"cashFlowData":         cf,
// 			"netOperating":         netOperating,
// 			"netInvesting":         netInvesting,
// 			"netFinancing":         netFinancing,
// 			"netCashIncrease":      netCashIncrease,
// 			"excludedAccounts":     excludedItems,
// 		},
// 	})
// }

// controllers/report_controller.go
package controllers

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"html"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ReportController struct {
	DB *gorm.DB

	schemaOnce    sync.Once
	hasExcludeCol bool

	cacheMu  sync.RWMutex
	cacheVer int64
	cacheMap map[string]*reportCacheEntry
}

type reportCacheEntry struct {
	data      gin.H
	expiresAt time.Time
}

type AccountBalance struct {
	Code    string  `json:"code"`
	Name    string  `json:"name"`
	Type    string  `json:"type"`
	Balance float64 `json:"balance"`
}

type CashFlowSummary struct {
	OperatingIn  float64 `json:"operating_in"`
	OperatingOut float64 `json:"operating_out"`
	InvestingIn  float64 `json:"investing_in"`
	InvestingOut float64 `json:"investing_out"`
	FinancingIn  float64 `json:"financing_in"`
	FinancingOut float64 `json:"financing_out"`
}

type ExcludedAccountItem struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type ReportPeriodFilter struct {
	Period      string  `json:"period"`
	Date        string  `json:"date"`
	Month       string  `json:"month"`
	Year        string  `json:"year"`
	StartDate   string  `json:"start_date"`
	EndDate     string  `json:"end_date"`
	QueryStart  *string `json:"queryStart"`
	QueryEnd    *string `json:"queryEnd"`
	PeriodLabel string  `json:"periodLabel"`
}

func (rc *ReportController) ClearCache() {
	rc.cacheMu.Lock()
	rc.cacheVer++
	rc.cacheMap = make(map[string]*reportCacheEntry)
	rc.cacheMu.Unlock()
}

func (rc *ReportController) supportsExcludeReportColumn() bool {
	rc.schemaOnce.Do(func() {
		rc.hasExcludeCol = rc.DB.Migrator().HasColumn("accounts", "exclude_from_report")
	})
	return rc.hasExcludeCol
}

func (rc *ReportController) canManageExcluded(c *gin.Context) bool {
	role := ""
	if r, exists := c.Get("role"); exists {
		role = fmt.Sprint(r)
	}
	if role == "" {
		return true
	}
	rolePerms := getCachedRolePermissions(rc.DB, false)
	if len(rolePerms) == 0 {
		return true
	}
	modPerms, ok := rolePerms[role]
	if !ok {
		return false
	}
	actions, ok := modPerms["Akun CoA"]
	if !ok {
		return false
	}
	for _, a := range actions {
		if a == "U" {
			return true
		}
	}
	return false
}

func (rc *ReportController) getExcludedAccountsInfo() ([]string, []ExcludedAccountItem) {
	if !rc.supportsExcludeReportColumn() {
		return []string{}, []ExcludedAccountItem{}
	}

	items := make([]ExcludedAccountItem, 0)
	rc.DB.Table("accounts").
		Select("code, name").
		Where("is_header = ? AND exclude_from_report = ?", false, true).
		Order("code ASC").
		Scan(&items)

	codes := make([]string, 0, len(items))
	for _, it := range items {
		codes = append(codes, it.Code)
	}
	return codes, items
}

func formatMonthYearID(t time.Time) string {
	months := map[time.Month]string{
		time.January: "Januari", time.February: "Februari", time.March: "Maret",
		time.April: "April", time.May: "Mei", time.June: "Juni",
		time.July: "Juli", time.August: "Agustus", time.September: "September",
		time.October: "Oktober", time.November: "November", time.December: "Desember",
	}
	return fmt.Sprintf("%s %d", months[t.Month()], t.Year())
}

func formatShortDateID(t time.Time) string {
	shortMonths := map[time.Month]string{
		time.January: "Jan", time.February: "Feb", time.March: "Mar",
		time.April: "Apr", time.May: "Mei", time.June: "Jun",
		time.July: "Jul", time.August: "Agu", time.September: "Sep",
		time.October: "Okt", time.November: "Nov", time.December: "Des",
	}
	return fmt.Sprintf("%02d %s %d", t.Day(), shortMonths[t.Month()], t.Year())
}

func formatDateTimeID(t time.Time) string {
	return fmt.Sprintf("%s %02d:%02d", formatDateID(t), t.Hour(), t.Minute())
}

func formatReportMoney(val float64) string {
	if val < 0 {
		return "(Rp " + formatRupiahID(math.Abs(val)) + ")"
	}
	return "Rp " + formatRupiahID(val)
}

func nextDayStr(dateStr string) string {
	if dateStr == "" {
		return ""
	}
	if d, err := time.Parse("2006-01-02", dateStr); err == nil {
		return d.AddDate(0, 0, 1).Format("2006-01-02")
	}
	return ""
}

// Helper untuk menerjemahkan filter (Semua / Harian / Bulanan / Tahunan / Rentang)
func (rc *ReportController) resolvePeriod(c *gin.Context) ReportPeriodFilter {
	now := time.Now()
	todayStr := now.Format("2006-01-02")
	startOfMonthStr := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02")

	period := strings.TrimSpace(c.DefaultQuery("period", "all"))
	dateStr := strings.TrimSpace(c.DefaultQuery("date", todayStr))
	monthStr := strings.TrimSpace(c.DefaultQuery("month", now.Format("2006-01")))
	yearStr := strings.TrimSpace(c.DefaultQuery("year", now.Format("2006")))
	customStart := strings.TrimSpace(c.DefaultQuery("start_date", startOfMonthStr))
	customEnd := strings.TrimSpace(c.DefaultQuery("end_date", todayStr))

	var qStart, qEnd *string
	periodLabel := "Semua Periode"

	switch period {
	case "daily":
		if d, err := time.Parse("2006-01-02", dateStr); err == nil {
			s := d.Format("2006-01-02")
			qStart = &s
			qEnd = &s
			periodLabel = "Harian: " + formatDateID(d)
		}
	case "monthly":
		if m, err := time.Parse("2006-01", monthStr); err == nil {
			s := time.Date(m.Year(), m.Month(), 1, 0, 0, 0, 0, time.Local).Format("2006-01-02")
			e := time.Date(m.Year(), m.Month()+1, 0, 0, 0, 0, 0, time.Local).Format("2006-01-02")
			qStart = &s
			qEnd = &e
			periodLabel = "Bulanan: " + formatMonthYearID(m)
		}
	case "yearly":
		if y, err := strconv.Atoi(yearStr); err == nil && y > 0 {
			s := fmt.Sprintf("%04d-01-01", y)
			e := fmt.Sprintf("%04d-12-31", y)
			qStart = &s
			qEnd = &e
			periodLabel = fmt.Sprintf("Tahunan: Tahun %d", y)
		}
	case "custom":
		sDt, errS := time.Parse("2006-01-02", customStart)
		eDt, errE := time.Parse("2006-01-02", customEnd)
		if errS == nil && errE == nil {
			if sDt.After(eDt) {
				sDt, eDt = eDt, sDt
			}
			s := sDt.Format("2006-01-02")
			e := eDt.Format("2006-01-02")
			qStart = &s
			qEnd = &e
			periodLabel = fmt.Sprintf("Periode: %s s/d %s", formatShortDateID(sDt), formatShortDateID(eDt))
		}
	}

	return ReportPeriodFilter{
		Period:      period,
		Date:        dateStr,
		Month:       monthStr,
		Year:        yearStr,
		StartDate:   customStart,
		EndDate:     customEnd,
		QueryStart:  qStart,
		QueryEnd:    qEnd,
		PeriodLabel: periodLabel,
	}
}

// Hitung saldo akun & laba bersih dalam 1 query SQL (CoA baru: 1=Aset, 2=Liabilitas, 3=Modal, 4=Pendapatan, 511=HPP, 5=Beban)
func (rc *ReportController) buildAccountSummary(startDate, endDate *string, reportType string) ([]AccountBalance, float64) {
	var endNext string
	if endDate != nil && *endDate != "" {
		endNext = nextDayStr(*endDate)
	}

	q := rc.DB.Table("journal_entries").
		Select("accounts.code, accounts.name, COALESCE(SUM(journal_entries.debit), 0) AS total_debit, COALESCE(SUM(journal_entries.credit), 0) AS total_credit").
		Joins("JOIN journals ON journal_entries.journal_id = journals.id").
		Joins("JOIN accounts ON journal_entries.account_code = accounts.code").
		Where("accounts.is_header = ?", false)

	if rc.supportsExcludeReportColumn() {
		q = q.Where("accounts.exclude_from_report = ?", false)
	}

	if reportType == "profit-loss" {
		q = q.Where("(accounts.code LIKE '4%' OR accounts.code LIKE '5%')")
	}

	// Neraca bersifat kumulatif s/d tanggal akhir; Laba Rugi sesuai rentang periode
	if reportType == "balance-sheet" {
		if endNext != "" {
			q = q.Where("journals.date < ?", endNext)
		}
	} else if startDate != nil && *startDate != "" && endNext != "" {
		q = q.Where("journals.date >= ? AND journals.date < ?", *startDate, endNext)
	}

	type aggRow struct {
		Code        string  `gorm:"column:code"`
		Name        string  `gorm:"column:name"`
		TotalDebit  float64 `gorm:"column:total_debit"`
		TotalCredit float64 `gorm:"column:total_credit"`
	}
	var rows []aggRow
	q.Group("accounts.code, accounts.name").Order("accounts.code ASC").Scan(&rows)

	reportData := make([]AccountBalance, 0, len(rows))
	netProfit := 0.0

	for _, r := range rows {
		code := r.Code
		balance := 0.0
		accType := ""

		switch {
		case strings.HasPrefix(code, "1"):
			// 1 = Aset (kontra aset: 114.200 Cadangan Piutang, 121.2xx Akum. Penyusutan, 123.2xx Amortisasi bernilai negatif sebagai pengurang Aktiva)
			accType = "Harta"
			balance = r.TotalDebit - r.TotalCredit
		case strings.HasPrefix(code, "2"):
			accType = "Kewajiban"
			balance = r.TotalCredit - r.TotalDebit
		case strings.HasPrefix(code, "3"):
			accType = "Modal"
			balance = r.TotalCredit - r.TotalDebit
		case strings.HasPrefix(code, "4"):
			// 4 = Pendapatan (412 Retur Penjualan & 413 Potongan Penjualan bernilai negatif sebagai pengurang Pendapatan)
			accType = "Pendapatan"
			balance = r.TotalCredit - r.TotalDebit
			netProfit += balance
		case strings.HasPrefix(code, "511"):
			accType = "HPP"
			balance = r.TotalDebit - r.TotalCredit
			netProfit -= balance
		case strings.HasPrefix(code, "5"):
			accType = "Beban"
			balance = r.TotalDebit - r.TotalCredit
			netProfit -= balance
		}

		if balance != 0 && accType != "" {
			reportData = append(reportData, AccountBalance{
				Code:    code,
				Name:    r.Name,
				Type:    accType,
				Balance: balance,
			})
		}
	}

	return reportData, netProfit
}

// Hitung Laporan Arus Kas (Direct Method) tanpa N+1 preload
func (rc *ReportController) buildCashFlowData(startDate, endDate *string) CashFlowSummary {
	cf := CashFlowSummary{}

	excludedCodes, _ := rc.getExcludedAccountsInfo()
	excludedSet := make(map[string]bool, len(excludedCodes))
	for _, c := range excludedCodes {
		excludedSet[c] = true
	}

	// CoA baru: Kas (111%) & Bank (112%)
	bankQuery := rc.DB.Table("accounts").Where("(code LIKE '111%' OR code LIKE '112%')")
	if rc.supportsExcludeReportColumn() {
		bankQuery = bankQuery.Where("exclude_from_report = ?", false)
	}
	var bankCodes []string
	bankQuery.Pluck("code", &bankCodes)
	if len(bankCodes) == 0 {
		return cf
	}

	var endNext string
	if endDate != nil && *endDate != "" {
		endNext = nextDayStr(*endDate)
	}

	type bankEntryRow struct {
		JournalID uint    `gorm:"column:journal_id"`
		Debit     float64 `gorm:"column:debit"`
		Credit    float64 `gorm:"column:credit"`
	}
	beQuery := rc.DB.Table("journal_entries").
		Select("journal_entries.journal_id, journal_entries.debit, journal_entries.credit").
		Joins("JOIN journals ON journal_entries.journal_id = journals.id").
		Where("journal_entries.account_code IN ?", bankCodes)

	if startDate != nil && *startDate != "" && endNext != "" {
		beQuery = beQuery.Where("journals.date >= ? AND journals.date < ?", *startDate, endNext)
	}

	var bankEntries []bankEntryRow
	beQuery.Scan(&bankEntries)
	if len(bankEntries) == 0 {
		return cf
	}

	jIDSet := make(map[uint]bool, len(bankEntries))
	journalIDs := make([]uint, 0, len(bankEntries))
	for _, be := range bankEntries {
		if !jIDSet[be.JournalID] {
			jIDSet[be.JournalID] = true
			journalIDs = append(journalIDs, be.JournalID)
		}
	}

	// 1 query untuk akun lawan (non-bank) pertama pada tiap journal_id
	type lawanRow struct {
		JournalID   uint   `gorm:"column:journal_id"`
		AccountCode string `gorm:"column:account_code"`
	}
	var lawanRows []lawanRow
	rc.DB.Table("journal_entries").
		Select("journal_id, account_code").
		Where("journal_id IN ? AND account_code NOT IN ?", journalIDs, bankCodes).
		Order("id ASC").
		Scan(&lawanRows)

	lawanByJournal := make(map[uint]string, len(journalIDs))
	for _, lr := range lawanRows {
		if _, exists := lawanByJournal[lr.JournalID]; !exists {
			lawanByJournal[lr.JournalID] = lr.AccountCode
		}
	}

	for _, be := range bankEntries {
		lawanCode, ok := lawanByJournal[be.JournalID]
		if !ok || lawanCode == "" || excludedSet[lawanCode] {
			continue
		}

		isCashIn := be.Debit > 0
		amount := be.Credit
		if isCashIn {
			amount = be.Debit
		}

		if strings.HasPrefix(lawanCode, "12") || strings.HasPrefix(lawanCode, "113") {
			// Aset Tidak Lancar (12x) & Investasi Jangka Pendek / Deposito (113x) -> Aktivitas Investasi
			if isCashIn {
				cf.InvestingIn += amount
			} else {
				cf.InvestingOut += amount
			}
		} else if strings.HasPrefix(lawanCode, "3") ||
			strings.HasPrefix(lawanCode, "22") ||
			strings.HasPrefix(lawanCode, "212") ||
			strings.HasPrefix(lawanCode, "213") {
			// Modal (3x), Liabilitas Jangka Panjang (22x), Utang Wesel (212), Utang Bank JP (213) -> Aktivitas Pendanaan
			if isCashIn {
				cf.FinancingIn += amount
			} else {
				cf.FinancingOut += amount
			}
		} else {
			// Sisanya (Piutang 114, BDMK 115, Pajak Dibayar Dimuka 116, Persediaan 117, Utang Usaha 211, UM Penjualan 214, BYMHD 215, Utang Pajak 216, Utang Lain-lain 217, Pendapatan 4x, Beban 5x) -> Aktivitas Operasi
			if isCashIn {
				cf.OperatingIn += amount
			} else {
				cf.OperatingOut += amount
			}
		}
	}

	return cf
}

func (rc *ReportController) buildFinancialData(startDate, endDate *string, reportType string) ([]AccountBalance, float64, CashFlowSummary) {
	if reportType == "cash-flow" {
		return []AccountBalance{}, 0.0, rc.buildCashFlowData(startDate, endDate)
	}
	reportData, netProfit := rc.buildAccountSummary(startDate, endDate, reportType)
	return reportData, netProfit, CashFlowSummary{}
}

// =========================================================================
// 1. GET /api/reports?type=profit-loss|balance-sheet|cash-flow&period=...
// =========================================================================
func (rc *ReportController) GetFinancialReport(c *gin.Context) {
	reportType := strings.TrimSpace(c.DefaultQuery("type", "profit-loss"))
	filter := rc.resolvePeriod(c)
	refresh := parseBoolQuery(c.Query("refresh"))

	qs, qe := "", ""
	if filter.QueryStart != nil {
		qs = *filter.QueryStart
	}
	if filter.QueryEnd != nil {
		qe = *filter.QueryEnd
	}

	rawKey := fmt.Sprintf("%s|%s|%s|%s", reportType, filter.Period, qs, qe)
	sum := md5.Sum([]byte(rawKey))

	rc.cacheMu.RLock()
	cacheKey := fmt.Sprintf("api_web_reports_v2_%d_index_%s", rc.cacheVer, hex.EncodeToString(sum[:]))
	var cached *reportCacheEntry
	if !refresh && rc.cacheMap != nil {
		if entry, ok := rc.cacheMap[cacheKey]; ok && time.Now().Before(entry.expiresAt) {
			cached = entry
		}
	}
	rc.cacheMu.RUnlock()

	var payload gin.H
	if cached != nil {
		payload = cached.data
	} else {
		excludedCodes, excludedItems := rc.getExcludedAccountsInfo()
		reportData, netProfit, cashFlowData := rc.buildFinancialData(filter.QueryStart, filter.QueryEnd, reportType)

		detailPendapatan := []gin.H{}
		detailHPP := []gin.H{}

		// Detail modal Pendapatan (4%) & HPP (511%) hanya ditarik saat tab Laba Rugi aktif
		if reportType == "profit-loss" {
			endNext := nextDayStr(qe)
			dq := rc.DB.Table("journal_entries").
				Select(`
					journal_entries.id,
					journal_entries.account_code,
					journal_entries.debit,
					journal_entries.credit,
					COALESCE(DATE_FORMAT(journals.date, '%Y-%m-%d'), '') AS journal_date,
					COALESCE(journals.description, '') AS journal_description,
					COALESCE(journals.reference_no, '') AS journal_reference_no
				`).
				Joins("JOIN journals ON journal_entries.journal_id = journals.id").
				Where("(journal_entries.account_code LIKE '4%' OR journal_entries.account_code LIKE '511%')")

			if qs != "" && endNext != "" {
				dq = dq.Where("journals.date >= ? AND journals.date < ?", qs, endNext)
			}
			if len(excludedCodes) > 0 {
				dq = dq.Where("journal_entries.account_code NOT IN ?", excludedCodes)
			}

			type detRow struct {
				ID          uint    `gorm:"column:id"`
				AccountCode string  `gorm:"column:account_code"`
				Debit       float64 `gorm:"column:debit"`
				Credit      float64 `gorm:"column:credit"`
				JournalDate string  `gorm:"column:journal_date"`
				JournalDesc string  `gorm:"column:journal_description"`
				JournalRef  string  `gorm:"column:journal_reference_no"`
			}
			var dRows []detRow
			dq.Order("journals.date DESC, journal_entries.id DESC").Scan(&dRows)

			for _, r := range dRows {
				formatted := gin.H{
					"id":           r.ID,
					"account_code": r.AccountCode,
					"debit":        r.Debit,
					"credit":       r.Credit,
					"journal": gin.H{
						"date":         r.JournalDate,
						"description":  r.JournalDesc,
						"reference_no": r.JournalRef,
					},
				}
				if strings.HasPrefix(r.AccountCode, "4") {
					detailPendapatan = append(detailPendapatan, formatted)
				} else {
					detailHPP = append(detailHPP, formatted)
				}
			}
		}

		displayLabel := filter.PeriodLabel
		if reportType == "balance-sheet" && qe != "" {
			if endDt, err := time.Parse("2006-01-02", qe); err == nil {
				displayLabel = "Posisi Per Tanggal: " + formatDateID(endDt)
			}
		}

		payload = gin.H{
			"reportType":       reportType,
			"reportData":       reportData,
			"netProfit":        netProfit,
			"cashFlowData":     cashFlowData,
			"detailPendapatan": detailPendapatan,
			"detailHPP":        detailHPP,
			"filter": gin.H{
				"period":       filter.Period,
				"date":         filter.Date,
				"month":        filter.Month,
				"year":         filter.Year,
				"start_date":   filter.StartDate,
				"end_date":     filter.EndDate,
				"queryStart":   filter.QueryStart,
				"queryEnd":     filter.QueryEnd,
				"periodLabel":  filter.PeriodLabel,
				"displayLabel": displayLabel,
			},
			"excludedAccounts": excludedItems,
		}

		rc.cacheMu.Lock()
		if rc.cacheMap == nil {
			rc.cacheMap = make(map[string]*reportCacheEntry)
		}
		rc.cacheMap[cacheKey] = &reportCacheEntry{
			data:      payload,
			expiresAt: time.Now().Add(60 * time.Second),
		}
		rc.cacheMu.Unlock()
	}

	respData := gin.H{}
	for k, v := range payload {
		respData[k] = v
	}
	respData["canManageExcluded"] = rc.canManageExcluded(c)

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   respData,
	})
}

// =========================================================================
// 2. GET /api/reports/export?type=profit-loss&format=excel|json&period=...
// =========================================================================
func (rc *ReportController) ExportReport(c *gin.Context) {
	_, excludedItems := rc.getExcludedAccountsInfo()

	reportType := strings.TrimSpace(c.DefaultQuery("type", "profit-loss"))
	format := strings.TrimSpace(c.DefaultQuery("format", "json"))
	filter := rc.resolvePeriod(c)

	reportData, netProfit, cf := rc.buildFinancialData(filter.QueryStart, filter.QueryEnd, reportType)

	revenues, cogs, expenses := []AccountBalance{}, []AccountBalance{}, []AccountBalance{}
	assets, liabilities, equities := []AccountBalance{}, []AccountBalance{}, []AccountBalance{}
	var totalRevenues, totalCogs, totalExpenses, totalAssets, totalLiabilities, totalEquities float64

	for _, item := range reportData {
		switch item.Type {
		case "Pendapatan":
			revenues = append(revenues, item)
			totalRevenues += item.Balance
		case "HPP":
			cogs = append(cogs, item)
			totalCogs += item.Balance
		case "Beban":
			expenses = append(expenses, item)
			totalExpenses += item.Balance
		case "Harta":
			assets = append(assets, item)
			totalAssets += item.Balance
		case "Kewajiban":
			liabilities = append(liabilities, item)
			totalLiabilities += item.Balance
		case "Modal":
			equities = append(equities, item)
			totalEquities += item.Balance
		}
	}

	grossProfit := totalRevenues - totalCogs
	liabilitiesAndEquity := totalLiabilities + totalEquities + netProfit

	netOperating := cf.OperatingIn - cf.OperatingOut
	netInvesting := cf.InvestingIn - cf.InvestingOut
	netFinancing := cf.FinancingIn - cf.FinancingOut
	netCashIncrease := netOperating + netInvesting + netFinancing

	titles := map[string]string{
		"profit-loss":   "LAPORAN LABA RUGI (PROFIT & LOSS)",
		"balance-sheet": "NERACA KEUANGAN (BALANCE SHEET)",
		"cash-flow":     "LAPORAN ARUS KAS (CASH FLOW)",
	}
	filePrefixes := map[string]string{
		"profit-loss":   "Laba_Rugi",
		"balance-sheet": "Neraca_Keuangan",
		"cash-flow":     "Arus_Kas",
	}

	reportTitle := titles[reportType]
	if reportTitle == "" {
		reportTitle = titles["profit-loss"]
	}
	filePrefix := filePrefixes[reportType]
	if filePrefix == "" {
		filePrefix = "Laporan_Keuangan"
	}

	now := time.Now()
	printDate := formatDateTimeID(now)
	periodLabel := filter.PeriodLabel
	if reportType == "balance-sheet" && filter.QueryEnd != nil && *filter.QueryEnd != "" {
		if endDt, err := time.Parse("2006-01-02", *filter.QueryEnd); err == nil {
			periodLabel = "Posisi Per Tanggal: " + formatDateID(endDt)
		}
	}

	// 1. EKSPOR EXCEL (.xls)
	if format == "excel" {
		suffix := now.Format("20060102")
		if filter.QueryEnd != nil && *filter.QueryEnd != "" {
			suffix = *filter.QueryEnd
		}
		filename := fmt.Sprintf("%s_%s.xls", filePrefix, suffix)

		var sb strings.Builder
		sb.WriteString(`<html xmlns:x="urn:schemas-microsoft-com:office:excel"><head><meta http-equiv="Content-Type" content="text/html; charset=utf-8"></head><body>`)
		sb.WriteString(`<table border="0" style="font-family: Arial, sans-serif;">`)
		sb.WriteString(`<tr><th colspan="3" style="font-size:16px; font-weight:bold; text-align:center;">PT. MEKATATA PERKASA MAKMUR</th></tr>`)
		sb.WriteString(`<tr><th colspan="3" style="font-size:13px; font-weight:bold; text-align:center;">` + html.EscapeString(reportTitle) + `</th></tr>`)
		sb.WriteString(`<tr><td colspan="3" style="font-size:11px; font-weight:bold; text-align:center;">` + html.EscapeString(periodLabel) + `</td></tr>`)
		sb.WriteString(`<tr><td colspan="3" style="font-size:10px; text-align:center;">Dicetak pada: ` + html.EscapeString(printDate) + `</td></tr>`)

		if len(excludedItems) > 0 {
			parts := make([]string, 0, len(excludedItems))
			for _, ex := range excludedItems {
				parts = append(parts, fmt.Sprintf("[%s] %s", ex.Code, ex.Name))
			}
			sb.WriteString(`<tr><td colspan="3" style="font-size:10px; text-align:center; color:#b45309;">Akun diabaikan: ` + html.EscapeString(strings.Join(parts, ", ")) + `</td></tr>`)
		}
		sb.WriteString(`<tr><td colspan="3"></td></tr></table>`)

		sb.WriteString(`<table border="1" style="font-family: Arial, sans-serif; font-size: 12px; border-collapse: collapse;">`)
		sb.WriteString(`<thead style="background-color:#e2e8f0;"><tr><th style="padding:8px; width:100px;">Kode</th><th style="padding:8px; width:360px;">Keterangan / Akun</th><th style="padding:8px; width:180px;">Jumlah</th></tr></thead><tbody>`)

		switch reportType {
		case "profit-loss":
			sb.WriteString(`<tr style="background-color:#f1f5f9; font-weight:bold;"><td colspan="3" style="padding:8px;">PENDAPATAN</td></tr>`)
			for _, a := range revenues {
				sb.WriteString(`<tr><td style="padding:6px; text-align:center;">` + html.EscapeString(a.Code) + `</td><td style="padding:6px;">` + html.EscapeString(a.Name) + `</td><td style="padding:6px; text-align:right;">` + formatReportMoney(a.Balance) + `</td></tr>`)
			}
			sb.WriteString(`<tr style="font-weight:bold; background-color:#eff6ff;"><td colspan="2" style="padding:8px;">Total Pendapatan</td><td style="padding:8px; text-align:right;">` + formatReportMoney(totalRevenues) + `</td></tr>`)

			sb.WriteString(`<tr style="background-color:#f1f5f9; font-weight:bold;"><td colspan="3" style="padding:8px;">HARGA POKOK PENJUALAN (HPP)</td></tr>`)
			for _, a := range cogs {
				sb.WriteString(`<tr><td style="padding:6px; text-align:center;">` + html.EscapeString(a.Code) + `</td><td style="padding:6px;">` + html.EscapeString(a.Name) + `</td><td style="padding:6px; text-align:right;">` + formatReportMoney(a.Balance) + `</td></tr>`)
			}
			sb.WriteString(`<tr style="font-weight:bold; background-color:#fff7ed;"><td colspan="2" style="padding:8px;">Total HPP</td><td style="padding:8px; text-align:right;">` + formatReportMoney(totalCogs) + `</td></tr>`)
			sb.WriteString(`<tr style="font-weight:bold; background-color:#e2e8f0;"><td colspan="2" style="padding:8px;">LABA KOTOR</td><td style="padding:8px; text-align:right;">` + formatReportMoney(grossProfit) + `</td></tr>`)

			sb.WriteString(`<tr style="background-color:#f1f5f9; font-weight:bold;"><td colspan="3" style="padding:8px;">BEBAN OPERASIONAL</td></tr>`)
			for _, a := range expenses {
				sb.WriteString(`<tr><td style="padding:6px; text-align:center;">` + html.EscapeString(a.Code) + `</td><td style="padding:6px;">` + html.EscapeString(a.Name) + `</td><td style="padding:6px; text-align:right;">` + formatReportMoney(a.Balance) + `</td></tr>`)
			}
			sb.WriteString(`<tr style="font-weight:bold; background-color:#fef2f2;"><td colspan="2" style="padding:8px;">Total Beban Operasional</td><td style="padding:8px; text-align:right;">` + formatReportMoney(totalExpenses) + `</td></tr>`)
			sb.WriteString(`<tr style="font-weight:bold; background-color:#d1fae5;"><td colspan="2" style="padding:10px;">LABA (RUGI) BERSIH</td><td style="padding:10px; text-align:right;">` + formatReportMoney(netProfit) + `</td></tr>`)

		case "balance-sheet":
			sb.WriteString(`<tr style="background-color:#f1f5f9; font-weight:bold;"><td colspan="3" style="padding:8px;">AKTIVA (HARTA)</td></tr>`)
			for _, a := range assets {
				sb.WriteString(`<tr><td style="padding:6px; text-align:center;">` + html.EscapeString(a.Code) + `</td><td style="padding:6px;">` + html.EscapeString(a.Name) + `</td><td style="padding:6px; text-align:right;">` + formatReportMoney(a.Balance) + `</td></tr>`)
			}
			sb.WriteString(`<tr style="font-weight:bold; background-color:#d1fae5;"><td colspan="2" style="padding:8px;">TOTAL AKTIVA</td><td style="padding:8px; text-align:right;">` + formatReportMoney(totalAssets) + `</td></tr>`)

			sb.WriteString(`<tr style="background-color:#f1f5f9; font-weight:bold;"><td colspan="3" style="padding:8px;">KEWAJIBAN (UTANG)</td></tr>`)
			for _, a := range liabilities {
				sb.WriteString(`<tr><td style="padding:6px; text-align:center;">` + html.EscapeString(a.Code) + `</td><td style="padding:6px;">` + html.EscapeString(a.Name) + `</td><td style="padding:6px; text-align:right;">` + formatReportMoney(a.Balance) + `</td></tr>`)
			}
			sb.WriteString(`<tr style="font-weight:bold;"><td colspan="2" style="padding:8px;">Total Kewajiban</td><td style="padding:8px; text-align:right;">` + formatReportMoney(totalLiabilities) + `</td></tr>`)

			sb.WriteString(`<tr style="background-color:#f1f5f9; font-weight:bold;"><td colspan="3" style="padding:8px;">MODAL EKUITAS</td></tr>`)
			for _, a := range equities {
				sb.WriteString(`<tr><td style="padding:6px; text-align:center;">` + html.EscapeString(a.Code) + `</td><td style="padding:6px;">` + html.EscapeString(a.Name) + `</td><td style="padding:6px; text-align:right;">` + formatReportMoney(a.Balance) + `</td></tr>`)
			}
			sb.WriteString(`<tr><td style="padding:6px; text-align:center;">-</td><td style="padding:6px; font-weight:bold;">Laba Berjalan</td><td style="padding:6px; text-align:right; font-weight:bold;">` + formatReportMoney(netProfit) + `</td></tr>`)
			sb.WriteString(`<tr style="font-weight:bold; background-color:#d1fae5;"><td colspan="2" style="padding:10px;">TOTAL PASIVA (KEWAJIBAN + MODAL)</td><td style="padding:10px; text-align:right;">` + formatReportMoney(liabilitiesAndEquity) + `</td></tr>`)

		case "cash-flow":
			sb.WriteString(`<tr style="background-color:#f1f5f9; font-weight:bold;"><td colspan="3" style="padding:8px;">ARUS KAS DARI AKTIVITAS OPERASI</td></tr>`)
			sb.WriteString(`<tr><td style="padding:6px; text-align:center;">IN</td><td style="padding:6px;">Penerimaan Kas dari Pelanggan &amp; Pendapatan Lain</td><td style="padding:6px; text-align:right;">` + formatReportMoney(cf.OperatingIn) + `</td></tr>`)
			sb.WriteString(`<tr><td style="padding:6px; text-align:center;">OUT</td><td style="padding:6px;">Pembayaran Kas ke Pemasok &amp; Biaya Operasional</td><td style="padding:6px; text-align:right;">` + formatReportMoney(-cf.OperatingOut) + `</td></tr>`)
			sb.WriteString(`<tr style="font-weight:bold; background-color:#eff6ff;"><td colspan="2" style="padding:8px;">Kas Bersih Aktivitas Operasi</td><td style="padding:8px; text-align:right;">` + formatReportMoney(netOperating) + `</td></tr>`)

			sb.WriteString(`<tr style="background-color:#f1f5f9; font-weight:bold;"><td colspan="3" style="padding:8px;">ARUS KAS DARI AKTIVITAS INVESTASI</td></tr>`)
			sb.WriteString(`<tr><td style="padding:6px; text-align:center;">IN</td><td style="padding:6px;">Penerimaan dari Penjualan Aset Tetap</td><td style="padding:6px; text-align:right;">` + formatReportMoney(cf.InvestingIn) + `</td></tr>`)
			sb.WriteString(`<tr><td style="padding:6px; text-align:center;">OUT</td><td style="padding:6px;">Pembayaran untuk Pembelian Aset Tetap Baru</td><td style="padding:6px; text-align:right;">` + formatReportMoney(-cf.InvestingOut) + `</td></tr>`)
			sb.WriteString(`<tr style="font-weight:bold; background-color:#eff6ff;"><td colspan="2" style="padding:8px;">Kas Bersih Aktivitas Investasi</td><td style="padding:8px; text-align:right;">` + formatReportMoney(netInvesting) + `</td></tr>`)

			sb.WriteString(`<tr style="background-color:#f1f5f9; font-weight:bold;"><td colspan="3" style="padding:8px;">ARUS KAS DARI AKTIVITAS PENDANAAN</td></tr>`)
			sb.WriteString(`<tr><td style="padding:6px; text-align:center;">IN</td><td style="padding:6px;">Penerimaan dari Setoran Modal / Pinjaman Bank</td><td style="padding:6px; text-align:right;">` + formatReportMoney(cf.FinancingIn) + `</td></tr>`)
			sb.WriteString(`<tr><td style="padding:6px; text-align:center;">OUT</td><td style="padding:6px;">Pembayaran Dividen / Pelunasan Hutang Bank</td><td style="padding:6px; text-align:right;">` + formatReportMoney(-cf.FinancingOut) + `</td></tr>`)
			sb.WriteString(`<tr style="font-weight:bold; background-color:#eff6ff;"><td colspan="2" style="padding:8px;">Kas Bersih Aktivitas Pendanaan</td><td style="padding:8px; text-align:right;">` + formatReportMoney(netFinancing) + `</td></tr>`)

			sb.WriteString(`<tr style="font-weight:bold; background-color:#f3e8ff;"><td colspan="2" style="padding:10px;">KENAIKAN (PENURUNAN) KAS BERSIH</td><td style="padding:10px; text-align:right;">` + formatReportMoney(netCashIncrease) + `</td></tr>`)
		}

		sb.WriteString(`</tbody></table></body></html>`)

		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
		c.Header("Pragma", "no-cache")
		c.Header("Cache-Control", "must-revalidate, post-check=0, pre-check=0")
		c.Header("Expires", "0")
		c.Data(http.StatusOK, "application/vnd.ms-excel; charset=utf-8", []byte(sb.String()))
		return
	}

	// 2. JSON UNTUK PRINT PREVIEW A4 PORTRAIT DI REACT
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"reportType":           reportType,
			"reportTitle":          reportTitle,
			"periodLabel":          periodLabel,
			"printDate":            printDate,
			"revenues":             revenues,
			"cogs":                 cogs,
			"expenses":             expenses,
			"totalRevenues":        totalRevenues,
			"totalCogs":            totalCogs,
			"totalExpenses":        totalExpenses,
			"grossProfit":          grossProfit,
			"netProfit":            netProfit,
			"assets":               assets,
			"liabilities":          liabilities,
			"equities":             equities,
			"totalAssets":          totalAssets,
			"totalLiabilities":     totalLiabilities,
			"totalEquities":        totalEquities,
			"liabilitiesAndEquity": liabilitiesAndEquity,
			"cashFlowData":         cf,
			"netOperating":         netOperating,
			"netInvesting":         netInvesting,
			"netFinancing":         netFinancing,
			"netCashIncrease":      netCashIncrease,
			"excludedAccounts":     excludedItems,
		},
	})
}