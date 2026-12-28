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
// package controllers

// import (
// 	"fmt"
// 	"math"
// 	"net/http"
// 	"strconv"
// 	"strings"
// 	"time"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"

// 	"accounting-be/models"
// )

// type JournalController struct {
// 	DB *gorm.DB
// }

// type JournalInput struct {
// 	Date        string `json:"date" binding:"required"`
// 	Description string `json:"description" binding:"required"`
// 	ReferenceNo string `json:"reference_no"`
// 	Entries     []struct {
// 		AccountCode string  `json:"account_code" binding:"required"`
// 		Debit       float64 `json:"debit" binding:"gte=0"`
// 		Credit      float64 `json:"credit" binding:"gte=0"`
// 	} `json:"entries" binding:"required,min=2"`
// }

// type SaveReconciliationInput struct {
// 	AccountCode string `json:"account_code" binding:"required"`
// 	Month       string `json:"month" binding:"required"` // Format YYYY-MM
// 	EntryIDs    []uint `json:"entry_ids"`
// }

// type ReconciliationAdjustInput struct {
// 	Date           string  `json:"date" binding:"required"`
// 	BankCode       string  `json:"bank_code" binding:"required"`
// 	AdjAccountCode string  `json:"adj_account_code" binding:"required"`
// 	Type           string  `json:"type" binding:"required,oneof=in out"`
// 	Amount         float64 `json:"amount" binding:"required,gte=1"`
// 	Description    string  `json:"description" binding:"required"`
// }

// // Helper: ambil metadata akun (kompatibel baik kolom DB bernama `normal_balance` maupun `pos`)
// type accountMeta struct {
// 	Code          string `json:"code"`
// 	Name          string `json:"name"`
// 	NormalBalance string `json:"normal_balance"`
// }

// func (jc *JournalController) getAccountMeta(code string) (*accountMeta, error) {
// 	balCol := "normal_balance"
// 	if !jc.DB.Migrator().HasColumn("accounts", "normal_balance") && jc.DB.Migrator().HasColumn("accounts", "pos") {
// 		balCol = "pos"
// 	}

// 	var meta accountMeta
// 	err := jc.DB.Table("accounts").
// 		Select(fmt.Sprintf("code, name, %s AS normal_balance", balCol)).
// 		Where("code = ?", code).
// 		Take(&meta).Error
// 	if err != nil {
// 		return nil, err
// 	}
// 	return &meta, nil
// }

// // =========================================================================
// // 1. MUTASI REKENING BANK (GET /api/journals/mutations)
// // =========================================================================
// func (jc *JournalController) GetBankMutations(c *gin.Context) {
// 	accountCode := strings.TrimSpace(c.Query("account_code"))
// 	startDate := strings.TrimSpace(c.Query("start_date"))
// 	endDate := strings.TrimSpace(c.Query("end_date"))

// 	if accountCode == "" {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Parameter account_code diperlukan"})
// 		return
// 	}

// 	var bank models.Account
// 	if err := jc.DB.Where("code = ?", accountCode).First(&bank).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Rekening bank tidak ditemukan"})
// 		return
// 	}

// 	// 1. Cari semua ID Jurnal unik yang memiliki mutasi pada akun dipilih
// 	var journalIDs []uint
// 	jc.DB.Model(&models.JournalEntry{}).
// 		Distinct("journal_id").
// 		Where("account_code = ?", accountCode).
// 		Pluck("journal_id", &journalIDs)

// 	var saldoAwal float64
// 	if startDate != "" {
// 		var sumRow struct {
// 			OpeningDebit  float64
// 			OpeningCredit float64
// 		}
// 		jc.DB.Table("journal_entries").
// 			Select("COALESCE(SUM(journal_entries.debit), 0) AS opening_debit, COALESCE(SUM(journal_entries.credit), 0) AS opening_credit").
// 			Joins("JOIN journals ON journals.id = journal_entries.journal_id").
// 			Where("journal_entries.account_code = ? AND DATE(journals.date) < ?", accountCode, startDate).
// 			Scan(&sumRow)

// 		saldoAwal = sumRow.OpeningDebit - sumRow.OpeningCredit
// 	}

// 	if len(journalIDs) == 0 {
// 		c.JSON(http.StatusOK, gin.H{
// 			"status":     "success",
// 			"bank":       bank,
// 			"saldo_awal": saldoAwal,
// 			"data":       []models.Journal{},
// 		})
// 		return
// 	}

// 	// 2. Tarik Induk Jurnal + Entries + Account secara kronologis (ASC)
// 	query := jc.DB.
// 		Preload("Entries", func(db *gorm.DB) *gorm.DB {
// 			return db.Order("id ASC")
// 		}).
// 		Preload("Entries.Account").
// 		Where("id IN ?", journalIDs)

// 	if startDate != "" {
// 		query = query.Where("DATE(date) >= ?", startDate)
// 	}
// 	if endDate != "" {
// 		query = query.Where("DATE(date) <= ?", endDate)
// 	}

// 	var journals []models.Journal
// 	if err := query.Order("date ASC, id ASC").Find(&journals).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data mutasi: " + err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":     "success",
// 		"bank":       bank,
// 		"saldo_awal": saldoAwal,
// 		"data":       journals,
// 	})
// }

// // =========================================================================
// // 2. SIMPAN JURNAL MANUAL BARU (POST /api/journals)
// // =========================================================================
// func (jc *JournalController) CreateJournal(c *gin.Context) {
// 	var input JournalInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
// 		return
// 	}

// 	parsedDate, err := time.Parse("2006-01-02", input.Date)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format tanggal tidak valid (gunakan YYYY-MM-DD)."})
// 		return
// 	}

// 	// Validasi Akuntansi: Total Debit harus sama dengan Total Kredit & akun harus ada
// 	var totalDebit, totalCredit float64
// 	for _, entry := range input.Entries {
// 		var accCount int64
// 		jc.DB.Model(&models.Account{}).Where("code = ?", entry.AccountCode).Count(&accCount)
// 		if accCount == 0 {
// 			c.JSON(http.StatusUnprocessableEntity, gin.H{
// 				"error": fmt.Sprintf("Nomor akun %s tidak ditemukan di Chart of Accounts.", entry.AccountCode),
// 			})
// 			return
// 		}
// 		totalDebit += entry.Debit
// 		totalCredit += entry.Credit
// 	}

// 	if totalDebit <= 0 || math.Abs(totalDebit-totalCredit) > 0.009 {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal: Total Debit harus sama dengan Total Kredit!"})
// 		return
// 	}

// 	tx := jc.DB.Begin()
// 	if tx.Error != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memulai transaksi database."})
// 		return
// 	}

// 	journal := models.Journal{
// 		Date:        parsedDate,
// 		ReferenceNo: strings.TrimSpace(input.ReferenceNo),
// 		Description: strings.TrimSpace(input.Description),
// 	}

// 	if err := tx.Create(&journal).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan header jurnal: " + err.Error()})
// 		return
// 	}

// 	for _, e := range input.Entries {
// 		if e.Debit > 0 || e.Credit > 0 {
// 			entry := models.JournalEntry{
// 				JournalID:   journal.ID,
// 				AccountCode: e.AccountCode,
// 				Debit:       e.Debit,
// 				Credit:      e.Credit,
// 			}
// 			if err := tx.Create(&entry).Error; err != nil {
// 				tx.Rollback()
// 				c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan detail jurnal: " + err.Error()})
// 				return
// 			}
// 		}
// 	}

// 	if err := tx.Commit().Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyelesaikan transaksi jurnal: " + err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusCreated, gin.H{
// 		"status":  "success",
// 		"message": "Jurnal Manual berhasil disimpan.",
// 		"data":    journal,
// 	})
// }

// // =========================================================================
// // 3. BUKU BESAR / GENERAL LEDGER (GET /api/journals/ledger)
// // =========================================================================
// func (jc *JournalController) GetGeneralLedger(c *gin.Context) {
// 	accountCode := strings.TrimSpace(c.Query("account_code"))

// 	now := time.Now()
// 	defaultStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02")
// 	defaultEnd := time.Date(now.Year(), now.Month()+1, 0, 0, 0, 0, 0, now.Location()).Format("2006-01-02")

// 	startDate := strings.TrimSpace(c.DefaultQuery("start_date", defaultStart))
// 	endDate := strings.TrimSpace(c.DefaultQuery("end_date", defaultEnd))

// 	if accountCode == "" {
// 		c.JSON(http.StatusOK, gin.H{
// 			"status":            "success",
// 			"account":           nil,
// 			"start_date":        startDate,
// 			"end_date":          endDate,
// 			"beginning_balance": 0,
// 			"entries":           []interface{}{},
// 		})
// 		return
// 	}

// 	selectedAcc, err := jc.getAccountMeta(accountCode)
// 	if err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Akun CoA tidak ditemukan."})
// 		return
// 	}

// 	// A. Hitung Saldo Awal (semua transaksi SEBELUM start_date)
// 	var prevSum struct {
// 		TotalDebit  float64
// 		TotalCredit float64
// 	}
// 	jc.DB.Table("journal_entries").
// 		Select("COALESCE(SUM(journal_entries.debit), 0) AS total_debit, COALESCE(SUM(journal_entries.credit), 0) AS total_credit").
// 		Joins("JOIN journals ON journals.id = journal_entries.journal_id").
// 		Where("journal_entries.account_code = ? AND DATE(journals.date) < ?", accountCode, startDate).
// 		Scan(&prevSum)

