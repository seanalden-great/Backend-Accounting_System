// // controllers/journal_controller.go
// package controllers

// import (
// 	"time" // Tambahkan di bagian atas jika belum ada
// 	"net/http"

// 	"accounting-be/models"
// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"
// )

// // Ini yang sebelumnya hilang
// type JournalController struct {
// 	DB *gorm.DB
// }

// // Struktur format JSON yang diharapkan dari Frontend
// type JournalInput struct {
// 	Date        string `json:"date" binding:"required"`
// 	Description string `json:"description" binding:"required"`
// 	ReferenceNo string `json:"reference_no"`
// 	Entries     []struct {
// 		AccountCode string  `json:"account_code" binding:"required"`
// 		Debit       float64 `json:"debit"`
// 		Credit      float64 `json:"credit"`
// 	} `json:"entries" binding:"required,min=2"` // Minimal harus ada 2 baris (Debit & Kredit)
// }

// // GET /api/journals/mutations?account_code=111
// func (jc *JournalController) GetBankMutations(c *gin.Context) {
// 	accountCode := c.Query("account_code")
// 	if accountCode == "" {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Parameter account_code diperlukan"})
// 		return
// 	}

// 	// 1. Cari semua ID Jurnal yang melibatkan bank yang dipilih
// 	var journalIDs []uint
// 	jc.DB.Model(&models.JournalEntry{}).
// 		Where("account_code = ?", accountCode).
// 		Pluck("journal_id", &journalIDs)

// 	// Jika bank belum memiliki transaksi sama sekali
// 	if len(journalIDs) == 0 {
// 		c.JSON(http.StatusOK, gin.H{"status": "success", "data": []models.Journal{}})
// 		return
// 	}

// 	// 2. Tarik data Induk Jurnal, relasi Detail Baris (Entries), dan Nama Akunnya sekaligus
// 	var journals []models.Journal
// 	err := jc.DB.
// 		Preload("Entries").
// 		Preload("Entries.Account"). // Mengambil data relasi dari tabel accounts
// 		Where("id IN ?", journalIDs).
// 		Order("date DESC, id DESC"). // Urutkan dari transaksi terbaru
// 		Find(&journals).Error

// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data mutasi"})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data":   journals,
// 	})
// }

// // POST /api/journals
// func (jc *JournalController) CreateJournal(c *gin.Context) {
// 	var input JournalInput

// 	// 1. Validasi input JSON
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
// 		return
// 	}

// 	// 2. Validasi Akuntansi: Total Debit harus sama dengan Total Kredit
// 	var totalDebit, totalCredit float64
// 	for _, entry := range input.Entries {
// 		totalDebit += entry.Debit
// 		totalCredit += entry.Credit
// 	}
// 	if totalDebit != totalCredit {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Jurnal tidak seimbang (Total Debit != Total Kredit)"})
// 		return
// 	}

// 	// 3. Mulai Transaksi Database (GORM Transaction)
// 	// Jika salah satu gagal, seluruh proses akan di-rollback (dibatalkan)
// 	tx := jc.DB.Begin()

// 	parsedDate, _ := time.Parse("2006-01-02", input.Date)
	
// 	// Insert Header Jurnal
// 	journal := models.Journal{
// 		Date:        parsedDate,
// 		ReferenceNo: input.ReferenceNo,
// 		Description: input.Description,
// 	}

// 	if err := tx.Create(&journal).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan header jurnal"})
// 		return
// 	}

// 	// Insert Detail Entries
// 	for _, e := range input.Entries {
// 		entry := models.JournalEntry{
// 			JournalID:   journal.ID,
// 			AccountCode: e.AccountCode,
// 			Debit:       e.Debit,
// 			Credit:      e.Credit,
// 		}
// 		if err := tx.Create(&entry).Error; err != nil {
// 			tx.Rollback()
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan detail jurnal"})
// 			return
// 		}
// 	}

// 	// 4. Commit transaksi jika semuanya sukses
// 	tx.Commit()
// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "Jurnal berhasil disimpan",
// 	})
// }

// controllers/journal_controller.go
package controllers

import (
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"accounting-be/models"
)

type JournalController struct {
	DB *gorm.DB
}

type JournalInput struct {
	Date        string `json:"date" binding:"required"`
	Description string `json:"description" binding:"required"`
	ReferenceNo string `json:"reference_no"`
	Entries     []struct {
		AccountCode string  `json:"account_code" binding:"required"`
		Debit       float64 `json:"debit" binding:"gte=0"`
		Credit      float64 `json:"credit" binding:"gte=0"`
	} `json:"entries" binding:"required,min=2"`
}

