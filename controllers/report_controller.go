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

// controllers/report_controller.go
package controllers

import (
	"math"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"accounting-be/models"
)

type ReportController struct {
	DB *gorm.DB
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

type ReportDetailItem struct {
	ID          uint    `json:"id"`
	JournalID   uint    `json:"journal_id"`
	Date        string  `json:"date"`
	Description string  `json:"description"`
	ReferenceNo string  `json:"reference_no"`
	AccountCode string  `json:"account_code"`
	AccountName string  `json:"account_name"`
	Debit       float64 `json:"debit"`
	Credit      float64 `json:"credit"`
}

func roundReportAmount(v float64) float64 {
	return math.Round(v*100) / 100
}

// GET /api/reports
func (rc *ReportController) GetFinancialReport(c *gin.Context) {
	var accounts []models.Account
	if err := rc.DB.Order("code ASC").Find(&accounts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data akun: " + err.Error()})
		return
	}

	// 1. Agregasi mutasi debit dan kredit per akun dari tabel journal_entries
	type JournalSummary struct {
		AccountCode string
		TotalDebit  float64
		TotalCredit float64
	}
	var summaries []JournalSummary
	if err := rc.DB.Table("journal_entries").
		Select("account_code, COALESCE(SUM(debit), 0) AS total_debit, COALESCE(SUM(credit), 0) AS total_credit").
		Group("account_code").
		Scan(&summaries).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengagregasi mutasi jurnal: " + err.Error()})
		return
	}

	summaryMap := make(map[string]JournalSummary, len(summaries))
	for _, s := range summaries {
		summaryMap[s.AccountCode] = s
	}

	reportData := make([]AccountBalance, 0)
	var netProfit float64

	// 2. Kalkulasi saldo sesuai pemetaan CoA Excel baru (persis seperti ReportController.php)
	for _, acc := range accounts {
		if acc.IsHeader {
			continue
		}

		sum, exists := summaryMap[acc.Code]
		if !exists {
			continue
		}

		totalDebit := sum.TotalDebit
		totalCredit := sum.TotalCredit
		var balance float64
		accType := ""

		if strings.HasPrefix(acc.Code, "1") || strings.HasPrefix(acc.Code, "2") {
			// 1 = Aktiva Lancar, 2 = Aktiva Tetap & Akumulasi Penyusutan
			accType = "Harta"
			if strings.HasPrefix(acc.Code, "21") {
				balance = totalCredit - totalDebit
			} else {
				balance = totalDebit - totalCredit
			}
		} else if strings.HasPrefix(acc.Code, "3") {
			accType = "Kewajiban"
			balance = totalCredit - totalDebit
		} else if strings.HasPrefix(acc.Code, "4") {
			accType = "Modal"
			balance = totalCredit - totalDebit
		} else if strings.HasPrefix(acc.Code, "5") {
			accType = "Pendapatan"
			balance = totalCredit - totalDebit
			netProfit += balance
		} else if strings.HasPrefix(acc.Code, "6") {
			accType = "HPP"
			balance = totalDebit - totalCredit
			netProfit -= balance
		} else if strings.HasPrefix(acc.Code, "7") {
			accType = "Beban"
			balance = totalDebit - totalCredit
			netProfit -= balance
		}

		balance = roundReportAmount(balance)
		if balance != 0 && accType != "" {
			reportData = append(reportData, AccountBalance{
				Code:    acc.Code,
				Name:    acc.Name,
				Type:    accType,
				Balance: balance,
			})
		}
	}

	// ==============================================================
	// 3. ALGORITMA LAPORAN ARUS KAS (CASH FLOW - DIRECT METHOD)
	// ==============================================================
	cashFlowData := CashFlowSummary{}

	var bankCodes []string
	rc.DB.Model(&models.Account{}).
		Where("code LIKE ? OR code LIKE ?", "10%", "11%").
		Pluck("code", &bankCodes)

	bankCodeSet := make(map[string]bool, len(bankCodes))
	for _, code := range bankCodes {
		bankCodeSet[code] = true
	}

	if len(bankCodes) > 0 {
		var bankEntries []models.JournalEntry
		rc.DB.
			Preload("Journal").
			Preload("Journal.Entries", func(db *gorm.DB) *gorm.DB {
				return db.Order("id ASC")
			}).
			Where("account_code IN ?", bankCodes).
			Find(&bankEntries)

		for _, bankEntry := range bankEntries {
			if bankEntry.Journal == nil {
				continue
			}

			// Intip akun lawan pertama (yang bukan Kas/Bank) untuk menentukan kategori aktivitas
			var lawanEntry *models.JournalEntry
			for i := range bankEntry.Journal.Entries {
				e := &bankEntry.Journal.Entries[i]
				if !bankCodeSet[e.AccountCode] {
					lawanEntry = e
					break
				}
			}

			if lawanEntry != nil {
				lawanCode := lawanEntry.AccountCode
				isCashIn := bankEntry.Debit > 0
				amount := bankEntry.Credit
				if isCashIn {
					amount = bankEntry.Debit
				}

				if strings.HasPrefix(lawanCode, "20") {
					// Aset Tetap (20x) -> Aktivitas Investasi
					if isCashIn {
						cashFlowData.InvestingIn += amount
					} else {
						cashFlowData.InvestingOut += amount
					}
				} else if strings.HasPrefix(lawanCode, "4") || (strings.HasPrefix(lawanCode, "3") && !strings.HasPrefix(lawanCode, "31")) {
					// Modal (4x) atau Hutang non-usaha (3x selain 31x) -> Aktivitas Pendanaan
					if isCashIn {
						cashFlowData.FinancingIn += amount
					} else {
						cashFlowData.FinancingOut += amount
					}
				} else {
					// Sisanya (Piutang 12x, Hutang Usaha 31x, Pendapatan 5x, HPP 6x, Beban 7x) -> Aktivitas Operasi
					if isCashIn {
						cashFlowData.OperatingIn += amount
					} else {
						cashFlowData.OperatingOut += amount
					}
				}
			}
		}
	}

	cashFlowData.OperatingIn = roundReportAmount(cashFlowData.OperatingIn)
	cashFlowData.OperatingOut = roundReportAmount(cashFlowData.OperatingOut)
	cashFlowData.InvestingIn = roundReportAmount(cashFlowData.InvestingIn)
	cashFlowData.InvestingOut = roundReportAmount(cashFlowData.InvestingOut)
	cashFlowData.FinancingIn = roundReportAmount(cashFlowData.FinancingIn)
	cashFlowData.FinancingOut = roundReportAmount(cashFlowData.FinancingOut)

	// ==============================================================
	// 4. RINCIAN TRANSAKSI JURNAL UNTUK LABA RUGI (PENDAPATAN 5% & HPP 6%)
	// ==============================================================
	detailPendapatan := make([]ReportDetailItem, 0)
	rc.DB.Table("journal_entries").
		Select("journal_entries.id, journal_entries.journal_id, DATE_FORMAT(journals.date, '%Y-%m-%d') AS date, journals.description, COALESCE(journals.reference_no, '') AS reference_no, journal_entries.account_code, COALESCE(accounts.name, '') AS account_name, journal_entries.debit, journal_entries.credit").
		Joins("JOIN journals ON journals.id = journal_entries.journal_id").
		Joins("LEFT JOIN accounts ON accounts.code = journal_entries.account_code").
		Where("journal_entries.account_code LIKE ?", "5%").
		Order("journals.date DESC, journal_entries.id DESC").
		Scan(&detailPendapatan)

	detailHPP := make([]ReportDetailItem, 0)
	rc.DB.Table("journal_entries").
		Select("journal_entries.id, journal_entries.journal_id, DATE_FORMAT(journals.date, '%Y-%m-%d') AS date, journals.description, COALESCE(journals.reference_no, '') AS reference_no, journal_entries.account_code, COALESCE(accounts.name, '') AS account_name, journal_entries.debit, journal_entries.credit").
		Joins("JOIN journals ON journals.id = journal_entries.journal_id").
		Joins("LEFT JOIN accounts ON accounts.code = journal_entries.account_code").
		Where("journal_entries.account_code LIKE ?", "6%").
		Order("journals.date DESC, journal_entries.id DESC").
		Scan(&detailHPP)

	c.JSON(http.StatusOK, gin.H{
		"status":            "success",
		"data":              reportData,
		"net_profit":        roundReportAmount(netProfit),
		"cash_flow":         cashFlowData,
		"detail_pendapatan": detailPendapatan,
		"detail_hpp":        detailHPP,
	})
}