// 	beginningBalance := prevSum.TotalDebit - prevSum.TotalCredit
// 	if strings.ToUpper(selectedAcc.NormalBalance) == "K" {
// 		beginningBalance = prevSum.TotalCredit - prevSum.TotalDebit
// 	}

// 	// B. Ambil Mutasi Periode Berjalan (antara start_date & end_date), urut tanggal & ID jurnal ASC
// 	type LedgerEntryRow struct {
// 		ID          uint    `json:"id"`
// 		JournalID   uint    `json:"journal_id"`
// 		Date        string  `json:"date"`
// 		ReferenceNo string  `json:"reference_no"`
// 		Description string  `json:"description"`
// 		Debit       float64 `json:"debit"`
// 		Credit      float64 `json:"credit"`
// 	}

// 	entries := []LedgerEntryRow{}
// 	if err := jc.DB.Table("journal_entries").
// 		Select("journal_entries.id, journal_entries.journal_id, DATE_FORMAT(journals.date, '%Y-%m-%d') AS date, COALESCE(journals.reference_no, '') AS reference_no, journals.description, journal_entries.debit, journal_entries.credit").
// 		Joins("JOIN journals ON journals.id = journal_entries.journal_id").
// 		Where("journal_entries.account_code = ? AND DATE(journals.date) >= ? AND DATE(journals.date) <= ?", accountCode, startDate, endDate).
// 		Order("journals.date ASC, journals.id ASC, journal_entries.id ASC").
// 		Scan(&entries).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memuat mutasi Buku Besar: " + err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":            "success",
// 		"account":           selectedAcc,
// 		"start_date":        startDate,
// 		"end_date":          endDate,
// 		"beginning_balance": beginningBalance,
// 		"entries":           entries,
// 	})
// }

// // =========================================================================
// // 4. REKONSILIASI BANK (GET /api/journals/reconciliation)
// // =========================================================================
// func parseYearMonth(ym string) (int, int, error) {
// 	parts := strings.Split(strings.TrimSpace(ym), "-")
// 	if len(parts) != 2 {
// 		return 0, 0, fmt.Errorf("format bulan harus YYYY-MM")
// 	}
// 	year, err1 := strconv.Atoi(parts[0])
// 	month, err2 := strconv.Atoi(parts[1])
// 	if err1 != nil || err2 != nil || month < 1 || month > 12 {
// 		return 0, 0, fmt.Errorf("bulan atau tahun tidak valid")
// 	}
// 	return year, month, nil
// }

// func (jc *JournalController) GetReconciliation(c *gin.Context) {
// 	selectedBank := strings.TrimSpace(c.Query("account_code"))
// 	selectedMonth := strings.TrimSpace(c.DefaultQuery("month", time.Now().Format("2006-01")))

// 	type ReconEntryRow struct {
// 		ID           uint    `json:"id"`
// 		JournalID    uint    `json:"journal_id"`
// 		Date         string  `json:"date"`
// 		ReferenceNo  string  `json:"reference_no"`
// 		Description  string  `json:"description"`
// 		Debit        float64 `json:"debit"`
// 		Credit       float64 `json:"credit"`
// 		IsReconciled bool    `json:"is_reconciled"`
// 	}

// 	if selectedBank == "" {
// 		c.JSON(http.StatusOK, gin.H{
// 			"status":               "success",
// 			"month":                selectedMonth,
// 			"system_balance":       0,
// 			"beginning_reconciled": 0,
// 			"entries":              []ReconEntryRow{},
// 		})
// 		return
// 	}

// 	year, month, err := parseYearMonth(selectedMonth)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
// 		return
// 	}

// 	startOfMonth := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.Local).Format("2006-01-02")
// 	endOfMonth := time.Date(year, time.Month(month)+1, 0, 0, 0, 0, 0, time.Local).Format("2006-01-02")

// 	// 1. Transaksi khusus di bulan yang dipilih
// 	entries := []ReconEntryRow{}
// 	if err := jc.DB.Table("journal_entries").
// 		Select("journal_entries.id, journal_entries.journal_id, DATE_FORMAT(journals.date, '%Y-%m-%d') AS date, COALESCE(journals.reference_no, '') AS reference_no, journals.description, journal_entries.debit, journal_entries.credit, journal_entries.is_reconciled").
// 		Joins("JOIN journals ON journals.id = journal_entries.journal_id").
// 		Where("journal_entries.account_code = ? AND YEAR(journals.date) = ? AND MONTH(journals.date) = ?", selectedBank, year, month).
// 		Order("journals.date ASC, journals.id ASC, journal_entries.id ASC").
// 		Scan(&entries).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memuat data rekonsiliasi: " + err.Error()})
// 		return
// 	}

// 	// 2. Total Saldo Sistem ERP sampai akhir bulan pilihan
// 	var systemBalance float64
// 	jc.DB.Table("journal_entries").
// 		Select("COALESCE(SUM(journal_entries.debit) - SUM(journal_entries.credit), 0)").
// 		Joins("JOIN journals ON journals.id = journal_entries.journal_id").
// 		Where("journal_entries.account_code = ? AND DATE(journals.date) <= ?", selectedBank, endOfMonth).
// 		Scan(&systemBalance)

// 	// 3. Saldo Awal Pencocokan (sudah reconciled sebelum awal bulan pilihan)
// 	var beginningReconciled float64
// 	jc.DB.Table("journal_entries").
// 		Select("COALESCE(SUM(journal_entries.debit) - SUM(journal_entries.credit), 0)").
// 		Joins("JOIN journals ON journals.id = journal_entries.journal_id").
// 		Where("journal_entries.account_code = ? AND journal_entries.is_reconciled = ? AND DATE(journals.date) < ?", selectedBank, true, startOfMonth).
// 		Scan(&beginningReconciled)

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":               "success",
// 		"account_code":         selectedBank,
// 		"month":                selectedMonth,
// 		"system_balance":       systemBalance,
// 		"beginning_reconciled": beginningReconciled,
// 		"entries":              entries,
// 	})
// }

// // =========================================================================
// // 5. SIMPAN HASIL REKONSILIASI (POST /api/journals/reconciliation/save)
// // =========================================================================
// func (jc *JournalController) SaveReconciliation(c *gin.Context) {
// 	var input SaveReconciliationInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Data rekonsiliasi tidak valid: " + err.Error()})
// 		return
// 	}

// 	year, month, err := parseYearMonth(input.Month)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
// 		return
// 	}

// 	var accCount int64
// 	jc.DB.Model(&models.Account{}).Where("code = ?", input.AccountCode).Count(&accCount)
// 	if accCount == 0 {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "Akun kas/bank tidak ditemukan."})
// 		return
// 	}

// 	tx := jc.DB.Begin()
// 	if tx.Error != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memulai transaksi database."})
// 		return
// 	}

// 	// 1. Reset status rekonsiliasi untuk semua transaksi rekening ini di bulan pilihan
// 	var monthEntryIDs []uint
// 	if err := tx.Table("journal_entries").
// 		Joins("JOIN journals ON journals.id = journal_entries.journal_id").
// 		Where("journal_entries.account_code = ? AND YEAR(journals.date) = ? AND MONTH(journals.date) = ?", input.AccountCode, year, month).
// 		Pluck("journal_entries.id", &monthEntryIDs).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membaca transaksi bulan ini."})
// 		return
// 	}

// 	if len(monthEntryIDs) > 0 {
// 		if err := tx.Model(&models.JournalEntry{}).
// 			Where("id IN ?", monthEntryIDs).
// 			Update("is_reconciled", false).Error; err != nil {
// 			tx.Rollback()
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mereset status rekonsiliasi."})
// 			return
// 		}
// 	}

// 	// 2. Centang kembali (Reconcile) khusus ID yang dikirim dari form (dan valid di bulan ini)
// 	if len(input.EntryIDs) > 0 && len(monthEntryIDs) > 0 {
// 		if err := tx.Model(&models.JournalEntry{}).
// 			Where("id IN ? AND id IN ?", input.EntryIDs, monthEntryIDs).
// 			Update("is_reconciled", true).Error; err != nil {
// 			tx.Rollback()
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan status rekonsiliasi."})
// 			return
// 		}
// 	}

// 	if err := tx.Commit().Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyelesaikan transaksi rekonsiliasi: " + err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "Hebat! Data Rekonsiliasi Bank bulan ini berhasil dicocokkan dan disimpan.",
// 	})
// }

// // =========================================================================
// // 6. PENYESUAIAN CEPAT ADMIN / BUNGA BANK (POST /api/journals/reconciliation/adjust)
// // =========================================================================
// func (jc *JournalController) ReconciliationAdjust(c *gin.Context) {
// 	var input ReconciliationAdjustInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Data penyesuaian tidak valid: " + err.Error()})
// 		return
// 	}

// 	parsedDate, err := time.Parse("2006-01-02", input.Date)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format tanggal tidak valid (gunakan YYYY-MM-DD)."})
// 		return
// 	}