type SaveReconciliationInput struct {
	AccountCode string `json:"account_code" binding:"required"`
	Month       string `json:"month" binding:"required"` // Format YYYY-MM
	EntryIDs    []uint `json:"entry_ids"`
}

type ReconciliationAdjustInput struct {
	Date           string  `json:"date" binding:"required"`
	BankCode       string  `json:"bank_code" binding:"required"`
	AdjAccountCode string  `json:"adj_account_code" binding:"required"`
	Type           string  `json:"type" binding:"required,oneof=in out"`
	Amount         float64 `json:"amount" binding:"required,gte=1"`
	Description    string  `json:"description" binding:"required"`
}

// Helper: ambil metadata akun (kompatibel baik kolom DB bernama `normal_balance` maupun `pos`)
type accountMeta struct {
	Code          string `json:"code"`
	Name          string `json:"name"`
	NormalBalance string `json:"normal_balance"`
}

func (jc *JournalController) getAccountMeta(code string) (*accountMeta, error) {
	balCol := "normal_balance"
	if !jc.DB.Migrator().HasColumn("accounts", "normal_balance") && jc.DB.Migrator().HasColumn("accounts", "pos") {
		balCol = "pos"
	}

	var meta accountMeta
	err := jc.DB.Table("accounts").
		Select(fmt.Sprintf("code, name, %s AS normal_balance", balCol)).
		Where("code = ?", code).
		Take(&meta).Error
	if err != nil {
		return nil, err
	}
	return &meta, nil
}

// =========================================================================
// 1. MUTASI REKENING BANK (GET /api/journals/mutations)
// =========================================================================
func (jc *JournalController) GetBankMutations(c *gin.Context) {
	accountCode := strings.TrimSpace(c.Query("account_code"))
	startDate := strings.TrimSpace(c.Query("start_date"))
	endDate := strings.TrimSpace(c.Query("end_date"))

	if accountCode == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Parameter account_code diperlukan"})
		return
	}

	var bank models.Account
	if err := jc.DB.Where("code = ?", accountCode).First(&bank).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Rekening bank tidak ditemukan"})
		return
	}

	// 1. Cari semua ID Jurnal unik yang memiliki mutasi pada akun dipilih
	var journalIDs []uint
	jc.DB.Model(&models.JournalEntry{}).
		Distinct("journal_id").
		Where("account_code = ?", accountCode).
		Pluck("journal_id", &journalIDs)

	var saldoAwal float64
	if startDate != "" {
		var sumRow struct {
			OpeningDebit  float64
			OpeningCredit float64
		}
		jc.DB.Table("journal_entries").
			Select("COALESCE(SUM(journal_entries.debit), 0) AS opening_debit, COALESCE(SUM(journal_entries.credit), 0) AS opening_credit").
			Joins("JOIN journals ON journals.id = journal_entries.journal_id").
			Where("journal_entries.account_code = ? AND DATE(journals.date) < ?", accountCode, startDate).
			Scan(&sumRow)

		saldoAwal = sumRow.OpeningDebit - sumRow.OpeningCredit
	}

	if len(journalIDs) == 0 {
		c.JSON(http.StatusOK, gin.H{
			"status":     "success",
			"bank":       bank,
			"saldo_awal": saldoAwal,
			"data":       []models.Journal{},
		})
		return
	}

	// 2. Tarik Induk Jurnal + Entries + Account secara kronologis (ASC)
	query := jc.DB.
		Preload("Entries", func(db *gorm.DB) *gorm.DB {
			return db.Order("id ASC")
		}).
		Preload("Entries.Account").
		Where("id IN ?", journalIDs)

	if startDate != "" {
		query = query.Where("DATE(date) >= ?", startDate)
	}
	if endDate != "" {
		query = query.Where("DATE(date) <= ?", endDate)
	}

	var journals []models.Journal
	if err := query.Order("date ASC, id ASC").Find(&journals).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data mutasi: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":     "success",
		"bank":       bank,
		"saldo_awal": saldoAwal,
		"data":       journals,
	})
}