// 	var bankCount, adjAccCount int64
// 	jc.DB.Model(&models.Account{}).Where("code = ?", input.BankCode).Count(&bankCount)
// 	jc.DB.Model(&models.Account{}).Where("code = ?", input.AdjAccountCode).Count(&adjAccCount)
// 	if bankCount == 0 || adjAccCount == 0 {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "Akun Bank atau Akun Lawan tidak ditemukan di Chart of Accounts."})
// 		return
// 	}

// 	tx := jc.DB.Begin()
// 	if tx.Error != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memulai transaksi database."})
// 		return
// 	}

// 	jCode := fmt.Sprintf("ADJ-BNK-%s%s", parsedDate.Format("20060102"), time.Now().Format("150405"))
// 	journal := models.Journal{
// 		Date:        parsedDate,
// 		Description: "[Rekonsiliasi] " + strings.TrimSpace(input.Description),
// 		ReferenceNo: jCode,
// 	}

// 	if err := tx.Create(&journal).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat jurnal penyesuaian: " + err.Error()})
// 		return
// 	}

// 	// Baris akun Bank otomatis berstatus is_reconciled = true
// 	if input.Type == "in" {
// 		if err := tx.Create(&models.JournalEntry{
// 			JournalID:    journal.ID,
// 			AccountCode:  input.BankCode,
// 			Debit:        input.Amount,
// 			Credit:       0,
// 			IsReconciled: true,
// 		}).Error; err != nil {
// 			tx.Rollback()
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat debit bank."})
// 			return
// 		}
// 		if err := tx.Create(&models.JournalEntry{
// 			JournalID:    journal.ID,
// 			AccountCode:  input.AdjAccountCode,
// 			Debit:        0,
// 			Credit:       input.Amount,
// 			IsReconciled: false,
// 		}).Error; err != nil {
// 			tx.Rollback()
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat kredit pendapatan."})
// 			return
// 		}
// 	} else {
// 		if err := tx.Create(&models.JournalEntry{
// 			JournalID:    journal.ID,
// 			AccountCode:  input.AdjAccountCode,
// 			Debit:        input.Amount,
// 			Credit:       0,
// 			IsReconciled: false,
// 		}).Error; err != nil {
// 			tx.Rollback()
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat debit beban."})
// 			return
// 		}
// 		if err := tx.Create(&models.JournalEntry{
// 			JournalID:    journal.ID,
// 			AccountCode:  input.BankCode,
// 			Debit:        0,
// 			Credit:       input.Amount,
// 			IsReconciled: true,
// 		}).Error; err != nil {
// 			tx.Rollback()
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat kredit bank."})
// 			return
// 		}
// 	}

// 	if err := tx.Commit().Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyelesaikan transaksi penyesuaian: " + err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusCreated, gin.H{
// 		"status":  "success",
// 		"message": "Jurnal Penyesuaian berhasil ditambahkan dan otomatis terekonsiliasi.",
// 		"data":    journal,
// 	})
// }

// controllers/journal_controller.go
package controllers

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"html"
	"math"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"accounting-be/models"
)

type JournalController struct {
	DB *gorm.DB

	cacheMu  sync.RWMutex
	cacheVer int64
	cacheMap map[string]*journalCacheEntry
}

const journalModuleName = "Kas & Bank"

var (
	reSJ  = regexp.MustCompile(`(?i)/SJ/`)
	reGKP = regexp.MustCompile(`(?i)/GKP/`)
	reSO  = regexp.MustCompile(`(?i)/SO/`)
	rePI  = regexp.MustCompile(`(?i)/PI/`)
	rePO  = regexp.MustCompile(`(?i)/PO/`)
	reRET = regexp.MustCompile(`(?i)/RET/`)
	reSafeFilename = regexp.MustCompile(`[^A-Za-z0-9_\-]`)
)

type journalCacheEntry struct {
	data      gin.H
	expiresAt time.Time
}

type JournalEntryInput struct {
	AccountCode string  `json:"account_code" binding:"required"`
	Debit       float64 `json:"debit" binding:"gte=0"`
	Credit      float64 `json:"credit" binding:"gte=0"`
}

type JournalInput struct {
	Date        string              `json:"date" binding:"required"`
	Description string              `json:"description" binding:"required,max=500"`
	ReferenceNo string              `json:"reference_no" binding:"omitempty,max=100"`
	IsMemorial  bool                `json:"is_memorial"`
	Entries     []JournalEntryInput `json:"entries" binding:"required,min=2,dive"`
}

type SaveReconciliationInput struct {
	AccountCode string `json:"account_code" binding:"required"`
	Month       string `json:"month" binding:"required"` // YYYY-MM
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

type journalLockInfo struct {
	IsLocked     bool
	IsReconciled bool
	SourceModule string
	LockReason   *string
}

type accountMeta struct {
	Code          string `json:"code"`
	Name          string `json:"name"`
	NormalBalance string `json:"normal_balance"`
}

func (jc *JournalController) clearRelatedCaches() {
	jc.cacheMu.Lock()
	jc.cacheVer++
	jc.cacheMap = make(map[string]*journalCacheEntry)
	jc.cacheMu.Unlock()
}

func (jc *JournalController) getCache(suffix string, refresh bool) (gin.H, string, bool) {
	jc.cacheMu.RLock()
	key := fmt.Sprintf("api_web_journals_v%d_%s", jc.cacheVer, suffix)
	if !refresh && jc.cacheMap != nil {
		if entry, ok := jc.cacheMap[key]; ok && time.Now().Before(entry.expiresAt) {
			data := entry.data
			jc.cacheMu.RUnlock()
			return data, key, true
		}
	}
	jc.cacheMu.RUnlock()
	return nil, key, false
}

func (jc *JournalController) setCache(key string, data gin.H) {
	jc.cacheMu.Lock()
	if jc.cacheMap == nil {
		jc.cacheMap = make(map[string]*journalCacheEntry)
	}
	jc.cacheMap[key] = &journalCacheEntry{
		data:      data,
		expiresAt: time.Now().Add(60 * time.Second),
	}
	jc.cacheMu.Unlock()
}

func (jc *JournalController) canAction(c *gin.Context, action string) bool {
	role := ""
	if r, exists := c.Get("role"); exists {
		role = fmt.Sprint(r)
	}
	if role == "" {
		return true
	}
	rolePerms := getCachedRolePermissions(jc.DB, false)
	if len(rolePerms) == 0 {
		return true
	}
	modPerms, ok := rolePerms[role]
	if !ok {
		return false
	}
	actions, ok := modPerms[journalModuleName]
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

func (jc *JournalController) inspectJournalLock(referenceNo string, entries []models.JournalEntry) journalLockInfo {
	ref := strings.TrimSpace(referenceNo)
	refUpper := strings.ToUpper(ref)

	isReconciled := false
	for _, e := range entries {
		if e.IsReconciled {
			isReconciled = true
			break
		}
	}

	moduleSource := ""
	moduleMenu := ""

	switch {
	case reSJ.MatchString(ref):
		moduleSource = "Pengiriman Penjualan (Surat Jalan)"
		moduleMenu = "Pengiriman Penjualan"
	case reGKP.MatchString(ref):
		moduleSource = "Pembayaran Tagihan Penjualan"
		moduleMenu = "Tagihan Penjualan"
	case reSO.MatchString(ref) || strings.HasPrefix(refUpper, "SO-"):
		moduleSource = "Pesanan Penjualan (SO)"
		moduleMenu = "Pesanan Penjualan"
	case rePI.MatchString(ref):
		moduleSource = "Pembayaran Tagihan Pembelian"
		moduleMenu = "Tagihan Pembelian"
	case strings.HasPrefix(refUpper, "RCV-P-") || rePO.MatchString(ref) || strings.HasPrefix(refUpper, "PO-"):
		moduleSource = "Penerimaan / Pesanan Pembelian"
		moduleMenu = "Pengiriman / Pesanan Pembelian"
	case reRET.MatchString(ref) || strings.HasPrefix(refUpper, "RET-"):
		moduleSource = "Retur Penjualan / Pembelian"
		moduleMenu = "Pengiriman Penjualan / Pembelian"
	case strings.HasPrefix(refUpper, "EXP-") || strings.HasPrefix(refUpper, "PAY-EXP-"):
		moduleSource = "Pengeluaran Biaya (KBD)"
		moduleMenu = "Biaya & Pengeluaran"
	case strings.HasPrefix(refUpper, "IN-") || (strings.HasPrefix(refUpper, "ADJ-") && !strings.HasPrefix(refUpper, "ADJ-BNK-")):
		moduleSource = "Inventori (Barang Masuk / Keluar / Stock Opname)"
		moduleMenu = "Inventori"
	case strings.HasPrefix(refUpper, "PAYROLL-") || strings.HasPrefix(refUpper, "GAJI-") || strings.HasPrefix(refUpper, "PYR-"):
		moduleSource = "Penggajian Karyawan (Payroll)"
		moduleMenu = "Payroll / Penggajian"
	case strings.HasPrefix(refUpper, "DEPR-") || strings.HasPrefix(refUpper, "DEP-") || strings.HasPrefix(refUpper, "DPR-") || strings.HasPrefix(refUpper, "FA-") || strings.HasPrefix(refUpper, "AST-"):
		moduleSource = "Aset Tetap & Penyusutan"
		moduleMenu = "Aset Tetap"
	}

	if moduleSource != "" {
		reason := fmt.Sprintf("Terkunci: Jurnal otomatis dari modul %s. Untuk menjaga keakuratan angka & stok, ubah atau hapus transaksi dari menu %s.", moduleSource, moduleMenu)
		return journalLockInfo{
			IsLocked:     true,
			IsReconciled: isReconciled,
			SourceModule: moduleSource,
			LockReason:   &reason,
		}
	}

	if isReconciled {
		src := "Jurnal Manual / Memorial"
		if strings.HasPrefix(refUpper, "ADJ-BNK-") {
			src = "Penyesuaian Rekonsiliasi Bank"
		}
		reason := "Terkunci: Jurnal ini sudah dicocokkan (Terekonsiliasi) pada Rekonsiliasi Bank. Lepas centang rekonsiliasi terlebih dahulu jika ingin mengubah atau menghapus."
		return journalLockInfo{
			IsLocked:     true,
			IsReconciled: true,
			SourceModule: src,
			LockReason:   &reason,
		}
	}

	sourceLabel := "Jurnal Manual"
	if strings.HasPrefix(refUpper, "MEM-") || strings.HasPrefix(refUpper, "JU-") || strings.HasPrefix(refUpper, "OB-") {
		sourceLabel = "Jurnal Umum / Memorial"
	} else if strings.HasPrefix(refUpper, "ADJ-BNK-") {
		sourceLabel = "Penyesuaian Rekonsiliasi Bank"
	}

	return journalLockInfo{
		IsLocked:     false,
		IsReconciled: false,
		SourceModule: sourceLabel,
		LockReason:   nil,
	}
}

func sortEntriesDebitFirst(entries []models.JournalEntry) []models.JournalEntry {
	sorted := make([]models.JournalEntry, len(entries))
	copy(sorted, entries)
	sort.SliceStable(sorted, func(i, j int) bool {
		rank := func(e models.JournalEntry) int {
			if e.Debit > 0 {
				return 0
			}
			if e.Credit > 0 {
				return 1
			}
			return 2
		}
		ri, rj := rank(sorted[i]), rank(sorted[j])
		if ri != rj {
			return ri < rj
		}
		return sorted[i].ID < sorted[j].ID
	})
	return sorted
}

func (jc *JournalController) validateJournalEntries(rawEntries []JournalEntryInput) ([]JournalEntryInput, float64, float64, string) {
	var totalDebit, totalCredit float64
	validRows := make([]JournalEntryInput, 0, len(rawEntries))
	codeSet := make(map[string]bool)

	for _, entry := range rawEntries {
		code := strings.TrimSpace(entry.AccountCode)
		d := math.Round(entry.Debit*100) / 100
		cr := math.Round(entry.Credit*100) / 100

		if d > 0 && cr > 0 {
			return nil, 0, 0, "Gagal: Satu baris akun hanya boleh diisi Debit ATAU Kredit, tidak keduanya."
		}

		if d > 0 || cr > 0 {
			totalDebit += d
			totalCredit += cr
			codeSet[code] = true
			validRows = append(validRows, JournalEntryInput{
				AccountCode: code,
				Debit:       d,
				Credit:      cr,
			})
		}
	}

	if len(validRows) < 2 || totalDebit <= 0 {
		return nil, 0, 0, "Gagal: Minimal harus terdapat 2 baris akun aktif dengan nominal lebih dari 0."
	}

	if math.Abs(totalDebit-totalCredit) > 0.01 {
		return nil, 0, 0, fmt.Sprintf("Gagal: Total Debit harus sama dengan Total Kredit (selisih: Rp %s).", formatRupiahID(math.Abs(totalDebit-totalCredit)))
	}

	codes := make([]string, 0, len(codeSet))
	for k := range codeSet {
		codes = append(codes, k)
	}

	// Pastikan semua akun ada dan tidak ada akun Header
	var existingAccs []models.Account
	jc.DB.Select("code, is_header").Where("code IN ?", codes).Find(&existingAccs)
	foundMap := make(map[string]bool, len(existingAccs))
	var headerCodes []string
	for _, a := range existingAccs {
		foundMap[a.Code] = true
		if a.IsHeader {
			headerCodes = append(headerCodes, a.Code)
		}
	}
	for _, code := range codes {
		if !foundMap[code] {
			return nil, 0, 0, fmt.Sprintf("Gagal: Nomor akun %s tidak ditemukan di Chart of Accounts.", code)
		}
	}
	if len(headerCodes) > 0 {
		return nil, 0, 0, fmt.Sprintf("Gagal: Akun Header (%s) tidak boleh digunakan untuk transaksi jurnal. Pilih akun detail.", strings.Join(headerCodes, ", "))
	}

	debitRows := make([]JournalEntryInput, 0, len(validRows))
	creditRows := make([]JournalEntryInput, 0, len(validRows))
	for _, r := range validRows {
		if r.Debit > 0 {
			debitRows = append(debitRows, r)
		} else {
			creditRows = append(creditRows, r)
		}
	}

	return append(debitRows, creditRows...), totalDebit, totalCredit, ""
}

func (jc *JournalController) formatJournalPayload(j models.Journal) gin.H {
	lock := jc.inspectJournalLock(j.ReferenceNo, j.Entries)
	sorted := sortEntriesDebitFirst(j.Entries)

	var totalDebit, totalCredit float64
	entries := make([]gin.H, 0, len(sorted))
	for _, e := range sorted {
		totalDebit += e.Debit
		totalCredit += e.Credit

		var accObj interface{}
		if e.Account.Code != "" {
			accObj = gin.H{
				"code":           e.Account.Code,
				"name":           e.Account.Name,
				"normal_balance": e.Account.NormalBalance,
			}
		}

		entries = append(entries, gin.H{
			"id":            e.ID,
			"account_code":  e.AccountCode,
			"debit":         e.Debit,
			"credit":        e.Credit,
			"is_reconciled": e.IsReconciled,
			"account":       accObj,
		})
	}

	return gin.H{
		"id":            j.ID,
		"date":          j.Date.Format("2006-01-02"),
		"description":   j.Description,
		"reference_no":  j.ReferenceNo,
		"total_debit":   totalDebit,
		"total_credit":  totalCredit,
		"is_locked":     lock.IsLocked,
		"is_reconciled": lock.IsReconciled,
		"source_module": lock.SourceModule,
		"lock_reason":   lock.LockReason,
		"entries":       entries,
	}
}

func (jc *JournalController) fetchBankJournals(accountCode, startDate, endDate string) (float64, []gin.H) {
	var saldoAwal float64
	endNextDay := ""
	if endDate != "" {
		if parsedEnd, err := time.Parse("2006-01-02", endDate); err == nil {
			endNextDay = parsedEnd.AddDate(0, 0, 1).Format("2006-01-02")
		}
	}

	if startDate != "" {
		jc.DB.Table("journal_entries").
			Select("COALESCE(SUM(journal_entries.debit) - SUM(journal_entries.credit), 0)").
			Joins("JOIN journals ON journal_entries.journal_id = journals.id").
			Where("journal_entries.account_code = ? AND journals.date < ?", accountCode, startDate).
			Scan(&saldoAwal)
	}

	idQuery := jc.DB.Table("journal_entries").
		Joins("JOIN journals ON journal_entries.journal_id = journals.id").
		Where("journal_entries.account_code = ?", accountCode)
	if startDate != "" {
		idQuery = idQuery.Where("journals.date >= ?", startDate)
	}
	if endNextDay != "" {
		idQuery = idQuery.Where("journals.date < ?", endNextDay)
	}

	var journalIDs []uint
	idQuery.Distinct("journals.id").Pluck("journals.id", &journalIDs)
	if len(journalIDs) == 0 {
		return saldoAwal, []gin.H{}
	}

	var journals []models.Journal
	jc.DB.Preload("Entries", func(db *gorm.DB) *gorm.DB {
		return db.Order("id ASC")
	}).
		Preload("Entries.Account").
		Where("id IN ?", journalIDs).
		Order("date ASC, id ASC").
		Find(&journals)

	formatted := make([]gin.H, 0, len(journals))
	for _, j := range journals {
		formatted = append(formatted, jc.formatJournalPayload(j))
	}
	return saldoAwal, formatted
}

// =========================================================================
// 1. INDEX / MUTASI REKENING BANK (GET /api/journals)
// =========================================================================
func (jc *JournalController) GetBankMutations(c *gin.Context) {
	accountCode := strings.TrimSpace(c.Query("account_code"))
	startDate := strings.TrimSpace(c.Query("start_date"))
	endDate := strings.TrimSpace(c.Query("end_date"))
	refresh := parseBoolQuery(c.Query("refresh"))

	sum := md5.Sum([]byte(fmt.Sprintf("%s|%s|%s", accountCode, startDate, endDate)))
	suffix := "index_v4_" + hex.EncodeToString(sum[:])

	var payload gin.H
	if cached, _, ok := jc.getCache(suffix, refresh); ok {
		payload = cached
	} else {
		// var banks []struct {
		// 	Code string `json:"code"`
		// 	Name string `json:"name"`
		// }
		// jc.DB.Table("accounts").
		// 	Select("code, name").
		// 	Where("(code LIKE '10%' OR code LIKE '11%') AND is_header = ?", false).
		// 	Order("code ASC").
		// 	Scan(&banks)

		var banks []struct {
			Code string `json:"code"`
			Name string `json:"name"`
		}
		jc.DB.Table("accounts").
			Select("code, name").
			Where("(code LIKE '111%' OR code LIKE '112%') AND is_header = ?", false).
			Order("code ASC").
			Scan(&banks)

		var accounts []accountMeta
		jc.DB.Table("accounts").
			Select("code, name, normal_balance").
			Where("is_header = ?", false).
			Order("code ASC").
			Scan(&accounts)

		saldoAwal := 0.0
		journals := []gin.H{}
		if accountCode != "" {
			saldoAwal, journals = jc.fetchBankJournals(accountCode, startDate, endDate)
		}

		var acOut, sdOut, edOut interface{}
		if accountCode != "" {
			acOut = accountCode
		}
		if startDate != "" {
			sdOut = startDate
		}
		if endDate != "" {
			edOut = endDate
		}

		payload = gin.H{
			"banks":       banks,
			"accounts":    accounts,
			"journals":    journals,
			"accountCode": acOut,
			"startDate":   sdOut,
			"endDate":     edOut,
			"saldoAwal":   saldoAwal,
		}

		_, key, _ := jc.getCache(suffix, true)
		jc.setCache(key, payload)
	}

	respData := gin.H{}
	for k, v := range payload {
		respData[k] = v
	}
	respData["permissions"] = gin.H{
		"can_create": jc.canAction(c, "C"),
		"can_update": jc.canAction(c, "U"),
		"can_delete": jc.canAction(c, "D"),
	}

	c.JSON(http.StatusOK, gin.H{"status": "success", "data": respData})
}

// =========================================================================
// 2. JURNAL MEMORIAL (GET /api/journals/memorial)
// =========================================================================
func (jc *JournalController) MemorialIndex(c *gin.Context) {
	startDate := strings.TrimSpace(c.Query("start_date"))
	endDate := strings.TrimSpace(c.Query("end_date"))
	scope := "memorial"
	if c.Query("scope") == "all" {
		scope = "all"
	}
	refresh := parseBoolQuery(c.Query("refresh"))

	sum := md5.Sum([]byte(fmt.Sprintf("%s|%s|%s", scope, startDate, endDate)))
	suffix := "memorial_v4_" + hex.EncodeToString(sum[:])

	var payload gin.H
	if cached, _, ok := jc.getCache(suffix, refresh); ok {
		payload = cached
	} else {
		var accounts []accountMeta
		jc.DB.Table("accounts").
			Select("code, name, normal_balance").
			Where("is_header = ?", false).
			Order("code ASC").
			Scan(&accounts)

		q := jc.DB.Preload("Entries", func(db *gorm.DB) *gorm.DB {
			return db.Order("id ASC")
		}).Preload("Entries.Account")

		if scope == "memorial" {
			q = q.Where("reference_no LIKE 'MEM-%' OR reference_no LIKE 'JU-%' OR reference_no LIKE 'OB-%'")
		}
		if startDate != "" {
			q = q.Where("date >= ?", startDate)
		}
		if endDate != "" {
			if parsedEnd, err := time.Parse("2006-01-02", endDate); err == nil {
				q = q.Where("date < ?", parsedEnd.AddDate(0, 0, 1).Format("2006-01-02"))
			}
		}

		q = q.Order("date DESC, id DESC")
		if startDate == "" && endDate == "" {
			q = q.Limit(200)
		}

		var journals []models.Journal
		q.Find(&journals)

		formatted := make([]gin.H, 0, len(journals))
		for _, j := range journals {
			formatted = append(formatted, jc.formatJournalPayload(j))
		}

		payload = gin.H{
			"accounts": accounts,
			"journals": formatted,
			"scope":    scope,
		}

		_, key, _ := jc.getCache(suffix, true)
		jc.setCache(key, payload)
	}

	respData := gin.H{}
	for k, v := range payload {
		respData[k] = v
	}
	respData["permissions"] = gin.H{
		"can_create": jc.canAction(c, "C"),
		"can_update": jc.canAction(c, "U"),
		"can_delete": jc.canAction(c, "D"),
	}

	c.JSON(http.StatusOK, gin.H{"status": "success", "data": respData})
}

// =========================================================================
// 3. SIMPAN JURNAL MANUAL / MEMORIAL (POST /api/journals)
// =========================================================================
func (jc *JournalController) CreateJournal(c *gin.Context) {
	if !jc.canAction(c, "C") {
		c.JSON(http.StatusForbidden, gin.H{"status": "error", "message": "Akses ditolak: Anda tidak memiliki izin mencatat jurnal."})
		return
	}

	var input JournalInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Format data tidak valid: " + err.Error()})
		return
	}

	parsedDate, err := time.Parse("2006-01-02", input.Date)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Format tanggal tidak valid (gunakan YYYY-MM-DD)."})
		return
	}

	rows, _, _, errMsg := jc.validateJournalEntries(input.Entries)
	if errMsg != "" {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": errMsg})
		return
	}

	refNo := strings.TrimSpace(input.ReferenceNo)
	if input.IsMemorial && refNo == "" {
		refNo = fmt.Sprintf("MEM-%s-%s", parsedDate.Format("20060102"), time.Now().Format("150405"))
	}

	if refNo != "" {
		dummyCheck := jc.inspectJournalLock(refNo, nil)
		if dummyCheck.IsLocked {
			c.JSON(http.StatusUnprocessableEntity, gin.H{
				"status":  "error",
				"message": fmt.Sprintf("Nomor referensi %q menggunakan kode khusus modul %s. Gunakan awalan lain seperti MEM- atau JU-.", refNo, dummyCheck.SourceModule),
			})
			return
		}
	}

	var journal models.Journal
	err = jc.DB.Transaction(func(tx *gorm.DB) error {
		journal = models.Journal{
			Date:        parsedDate,
			ReferenceNo: refNo,
			Description: strings.TrimSpace(input.Description),
		}
		if err := tx.Create(&journal).Error; err != nil {
			return err
		}

		entries := make([]models.JournalEntry, 0, len(rows))
		for _, r := range rows {
			entries = append(entries, models.JournalEntry{
				JournalID:    journal.ID,
				AccountCode:  r.AccountCode,
				Debit:        r.Debit,
				Credit:       r.Credit,
				IsReconciled: false,
			})
		}
		return tx.Create(&entries).Error
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal menyimpan transaksi jurnal: " + err.Error()})
		return
	}

	jc.clearRelatedCaches()

	var loaded models.Journal
	jc.DB.Preload("Entries").Preload("Entries.Account").First(&loaded, journal.ID)

	msg := "Jurnal Manual berhasil disimpan."
	if input.IsMemorial {
		msg = fmt.Sprintf("Jurnal Umum / Memorial (%s) berhasil disimpan.", refNo)
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": msg,
		"data":    jc.formatJournalPayload(loaded),
	})
}