// =========================================================================
// 2. SIMPAN JURNAL MANUAL BARU (POST /api/journals)
// =========================================================================
func (jc *JournalController) CreateJournal(c *gin.Context) {
	var input JournalInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	parsedDate, err := time.Parse("2006-01-02", input.Date)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format tanggal tidak valid (gunakan YYYY-MM-DD)."})
		return
	}

	// Validasi Akuntansi: Total Debit harus sama dengan Total Kredit & akun harus ada
	var totalDebit, totalCredit float64
	for _, entry := range input.Entries {
		var accCount int64
		jc.DB.Model(&models.Account{}).Where("code = ?", entry.AccountCode).Count(&accCount)
		if accCount == 0 {
			c.JSON(http.StatusUnprocessableEntity, gin.H{
				"error": fmt.Sprintf("Nomor akun %s tidak ditemukan di Chart of Accounts.", entry.AccountCode),
			})
			return
		}
		totalDebit += entry.Debit
		totalCredit += entry.Credit
	}

	if totalDebit <= 0 || math.Abs(totalDebit-totalCredit) > 0.009 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal: Total Debit harus sama dengan Total Kredit!"})
		return
	}

	tx := jc.DB.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memulai transaksi database."})
		return
	}

	journal := models.Journal{
		Date:        parsedDate,
		ReferenceNo: strings.TrimSpace(input.ReferenceNo),
		Description: strings.TrimSpace(input.Description),
	}

	if err := tx.Create(&journal).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan header jurnal: " + err.Error()})
		return
	}

	for _, e := range input.Entries {
		if e.Debit > 0 || e.Credit > 0 {
			entry := models.JournalEntry{
				JournalID:   journal.ID,
				AccountCode: e.AccountCode,
				Debit:       e.Debit,
				Credit:      e.Credit,
			}
			if err := tx.Create(&entry).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan detail jurnal: " + err.Error()})
				return
			}
		}
	}

	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyelesaikan transaksi jurnal: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": "Jurnal Manual berhasil disimpan.",
		"data":    journal,
	})
}

// =========================================================================
// 3. BUKU BESAR / GENERAL LEDGER (GET /api/journals/ledger)
// =========================================================================
func (jc *JournalController) GetGeneralLedger(c *gin.Context) {
	accountCode := strings.TrimSpace(c.Query("account_code"))

	now := time.Now()
	defaultStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02")
	defaultEnd := time.Date(now.Year(), now.Month()+1, 0, 0, 0, 0, 0, now.Location()).Format("2006-01-02")

	startDate := strings.TrimSpace(c.DefaultQuery("start_date", defaultStart))
	endDate := strings.TrimSpace(c.DefaultQuery("end_date", defaultEnd))

	if accountCode == "" {
		c.JSON(http.StatusOK, gin.H{
			"status":            "success",
			"account":           nil,
			"start_date":        startDate,
			"end_date":          endDate,
			"beginning_balance": 0,
			"entries":           []interface{}{},
		})
		return
	}

	selectedAcc, err := jc.getAccountMeta(accountCode)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Akun CoA tidak ditemukan."})
		return
	}

	// A. Hitung Saldo Awal (semua transaksi SEBELUM start_date)
	var prevSum struct {
		TotalDebit  float64
		TotalCredit float64
	}
	jc.DB.Table("journal_entries").
		Select("COALESCE(SUM(journal_entries.debit), 0) AS total_debit, COALESCE(SUM(journal_entries.credit), 0) AS total_credit").
		Joins("JOIN journals ON journals.id = journal_entries.journal_id").
		Where("journal_entries.account_code = ? AND DATE(journals.date) < ?", accountCode, startDate).
		Scan(&prevSum)

	beginningBalance := prevSum.TotalDebit - prevSum.TotalCredit
	if strings.ToUpper(selectedAcc.NormalBalance) == "K" {
		beginningBalance = prevSum.TotalCredit - prevSum.TotalDebit
	}

	// B. Ambil Mutasi Periode Berjalan (antara start_date & end_date), urut tanggal & ID jurnal ASC
	type LedgerEntryRow struct {
		ID          uint    `json:"id"`
		JournalID   uint    `json:"journal_id"`
		Date        string  `json:"date"`
		ReferenceNo string  `json:"reference_no"`
		Description string  `json:"description"`
		Debit       float64 `json:"debit"`
		Credit      float64 `json:"credit"`
	}

	entries := []LedgerEntryRow{}
	if err := jc.DB.Table("journal_entries").
		Select("journal_entries.id, journal_entries.journal_id, DATE_FORMAT(journals.date, '%Y-%m-%d') AS date, COALESCE(journals.reference_no, '') AS reference_no, journals.description, journal_entries.debit, journal_entries.credit").
		Joins("JOIN journals ON journals.id = journal_entries.journal_id").
		Where("journal_entries.account_code = ? AND DATE(journals.date) >= ? AND DATE(journals.date) <= ?", accountCode, startDate, endDate).
		Order("journals.date ASC, journals.id ASC, journal_entries.id ASC").
		Scan(&entries).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memuat mutasi Buku Besar: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":            "success",
		"account":           selectedAcc,
		"start_date":        startDate,
		"end_date":          endDate,
		"beginning_balance": beginningBalance,
		"entries":           entries,
	})
}

// =========================================================================
// 4. REKONSILIASI BANK (GET /api/journals/reconciliation)
// =========================================================================
func parseYearMonth(ym string) (int, int, error) {
	parts := strings.Split(strings.TrimSpace(ym), "-")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("format bulan harus YYYY-MM")
	}
	year, err1 := strconv.Atoi(parts[0])
	month, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || month < 1 || month > 12 {
		return 0, 0, fmt.Errorf("bulan atau tahun tidak valid")
	}
	return year, month, nil
}

func (jc *JournalController) GetReconciliation(c *gin.Context) {
	selectedBank := strings.TrimSpace(c.Query("account_code"))
	selectedMonth := strings.TrimSpace(c.DefaultQuery("month", time.Now().Format("2006-01")))

	type ReconEntryRow struct {
		ID           uint    `json:"id"`
		JournalID    uint    `json:"journal_id"`
		Date         string  `json:"date"`
		ReferenceNo  string  `json:"reference_no"`
		Description  string  `json:"description"`
		Debit        float64 `json:"debit"`
		Credit       float64 `json:"credit"`
		IsReconciled bool    `json:"is_reconciled"`
	}

	if selectedBank == "" {
		c.JSON(http.StatusOK, gin.H{
			"status":               "success",
			"month":                selectedMonth,
			"system_balance":       0,
			"beginning_reconciled": 0,
			"entries":              []ReconEntryRow{},
		})
		return
	}

	year, month, err := parseYearMonth(selectedMonth)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	startOfMonth := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.Local).Format("2006-01-02")
	endOfMonth := time.Date(year, time.Month(month)+1, 0, 0, 0, 0, 0, time.Local).Format("2006-01-02")

	// 1. Transaksi khusus di bulan yang dipilih
	entries := []ReconEntryRow{}
	if err := jc.DB.Table("journal_entries").
		Select("journal_entries.id, journal_entries.journal_id, DATE_FORMAT(journals.date, '%Y-%m-%d') AS date, COALESCE(journals.reference_no, '') AS reference_no, journals.description, journal_entries.debit, journal_entries.credit, journal_entries.is_reconciled").
		Joins("JOIN journals ON journals.id = journal_entries.journal_id").
		Where("journal_entries.account_code = ? AND YEAR(journals.date) = ? AND MONTH(journals.date) = ?", selectedBank, year, month).
		Order("journals.date ASC, journals.id ASC, journal_entries.id ASC").
		Scan(&entries).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memuat data rekonsiliasi: " + err.Error()})
		return
	}

	// 2. Total Saldo Sistem ERP sampai akhir bulan pilihan
	var systemBalance float64
	jc.DB.Table("journal_entries").
		Select("COALESCE(SUM(journal_entries.debit) - SUM(journal_entries.credit), 0)").
		Joins("JOIN journals ON journals.id = journal_entries.journal_id").
		Where("journal_entries.account_code = ? AND DATE(journals.date) <= ?", selectedBank, endOfMonth).
		Scan(&systemBalance)

	// 3. Saldo Awal Pencocokan (sudah reconciled sebelum awal bulan pilihan)
	var beginningReconciled float64
	jc.DB.Table("journal_entries").
		Select("COALESCE(SUM(journal_entries.debit) - SUM(journal_entries.credit), 0)").
		Joins("JOIN journals ON journals.id = journal_entries.journal_id").
		Where("journal_entries.account_code = ? AND journal_entries.is_reconciled = ? AND DATE(journals.date) < ?", selectedBank, true, startOfMonth).
		Scan(&beginningReconciled)

	c.JSON(http.StatusOK, gin.H{
		"status":               "success",
		"account_code":         selectedBank,
		"month":                selectedMonth,
		"system_balance":       systemBalance,
		"beginning_reconciled": beginningReconciled,
		"entries":              entries,
	})
}