// =========================================================================
// 4. UPDATE JURNAL MANUAL / MEMORIAL (PUT /api/journals/:id)
// =========================================================================
func (jc *JournalController) UpdateJournal(c *gin.Context) {
	if !jc.canAction(c, "U") {
		c.JSON(http.StatusForbidden, gin.H{"status": "error", "message": "Akses ditolak: Anda tidak memiliki izin mengubah jurnal."})
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID jurnal tidak valid."})
		return
	}

	var input JournalInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Format data tidak valid: " + err.Error()})
		return
	}

	parsedDate, err := time.Parse("2006-01-02", input.Date)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Format tanggal tidak valid (gunakan YYYY-MM-DD)."})
		return
	}

	rows, _, _, errMsg := jc.validateJournalEntries(input.Entries)
	if errMsg != "" {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": errMsg})
		return
	}

	newRefNo := strings.TrimSpace(input.ReferenceNo)
	statusCode := http.StatusInternalServerError

	err = jc.DB.Transaction(func(tx *gorm.DB) error {
		var journal models.Journal
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&journal, id).Error; err != nil {
			statusCode = http.StatusNotFound
			return fmt.Errorf("Jurnal tidak ditemukan.")
		}

		var lockedEntries []models.JournalEntry
		tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("journal_id = ?", journal.ID).Find(&lockedEntries)

		lock := jc.inspectJournalLock(journal.ReferenceNo, lockedEntries)
		if lock.IsLocked {
			statusCode = http.StatusUnprocessableEntity
			return fmt.Errorf("%s", *lock.LockReason)
		}

		if newRefNo != "" && !strings.EqualFold(newRefNo, journal.ReferenceNo) {
			newRefCheck := jc.inspectJournalLock(newRefNo, nil)
			if newRefCheck.IsLocked {
				statusCode = http.StatusUnprocessableEntity
				return fmt.Errorf("Nomor referensi %q merupakan kode khusus modul %s. Gunakan kode referensi lain.", newRefNo, newRefCheck.SourceModule)
			}
		}

		if err := tx.Model(&journal).Updates(map[string]interface{}{
			"date":         parsedDate,
			"description":  strings.TrimSpace(input.Description),
			"reference_no": newRefNo,
		}).Error; err != nil {
			return err
		}

		if err := tx.Where("journal_id = ?", journal.ID).Delete(&models.JournalEntry{}).Error; err != nil {
			return err
		}

		entries := make([]models.JournalEntry, 0, len(rows))
		for _, r := range rows {
			entries = append(entries, models.JournalEntry{
				JournalID:    journal.ID,
				AccountCode:  r.AccountCode,
				Debit:        r.Debit,
				Credit:       r.Credit,
				IsReconciled: false,
			})
		}
		return tx.Create(&entries).Error
	})

	if err != nil {
		c.JSON(statusCode, gin.H{"status": "error", "message": err.Error()})
		return
	}

	jc.clearRelatedCaches()

	var fresh models.Journal
	jc.DB.Preload("Entries").Preload("Entries.Account").First(&fresh, id)
	refLabel := fresh.ReferenceNo
	if refLabel == "" {
		refLabel = fmt.Sprintf("JRN-#%d", fresh.ID)
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": fmt.Sprintf("Jurnal %s berhasil diperbarui. Saldo Buku Besar & Neraca telah disesuaikan otomatis.", refLabel),
		"data":    jc.formatJournalPayload(fresh),
	})
}

// =========================================================================
// 5. HAPUS JURNAL MANUAL / MEMORIAL (DELETE /api/journals/:id)
// =========================================================================
func (jc *JournalController) DeleteJournal(c *gin.Context) {
	if !jc.canAction(c, "D") {
		c.JSON(http.StatusForbidden, gin.H{"status": "error", "message": "Akses ditolak: Anda tidak memiliki izin menghapus jurnal."})
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID jurnal tidak valid."})
		return
	}

	var refLabel string
	statusCode := http.StatusInternalServerError

	err = jc.DB.Transaction(func(tx *gorm.DB) error {
		var journal models.Journal
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&journal, id).Error; err != nil {
			statusCode = http.StatusNotFound
			return fmt.Errorf("Jurnal tidak ditemukan.")
		}

		var lockedEntries []models.JournalEntry
		tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("journal_id = ?", journal.ID).Find(&lockedEntries)

		lock := jc.inspectJournalLock(journal.ReferenceNo, lockedEntries)
		if lock.IsLocked {
			statusCode = http.StatusUnprocessableEntity
			return fmt.Errorf("%s", *lock.LockReason)
		}

		refLabel = journal.ReferenceNo
		if refLabel == "" {
			refLabel = fmt.Sprintf("JRN-#%d", journal.ID)
		}

		if err := tx.Where("journal_id = ?", journal.ID).Delete(&models.JournalEntry{}).Error; err != nil {
			return err
		}
		return tx.Delete(&journal).Error
	})

	if err != nil {
		c.JSON(statusCode, gin.H{"status": "error", "message": err.Error()})
		return
	}

	jc.clearRelatedCaches()

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": fmt.Sprintf("Jurnal %s berhasil dihapus. Saldo akun, mutasi bank, dan laporan keuangan telah dihitung ulang secara otomatis.", refLabel),
	})
}

// =========================================================================
// 6. EXPORT MUTASI BANK (GET /api/journals/export)
// =========================================================================
func (jc *JournalController) ExportJournals(c *gin.Context) {
	accountCode := strings.TrimSpace(c.Query("account_code"))
	startDate := strings.TrimSpace(c.Query("start_date"))
	endDate := strings.TrimSpace(c.Query("end_date"))
	reportType := c.DefaultQuery("type", "internal")
	format := c.DefaultQuery("format", "json")

	if accountCode == "" {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Pilih rekening bank terlebih dahulu."})
		return
	}

	var bank struct {
		Code string `json:"code"`
		Name string `json:"name"`
	}
	if err := jc.DB.Table("accounts").Select("code, name").Where("code = ?", accountCode).First(&bank).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Rekening bank tidak ditemukan."})
		return
	}

	saldoAwal, journals := jc.fetchBankJournals(accountCode, startDate, endDate)

	reportName := "LAPORAN MUTASI BANK (INTERNAL)"
	if reportType == "pajak" {
		reportName = "LAPORAN MUTASI BANK (PAJAK)"
	}

	if format == "csv" {
		tglAwal := "Awal"
		if startDate != "" {
			if t, err := time.Parse("2006-01-02", startDate); err == nil {
				tglAwal = t.Format("02/01/2006")
			}
		}
		tglAkhir := "Akhir"
		if endDate != "" {
			if t, err := time.Parse("2006-01-02", endDate); err == nil {
				tglAkhir = t.Format("02/01/2006")
			}
		}

		var sb strings.Builder
		sb.WriteString(`<html xmlns:x="urn:schemas-microsoft-com:office:excel"><head><meta http-equiv="Content-Type" content="text/html; charset=utf-8"></head><body>`)
		sb.WriteString(`<table border="0" style="font-family: Arial, sans-serif;">`)
		sb.WriteString(`<tr><th colspan="9" style="font-size:16px; font-weight:bold; text-align:center;">PT. MEKATATA PERKASA MAKMUR</th></tr>`)
		sb.WriteString(`<tr><th colspan="9" style="font-size:14px; font-weight:bold; text-align:center;">` + html.EscapeString(reportName) + `</th></tr>`)
		sb.WriteString(`<tr><td colspan="9"></td></tr>`)
		sb.WriteString(`<tr><td colspan="2"><strong>Buku Besar Akun:</strong></td><td colspan="7">` + html.EscapeString(bank.Name) + ` (` + html.EscapeString(bank.Code) + `)</td></tr>`)
		sb.WriteString(`<tr><td colspan="2"><strong>Periode:</strong></td><td colspan="7">` + tglAwal + ` s/d ` + tglAkhir + `</td></tr>`)
		sb.WriteString(`<tr><td colspan="9"></td></tr></table>`)

		sb.WriteString(`<table border="1" style="font-family: Arial, sans-serif; font-size: 12px; border-collapse: collapse;">`)
		sb.WriteString(`<thead style="background-color: #f1f5f9;"><tr>`)
		sb.WriteString(`<th style="padding:8px; text-align:center;">No.</th>`)
		sb.WriteString(`<th style="padding:8px; text-align:center;">Tanggal</th>`)
		sb.WriteString(`<th style="padding:8px; text-align:center;">Uraian / Keterangan</th>`)
		sb.WriteString(`<th style="padding:8px; text-align:center;">No. AKUN</th>`)
		sb.WriteString(`<th style="padding:8px; text-align:center;">DEBET</th>`)
		sb.WriteString(`<th style="padding:8px; text-align:center;">KREDIT</th>`)
		sb.WriteString(`<th style="padding:8px; text-align:center;">SISA SALDO</th>`)
		sb.WriteString(`<th style="padding:8px; background-color: #ffffff; border:none;"></th>`)
		sb.WriteString(`<th style="padding:8px; text-align:center;">KETERANGAN / LAWAN</th>`)
		sb.WriteString(`</tr></thead><tbody>`)

		runningBalance := saldoAwal
		rowNumber := 1

		if startDate != "" {
			color := "#1d4ed8"
			salStr := "Rp " + formatRupiahID(runningBalance)
			if runningBalance < 0 {
				color = "#dc2626"
				salStr = "(Rp " + formatRupiahID(math.Abs(runningBalance)) + ")"
			}
			tDisp := startDate
			if t, err := time.Parse("2006-01-02", startDate); err == nil {
				tDisp = t.Format("02-Jan-2006")
			}
			sb.WriteString(`<tr style="background-color: #eff6ff;">`)
			sb.WriteString(`<td style="padding:8px; text-align:center; color: #94a3b8;">-</td>`)
			sb.WriteString(`<td style="padding:8px; text-align:center; color: #475569;">` + html.EscapeString(tDisp) + `</td>`)
			sb.WriteString(`<td style="padding:8px; font-weight:bold; color: #1e40af;">SALDO AWAL (Pindahan)</td>`)
			sb.WriteString(`<td></td><td></td><td></td>`)
			sb.WriteString(`<td style="padding:8px; text-align:right; font-weight:bold; color: ` + color + `;">` + salStr + `</td>`)
			sb.WriteString(`<td style="background-color: #ffffff; border:none;"></td>`)
			sb.WriteString(`<td style="padding:8px; text-align:center; color: #64748b; font-style: italic;">Akumulasi historis</td>`)
			sb.WriteString(`</tr>`)
		}

		for _, j := range journals {
			entries := j["entries"].([]gin.H)
			jDateStr := fmt.Sprint(j["date"])
			if t, err := time.Parse("2006-01-02", jDateStr); err == nil {
				jDateStr = t.Format("02-Jan-2006")
			}
			jDesc := fmt.Sprint(j["description"])
			jRef := fmt.Sprint(j["reference_no"])
			if jRef != "" && !strings.Contains(jDesc, jRef) {
				jDesc += " - " + jRef
			}

			for eIdx, e := range entries {
				accCode := fmt.Sprint(e["account_code"])
				dVal := e["debit"].(float64)
				cVal := e["credit"].(float64)
				isBankRow := accCode == bank.Code
				isLast := eIdx == len(entries)-1

				if isBankRow {
					runningBalance += dVal - cVal
				}

				debitStr := ""
				if dVal > 0 {
					debitStr = "Rp " + formatRupiahID(dVal)
				}
				creditStr := ""
				if cVal > 0 {
					creditStr = "Rp " + formatRupiahID(cVal)
				}

				balColor := "#2563eb"
				balStr := ""
				if isBankRow {
					if runningBalance < 0 {
						balColor = "#dc2626"
						balStr = "(Rp " + formatRupiahID(math.Abs(runningBalance)) + ")"
					} else {
						balStr = "Rp " + formatRupiahID(runningBalance)
					}
				}

				lawanName := "Tanpa Keterangan"
				if accMap, ok := e["account"].(gin.H); ok && accMap != nil {
					if n, ok := accMap["name"].(string); ok && n != "" {
						lawanName = n
					}
				}

				rowBorder := ""
				if isLast {
					rowBorder = "border-bottom: 2px solid #475569;"
				}

				sb.WriteString("<tr>")
				sb.WriteString(fmt.Sprintf(`<td style="padding:8px; text-align:center; %s">%d</td>`, rowBorder, rowNumber))
				rowNumber++
				sb.WriteString(`<td style="padding:8px; text-align:center; ` + rowBorder + `">` + html.EscapeString(jDateStr) + `</td>`)
				sb.WriteString(`<td style="padding:8px; ` + rowBorder + `">` + html.EscapeString(jDesc) + `</td>`)
				sb.WriteString(`<td style="padding:8px; text-align:center; font-weight:bold; ` + rowBorder + `">` + html.EscapeString(accCode) + `</td>`)
				sb.WriteString(`<td style="padding:8px; text-align:right; ` + rowBorder + `">` + debitStr + `</td>`)
				sb.WriteString(`<td style="padding:8px; text-align:right; ` + rowBorder + `">` + creditStr + `</td>`)
				sb.WriteString(`<td style="padding:8px; text-align:right; font-weight:bold; color: ` + balColor + `; ` + rowBorder + `">` + balStr + `</td>`)
				sb.WriteString(`<td style="background-color: #ffffff; border:none;"></td>`)
				sb.WriteString(`<td style="padding:8px; text-align:center; color: #475569; ` + rowBorder + `">` + html.EscapeString(lawanName) + `</td>`)
				sb.WriteString("</tr>")
			}
		}

		sb.WriteString(`</tbody></table></body></html>`)
		safeName := reSafeFilename.ReplaceAllString(bank.Name, "_")
		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=Mutasi_%s_%s.xls", reportType, safeName))
		c.Header("Pragma", "no-cache")
		c.Header("Cache-Control", "must-revalidate, post-check=0, pre-check=0")
		c.Header("Expires", "0")
		c.Data(http.StatusOK, "application/vnd.ms-excel; charset=utf-8", []byte(sb.String()))
		return
	}

	var sdOut, edOut interface{}
	if startDate != "" {
		sdOut = startDate
	}
	if endDate != "" {
		edOut = endDate
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"reportName": reportName,
			"bank":       bank,
			"saldoAwal":  saldoAwal,
			"startDate":  sdOut,
			"endDate":    edOut,
			"journals":   journals,
		},
	})
}