// =========================================================================
// 5. SIMPAN HASIL REKONSILIASI (POST /api/journals/reconciliation/save)
// =========================================================================
func (jc *JournalController) SaveReconciliation(c *gin.Context) {
	var input SaveReconciliationInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data rekonsiliasi tidak valid: " + err.Error()})
		return
	}

	year, month, err := parseYearMonth(input.Month)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var accCount int64
	jc.DB.Model(&models.Account{}).Where("code = ?", input.AccountCode).Count(&accCount)
	if accCount == 0 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "Akun kas/bank tidak ditemukan."})
		return
	}

	tx := jc.DB.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memulai transaksi database."})
		return
	}

	// 1. Reset status rekonsiliasi untuk semua transaksi rekening ini di bulan pilihan
	var monthEntryIDs []uint
	if err := tx.Table("journal_entries").
		Joins("JOIN journals ON journals.id = journal_entries.journal_id").
		Where("journal_entries.account_code = ? AND YEAR(journals.date) = ? AND MONTH(journals.date) = ?", input.AccountCode, year, month).
		Pluck("journal_entries.id", &monthEntryIDs).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membaca transaksi bulan ini."})
		return
	}

	if len(monthEntryIDs) > 0 {
		if err := tx.Model(&models.JournalEntry{}).
			Where("id IN ?", monthEntryIDs).
			Update("is_reconciled", false).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mereset status rekonsiliasi."})
			return
		}
	}

	// 2. Centang kembali (Reconcile) khusus ID yang dikirim dari form (dan valid di bulan ini)
	if len(input.EntryIDs) > 0 && len(monthEntryIDs) > 0 {
		if err := tx.Model(&models.JournalEntry{}).
			Where("id IN ? AND id IN ?", input.EntryIDs, monthEntryIDs).
			Update("is_reconciled", true).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan status rekonsiliasi."})
			return
		}
	}

	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyelesaikan transaksi rekonsiliasi: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Hebat! Data Rekonsiliasi Bank bulan ini berhasil dicocokkan dan disimpan.",
	})
}

// =========================================================================
// 6. PENYESUAIAN CEPAT ADMIN / BUNGA BANK (POST /api/journals/reconciliation/adjust)
// =========================================================================
func (jc *JournalController) ReconciliationAdjust(c *gin.Context) {
	var input ReconciliationAdjustInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data penyesuaian tidak valid: " + err.Error()})
		return
	}

	parsedDate, err := time.Parse("2006-01-02", input.Date)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format tanggal tidak valid (gunakan YYYY-MM-DD)."})
		return
	}

	var bankCount, adjAccCount int64
	jc.DB.Model(&models.Account{}).Where("code = ?", input.BankCode).Count(&bankCount)
	jc.DB.Model(&models.Account{}).Where("code = ?", input.AdjAccountCode).Count(&adjAccCount)
	if bankCount == 0 || adjAccCount == 0 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "Akun Bank atau Akun Lawan tidak ditemukan di Chart of Accounts."})
		return
	}

	tx := jc.DB.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memulai transaksi database."})
		return
	}

	jCode := fmt.Sprintf("ADJ-BNK-%s%s", parsedDate.Format("20060102"), time.Now().Format("150405"))
	journal := models.Journal{
		Date:        parsedDate,
		Description: "[Rekonsiliasi] " + strings.TrimSpace(input.Description),
		ReferenceNo: jCode,
	}

	if err := tx.Create(&journal).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat jurnal penyesuaian: " + err.Error()})
		return
	}

	// Baris akun Bank otomatis berstatus is_reconciled = true
	if input.Type == "in" {
		if err := tx.Create(&models.JournalEntry{
			JournalID:    journal.ID,
			AccountCode:  input.BankCode,
			Debit:        input.Amount,
			Credit:       0,
			IsReconciled: true,
		}).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat debit bank."})
			return
		}
		if err := tx.Create(&models.JournalEntry{
			JournalID:    journal.ID,
			AccountCode:  input.AdjAccountCode,
			Debit:        0,
			Credit:       input.Amount,
			IsReconciled: false,
		}).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat kredit pendapatan."})
			return
		}
	} else {
		if err := tx.Create(&models.JournalEntry{
			JournalID:    journal.ID,
			AccountCode:  input.AdjAccountCode,
			Debit:        input.Amount,
			Credit:       0,
			IsReconciled: false,
		}).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat debit beban."})
			return
		}
		if err := tx.Create(&models.JournalEntry{
			JournalID:    journal.ID,
			AccountCode:  input.BankCode,
			Debit:        0,
			Credit:       input.Amount,
			IsReconciled: true,
		}).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat kredit bank."})
			return
		}
	}

	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyelesaikan transaksi penyesuaian: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": "Jurnal Penyesuaian berhasil ditambahkan dan otomatis terekonsiliasi.",
		"data":    journal,
	})
}