// =========================================================================
// 7. REKONSILIASI BANK (GET /api/journals/reconciliation)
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
	refresh := parseBoolQuery(c.Query("refresh"))

	sum := md5.Sum([]byte(fmt.Sprintf("%s|%s", selectedBank, selectedMonth)))
	suffix := "recon_" + hex.EncodeToString(sum[:])

	var payload gin.H
	if cached, _, ok := jc.getCache(suffix, refresh); ok {
		payload = cached
	} else {
		// type accOpt struct {
		// 	Code string `json:"code"`
		// 	Name string `json:"name"`
		// }
		// var allAccs []accOpt
		// jc.DB.Table("accounts").
		// 	Select("code, name").
		// 	Where("is_header = ? AND (code LIKE '10%' OR code LIKE '11%' OR code LIKE '7%' OR code LIKE '8%' OR code LIKE '4%' OR code LIKE '9%')", false).
		// 	Order("code ASC").
		// 	Scan(&allAccs)

		// banks, expenseAccounts, incomeAccounts := []accOpt{}, []accOpt{}, []accOpt{}
		// for _, a := range allAccs {
		// 	if strings.HasPrefix(a.Code, "10") || strings.HasPrefix(a.Code, "11") {
		// 		banks = append(banks, a)
		// 	}
		// 	if strings.HasPrefix(a.Code, "7") || strings.HasPrefix(a.Code, "8") {
		// 		expenseAccounts = append(expenseAccounts, a)
		// 	}
		// 	if strings.HasPrefix(a.Code, "4") || strings.HasPrefix(a.Code, "9") {
		// 		incomeAccounts = append(incomeAccounts, a)
		// 	}
		// }

		type accOpt struct {
			Code string `json:"code"`
			Name string `json:"name"`
		}
		var allAccs []accOpt
		jc.DB.Table("accounts").
			Select("code, name").
			Where("is_header = ? AND (code LIKE '111%' OR code LIKE '112%' OR code LIKE '5%' OR code LIKE '4%')", false).
			Order("code ASC").
			Scan(&allAccs)

		banks, expenseAccounts, incomeAccounts := []accOpt{}, []accOpt{}, []accOpt{}
		for _, a := range allAccs {
			if strings.HasPrefix(a.Code, "111") || strings.HasPrefix(a.Code, "112") {
				banks = append(banks, a)
			}
			if strings.HasPrefix(a.Code, "5") {
				expenseAccounts = append(expenseAccounts, a)
			}
			if strings.HasPrefix(a.Code, "4") {
				incomeAccounts = append(incomeAccounts, a)
			}
		}

		entries := []gin.H{}
		systemBalance := 0.0
		beginningReconciled := 0.0

		if selectedBank != "" {
			if year, month, err := parseYearMonth(selectedMonth); err == nil {
				startDt := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.Local)
				startOfMonth := startDt.Format("2006-01-02")
				nextMonthStart := startDt.AddDate(0, 1, 0).Format("2006-01-02")

				type reconRow struct {
					ID           uint    `gorm:"column:id"`
					JournalID    uint    `gorm:"column:journal_id"`
					Debit        float64 `gorm:"column:debit"`
					Credit       float64 `gorm:"column:credit"`
					IsReconciled bool    `gorm:"column:is_reconciled"`
					JournalDate  string  `gorm:"column:journal_date"`
					ReferenceNo  string  `gorm:"column:reference_no"`
					Description  string  `gorm:"column:description"`
				}
				var rows []reconRow
				jc.DB.Table("journal_entries").
					Select(`
						journal_entries.id,
						journal_entries.journal_id,
						journal_entries.debit,
						journal_entries.credit,
						journal_entries.is_reconciled,
						DATE_FORMAT(journals.date, '%Y-%m-%d') AS journal_date,
						COALESCE(journals.reference_no, '') AS reference_no,
						COALESCE(journals.description, '') AS description
					`).
					Joins("JOIN journals ON journal_entries.journal_id = journals.id").
					Where("journal_entries.account_code = ? AND journals.date >= ? AND journals.date < ?", selectedBank, startOfMonth, nextMonthStart).
					Order("journals.date ASC, journal_entries.journal_id ASC, journal_entries.id ASC").
					Scan(&rows)

				for _, r := range rows {
					entries = append(entries, gin.H{
						"id":            r.ID,
						"journal_id":    r.JournalID,
						"debit":         r.Debit,
						"credit":        r.Credit,
						"is_reconciled": r.IsReconciled,
						"journal": gin.H{
							"date":         r.JournalDate,
							"reference_no": r.ReferenceNo,
							"description":  r.Description,
						},
					})
				}

				var balRow struct {
					SystemBalance       float64 `gorm:"column:system_balance"`
					BeginningReconciled float64 `gorm:"column:beginning_reconciled"`
				}
				jc.DB.Table("journal_entries").
					Select(`
						COALESCE(SUM(journal_entries.debit) - SUM(journal_entries.credit), 0) AS system_balance,
						COALESCE(SUM(CASE WHEN journals.date < ? AND journal_entries.is_reconciled = 1 THEN journal_entries.debit - journal_entries.credit ELSE 0 END), 0) AS beginning_reconciled
					`, startOfMonth).
					Joins("JOIN journals ON journal_entries.journal_id = journals.id").
					Where("journal_entries.account_code = ? AND journals.date < ?", selectedBank, nextMonthStart).
					Scan(&balRow)

				systemBalance = balRow.SystemBalance
				beginningReconciled = balRow.BeginningReconciled
			}
		}

		var bankOut interface{}
		if selectedBank != "" {
			bankOut = selectedBank
		}

		payload = gin.H{
			"banks":               banks,
			"selectedBank":        bankOut,
			"selectedMonth":       selectedMonth,
			"entries":             entries,
			"systemBalance":       systemBalance,
			"beginningReconciled": beginningReconciled,
			"expenseAccounts":     expenseAccounts,
			"incomeAccounts":      incomeAccounts,
		}

		_, key, _ := jc.getCache(suffix, true)
		jc.setCache(key, payload)
	}

	respData := gin.H{}
	for k, v := range payload {
		respData[k] = v
	}
	respData["permissions"] = gin.H{
		"can_create": jc.canAction(c, "C"),
		"can_update": jc.canAction(c, "U"),
	}

	c.JSON(http.StatusOK, gin.H{"status": "success", "data": respData})
}

// =========================================================================
// 8. SIMPAN REKONSILIASI (POST /api/journals/reconciliation/save)
// =========================================================================
func (jc *JournalController) SaveReconciliation(c *gin.Context) {
	if !jc.canAction(c, "U") {
		c.JSON(http.StatusForbidden, gin.H{"status": "error", "message": "Akses ditolak: Anda tidak memiliki izin menyimpan rekonsiliasi."})
		return
	}

	var input SaveReconciliationInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Data rekonsiliasi tidak valid: " + err.Error()})
		return
	}

	year, month, err := parseYearMonth(input.Month)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": err.Error()})
		return
	}

	startDt := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.Local)
	startOfMonth := startDt.Format("2006-01-02")
	nextMonthStart := startDt.AddDate(0, 1, 0).Format("2006-01-02")

	err = jc.DB.Transaction(func(tx *gorm.DB) error {
		var entriesInMonth []uint
		if err := tx.Table("journal_entries").
			Joins("JOIN journals ON journal_entries.journal_id = journals.id").
			Where("journal_entries.account_code = ? AND journals.date >= ? AND journals.date < ?", input.AccountCode, startOfMonth, nextMonthStart).
			Pluck("journal_entries.id", &entriesInMonth).Error; err != nil {
			return err
		}

		if len(entriesInMonth) > 0 {
			if err := tx.Model(&models.JournalEntry{}).Where("id IN ?", entriesInMonth).Update("is_reconciled", false).Error; err != nil {
				return err
			}

			monthSet := make(map[uint]bool, len(entriesInMonth))
			for _, id := range entriesInMonth {
				monthSet[id] = true
			}
			validChecked := make([]uint, 0, len(input.EntryIDs))
			for _, id := range input.EntryIDs {
				if monthSet[id] {
					validChecked = append(validChecked, id)
				}
			}
			if len(validChecked) > 0 {
				if err := tx.Model(&models.JournalEntry{}).Where("id IN ?", validChecked).Update("is_reconciled", true).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal menyimpan rekonsiliasi: " + err.Error()})
		return
	}

	jc.clearRelatedCaches()
	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Hebat! Data Rekonsiliasi Bank bulan ini berhasil dicocokkan dan disimpan.",
	})
}

// =========================================================================
// 9. PENYESUAIAN BANK (POST /api/journals/reconciliation/adjust)
// =========================================================================
func (jc *JournalController) ReconciliationAdjust(c *gin.Context) {
	if !jc.canAction(c, "C") {
		c.JSON(http.StatusForbidden, gin.H{"status": "error", "message": "Akses ditolak: Anda tidak memiliki izin menambah penyesuaian bank."})
		return
	}

	var input ReconciliationAdjustInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Data penyesuaian tidak valid: " + err.Error()})
		return
	}

	parsedDate, err := time.Parse("2006-01-02", input.Date)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Format tanggal tidak valid (gunakan YYYY-MM-DD)."})
		return
	}

	var journal models.Journal
	err = jc.DB.Transaction(func(tx *gorm.DB) error {
		journal = models.Journal{
			Date:        parsedDate,
			Description: "[Rekonsiliasi] " + strings.TrimSpace(input.Description),
			ReferenceNo: fmt.Sprintf("ADJ-BNK-%s%s", parsedDate.Format("20060102"), time.Now().Format("150405")),
		}
		if err := tx.Create(&journal).Error; err != nil {
			return err
		}

		var entries []models.JournalEntry
		if input.Type == "in" {
			entries = []models.JournalEntry{
				{JournalID: journal.ID, AccountCode: input.BankCode, Debit: input.Amount, Credit: 0, IsReconciled: true},
				{JournalID: journal.ID, AccountCode: input.AdjAccountCode, Debit: 0, Credit: input.Amount, IsReconciled: false},
			}
		} else {
			entries = []models.JournalEntry{
				{JournalID: journal.ID, AccountCode: input.AdjAccountCode, Debit: input.Amount, Credit: 0, IsReconciled: false},
				{JournalID: journal.ID, AccountCode: input.BankCode, Debit: 0, Credit: input.Amount, IsReconciled: true},
			}
		}
		return tx.Create(&entries).Error
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal menambah penyesuaian: " + err.Error()})
		return
	}

	jc.clearRelatedCaches()
	jc.DB.Preload("Entries").First(&journal, journal.ID)

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": "Jurnal Penyesuaian berhasil ditambahkan dan otomatis terekonsiliasi.",
		"data":    journal,
	})
}

// =========================================================================
// 10. BUKU BESAR / GENERAL LEDGER (GET /api/journals/ledger)
// =========================================================================
func (jc *JournalController) GetGeneralLedger(c *gin.Context) {
	selectedAccountCode := strings.TrimSpace(c.Query("account_code"))
	now := time.Now()
	defaultStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02")
	defaultEnd := time.Date(now.Year(), now.Month()+1, 0, 0, 0, 0, 0, now.Location()).Format("2006-01-02")

	startDate := strings.TrimSpace(c.DefaultQuery("start_date", defaultStart))
	endDate := strings.TrimSpace(c.DefaultQuery("end_date", defaultEnd))
	refresh := parseBoolQuery(c.Query("refresh"))

	sum := md5.Sum([]byte(fmt.Sprintf("%s|%s|%s", selectedAccountCode, startDate, endDate)))
	suffix := "ledger_" + hex.EncodeToString(sum[:])

	if cached, _, ok := jc.getCache(suffix, refresh); ok {
		c.JSON(http.StatusOK, gin.H{"status": "success", "data": cached})
		return
	}

	var accounts []accountMeta
	jc.DB.Table("accounts").
		Select("code, name, normal_balance").
		Where("is_header = ?", false).
		Order("code ASC").
		Scan(&accounts)

	entries := []gin.H{}
	beginningBalance := 0.0
	var selectedAccount *accountMeta

	if selectedAccountCode != "" {
		for i := range accounts {
			if accounts[i].Code == selectedAccountCode {
				selectedAccount = &accounts[i]
				break
			}
		}
		if selectedAccount == nil {
			var acc accountMeta
			if err := jc.DB.Table("accounts").Select("code, name, normal_balance").Where("code = ?", selectedAccountCode).First(&acc).Error; err == nil {
				selectedAccount = &acc
			}
		}

		if selectedAccount != nil {
			endNextDay := endDate
			if parsedEnd, err := time.Parse("2006-01-02", endDate); err == nil {
				endNextDay = parsedEnd.AddDate(0, 0, 1).Format("2006-01-02")
			}

			var prev struct {
				TotalDebit  float64 `gorm:"column:total_debit"`
				TotalCredit float64 `gorm:"column:total_credit"`
			}
			jc.DB.Table("journal_entries").
				Select("COALESCE(SUM(journal_entries.debit), 0) AS total_debit, COALESCE(SUM(journal_entries.credit), 0) AS total_credit").
				Joins("JOIN journals ON journal_entries.journal_id = journals.id").
				Where("journal_entries.account_code = ? AND journals.date < ?", selectedAccountCode, startDate).
				Scan(&prev)

			if strings.ToUpper(selectedAccount.NormalBalance) == "K" {
				beginningBalance = prev.TotalCredit - prev.TotalDebit
			} else {
				beginningBalance = prev.TotalDebit - prev.TotalCredit
			}

			type ledgerRow struct {
				ID          uint    `gorm:"column:id"`
				JournalID   uint    `gorm:"column:journal_id"`
				Debit       float64 `gorm:"column:debit"`
				Credit      float64 `gorm:"column:credit"`
				JournalDate string  `gorm:"column:journal_date"`
				ReferenceNo string  `gorm:"column:reference_no"`
				Description string  `gorm:"column:description"`
			}
			var rows []ledgerRow
			jc.DB.Table("journal_entries").
				Select(`
					journal_entries.id,
					journal_entries.journal_id,
					journal_entries.debit,
					journal_entries.credit,
					DATE_FORMAT(journals.date, '%Y-%m-%d') AS journal_date,
					COALESCE(journals.reference_no, '') AS reference_no,
					COALESCE(journals.description, '') AS description
				`).
				Joins("JOIN journals ON journal_entries.journal_id = journals.id").
				Where("journal_entries.account_code = ? AND journals.date >= ? AND journals.date < ?", selectedAccountCode, startDate, endNextDay).
				Order("journals.date ASC, journal_entries.journal_id ASC, journal_entries.id ASC").
				Scan(&rows)

			for _, r := range rows {
				entries = append(entries, gin.H{
					"id":         r.ID,
					"journal_id": r.JournalID,
					"debit":      r.Debit,
					"credit":     r.Credit,
					"journal": gin.H{
						"date":         r.JournalDate,
						"reference_no": r.ReferenceNo,
						"description":  r.Description,
					},
				})
			}
		}
	}

	var codeOut interface{}
	if selectedAccountCode != "" {
		codeOut = selectedAccountCode
	}

	payload := gin.H{
		"accounts":            accounts,
		"selectedAccountCode": codeOut,
		"selectedAccount":     selectedAccount,
		"startDate":           startDate,
		"endDate":             endDate,
		"entries":             entries,
		"beginningBalance":    beginningBalance,
	}

	_, key, _ := jc.getCache(suffix, true)
	jc.setCache(key, payload)

	c.JSON(http.StatusOK, gin.H{"status": "success", "data": payload})
}