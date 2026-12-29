// // controllers/expense_controller.go
// package controllers

// import (
// 	"net/http"
// 	"time"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"

// 	"accounting-be/models"
// )

// type ExpenseController struct {
// 	DB *gorm.DB
// }

// type ExpenseInput struct {
// 	Date        string  `json:"date" binding:"required"`
// 	ReferenceNo string  `json:"reference_no"`
// 	ContactID   *uint   `json:"contact_id"`
// 	AccountCode string  `json:"account_code" binding:"required"`
// 	PaymentCode string  `json:"payment_code" binding:"required"`
// 	Amount      float64 `json:"amount" binding:"required,min=1"`
// 	Description string  `json:"description" binding:"required"`
// }

// // GET /api/expenses
// func (ec *ExpenseController) GetExpenses(c *gin.Context) {
// 	var expenses []models.Expense
// 	if err := ec.DB.Preload("Contact").Preload("Account").Preload("PaymentAcc").Order("date desc, id desc").Find(&expenses).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data biaya"})
// 		return
// 	}
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "data": expenses})
// }

// // POST /api/expenses (Buat Biaya & Jurnal Otomatis)
// func (ec *ExpenseController) CreateExpense(c *gin.Context) {
// 	var input ExpenseInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak valid: " + err.Error()})
// 		return
// 	}

// 	parsedDate, _ := time.Parse("2006-01-02", input.Date)

// 	tx := ec.DB.Begin()

// 	// 1. Simpan Data Pengeluaran Biaya
// 	expense := models.Expense{
// 		Date:        parsedDate,
// 		ReferenceNo: input.ReferenceNo,
// 		ContactID:   input.ContactID,
// 		AccountCode: input.AccountCode,
// 		PaymentCode: input.PaymentCode,
// 		Amount:      input.Amount,
// 		Description: input.Description,
// 	}

// 	if err := tx.Create(&expense).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan pengeluaran"})
// 		return
// 	}

// 	// 2. Buat Jurnal Otomatis (Debit: Akun Beban, Kredit: Akun Kas/Bank)
// 	j1 := models.Journal{Date: parsedDate, Description: "Biaya: " + input.Description}
// 	if input.ReferenceNo != "" {
// 		j1.Description += " (Ref: " + input.ReferenceNo + ")"
// 	}
// 	tx.Create(&j1)

// 	// Debit: Beban
// 	tx.Create(&models.JournalEntry{JournalID: j1.ID, AccountCode: input.AccountCode, Debit: input.Amount, Credit: 0})
// 	// Kredit: Kas/Bank
// 	tx.Create(&models.JournalEntry{JournalID: j1.ID, AccountCode: input.PaymentCode, Debit: 0, Credit: input.Amount})

// 	tx.Commit()
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Biaya berhasil dicatat beserta Jurnalnya!"})
// }

// // DELETE /api/expenses/:id
// func (ec *ExpenseController) DeleteExpense(c *gin.Context) {
// 	id := c.Param("id")
// 	if err := ec.DB.Delete(&models.Expense{}, id).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus biaya"})
// 		return
// 	}
// 	// Catatan: Di sistem ERP sungguhan, Jurnal tidak boleh dihapus, melainkan di-reverse.
// 	// Namun untuk penyederhanaan saat ini, kita biarkan jurnal lama tetap ada atau dihapus manual.
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Biaya berhasil dihapus"})
// }

// // controllers/expense_controller.go
// package controllers

// import (
// 	"fmt"
// 	"net/http"
// 	"time"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"

// 	"accounting-be/models"
// )

// type ExpenseController struct {
// 	DB *gorm.DB
// }

// type ExpenseInput struct {
// 	Date        string  `json:"date" binding:"required"`
// 	ReferenceNo string  `json:"reference_no"`
// 	ContactID   *uint   `json:"contact_id"`
// 	AccountCode string  `json:"account_code" binding:"required"`
// 	PaymentCode string  `json:"payment_code" binding:"required"`
// 	Amount      float64 `json:"amount" binding:"required,min=1"`
// 	PpnAmount   float64 `json:"ppn_amount"`
// 	PphAmount   float64 `json:"pph_amount"`
// 	Description string  `json:"description" binding:"required"`
// }

// func (ec *ExpenseController) createExpenseJournalEntries(tx *gorm.DB, journalID uint, input ExpenseInput) {
// 	ppn := input.PpnAmount
// 	pph := input.PphAmount
// 	netAmount := input.Amount + ppn - pph

// 	// 1. Jurnal Beban (Debit)
// 	tx.Create(&models.JournalEntry{
// 		JournalID:   journalID,
// 		AccountCode: input.AccountCode,
// 		Debit:       input.Amount,
// 		Credit:      0,
// 	})

// 	// 2. Jurnal PPN Masukan (Debit) jika ada
// 	if ppn > 0 {
// 		var ppnAcc models.Account
// 		tx.Where("name LIKE ?", "%PPN Masukan%").First(&ppnAcc)
// 		code := ppnAcc.Code
// 		if code == "" {
// 			code = input.AccountCode
// 		}
// 		tx.Create(&models.JournalEntry{
// 			JournalID:   journalID,
// 			AccountCode: code,
// 			Debit:       ppn,
// 			Credit:      0,
// 		})
// 	}

// 	// 3. Jurnal Hutang PPh (Kredit) jika ada
// 	if pph > 0 {
// 		var pphAcc models.Account
// 		tx.Where("name LIKE ? AND code LIKE ?", "%PPh%", "2%").First(&pphAcc)
// 		code := pphAcc.Code
// 		if code == "" {
// 			code = input.PaymentCode
// 		}
// 		tx.Create(&models.JournalEntry{
// 			JournalID:   journalID,
// 			AccountCode: code,
// 			Debit:       0,
// 			Credit:      pph,
// 		})
// 	}

// 	// 4. Jurnal Kas/Bank (Kredit sebesar Netto)
// 	tx.Create(&models.JournalEntry{
// 		JournalID:   journalID,
// 		AccountCode: input.PaymentCode,
// 		Debit:       0,
// 		Credit:      netAmount,
// 	})
// }

// // GET /api/expenses?start_date=YYYY-MM-DD&end_date=YYYY-MM-DD
// func (ec *ExpenseController) GetExpenses(c *gin.Context) {
// 	startDate := c.Query("start_date")
// 	endDate := c.Query("end_date")

// 	query := ec.DB.Preload("Contact").Preload("Account").Preload("PaymentAcc")
// 	if startDate != "" {
// 		query = query.Where("DATE(date) >= ?", startDate)
// 	}
// 	if endDate != "" {
// 		query = query.Where("DATE(date) <= ?", endDate)
// 	}

// 	var expenses []models.Expense
// 	if err := query.Order("date desc, id desc").Find(&expenses).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data biaya"})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{"status": "success", "data": expenses})
// }

// // POST /api/expenses
// func (ec *ExpenseController) CreateExpense(c *gin.Context) {
// 	var input ExpenseInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak valid: " + err.Error()})
// 		return
// 	}

// 	parsedDate, err := time.Parse("2006-01-02", input.Date)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format tanggal tidak valid"})
// 		return
// 	}

// 	tx := ec.DB.Begin()

// 	expense := models.Expense{
// 		Date:        parsedDate,
// 		ReferenceNo: input.ReferenceNo,
// 		ContactID:   input.ContactID,
// 		AccountCode: input.AccountCode,
// 		PaymentCode: input.PaymentCode,
// 		Amount:      input.Amount,
// 		PpnAmount:   input.PpnAmount,
// 		PphAmount:   input.PphAmount,
// 		Description: input.Description,
// 	}

// 	if err := tx.Create(&expense).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan pengeluaran"})
// 		return
// 	}

// 	jDesc := "Biaya: " + input.Description
// 	if input.ReferenceNo != "" {
// 		jDesc += " (Ref: " + input.ReferenceNo + ")"
// 	}
// 	journalCode := fmt.Sprintf("EXP-%s-%d", time.Now().Format("20060102"), expense.ID)

// 	journal := models.Journal{
// 		Date:        parsedDate,
// 		Description: jDesc,
// 		ReferenceNo: journalCode,
// 	}
// 	if err := tx.Create(&journal).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat jurnal biaya"})
// 		return
// 	}

// 	ec.createExpenseJournalEntries(tx, journal.ID, input)

// 	tx.Commit()
// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "Biaya dan Pajaknya berhasil dicatat beserta Jurnalnya!",
// 		"data":    expense,
// 	})
// }

// // PUT /api/expenses/:id
// func (ec *ExpenseController) UpdateExpense(c *gin.Context) {
// 	id := c.Param("id")
// 	var input ExpenseInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak valid: " + err.Error()})
// 		return
// 	}

// 	parsedDate, err := time.Parse("2006-01-02", input.Date)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format tanggal tidak valid"})
// 		return
// 	}

// 	var expense models.Expense
// 	if err := ec.DB.First(&expense, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Catatan biaya tidak ditemukan"})
// 		return
// 	}

// 	oldDateStr := expense.Date.Format("20060102")
// 	tx := ec.DB.Begin()

// 	expense.Date = parsedDate
// 	expense.ReferenceNo = input.ReferenceNo
// 	expense.ContactID = input.ContactID
// 	expense.AccountCode = input.AccountCode
// 	expense.PaymentCode = input.PaymentCode
// 	expense.Amount = input.Amount
// 	expense.PpnAmount = input.PpnAmount
// 	expense.PphAmount = input.PphAmount
// 	expense.Description = input.Description

// 	if err := tx.Save(&expense).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui catatan biaya"})
// 		return
// 	}

// 	jDesc := "Biaya: " + input.Description
// 	if input.ReferenceNo != "" {
// 		jDesc += " (Ref: " + input.ReferenceNo + ")"
// 	}

// 	// Cari jurnal terkait (EXP-YYYYMMDD-{id})
// 	var journal models.Journal
// 	oldJournalCode := fmt.Sprintf("EXP-%s-%d", oldDateStr, expense.ID)
// 	if err := tx.Where("reference_no = ?", oldJournalCode).First(&journal).Error; err == nil {
// 		journal.Date = parsedDate
// 		journal.Description = jDesc
// 		tx.Save(&journal)

// 		tx.Where("journal_id = ?", journal.ID).Delete(&models.JournalEntry{})
// 		ec.createExpenseJournalEntries(tx, journal.ID, input)
// 	}

// 	tx.Commit()
// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "Catatan biaya dan jurnal akuntansinya berhasil diperbarui.",
// 		"data":    expense,
// 	})
// }

// // DELETE /api/expenses/:id
// func (ec *ExpenseController) DeleteExpense(c *gin.Context) {
// 	id := c.Param("id")
// 	if err := ec.DB.Delete(&models.Expense{}, id).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus biaya"})
// 		return
// 	}
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Catatan biaya berhasil dihapus."})
// }

// func (ec *ExpenseController) generateKbdNumber() string {
// 	now := time.Now()
// 	month := int(now.Month())
// 	year := now.Year()

// 	var existingKbdCount int64
// 	ec.DB.Model(&models.Expense{}).
// 		Where("YEAR(date) = ? AND MONTH(date) = ? AND kbd_no IS NOT NULL AND kbd_no != ''", year, month).
// 		Distinct("kbd_no").
// 		Count(&existingKbdCount)

// 	nextSeq := existingKbdCount + 1
// 	return fmt.Sprintf("%03d/KBD-MPM/%s/%d", nextSeq, romanMonths[now.Month()], year)
// }

// type KbdExportInput struct {
// 	IDs []uint `json:"ids" binding:"required,min=1"`
// }

// // POST /api/expenses/kbd (Generate / Ambil Nomor KBD untuk item terpilih)
// func (ec *ExpenseController) GenerateKbd(c *gin.Context) {
// 	var input KbdExportInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Pilih minimal 1 pengeluaran untuk dicetak."})
// 		return
// 	}

// 	var expenses []models.Expense
// 	ec.DB.Where("id IN ?", input.IDs).Order("date asc, id asc").Find(&expenses)
// 	if len(expenses) == 0 {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Data pengeluaran tidak ditemukan."})
// 		return
// 	}

// 	kbdNo := ""
// 	if expenses[0].KbdNo != nil && *expenses[0].KbdNo != "" {
// 		kbdNo = *expenses[0].KbdNo
// 	} else {
// 		kbdNo = ec.generateKbdNumber()
// 		ec.DB.Model(&models.Expense{}).Where("id IN ?", input.IDs).Update("kbd_no", kbdNo)
// 		ec.DB.Where("id IN ?", input.IDs).Order("date asc, id asc").Find(&expenses)
// 	}

// 	var totalNetto float64
// 	for _, exp := range expenses {
// 		totalNetto += exp.Amount + exp.PpnAmount - exp.PphAmount
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":   "success",
// 		"kbd_no":   kbdNo,
// 		"total":    totalNetto,
// 		"expenses": expenses,
// 	})
// }

// package controllers

// import (
// 	"errors"
// 	"fmt"
// 	"net/http"
// 	"strings"
// 	"time"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"

// 	"accounting-be/models"
// )

// type ExpenseController struct {
// 	DB *gorm.DB
// }

// type ExpenseInput struct {
// 	Date        string  `json:"date" binding:"required"`
// 	ReferenceNo string  `json:"reference_no" binding:"max=50"`
// 	ContactID   *uint   `json:"contact_id"`
// 	AccountCode string  `json:"account_code" binding:"required"`
// 	PaymentCode string  `json:"payment_code" binding:"required"`
// 	Amount      float64 `json:"amount" binding:"required,gte=1"`
// 	PpnAmount   float64 `json:"ppn_amount" binding:"gte=0"`
// 	PphAmount   float64 `json:"pph_amount" binding:"gte=0"`
// 	Description string  `json:"description" binding:"required"`
// }

// type KbdExportInput struct {
// 	IDs  []uint `json:"ids" binding:"required,min=1"`
// 	Type string `json:"type"` // "internal" atau "pajak"
// }

// func (ec *ExpenseController) validateExpenseReferences(input ExpenseInput) error {
// 	var accCount int64
// 	if err := ec.DB.Model(&models.Account{}).Where("code = ?", input.AccountCode).Count(&accCount).Error; err != nil || accCount == 0 {
// 		return errors.New("akun biaya tidak ditemukan di Chart of Accounts")
// 	}

// 	var payCount int64
// 	if err := ec.DB.Model(&models.Account{}).Where("code = ?", input.PaymentCode).Count(&payCount).Error; err != nil || payCount == 0 {
// 		return errors.New("akun pembayaran (Kas/Bank) tidak ditemukan di Chart of Accounts")
// 	}

// 	if input.ContactID != nil {
// 		var contactCount int64
// 		if err := ec.DB.Model(&models.Contact{}).Where("id = ?", *input.ContactID).Count(&contactCount).Error; err != nil || contactCount == 0 {
// 			return errors.New("kontak tidak ditemukan")
// 		}
// 	}

// 	netAmount := input.Amount + input.PpnAmount - input.PphAmount
// 	if netAmount < 0 {
// 		return errors.New("nominal potongan PPh tidak boleh melebihi total DPP + PPN")
// 	}

// 	return nil
// }

// func (ec *ExpenseController) createExpenseJournalEntries(tx *gorm.DB, journalID uint, input ExpenseInput) error {
// 	ppn := input.PpnAmount
// 	pph := input.PphAmount
// 	netAmount := input.Amount + ppn - pph // Uang yang benar-benar keluar dari Kas/Bank

// 	// 1. Jurnal Beban (Debit)
// 	if err := tx.Create(&models.JournalEntry{
// 		JournalID:   journalID,
// 		AccountCode: input.AccountCode,
// 		Debit:       input.Amount,
// 		Credit:      0,
// 	}).Error; err != nil {
// 		return err
// 	}

// 	// 2. Jurnal PPN Masukan (Debit) jika ada
// 	if ppn > 0 {
// 		var ppnAcc models.Account
// 		code := input.AccountCode
// 		if err := tx.Where("name LIKE ?", "%PPN Masukan%").First(&ppnAcc).Error; err == nil && ppnAcc.Code != "" {
// 			code = ppnAcc.Code
// 		}
// 		if err := tx.Create(&models.JournalEntry{
// 			JournalID:   journalID,
// 			AccountCode: code,
// 			Debit:       ppn,
// 			Credit:      0,
// 		}).Error; err != nil {
// 			return err
// 		}
// 	}

// 	// 3. Jurnal Hutang PPh (Kredit) jika ada
// 	if pph > 0 {
// 		var pphAcc models.Account
// 		code := input.PaymentCode
// 		if err := tx.Where("name LIKE ? AND code LIKE ?", "%PPh%", "2%").First(&pphAcc).Error; err == nil && pphAcc.Code != "" {
// 			code = pphAcc.Code
// 		}
// 		if err := tx.Create(&models.JournalEntry{
// 			JournalID:   journalID,
// 			AccountCode: code,
// 			Debit:       0,
// 			Credit:      pph,
// 		}).Error; err != nil {
// 			return err
// 		}
// 	}

// 	// 4. Jurnal Kas/Bank (Kredit sebesar Netto)
// 	if err := tx.Create(&models.JournalEntry{
// 		JournalID:   journalID,
// 		AccountCode: input.PaymentCode,
// 		Debit:       0,
// 		Credit:      netAmount,
// 	}).Error; err != nil {
// 		return err
// 	}

// 	return nil
// }

// func formatExpenseJournalDesc(description, referenceNo string) string {
// 	jDesc := "Biaya: " + strings.TrimSpace(description)
// 	if strings.TrimSpace(referenceNo) != "" {
// 		jDesc += " (Ref: " + strings.TrimSpace(referenceNo) + ")"
// 	}
// 	return jDesc
// }

// func formatDateID(t time.Time) string {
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
// 	return fmt.Sprintf("%02d %s %d", t.Day(), months[t.Month()], t.Year())
// }

// // GET /api/expenses?start_date=YYYY-MM-DD&end_date=YYYY-MM-DD
// func (ec *ExpenseController) GetExpenses(c *gin.Context) {
// 	startDate := strings.TrimSpace(c.Query("start_date"))
// 	endDate := strings.TrimSpace(c.Query("end_date"))

// 	query := ec.DB.Preload("Contact").Preload("Account").Preload("PaymentAcc")
// 	if startDate != "" {
// 		query = query.Where("DATE(date) >= ?", startDate)
// 	}
// 	if endDate != "" {
// 		query = query.Where("DATE(date) <= ?", endDate)
// 	}

// 	var expenses []models.Expense
// 	if err := query.Order("date desc, id desc").Find(&expenses).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data biaya: " + err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data":   expenses,
// 	})
// }

// // POST /api/expenses
// func (ec *ExpenseController) CreateExpense(c *gin.Context) {
// 	var input ExpenseInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak valid: " + err.Error()})
// 		return
// 	}

// 	parsedDate, err := time.Parse("2006-01-02", input.Date)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format tanggal tidak valid (gunakan YYYY-MM-DD)"})
// 		return
// 	}

// 	if err := ec.validateExpenseReferences(input); err != nil {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
// 		return
// 	}

// 	tx := ec.DB.Begin()
// 	if tx.Error != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memulai transaksi database"})
// 		return
// 	}

// 	expense := models.Expense{
// 		Date:        parsedDate,
// 		ReferenceNo: strings.TrimSpace(input.ReferenceNo),
// 		ContactID:   input.ContactID,
// 		AccountCode: input.AccountCode,
// 		PaymentCode: input.PaymentCode,
// 		Amount:      input.Amount,
// 		PpnAmount:   input.PpnAmount,
// 		PphAmount:   input.PphAmount,
// 		Description: strings.TrimSpace(input.Description),
// 	}

// 	if err := tx.Create(&expense).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat pengeluaran biaya: " + err.Error()})
// 		return
// 	}

// 	journalCode := fmt.Sprintf("EXP-%s-%d", time.Now().Format("20060102"), expense.ID)
// 	journal := models.Journal{
// 		Date:        parsedDate,
// 		Description: formatExpenseJournalDesc(expense.Description, expense.ReferenceNo),
// 		ReferenceNo: journalCode,
// 	}

// 	if err := tx.Create(&journal).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat jurnal biaya: " + err.Error()})
// 		return
// 	}

// 	if err := ec.createExpenseJournalEntries(tx, journal.ID, input); err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat detail jurnal biaya: " + err.Error()})
// 		return
// 	}

// 	if err := tx.Commit().Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan transaksi: " + err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusCreated, gin.H{
// 		"status":  "success",
// 		"message": "Biaya dan Pajaknya berhasil dicatat beserta Jurnalnya!",
// 		"data":    expense,
// 	})
// }

// // PUT /api/expenses/:id
// func (ec *ExpenseController) UpdateExpense(c *gin.Context) {
// 	id := c.Param("id")
// 	var input ExpenseInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak valid: " + err.Error()})
// 		return
// 	}

// 	parsedDate, err := time.Parse("2006-01-02", input.Date)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format tanggal tidak valid (gunakan YYYY-MM-DD)"})
// 		return
// 	}

// 	if err := ec.validateExpenseReferences(input); err != nil {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
// 		return
// 	}

// 	var expense models.Expense
// 	if err := ec.DB.First(&expense, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Catatan biaya tidak ditemukan"})
// 		return
// 	}

// 	oldDateStr := expense.Date.Format("20060102")

// 	tx := ec.DB.Begin()
// 	if tx.Error != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memulai transaksi database"})
// 		return
// 	}

// 	expense.Date = parsedDate
// 	expense.ReferenceNo = strings.TrimSpace(input.ReferenceNo)
// 	expense.ContactID = input.ContactID
// 	expense.AccountCode = input.AccountCode
// 	expense.PaymentCode = input.PaymentCode
// 	expense.Amount = input.Amount
// 	expense.PpnAmount = input.PpnAmount
// 	expense.PphAmount = input.PphAmount
// 	expense.Description = strings.TrimSpace(input.Description)

// 	if err := tx.Save(&expense).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui catatan biaya: " + err.Error()})
// 		return
// 	}

// 	// Cari jurnal terkait: cocokkan EXP-{oldDate}-{id} terlebih dahulu, lalu fallback EXP-%-{id}
// 	var journal models.Journal
// 	oldJournalCode := fmt.Sprintf("EXP-%s-%d", oldDateStr, expense.ID)
// 	errJournal := tx.Where("reference_no = ?", oldJournalCode).First(&journal).Error
// 	if errors.Is(errJournal, gorm.ErrRecordNotFound) {
// 		fallbackPattern := fmt.Sprintf("EXP-%%-%d", expense.ID)
// 		errJournal = tx.Where("reference_no LIKE ?", fallbackPattern).Order("id desc").First(&journal).Error
// 	}

// 	if errJournal == nil {
// 		journal.Date = parsedDate
// 		journal.Description = formatExpenseJournalDesc(expense.Description, expense.ReferenceNo)
// 		if err := tx.Save(&journal).Error; err != nil {
// 			tx.Rollback()
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui induk jurnal: " + err.Error()})
// 			return
// 		}

// 		if err := tx.Where("journal_id = ?", journal.ID).Delete(&models.JournalEntry{}).Error; err != nil {
// 			tx.Rollback()
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mereset detail jurnal lama: " + err.Error()})
// 			return
// 		}

// 		if err := ec.createExpenseJournalEntries(tx, journal.ID, input); err != nil {
// 			tx.Rollback()
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui detail jurnal: " + err.Error()})
// 			return
// 		}
// 	}

// 	if err := tx.Commit().Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan perubahan: " + err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "Catatan biaya dan jurnal akuntansinya berhasil diperbarui.",
// 		"data":    expense,
// 	})
// }

// // DELETE /api/expenses/:id
// func (ec *ExpenseController) DeleteExpense(c *gin.Context) {
// 	id := c.Param("id")

// 	var expense models.Expense
// 	if err := ec.DB.First(&expense, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Catatan biaya tidak ditemukan"})
// 		return
// 	}

// 	if err := ec.DB.Delete(&expense).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus catatan biaya: " + err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "Catatan biaya berhasil dihapus.",
// 	})
// }

// // --- LOGIKA KBD (Anggaran Dana) ---
// func (ec *ExpenseController) generateKbdNumber(tx *gorm.DB) string {
// 	now := time.Now()
// 	month := int(now.Month())
// 	year := now.Year()

// 	kbdRomanMonths := map[time.Month]string{
// 		time.January:   "I",
// 		time.February:  "II",
// 		time.March:     "III",
// 		time.April:     "IV",
// 		time.May:       "V",
// 		time.June:      "VI",
// 		time.July:      "VII",
// 		time.August:    "VIII",
// 		time.September: "IX",
// 		time.October:   "X",
// 		time.November:  "XI",
// 		time.December:  "XII",
// 	}

// 	var existingKbdCount int64
// 	tx.Model(&models.Expense{}).
// 		Where("YEAR(date) = ? AND MONTH(date) = ? AND kbd_no IS NOT NULL AND kbd_no != ''", year, month).
// 		Distinct("kbd_no").
// 		Count(&existingKbdCount)

// 	nextSeq := existingKbdCount + 1
// 	return fmt.Sprintf("%03d/KBD-MPM/%s/%d", nextSeq, kbdRomanMonths[now.Month()], year)
// }

// // POST /api/expenses/kbd (Generate / Ambil Nomor KBD untuk item terpilih)
// func (ec *ExpenseController) GenerateKbd(c *gin.Context) {
// 	var input KbdExportInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Pilih minimal 1 pengeluaran untuk dicetak."})
// 		return
// 	}

// 	kbdType := strings.ToLower(strings.TrimSpace(input.Type))
// 	if kbdType != "pajak" {
// 		kbdType = "internal"
// 	}
// 	reportTitle := "ANGGARAN DANA (INTERNAL)"
// 	if kbdType == "pajak" {
// 		reportTitle = "ANGGARAN DANA (PAJAK)"
// 	}

// 	tx := ec.DB.Begin()
// 	if tx.Error != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memulai transaksi KBD"})
// 		return
// 	}

// 	var expenses []models.Expense
// 	if err := tx.Where("id IN ?", input.IDs).Order("date asc, id asc").Find(&expenses).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data pengeluaran"})
// 		return
// 	}

// 	if len(expenses) == 0 {
// 		tx.Rollback()
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Pilih minimal 1 pengeluaran."})
// 		return
// 	}

// 	kbdNo := ""
// 	if expenses[0].KbdNo != nil && strings.TrimSpace(*expenses[0].KbdNo) != "" {
// 		kbdNo = *expenses[0].KbdNo
// 	} else {
// 		kbdNo = ec.generateKbdNumber(tx)
// 		if err := tx.Model(&models.Expense{}).Where("id IN ?", input.IDs).Update("kbd_no", kbdNo).Error; err != nil {
// 			tx.Rollback()
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan nomor KBD"})
// 			return
// 		}
// 		if err := tx.Where("id IN ?", input.IDs).Order("date asc, id asc").Find(&expenses).Error; err != nil {
// 			tx.Rollback()
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memuat ulang data KBD"})
// 			return
// 		}
// 	}

// 	if err := tx.Commit().Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyelesaikan transaksi KBD"})
// 		return
// 	}

// 	// Hitung Grand Total dari Netto (DPP + PPN - PPh)
// 	var totalNetto float64
// 	for _, exp := range expenses {
// 		totalNetto += exp.Amount + exp.PpnAmount - exp.PphAmount
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":       "success",
// 		"kbd_no":       kbdNo,
// 		"type":         kbdType,
// 		"report_title": reportTitle,
// 		"date_str":     formatDateID(time.Now()),
// 		"total":        totalNetto,
// 		"expenses":     expenses,
// 	})
// }

// controllers/expense_controller.go
// package controllers

// import (
// 	"bytes"
// 	"crypto/md5"
// 	"encoding/csv"
// 	"encoding/hex"
// 	"errors"
// 	"fmt"
// 	"math"
// 	"net/http"
// 	"os"
// 	"path/filepath"
// 	"strconv"
// 	"strings"
// 	"sync"
// 	"time"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"
// 	"gorm.io/gorm/clause"

// 	"accounting-be/models"
// )

// type ExpenseController struct {
// 	DB *gorm.DB

// 	schemaOnce   sync.Once
// 	hasTaxCols   bool
// 	hasReimbCols bool
// 	cacheMu      sync.RWMutex
// 	cacheVer     int64
// 	indexCache   map[string]*expenseIndexCacheEntry
// }

// const expenseModuleName = "Biaya"

// type expenseIndexCacheEntry struct {
// 	data      gin.H
// 	expiresAt time.Time
// }

// type expenseRow struct {
// 	ID                 uint    `json:"id" gorm:"column:id"`
// 	Date               string  `json:"date" gorm:"column:date"`
// 	KbdNo              *string `json:"kbd_no" gorm:"column:kbd_no"`
// 	ReferenceNo        string  `json:"reference_no" gorm:"column:reference_no"`
// 	ContactID          *uint   `json:"contact_id" gorm:"column:contact_id"`
// 	AccountCode        string  `json:"account_code" gorm:"column:account_code"`
// 	PaymentCode        *string `json:"payment_code" gorm:"column:payment_code"`
// 	Status             *string `json:"status" gorm:"column:status"`
// 	PaidAt             *string `json:"paid_at" gorm:"column:paid_at"`
// 	PaymentProof       *string `json:"payment_proof" gorm:"column:payment_proof"`
// 	Amount             float64 `json:"amount" gorm:"column:amount"`
// 	PpnAmount          float64 `json:"ppn_amount" gorm:"column:ppn_amount"`
// 	PphAmount          float64 `json:"pph_amount" gorm:"column:pph_amount"`
// 	Description        string  `json:"description" gorm:"column:description"`
// 	PpnAccountCode     *string `json:"ppn_account_code" gorm:"column:ppn_account_code"`
// 	PphAccountCode     *string `json:"pph_account_code" gorm:"column:pph_account_code"`
// 	KbdType            *string `json:"kbd_type" gorm:"column:kbd_type"`
// 	ReimbursementTitle *string `json:"reimbursement_title" gorm:"column:reimbursement_title"`
// 	SectionOrder       int     `json:"section_order" gorm:"column:section_order"`
// }

// type ExpenseInput struct {
// 	Date               string  `json:"date" binding:"required"`
// 	KbdNo              string  `json:"kbd_no" binding:"omitempty,max=50"`
// 	KbdType            string  `json:"kbd_type" binding:"omitempty,oneof=regular reimbursement"`
// 	ReimbursementTitle string  `json:"reimbursement_title" binding:"omitempty,max=150"`
// 	ReferenceNo        string  `json:"reference_no" binding:"omitempty,max=50"`
// 	ContactID          *uint   `json:"contact_id"`
// 	AccountCode        string  `json:"account_code" binding:"required"`
// 	PaymentCode        string  `json:"payment_code"`
// 	PaidAt             string  `json:"paid_at"`
// 	Amount             float64 `json:"amount" binding:"required,gte=1"`
// 	PpnAmount          float64 `json:"ppn_amount" binding:"gte=0"`
// 	PpnAccountCode     string  `json:"ppn_account_code"`
// 	PphAmount          float64 `json:"pph_amount" binding:"gte=0"`
// 	PphAccountCode     string  `json:"pph_account_code"`
// 	Description        string  `json:"description" binding:"required"`
// }

// type ReimbursementItemInput struct {
// 	Date           string  `json:"date"`
// 	AccountCode    string  `json:"account_code" binding:"required"`
// 	Description    string  `json:"description" binding:"required"`
// 	ReferenceNo    string  `json:"reference_no" binding:"omitempty,max=50"`
// 	Amount         float64 `json:"amount" binding:"required,gte=1"`
// 	PpnAmount      float64 `json:"ppn_amount" binding:"gte=0"`
// 	PpnAccountCode string  `json:"ppn_account_code"`
// 	PphAmount      float64 `json:"pph_amount" binding:"gte=0"`
// 	PphAccountCode string  `json:"pph_account_code"`
// }

// type ReimbursementSectionInput struct {
// 	Title string                   `json:"title" binding:"required,max=150"`
// 	Items []ReimbursementItemInput `json:"items" binding:"required,min=1,dive"`
// }

// type ReimbursementStoreInput struct {
// 	Date        string                      `json:"date" binding:"required"`
// 	KbdNo       string                      `json:"kbd_no" binding:"omitempty,max=50"`
// 	ReferenceNo string                      `json:"reference_no" binding:"omitempty,max=50"`
// 	Sections    []ReimbursementSectionInput `json:"sections" binding:"required,min=1,dive"`
// }

// func (ec *ExpenseController) detectSchemaColumns() {
// 	ec.schemaOnce.Do(func() {
// 		m := ec.DB.Migrator()
// 		ec.hasTaxCols = m.HasColumn("expenses", "ppn_account_code") && m.HasColumn("expenses", "pph_account_code")
// 		ec.hasReimbCols = m.HasColumn("expenses", "kbd_type") &&
// 			m.HasColumn("expenses", "reimbursement_title") &&
// 			m.HasColumn("expenses", "section_order")
// 	})
// }

// func (ec *ExpenseController) clearRelatedCaches() {
// 	ec.cacheMu.Lock()
// 	ec.cacheVer++
// 	ec.indexCache = make(map[string]*expenseIndexCacheEntry)
// 	ec.cacheMu.Unlock()
// }

// func (ec *ExpenseController) canAction(c *gin.Context, action string) bool {
// 	role := ""
// 	if r, exists := c.Get("role"); exists {
// 		role = fmt.Sprint(r)
// 	}
// 	if role == "" {
// 		return true
// 	}
// 	rolePerms := getCachedRolePermissions(ec.DB, false)
// 	if len(rolePerms) == 0 {
// 		return true
// 	}
// 	modPerms, ok := rolePerms[role]
// 	if !ok {
// 		return false
// 	}
// 	actions, ok := modPerms[expenseModuleName]
// 	if !ok {
// 		return false
// 	}
// 	for _, a := range actions {
// 		if a == action {
// 			return true
// 		}
// 	}
// 	return false
// }

// func (ec *ExpenseController) denyUnless(c *gin.Context, actions []string, msg string) bool {
// 	for _, a := range actions {
// 		if ec.canAction(c, a) {
// 			return false
// 		}
// 	}
// 	c.JSON(http.StatusForbidden, gin.H{
// 		"status":  "error",
// 		"message": msg,
// 	})
// 	return true
// }

// func (ec *ExpenseController) expensePermissions(c *gin.Context) gin.H {
// 	return gin.H{
// 		"can_create": ec.canAction(c, "C"),
// 		"can_read":   ec.canAction(c, "R"),
// 		"can_update": ec.canAction(c, "U"),
// 		"can_delete": ec.canAction(c, "D"),
// 	}
// }

// func (ec *ExpenseController) baseSelectSQL() string {
// 	ec.detectSchemaColumns()
// 	cols := []string{
// 		"id",
// 		"COALESCE(DATE_FORMAT(date, '%Y-%m-%d'), '') AS date",
// 		"kbd_no",
// 		"COALESCE(reference_no, '') AS reference_no",
// 		"contact_id",
// 		"account_code",
// 		"payment_code",
// 		"status",
// 		"CASE WHEN paid_at IS NOT NULL THEN DATE_FORMAT(paid_at, '%Y-%m-%d') ELSE NULL END AS paid_at",
// 		"payment_proof",
// 		"COALESCE(amount, 0) AS amount",
// 		"COALESCE(ppn_amount, 0) AS ppn_amount",
// 		"COALESCE(pph_amount, 0) AS pph_amount",
// 		"COALESCE(description, '') AS description",
// 	}
// 	if ec.hasTaxCols {
// 		cols = append(cols, "ppn_account_code", "pph_account_code")
// 	}
// 	if ec.hasReimbCols {
// 		cols = append(cols, "kbd_type", "reimbursement_title", "COALESCE(section_order, 0) AS section_order")
// 	}
// 	return strings.Join(cols, ", ")
// }

// func resolveProofURL(path *string) *string {
// 	if path == nil || strings.TrimSpace(*path) == "" {
// 		return nil
// 	}
// 	p := strings.TrimSpace(*path)
// 	if strings.HasPrefix(p, "http://") || strings.HasPrefix(p, "https://") {
// 		return &p
// 	}
// 	baseURL := strings.TrimRight(os.Getenv("APP_URL"), "/")
// 	if baseURL != "" {
// 		full := baseURL + "/uploads/" + strings.TrimLeft(p, "/")
// 		return &full
// 	}
// 	rel := "/uploads/" + strings.TrimLeft(p, "/")
// 	return &rel
// }

// func savePaymentProofFile(c *gin.Context) (*string, error) {
// 	file, err := c.FormFile("payment_proof")
// 	if err != nil {
// 		return nil, nil // opsional jika tidak ada file
// 	}
// 	if file.Size > 5*1024*1024 {
// 		return nil, errors.New("ukuran file bukti pembayaran maksimal 5 MB")
// 	}
// 	ext := strings.ToLower(filepath.Ext(file.Filename))
// 	allowed := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true, ".pdf": true}
// 	if !allowed[ext] {
// 		return nil, errors.New("format bukti pembayaran harus jpg, jpeg, png, webp, atau pdf")
// 	}

// 	uploadDir := filepath.Join("uploads", "expense_payment_proofs")
// 	if err := os.MkdirAll(uploadDir, 0755); err != nil {
// 		return nil, err
// 	}

// 	filename := fmt.Sprintf("proof_%d%s", time.Now().UnixNano(), ext)
// 	fullPath := filepath.Join(uploadDir, filename)
// 	if err := c.SaveUploadedFile(file, fullPath); err != nil {
// 		return nil, err
// 	}

// 	relPath := filepath.ToSlash(filepath.Join("expense_payment_proofs", filename))
// 	return &relPath, nil
// }

// func deleteProofFileIfUnused(db *gorm.DB, relPath *string) {
// 	if relPath == nil || strings.TrimSpace(*relPath) == "" {
// 		return
// 	}
// 	var count int64
// 	db.Table("expenses").Where("payment_proof = ?", *relPath).Count(&count)
// 	if count == 0 {
// 		_ = os.Remove(filepath.Join("uploads", filepath.FromSlash(*relPath)))
// 	}
// }

// func (ec *ExpenseController) formatExpenseRow(r expenseRow, contactMap map[uint]string, accMap map[string]string) gin.H {
// 	kbdType := "regular"
// 	if r.KbdType != nil && strings.TrimSpace(*r.KbdType) != "" {
// 		kbdType = *r.KbdType
// 	}

// 	var contactObj interface{}
// 	if r.ContactID != nil {
// 		if name, ok := contactMap[*r.ContactID]; ok {
// 			contactObj = gin.H{"id": *r.ContactID, "name": name}
// 		}
// 	}

// 	var accObj interface{}
// 	if name, ok := accMap[r.AccountCode]; ok {
// 		accObj = gin.H{"code": r.AccountCode, "name": name}
// 	}

// 	var payAccObj interface{}
// 	if r.PaymentCode != nil && *r.PaymentCode != "" {
// 		if name, ok := accMap[*r.PaymentCode]; ok {
// 			payAccObj = gin.H{"code": *r.PaymentCode, "name": name}
// 		}
// 	}

// 	var ppnAccObj interface{}
// 	if r.PpnAccountCode != nil && *r.PpnAccountCode != "" {
// 		if name, ok := accMap[*r.PpnAccountCode]; ok {
// 			ppnAccObj = gin.H{"code": *r.PpnAccountCode, "name": name}
// 		}
// 	}

// 	var pphAccObj interface{}
// 	if r.PphAccountCode != nil && *r.PphAccountCode != "" {
// 		if name, ok := accMap[*r.PphAccountCode]; ok {
// 			pphAccObj = gin.H{"code": *r.PphAccountCode, "name": name}
// 		}
// 	}

// 	return gin.H{
// 		"id":                  r.ID,
// 		"date":                r.Date,
// 		"kbd_no":              r.KbdNo,
// 		"reference_no":        r.ReferenceNo,
// 		"contact_id":          r.ContactID,
// 		"account_code":        r.AccountCode,
// 		"payment_code":        r.PaymentCode,
// 		"status":              r.Status,
// 		"paid_at":             r.PaidAt,
// 		"payment_proof":       r.PaymentProof,
// 		"payment_proof_url":   resolveProofURL(r.PaymentProof),
// 		"amount":              r.Amount,
// 		"ppn_amount":          r.PpnAmount,
// 		"pph_amount":          r.PphAmount,
// 		"ppn_account_code":    r.PpnAccountCode,
// 		"pph_account_code":    r.PphAccountCode,
// 		"kbd_type":            kbdType,
// 		"reimbursement_title": r.ReimbursementTitle,
// 		"section_order":       r.SectionOrder,
// 		"description":         r.Description,
// 		"contact":             contactObj,
// 		"account":             accObj,
// 		"payment_account":     payAccObj,
// 		"ppn_account":         ppnAccObj,
// 		"pph_account":         pphAccObj,
// 	}
// }

// func (ec *ExpenseController) loadRelationMaps(db *gorm.DB) (map[uint]string, map[string]string) {
// 	contactMap := make(map[uint]string)
// 	var contacts []struct {
// 		ID   uint
// 		Name string
// 	}
// 	db.Table("contacts").Select("id, name").Scan(&contacts)
// 	for _, ct := range contacts {
// 		contactMap[ct.ID] = ct.Name
// 	}

// 	accMap := make(map[string]string)
// 	var accounts []struct {
// 		Code string
// 		Name string
// 	}
// 	db.Table("accounts").Select("code, name").Scan(&accounts)
// 	for _, a := range accounts {
// 		accMap[a.Code] = a.Name
// 	}
// 	return contactMap, accMap
// }

// // --- RESOLUSI AKUN PPN & PPH ---
// func (ec *ExpenseController) resolvePpnAccountCode(db *gorm.DB, requested string) string {
// 	code := strings.TrimSpace(requested)
// 	if code != "" {
// 		var acc models.Account
// 		if err := db.Select("code").Where("code = ? AND is_header = ?", code, false).First(&acc).Error; err == nil {
// 			return acc.Code
// 		}
// 	}

// 	var ppnMasukan models.Account
// 	if err := db.Select("code").Where("is_header = ? AND LOWER(name) LIKE ?", false, "%ppn masukan%").Order("code ASC").First(&ppnMasukan).Error; err == nil {
// 		return ppnMasukan.Code
// 	}

// 	var anyPpn models.Account
// 	if err := db.Select("code").Where("is_header = ? AND LOWER(name) LIKE ?", false, "%ppn%").Order("code ASC").First(&anyPpn).Error; err == nil {
// 		return anyPpn.Code
// 	}
// 	return ""
// }

// func (ec *ExpenseController) resolvePphAccountCode(db *gorm.DB, requested, expenseAccCode, description string) string {
// 	code := strings.TrimSpace(requested)
// 	if code != "" {
// 		var acc models.Account
// 		if err := db.Select("code").Where("code = ? AND is_header = ?", code, false).First(&acc).Error; err == nil {
// 			return acc.Code
// 		}
// 	}

// 	descLower := strings.ToLower(description)
// 	expCode := strings.TrimSpace(expenseAccCode)

// 	// var preferred []string
// 	// if expCode == "721" || expCode == "722" || expCode == "723" || expCode == "725" ||
// 	// 	strings.Contains(descLower, "komisi") ||
// 	// 	strings.Contains(descLower, "gaji") ||
// 	// 	strings.Contains(descLower, "lembur") ||
// 	// 	strings.Contains(descLower, "pph 21") {
// 	// 	preferred = []string{"321", "323"}
// 	// } else if expCode == "741" || expCode == "742" ||
// 	// 	strings.Contains(descLower, "sewa") ||
// 	// 	strings.Contains(descLower, "4(2)") ||
// 	// 	strings.Contains(descLower, "4 (2)") {
// 	// 	preferred = []string{"326", "323"}
// 	// } else {
// 	// 	preferred = []string{"323", "321"}
// 	// }

// 	// for _, pref := range preferred {
// 	// 	var found models.Account
// 	// 	if err := db.Select("code").Where("code = ? AND is_header = ?", pref, false).First(&found).Error; err == nil {
// 	// 		return found.Code
// 	// 	}
// 	// }

// 	// var anyPph models.Account
// 	// if err := db.Select("code").
// 	// 	Where("is_header = ? AND LOWER(name) LIKE ? AND (code LIKE '3%' OR code LIKE '2%')", false, "%pph%").
// 	// 	Order("code ASC").
// 	// 	First(&anyPph).Error; err == nil {
// 	// 	return anyPph.Code
// 	// }
// 	// return ""

// 	var preferred []string
// 	if expCode == "520.002" ||
// 		strings.Contains(descLower, "komisi") ||
// 		strings.Contains(descLower, "gaji") ||
// 		strings.Contains(descLower, "lembur") ||
// 		strings.Contains(descLower, "pph 21") {
// 		preferred = []string{"212.001", "212.003"}
// 	} else if strings.Contains(descLower, "sewa") ||
// 		strings.Contains(descLower, "4(2)") ||
// 		strings.Contains(descLower, "4 (2)") {
// 		preferred = []string{"212.008", "212.003"}
// 	} else {
// 		preferred = []string{"212.003", "212.001"}
// 	}

// 	for _, pref := range preferred {
// 		var found models.Account
// 		if err := db.Select("code").Where("code = ? AND is_header = ?", pref, false).First(&found).Error; err == nil {
// 			return found.Code
// 		}
// 	}

// 	var anyPph models.Account
// 	if err := db.Select("code").
// 		Where("is_header = ? AND LOWER(name) LIKE ? AND code LIKE '212%'", false, "%pph%").
// 		Order("code ASC").
// 		First(&anyPph).Error; err == nil {
// 		return anyPph.Code
// 	}
// 	return ""
// }

// // --- JURNAL PSAK ---
// func (ec *ExpenseController) buildExpenseEntries(
// 	db *gorm.DB,
// 	journalID uint,
// 	expenseAccCode string,
// 	amount float64,
// 	ppn float64,
// 	ppnAccCode string,
// 	pph float64,
// 	pphAccCode string,
// 	paymentAccCode string,
// 	description string,
// ) ([]models.JournalEntry, error) {
// 	round2 := func(v float64) float64 { return math.Round(v*100) / 100 }
// 	netAmount := round2(amount + ppn - pph)

// 	entries := []models.JournalEntry{
// 		{
// 			JournalID:   journalID,
// 			AccountCode: expenseAccCode,
// 			Debit:       round2(amount),
// 			Credit:      0,
// 		},
// 	}

// 	if ppn > 0 {
// 		resolvedPpn := ec.resolvePpnAccountCode(db, ppnAccCode)
// 		if resolvedPpn == "" {
// 			return nil, errors.New("Akun PPN (PPN Masukan 151 / Hutang PPN 327) tidak ditemukan di CoA.")
// 		}
// 		entries = append(entries, models.JournalEntry{
// 			JournalID:   journalID,
// 			AccountCode: resolvedPpn,
// 			Debit:       round2(ppn),
// 			Credit:      0,
// 		})
// 	}

// 	if pph > 0 {
// 		resolvedPph := ec.resolvePphAccountCode(db, pphAccCode, expenseAccCode, description)
// 		if resolvedPph == "" {
// 			return nil, errors.New("Akun Hutang PPh (321–326) tidak ditemukan di CoA.")
// 		}
// 		entries = append(entries, models.JournalEntry{
// 			JournalID:   journalID,
// 			AccountCode: resolvedPph,
// 			Debit:       0,
// 			Credit:      round2(pph),
// 		})
// 	}

// 	if netAmount > 0 {
// 		entries = append(entries, models.JournalEntry{
// 			JournalID:   journalID,
// 			AccountCode: paymentAccCode,
// 			Debit:       0,
// 			Credit:      netAmount,
// 		})
// 	}

// 	return entries, nil
// }

// func (ec *ExpenseController) deleteExpenseJournals(tx *gorm.DB, expenseID uint) error {
// 	var journalIDs []uint
// 	tx.Table("journals").
// 		Where("reference_no LIKE ? OR reference_no LIKE ?", fmt.Sprintf("EXP-%%-%d", expenseID), fmt.Sprintf("PAY-EXP-%%-%d", expenseID)).
// 		Pluck("id", &journalIDs)

// 	if len(journalIDs) > 0 {
// 		if err := tx.Where("journal_id IN ?", journalIDs).Delete(&models.JournalEntry{}).Error; err != nil {
// 			return err
// 		}
// 		if err := tx.Where("id IN ?", journalIDs).Delete(&models.Journal{}).Error; err != nil {
// 			return err
// 		}
// 	}
// 	return nil
// }

// func (ec *ExpenseController) settleSingleExpense(
// 	tx *gorm.DB,
// 	exp expenseRow,
// 	paymentCode string,
// 	paidAt string,
// 	paymentProofPath *string,
// ) (float64, error) {
// 	ec.detectSchemaColumns()

// 	netAmount := math.Round((exp.Amount+exp.PpnAmount-exp.PphAmount)*100) / 100

// 	var ppnAccCode, pphAccCode *string
// 	if exp.PpnAmount > 0 {
// 		req := ""
// 		if exp.PpnAccountCode != nil {
// 			req = *exp.PpnAccountCode
// 		}
// 		resolved := ec.resolvePpnAccountCode(tx, req)
// 		if resolved == "" {
// 			return 0, errors.New("Akun PPN (PPN Masukan / Hutang PPN) belum tersedia di CoA.")
// 		}
// 		ppnAccCode = &resolved
// 	}
// 	if exp.PphAmount > 0 {
// 		req := ""
// 		if exp.PphAccountCode != nil {
// 			req = *exp.PphAccountCode
// 		}
// 		resolved := ec.resolvePphAccountCode(tx, req, exp.AccountCode, exp.Description)
// 		if resolved == "" {
// 			return 0, errors.New("Akun Hutang PPh (321–326) belum tersedia di CoA.")
// 		}
// 		pphAccCode = &resolved
// 	}

// 	updateData := map[string]interface{}{
// 		"payment_code": paymentCode,
// 		"status":       "Lunas",
// 		"paid_at":      paidAt,
// 		"updated_at":   time.Now(),
// 	}
// 	if ec.hasTaxCols {
// 		updateData["ppn_account_code"] = ppnAccCode
// 		updateData["pph_account_code"] = pphAccCode
// 	}
// 	if paymentProofPath != nil && *paymentProofPath != "" {
// 		updateData["payment_proof"] = *paymentProofPath
// 	}

// 	if err := tx.Table("expenses").Where("id = ?", exp.ID).Updates(updateData).Error; err != nil {
// 		return 0, err
// 	}

// 	if err := ec.deleteExpenseJournals(tx, exp.ID); err != nil {
// 		return 0, err
// 	}

// 	if exp.Amount > 0 {
// 		prefix := "Biaya: "
// 		if exp.ReimbursementTitle != nil && strings.TrimSpace(*exp.ReimbursementTitle) != "" {
// 			prefix = fmt.Sprintf("Reimbursement [%s]: ", strings.TrimSpace(*exp.ReimbursementTitle))
// 		}
// 		jDesc := prefix + exp.Description
// 		if exp.KbdNo != nil && strings.TrimSpace(*exp.KbdNo) != "" {
// 			jDesc += " (KBD: " + strings.TrimSpace(*exp.KbdNo) + ")"
// 		} else if strings.TrimSpace(exp.ReferenceNo) != "" {
// 			jDesc += " (Ref: " + strings.TrimSpace(exp.ReferenceNo) + ")"
// 		}

// 		parsedPaidAt, err := time.Parse("2006-01-02", paidAt)
// 		if err != nil {
// 			parsedPaidAt = time.Now()
// 		}

// 		journal := models.Journal{
// 			Date:        parsedPaidAt,
// 			Description: jDesc,
// 			ReferenceNo: fmt.Sprintf("EXP-%s-%d", parsedPaidAt.Format("20060102"), exp.ID),
// 		}
// 		if err := tx.Create(&journal).Error; err != nil {
// 			return 0, err
// 		}

// 		ppnStr, pphStr := "", ""
// 		if ppnAccCode != nil {
// 			ppnStr = *ppnAccCode
// 		}
// 		if pphAccCode != nil {
// 			pphStr = *pphAccCode
// 		}

// 		entries, err := ec.buildExpenseEntries(
// 			tx,
// 			journal.ID,
// 			exp.AccountCode,
// 			exp.Amount,
// 			exp.PpnAmount,
// 			ppnStr,
// 			exp.PphAmount,
// 			pphStr,
// 			paymentCode,
// 			exp.Description,
// 		)
// 		if err != nil {
// 			return 0, err
// 		}
// 		if err := tx.Create(&entries).Error; err != nil {
// 			return 0, err
// 		}
// 	}

// 	if netAmount < 0 {
// 		return 0, nil
// 	}
// 	return netAmount, nil
// }

// func formatDateID(t time.Time) string {
// 	months := map[time.Month]string{
// 		time.January: "Januari", time.February: "Februari", time.March: "Maret",
// 		time.April: "April", time.May: "Mei", time.June: "Juni",
// 		time.July: "Juli", time.August: "Agustus", time.September: "September",
// 		time.October: "Oktober", time.November: "November", time.December: "Desember",
// 	}
// 	return fmt.Sprintf("%02d %s %d", t.Day(), months[t.Month()], t.Year())
// }

// // --- GENERATE NOMOR KBD ---
// func (ec *ExpenseController) generateKbdNumber(db *gorm.DB) string {
// 	now := time.Now()
// 	roman := map[time.Month]string{
// 		time.January: "I", time.February: "II", time.March: "III", time.April: "IV",
// 		time.May: "V", time.June: "VI", time.July: "VII", time.August: "VIII",
// 		time.September: "IX", time.October: "X", time.November: "XI", time.December: "XII",
// 	}
// 	suffix := fmt.Sprintf("/KBD-MPM/%s/%d", roman[now.Month()], now.Year())

// 	var existing []string
// 	db.Table("expenses").
// 		Where("kbd_no IS NOT NULL AND kbd_no LIKE ?", "%"+suffix).
// 		Distinct("kbd_no").
// 		Pluck("kbd_no", &existing)

// 	maxSeq := 0
// 	for _, code := range existing {
// 		parts := strings.Split(code, "/")
// 		if len(parts) > 0 {
// 			if seq, err := strconv.Atoi(strings.TrimSpace(parts[0])); err == nil && seq > maxSeq {
// 				maxSeq = seq
// 			}
// 		}
// 	}
// 	return fmt.Sprintf("%03d%s", maxSeq+1, suffix)
// }

// // GET /api/expenses?start_date=...&end_date=...
// func (ec *ExpenseController) GetExpenses(c *gin.Context) {
// 	if ec.denyUnless(c, []string{"R"}, "Akses ditolak: Anda tidak memiliki izin melihat data Biaya.") {
// 		return
// 	}

// 	startDate := strings.TrimSpace(c.Query("start_date"))
// 	endDate := strings.TrimSpace(c.Query("end_date"))
// 	refresh := parseBoolQuery(c.Query("refresh"))

// 	sum := md5.Sum([]byte(startDate + "|" + endDate))
// 	ec.cacheMu.RLock()
// 	cacheKey := fmt.Sprintf("api_web_expenses_v%d_index_%s", ec.cacheVer, hex.EncodeToString(sum[:]))
// 	var cached *expenseIndexCacheEntry
// 	if !refresh && ec.indexCache != nil {
// 		if entry, ok := ec.indexCache[cacheKey]; ok && time.Now().Before(entry.expiresAt) {
// 			cached = entry
// 		}
// 	}
// 	ec.cacheMu.RUnlock()

// 	var payload gin.H
// 	if cached != nil {
// 		payload = cached.data
// 	} else {
// 		q := ec.DB.Table("expenses").Select(ec.baseSelectSQL())
// 		if startDate != "" {
// 			q = q.Where("date >= ?", startDate)
// 		}
// 		if endDate != "" {
// 			if parsedEnd, err := time.Parse("2006-01-02", endDate); err == nil {
// 				nextDay := parsedEnd.AddDate(0, 0, 1).Format("2006-01-02")
// 				q = q.Where("date < ?", nextDay)
// 			}
// 		}

// 		var rows []expenseRow
// 		if err := q.Order("date DESC, id DESC").Scan(&rows).Error; err != nil {
// 			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal mengambil data biaya: " + err.Error()})
// 			return
// 		}

// 		contactMap, accMap := ec.loadRelationMaps(ec.DB)
// 		formatted := make([]gin.H, 0, len(rows))
// 		for _, r := range rows {
// 			formatted = append(formatted, ec.formatExpenseRow(r, contactMap, accMap))
// 		}

// 		type idName struct {
// 			ID   uint   `json:"id"`
// 			Name string `json:"name"`
// 		}
// 		var contacts []idName
// 		ec.DB.Table("contacts").Select("id, name").Order("name ASC").Scan(&contacts)

// 		type codeName struct {
// 			Code string `json:"code"`
// 			Name string `json:"name"`
// 		}
// 		// var accounts []codeName
// 		// ec.DB.Table("accounts").
// 		// 	Select("code, name").
// 		// 	Where("is_header = ? AND (code LIKE '7%' OR code LIKE '10%' OR code LIKE '11%' OR code LIKE '15%' OR code LIKE '32%' OR LOWER(name) LIKE '%ppn%' OR LOWER(name) LIKE '%pph%')", false).
// 		// 	Order("code ASC").
// 		// 	Scan(&accounts)

// 		// expenseAccounts, paymentAccounts, ppnAccounts, pphAccounts := []codeName{}, []codeName{}, []codeName{}, []codeName{}
// 		// for _, a := range accounts {
// 		// 	lower := strings.ToLower(a.Name)
// 		// 	if strings.HasPrefix(a.Code, "7") {
// 		// 		expenseAccounts = append(expenseAccounts, a)
// 		// 	}
// 		// 	if strings.HasPrefix(a.Code, "10") || strings.HasPrefix(a.Code, "11") {
// 		// 		paymentAccounts = append(paymentAccounts, a)
// 		// 	}
// 		// 	if strings.Contains(lower, "ppn") || strings.HasPrefix(a.Code, "15") {
// 		// 		ppnAccounts = append(ppnAccounts, a)
// 		// 	}
// 		// 	if strings.Contains(lower, "pph") && (strings.HasPrefix(a.Code, "3") || strings.HasPrefix(a.Code, "2")) {
// 		// 		pphAccounts = append(pphAccounts, a)
// 		// 	}
// 		// }

// 		var accounts []codeName
// 		ec.DB.Table("accounts").
// 			Select("code, name").
// 			Where("is_header = ? AND (code LIKE '5%' OR code LIKE '111%' OR code LIKE '112%' OR code LIKE '116%' OR code LIKE '212%' OR LOWER(name) LIKE '%ppn%' OR LOWER(name) LIKE '%pph%')", false).
// 			Order("code ASC").
// 			Scan(&accounts)

// 		expenseAccounts, paymentAccounts, ppnAccounts, pphAccounts := []codeName{}, []codeName{}, []codeName{}, []codeName{}
// 		for _, a := range accounts {
// 			lower := strings.ToLower(a.Name)
// 			if strings.HasPrefix(a.Code, "5") {
// 				expenseAccounts = append(expenseAccounts, a)
// 			}
// 			if strings.HasPrefix(a.Code, "111") || strings.HasPrefix(a.Code, "112") {
// 				paymentAccounts = append(paymentAccounts, a)
// 			}
// 			if strings.Contains(lower, "ppn") || strings.HasPrefix(a.Code, "116") {
// 				ppnAccounts = append(ppnAccounts, a)
// 			}
// 			if strings.Contains(lower, "pph") && strings.HasPrefix(a.Code, "212") {
// 				pphAccounts = append(pphAccounts, a)
// 			}
// 		}

// 		var sdOut, edOut interface{}
// 		if startDate != "" {
// 			sdOut = startDate
// 		}
// 		if endDate != "" {
// 			edOut = endDate
// 		}

// 		payload = gin.H{
// 			"expenses":        formatted,
// 			"contacts":        contacts,
// 			"expenseAccounts": expenseAccounts,
// 			"paymentAccounts": paymentAccounts,
// 			"ppnAccounts":     ppnAccounts,
// 			"pphAccounts":     pphAccounts,
// 			"startDate":       sdOut,
// 			"endDate":         edOut,
// 		}

// 		ec.cacheMu.Lock()
// 		if ec.indexCache == nil {
// 			ec.indexCache = make(map[string]*expenseIndexCacheEntry)
// 		}
// 		ec.indexCache[cacheKey] = &expenseIndexCacheEntry{
// 			data:      payload,
// 			expiresAt: time.Now().Add(60 * time.Second),
// 		}
// 		ec.cacheMu.Unlock()
// 	}

// 	// Copy map agar permissions selalu fresh per role
// 	respData := gin.H{}
// 	for k, v := range payload {
// 		respData[k] = v
// 	}
// 	respData["permissions"] = ec.expensePermissions(c)

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data":   respData,
// 	})
// }

// // TAHAP 1 (BIASA): POST /api/expenses
// func (ec *ExpenseController) CreateExpense(c *gin.Context) {
// 	if ec.denyUnless(c, []string{"C"}, "Akses ditolak: Anda tidak memiliki izin mencatat pengeluaran Biaya.") {
// 		return
// 	}

// 	var input ExpenseInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Data tidak valid: " + err.Error()})
// 		return
// 	}

// 	if _, err := time.Parse("2006-01-02", input.Date); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Format tanggal tidak valid (gunakan YYYY-MM-DD)."})
// 		return
// 	}

// 	netAmount := input.Amount + input.PpnAmount - input.PphAmount
// 	if netAmount < 0 {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Potongan PPh tidak boleh melebihi total nominal biaya + PPN."})
// 		return
// 	}

// 	var resolvedPpn, resolvedPph *string
// 	if input.PpnAmount > 0 {
// 		code := ec.resolvePpnAccountCode(ec.DB, input.PpnAccountCode)
// 		if code == "" {
// 			c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Akun PPN (PPN Masukan 151 / Hutang PPN 327) tidak ditemukan di CoA."})
// 			return
// 		}
// 		resolvedPpn = &code
// 	}
// 	if input.PphAmount > 0 {
// 		code := ec.resolvePphAccountCode(ec.DB, input.PphAccountCode, input.AccountCode, input.Description)
// 		if code == "" {
// 			c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Akun Hutang PPh (321–326) tidak ditemukan di CoA."})
// 			return
// 		}
// 		resolvedPph = &code
// 	}

// 	kbdNo := strings.TrimSpace(input.KbdNo)
// 	refNo := strings.TrimSpace(input.ReferenceNo)
// 	if kbdNo == "" && refNo != "" && strings.Contains(strings.ToUpper(refNo), "KBD") {
// 		kbdNo = refNo
// 	}

// 	ec.detectSchemaColumns()
// 	createData := map[string]interface{}{
// 		"date":          input.Date,
// 		"kbd_no":        nullableTrimmedString(kbdNo),
// 		"reference_no":  refNo,
// 		"contact_id":    input.ContactID,
// 		"account_code":  input.AccountCode,
// 		"payment_code":  nil,
// 		"status":        "Belum Dibayar",
// 		"paid_at":       nil,
// 		"payment_proof": nil,
// 		"amount":        input.Amount,
// 		"ppn_amount":    input.PpnAmount,
// 		"pph_amount":    input.PphAmount,
// 		"description":   strings.TrimSpace(input.Description),
// 		"created_at":    time.Now(),
// 		"updated_at":    time.Now(),
// 	}
// 	if ec.hasTaxCols {
// 		createData["ppn_account_code"] = resolvedPpn
// 		createData["pph_account_code"] = resolvedPph
// 	}
// 	if ec.hasReimbCols {
// 		reimbTitle := strings.TrimSpace(input.ReimbursementTitle)
// 		kbdType := input.KbdType
// 		if kbdType == "" {
// 			if reimbTitle != "" {
// 				kbdType = "reimbursement"
// 			} else {
// 				kbdType = "regular"
// 			}
// 		}
// 		createData["kbd_type"] = kbdType
// 		createData["reimbursement_title"] = nullableTrimmedString(reimbTitle)
// 		createData["section_order"] = 0
// 	}

// 	if err := ec.DB.Table("expenses").Create(&createData).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal mencatat pengeluaran biaya: " + err.Error()})
// 		return
// 	}

// 	var created expenseRow
// 	ec.DB.Table("expenses").Select(ec.baseSelectSQL()).Order("id DESC").First(&created)
// 	ec.clearRelatedCaches()

// 	contactMap, accMap := ec.loadRelationMaps(ec.DB)
// 	c.JSON(http.StatusCreated, gin.H{
// 		"status":  "success",
// 		"message": "Biaya berhasil dicatat (Menunggu Pembayaran). Jurnal akan terbentuk otomatis saat dibayar.",
// 		"data":    ec.formatExpenseRow(created, contactMap, accMap),
// 	})
// }

// // TAHAP 1 (REIMBURSEMENT MULTI-JUDUL & MULTI-ITEM): POST /api/expenses/reimbursement
// func (ec *ExpenseController) CreateReimbursement(c *gin.Context) {
// 	if ec.denyUnless(c, []string{"C"}, "Akses ditolak: Anda tidak memiliki izin mencatat pengeluaran Reimbursement.") {
// 		return
// 	}

// 	ec.detectSchemaColumns()
// 	if !ec.hasReimbCols {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{
// 			"status":  "error",
// 			"message": "Kolom kbd_type, reimbursement_title, dan section_order belum tersedia di tabel expenses.",
// 		})
// 		return
// 	}

// 	var input ReimbursementStoreInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Data tidak valid: " + err.Error()})
// 		return
// 	}

// 	kbdNo := strings.TrimSpace(input.KbdNo)
// 	globalRefNo := strings.TrimSpace(input.ReferenceNo)

// 	var createdIDs []uint
// 	var grandNetTotal float64
// 	sectionCount := 0

// 	err := ec.DB.Transaction(func(tx *gorm.DB) error {
// 		if kbdNo == "" {
// 			kbdNo = ec.generateKbdNumber(tx)
// 		}

// 		var baseOrder int
// 		tx.Table("expenses").Select("COALESCE(MAX(section_order), 0)").Where("kbd_no = ?", kbdNo).Scan(&baseOrder)

// 		for sIdx, sec := range input.Sections {
// 			title := strings.TrimSpace(sec.Title)
// 			if title == "" {
// 				return errors.New("Setiap bagian/kelompok reimbursement wajib memiliki judul.")
// 			}
// 			secOrder := baseOrder + sIdx + 1
// 			sectionCount++

// 			for iIdx, item := range sec.Items {
// 				itemDate := strings.TrimSpace(item.Date)
// 				if itemDate == "" {
// 					itemDate = input.Date
// 				}
// 				netAmount := math.Round((item.Amount+item.PpnAmount-item.PphAmount)*100) / 100
// 				if netAmount < 0 {
// 					return fmt.Errorf("Potongan PPh melebihi DPP + PPN pada bagian %q item #%d.", title, iIdx+1)
// 				}

// 				var resolvedPpn, resolvedPph *string
// 				if item.PpnAmount > 0 {
// 					code := ec.resolvePpnAccountCode(tx, item.PpnAccountCode)
// 					if code == "" {
// 						return errors.New("Akun PPN (PPN Masukan 151 / Hutang PPN 327) tidak ditemukan di CoA.")
// 					}
// 					resolvedPpn = &code
// 				}
// 				if item.PphAmount > 0 {
// 					code := ec.resolvePphAccountCode(tx, item.PphAccountCode, item.AccountCode, item.Description)
// 					if code == "" {
// 						return errors.New("Akun Hutang PPh (321–326) tidak ditemukan di CoA.")
// 					}
// 					resolvedPph = &code
// 				}

// 				itemRef := strings.TrimSpace(item.ReferenceNo)
// 				if itemRef == "" {
// 					itemRef = globalRefNo
// 				}

// 				rowPayload := map[string]interface{}{
// 					"date":                itemDate,
// 					"kbd_no":              kbdNo,
// 					"kbd_type":            "reimbursement",
// 					"reimbursement_title": title,
// 					"section_order":       secOrder,
// 					"reference_no":        itemRef,
// 					"contact_id":          nil,
// 					"account_code":        item.AccountCode,
// 					"payment_code":        nil,
// 					"status":              "Belum Dibayar",
// 					"paid_at":             nil,
// 					"payment_proof":       nil,
// 					"amount":              item.Amount,
// 					"ppn_amount":          item.PpnAmount,
// 					"pph_amount":          item.PphAmount,
// 					"description":         strings.TrimSpace(item.Description),
// 					"created_at":          time.Now(),
// 					"updated_at":          time.Now(),
// 				}
// 				if ec.hasTaxCols {
// 					rowPayload["ppn_account_code"] = resolvedPpn
// 					rowPayload["pph_account_code"] = resolvedPph
// 				}

// 				if err := tx.Table("expenses").Create(&rowPayload).Error; err != nil {
// 					return err
// 				}
// 				var lastID uint
// 				tx.Raw("SELECT LAST_INSERT_ID()").Scan(&lastID)
// 				createdIDs = append(createdIDs, lastID)
// 				grandNetTotal += netAmount
// 			}
// 		}
// 		return nil
// 	})

// 	if err != nil {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": err.Error()})
// 		return
// 	}

// 	ec.clearRelatedCaches()

// 	var rows []expenseRow
// 	ec.DB.Table("expenses").Select(ec.baseSelectSQL()).Where("id IN ?", createdIDs).Order("section_order ASC, id ASC").Scan(&rows)
// 	contactMap, accMap := ec.loadRelationMaps(ec.DB)
// 	formatted := make([]gin.H, 0, len(rows))
// 	for _, r := range rows {
// 		formatted = append(formatted, ec.formatExpenseRow(r, contactMap, accMap))
// 	}

// 	c.JSON(http.StatusCreated, gin.H{
// 		"status":  "success",
// 		"message": fmt.Sprintf("Reimbursement KBD %s (%d judul bagian, %d pengeluaran) berhasil dicatat!", kbdNo, sectionCount, len(rows)),
// 		"data": gin.H{
// 			"kbdNo":        kbdNo,
// 			"sectionCount": sectionCount,
// 			"count":        len(rows),
// 			"total":        grandNetTotal,
// 			"expenses":     formatted,
// 		},
// 	})
// }

// // TAHAP 2 (SATUAN): POST /api/expenses/:id/pay
// func (ec *ExpenseController) PayExpense(c *gin.Context) {
// 	if ec.denyUnless(c, []string{"C", "U"}, "Akses ditolak: Anda tidak memiliki izin memproses pembayaran Biaya.") {
// 		return
// 	}

// 	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
// 	if err != nil || id == 0 {
// 		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID biaya tidak valid."})
// 		return
// 	}

// 	paymentCode := strings.TrimSpace(c.PostForm("payment_code"))
// 	paidAt := strings.TrimSpace(c.PostForm("paid_at"))
// 	if paymentCode == "" || paidAt == "" {
// 		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "payment_code dan paid_at wajib diisi."})
// 		return
// 	}

// 	uploadedPath, uploadErr := savePaymentProofFile(c)
// 	if uploadErr != nil {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": uploadErr.Error()})
// 		return
// 	}

// 	var bankName string
// 	err = ec.DB.Transaction(func(tx *gorm.DB) error {
// 		var exp expenseRow
// 		if err := tx.Table("expenses").Clauses(clause.Locking{Strength: "UPDATE"}).Select(ec.baseSelectSQL()).Where("id = ?", id).First(&exp).Error; err != nil {
// 			return errors.New("Pengeluaran biaya tidak ditemukan.")
// 		}
// 		if exp.Status != nil && *exp.Status == "Lunas" {
// 			return errors.New("Pengeluaran biaya ini sudah berstatus Lunas.")
// 		}

// 		var bankAcc models.Account
// 		if err := tx.Select("code, name").Where("code = ?", paymentCode).First(&bankAcc).Error; err != nil {
// 			return errors.New("Akun pembayaran tidak ditemukan di CoA.")
// 		}
// 		bankName = bankAcc.Name

// 		_, err := ec.settleSingleExpense(tx, exp, paymentCode, paidAt, uploadedPath)
// 		return err
// 	})

// 	if err != nil {
// 		if uploadedPath != nil {
// 			_ = os.Remove(filepath.Join("uploads", filepath.FromSlash(*uploadedPath)))
// 		}
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": err.Error()})
// 		return
// 	}

// 	ec.clearRelatedCaches()

// 	var fresh expenseRow
// 	ec.DB.Table("expenses").Select(ec.baseSelectSQL()).Where("id = ?", id).First(&fresh)
// 	contactMap, accMap := ec.loadRelationMaps(ec.DB)

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": fmt.Sprintf("Pembayaran biaya berhasil dicatat via %s (Lunas)!", bankName),
// 		"data":    ec.formatExpenseRow(fresh, contactMap, accMap),
// 	})
// }

// // TAHAP 2 (PER NO. KBD SEKALIGUS): POST /api/expenses/pay-kbd
// func (ec *ExpenseController) PayByKbd(c *gin.Context) {
// 	if ec.denyUnless(c, []string{"C", "U"}, "Akses ditolak: Anda tidak memiliki izin melunasi KBD Biaya.") {
// 		return
// 	}

// 	kbdNo := strings.TrimSpace(c.PostForm("kbd_no"))
// 	paymentCode := strings.TrimSpace(c.PostForm("payment_code"))
// 	paidAt := strings.TrimSpace(c.PostForm("paid_at"))
// 	if kbdNo == "" || paymentCode == "" || paidAt == "" {
// 		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "kbd_no, payment_code, dan paid_at wajib diisi."})
// 		return
// 	}

// 	uploadedPath, uploadErr := savePaymentProofFile(c)
// 	if uploadErr != nil {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": uploadErr.Error()})
// 		return
// 	}

// 	var totalPaid float64
// 	var paidCount int
// 	var bankName string

// 	err := ec.DB.Transaction(func(tx *gorm.DB) error {
// 		var unpaid []expenseRow
// 		if err := tx.Table("expenses").
// 			Clauses(clause.Locking{Strength: "UPDATE"}).
// 			Select(ec.baseSelectSQL()).
// 			Where("kbd_no = ? AND (status IS NULL OR status != 'Lunas')", kbdNo).
// 			Order("date ASC, id ASC").
// 			Scan(&unpaid).Error; err != nil {
// 			return err
// 		}

// 		if len(unpaid) == 0 {
// 			return fmt.Errorf("Tidak ada item biaya yang menunggu pembayaran pada No. KBD %s.", kbdNo)
// 		}

// 		var bankAcc models.Account
// 		if err := tx.Select("code, name").Where("code = ?", paymentCode).First(&bankAcc).Error; err != nil {
// 			return errors.New("Akun pembayaran tidak ditemukan di CoA.")
// 		}
// 		bankName = bankAcc.Name

// 		for _, exp := range unpaid {
// 			net, err := ec.settleSingleExpense(tx, exp, paymentCode, paidAt, uploadedPath)
// 			if err != nil {
// 				return err
// 			}
// 			totalPaid += net
// 			paidCount++
// 		}
// 		return nil
// 	})

// 	if err != nil {
// 		if uploadedPath != nil {
// 			_ = os.Remove(filepath.Join("uploads", filepath.FromSlash(*uploadedPath)))
// 		}
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": err.Error()})
// 		return
// 	}

// 	ec.clearRelatedCaches()

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": fmt.Sprintf("Pelunasan KBD %s (%d item, Total Rp %s) berhasil dicatat via %s!", kbdNo, paidCount, formatRupiahID(totalPaid), bankName),
// 		"data": gin.H{
// 			"kbd_no":            kbdNo,
// 			"paid_count":        paidCount,
// 			"total_paid":        totalPaid,
// 			"payment_proof_url": resolveProofURL(uploadedPath),
// 		},
// 	})
// }

// // UPLOAD BUKTI SUSULAN (SATUAN): POST /api/expenses/:id/upload-proof
// func (ec *ExpenseController) UploadProof(c *gin.Context) {
// 	if ec.denyUnless(c, []string{"C", "U"}, "Akses ditolak: Anda tidak memiliki izin mengunggah bukti pembayaran Biaya.") {
// 		return
// 	}

// 	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
// 	if err != nil || id == 0 {
// 		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID biaya tidak valid."})
// 		return
// 	}

// 	uploadedPath, uploadErr := savePaymentProofFile(c)
// 	if uploadErr != nil {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": uploadErr.Error()})
// 		return
// 	}
// 	if uploadedPath == nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "File payment_proof wajib diunggah."})
// 		return
// 	}

// 	var oldProof *string
// 	err = ec.DB.Transaction(func(tx *gorm.DB) error {
// 		var exp expenseRow
// 		if err := tx.Table("expenses").Clauses(clause.Locking{Strength: "UPDATE"}).Select(ec.baseSelectSQL()).Where("id = ?", id).First(&exp).Error; err != nil {
// 			return errors.New("Biaya tidak ditemukan.")
// 		}
// 		isPaid := (exp.Status != nil && *exp.Status == "Lunas") ||
// 			((exp.Status == nil || *exp.Status == "") && exp.PaymentCode != nil && *exp.PaymentCode != "")
// 		if !isPaid {
// 			return errors.New("Biaya ini belum dilunasi. Gunakan tombol Bayar untuk melunasi sekaligus mengunggah bukti.")
// 		}

// 		oldProof = exp.PaymentProof
// 		return tx.Table("expenses").Where("id = ?", id).Update("payment_proof", *uploadedPath).Error
// 	})

// 	if err != nil {
// 		_ = os.Remove(filepath.Join("uploads", filepath.FromSlash(*uploadedPath)))
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": err.Error()})
// 		return
// 	}

// 	if oldProof != nil && *oldProof != *uploadedPath {
// 		deleteProofFileIfUnused(ec.DB, oldProof)
// 	}

// 	ec.clearRelatedCaches()
// 	var fresh expenseRow
// 	ec.DB.Table("expenses").Select(ec.baseSelectSQL()).Where("id = ?", id).First(&fresh)
// 	contactMap, accMap := ec.loadRelationMaps(ec.DB)

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "Bukti pembayaran berhasil diunggah!",
// 		"data":    ec.formatExpenseRow(fresh, contactMap, accMap),
// 	})
// }

// // UPLOAD BUKTI SUSULAN (PER KBD): POST /api/expenses/upload-proof-kbd
// func (ec *ExpenseController) UploadProofByKbd(c *gin.Context) {
// 	if ec.denyUnless(c, []string{"C", "U"}, "Akses ditolak: Anda tidak memiliki izin mengunggah bukti pembayaran KBD.") {
// 		return
// 	}

// 	kbdNo := strings.TrimSpace(c.PostForm("kbd_no"))
// 	if kbdNo == "" {
// 		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "kbd_no wajib diisi."})
// 		return
// 	}

// 	uploadedPath, uploadErr := savePaymentProofFile(c)
// 	if uploadErr != nil {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": uploadErr.Error()})
// 		return
// 	}
// 	if uploadedPath == nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "File payment_proof wajib diunggah."})
// 		return
// 	}

// 	var updatedCount int
// 	var oldPaths []*string

// 	err := ec.DB.Transaction(func(tx *gorm.DB) error {
// 		var paid []expenseRow
// 		if err := tx.Table("expenses").
// 			Clauses(clause.Locking{Strength: "UPDATE"}).
// 			Select(ec.baseSelectSQL()).
// 			Where("kbd_no = ? AND (status = 'Lunas' OR (status IS NULL AND payment_code IS NOT NULL))", kbdNo).
// 			Scan(&paid).Error; err != nil {
// 			return err
// 		}

// 		if len(paid) == 0 {
// 			return fmt.Errorf("Tidak ada item biaya berstatus Lunas pada No. KBD %s.", kbdNo)
// 		}

// 		ids := make([]uint, 0, len(paid))
// 		for _, p := range paid {
// 			ids = append(ids, p.ID)
// 			if p.PaymentProof != nil && *p.PaymentProof != "" {
// 				oldPaths = append(oldPaths, p.PaymentProof)
// 			}
// 		}
// 		updatedCount = len(ids)
// 		return tx.Table("expenses").Where("id IN ?", ids).Update("payment_proof", *uploadedPath).Error
// 	})

// 	if err != nil {
// 		_ = os.Remove(filepath.Join("uploads", filepath.FromSlash(*uploadedPath)))
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": err.Error()})
// 		return
// 	}

// 	for _, oldP := range oldPaths {
// 		if *oldP != *uploadedPath {
// 			deleteProofFileIfUnused(ec.DB, oldP)
// 		}
// 	}

// 	ec.clearRelatedCaches()

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": fmt.Sprintf("Bukti pembayaran untuk KBD %s (%d item Lunas) berhasil diunggah!", kbdNo, updatedCount),
// 		"data": gin.H{
// 			"kbd_no":            kbdNo,
// 			"updated_count":     updatedCount,
// 			"payment_proof_url": resolveProofURL(uploadedPath),
// 		},
// 	})
// }

// // PUT /api/expenses/:id
// func (ec *ExpenseController) UpdateExpense(c *gin.Context) {
// 	if ec.denyUnless(c, []string{"U"}, "Akses ditolak: Anda tidak memiliki izin mengubah catatan Biaya.") {
// 		return
// 	}

// 	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
// 	if err != nil || id == 0 {
// 		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID biaya tidak valid."})
// 		return
// 	}

// 	var input ExpenseInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Data tidak valid: " + err.Error()})
// 		return
// 	}

// 	if input.Amount+input.PpnAmount-input.PphAmount < 0 {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Potongan PPh tidak boleh melebihi total nominal biaya + PPN."})
// 		return
// 	}

// 	ec.detectSchemaColumns()

// 	err = ec.DB.Transaction(func(tx *gorm.DB) error {
// 		var exp expenseRow
// 		if err := tx.Table("expenses").Clauses(clause.Locking{Strength: "UPDATE"}).Select(ec.baseSelectSQL()).Where("id = ?", id).First(&exp).Error; err != nil {
// 			return errors.New("Catatan biaya tidak ditemukan.")
// 		}

// 		isPaid := exp.Status != nil && *exp.Status == "Lunas"

// 		reqPpn := strings.TrimSpace(input.PpnAccountCode)
// 		if reqPpn == "" && exp.PpnAccountCode != nil {
// 			reqPpn = *exp.PpnAccountCode
// 		}
// 		reqPph := strings.TrimSpace(input.PphAccountCode)
// 		if reqPph == "" && exp.PphAccountCode != nil {
// 			reqPph = *exp.PphAccountCode
// 		}

// 		var resolvedPpn, resolvedPph *string
// 		if input.PpnAmount > 0 {
// 			code := ec.resolvePpnAccountCode(tx, reqPpn)
// 			if code == "" {
// 				return errors.New("Akun PPN (PPN Masukan 151 / Hutang PPN 327) tidak ditemukan di CoA.")
// 			}
// 			resolvedPpn = &code
// 		}
// 		if input.PphAmount > 0 {
// 			code := ec.resolvePphAccountCode(tx, reqPph, input.AccountCode, input.Description)
// 			if code == "" {
// 				return errors.New("Akun Hutang PPh (321–326) tidak ditemukan di CoA.")
// 			}
// 			resolvedPph = &code
// 		}

// 		kbdNo := strings.TrimSpace(input.KbdNo)
// 		if kbdNo == "" && exp.KbdNo != nil {
// 			kbdNo = strings.TrimSpace(*exp.KbdNo)
// 		}
// 		refNo := strings.TrimSpace(input.ReferenceNo)
// 		if kbdNo == "" && refNo != "" && strings.Contains(strings.ToUpper(refNo), "KBD") {
// 			kbdNo = refNo
// 		}

// 		var effectivePayCode, effectivePaidAt *string
// 		if isPaid {
// 			pc := strings.TrimSpace(input.PaymentCode)
// 			if pc == "" && exp.PaymentCode != nil {
// 				pc = *exp.PaymentCode
// 			}
// 			if pc != "" {
// 				effectivePayCode = &pc
// 			}
// 			pa := strings.TrimSpace(input.PaidAt)
// 			if pa == "" && exp.PaidAt != nil {
// 				pa = *exp.PaidAt
// 			}
// 			if pa == "" {
// 				pa = input.Date
// 			}
// 			effectivePaidAt = &pa
// 		}

// 		updateData := map[string]interface{}{
// 			"date":         input.Date,
// 			"kbd_no":       nullableTrimmedString(kbdNo),
// 			"reference_no": refNo,
// 			"contact_id":   input.ContactID,
// 			"account_code": input.AccountCode,
// 			"payment_code": effectivePayCode,
// 			"paid_at":      effectivePaidAt,
// 			"amount":       input.Amount,
// 			"ppn_amount":   input.PpnAmount,
// 			"pph_amount":   input.PphAmount,
// 			"description":  strings.TrimSpace(input.Description),
// 			"updated_at":   time.Now(),
// 		}
// 		if ec.hasTaxCols {
// 			updateData["ppn_account_code"] = resolvedPpn
// 			updateData["pph_account_code"] = resolvedPph
// 		}
// 		effectiveReimbTitle := ""
// 		if exp.ReimbursementTitle != nil {
// 			effectiveReimbTitle = strings.TrimSpace(*exp.ReimbursementTitle)
// 		}
// 		if ec.hasReimbCols {
// 			if strings.TrimSpace(input.ReimbursementTitle) != "" {
// 				effectiveReimbTitle = strings.TrimSpace(input.ReimbursementTitle)
// 				updateData["reimbursement_title"] = effectiveReimbTitle
// 			}
// 			if input.KbdType != "" {
// 				updateData["kbd_type"] = input.KbdType
// 			} else if effectiveReimbTitle != "" {
// 				updateData["kbd_type"] = "reimbursement"
// 			}
// 		}

// 		if err := tx.Table("expenses").Where("id = ?", id).Updates(updateData).Error; err != nil {
// 			return err
// 		}

// 		if err := ec.deleteExpenseJournals(tx, uint(id)); err != nil {
// 			return err
// 		}

// 		if isPaid && effectivePayCode != nil && *effectivePayCode != "" {
// 			prefix := "Biaya: "
// 			if effectiveReimbTitle != "" {
// 				prefix = fmt.Sprintf("Reimbursement [%s]: ", effectiveReimbTitle)
// 			}
// 			jDesc := prefix + strings.TrimSpace(input.Description)
// 			if kbdNo != "" {
// 				jDesc += fmt.Sprintf(" (KBD: %s)", kbdNo)
// 			} else if refNo != "" {
// 				jDesc += fmt.Sprintf(" (Ref: %s)", refNo)
// 			}

// 			jDateStr := input.Date
// 			if effectivePaidAt != nil && *effectivePaidAt != "" {
// 				jDateStr = *effectivePaidAt
// 			}
// 			parsedJDate, _ := time.Parse("2006-01-02", jDateStr)

// 			journal := models.Journal{
// 				Date:        parsedJDate,
// 				Description: jDesc,
// 				ReferenceNo: fmt.Sprintf("EXP-%s-%d", parsedJDate.Format("20060102"), id),
// 			}
// 			if err := tx.Create(&journal).Error; err != nil {
// 				return err
// 			}

// 			ppnStr, pphStr := "", ""
// 			if resolvedPpn != nil {
// 				ppnStr = *resolvedPpn
// 			}
// 			if resolvedPph != nil {
// 				pphStr = *resolvedPph
// 			}
// 			entries, err := ec.buildExpenseEntries(
// 				tx, journal.ID, input.AccountCode, input.Amount,
// 				input.PpnAmount, ppnStr, input.PphAmount, pphStr,
// 				*effectivePayCode, input.Description,
// 			)
// 			if err != nil {
// 				return err
// 			}
// 			if err := tx.Create(&entries).Error; err != nil {
// 				return err
// 			}
// 		}
// 		return nil
// 	})

// 	if err != nil {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": err.Error()})
// 		return
// 	}

// 	ec.clearRelatedCaches()
// 	var fresh expenseRow
// 	ec.DB.Table("expenses").Select(ec.baseSelectSQL()).Where("id = ?", id).First(&fresh)
// 	contactMap, accMap := ec.loadRelationMaps(ec.DB)

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "Catatan biaya dan jurnal akuntansinya berhasil diperbarui.",
// 		"data":    ec.formatExpenseRow(fresh, contactMap, accMap),
// 	})
// }

// // DELETE /api/expenses/:id
// func (ec *ExpenseController) DeleteExpense(c *gin.Context) {
// 	if ec.denyUnless(c, []string{"D"}, "Akses ditolak: Anda tidak memiliki izin menghapus catatan Biaya.") {
// 		return
// 	}

// 	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
// 	if err != nil || id == 0 {
// 		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID biaya tidak valid."})
// 		return
// 	}

// 	var proofPath *string
// 	err = ec.DB.Transaction(func(tx *gorm.DB) error {
// 		var exp expenseRow
// 		if err := tx.Table("expenses").Clauses(clause.Locking{Strength: "UPDATE"}).Select(ec.baseSelectSQL()).Where("id = ?", id).First(&exp).Error; err != nil {
// 			return errors.New("Catatan biaya tidak ditemukan.")
// 		}
// 		proofPath = exp.PaymentProof

// 		if err := ec.deleteExpenseJournals(tx, uint(id)); err != nil {
// 			return err
// 		}
// 		return tx.Table("expenses").Where("id = ?", id).Delete(nil).Error
// 	})

// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal menghapus catatan biaya: " + err.Error()})
// 		return
// 	}

// 	deleteProofFileIfUnused(ec.DB, proofPath)
// 	ec.clearRelatedCaches()

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "Catatan biaya dan seluruh jurnal terkait berhasil dihapus.",
// 	})
// }

// // GET /api/expenses/export-kbd?ids=1,2&format=csv|json&mode=regular|reimbursement
// // atau GET /api/expenses/export-kbd?kbd_no=001/KBD-MPM/XII/2026&format=csv|json
// func (ec *ExpenseController) ExportKbd(c *gin.Context) {
// 	if ec.denyUnless(c, []string{"R"}, "Akses ditolak: Anda tidak memiliki izin mencetak/mengekspor KBD Biaya.") {
// 		return
// 	}

// 	ec.detectSchemaColumns()
// 	kbdNoParam := strings.TrimSpace(c.Query("kbd_no"))
// 	rawIds := strings.TrimSpace(c.Query("ids"))
// 	format := c.DefaultQuery("format", "json")
// 	requestedMode := strings.ToLower(strings.TrimSpace(c.Query("mode")))

// 	orderSQL := "date ASC, id ASC"
// 	if ec.hasReimbCols {
// 		orderSQL = "section_order ASC, date ASC, id ASC"
// 	}

// 	var rows []expenseRow
// 	kbdNo := ""

// 	if kbdNoParam != "" {
// 		ec.DB.Table("expenses").Select(ec.baseSelectSQL()).Where("kbd_no = ?", kbdNoParam).Order(orderSQL).Scan(&rows)
// 		if len(rows) == 0 {
// 			c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": fmt.Sprintf("Data pengeluaran untuk No. KBD %s tidak ditemukan.", kbdNoParam)})
// 			return
// 		}
// 		kbdNo = kbdNoParam
// 	} else {
// 		var ids []uint
// 		for _, part := range strings.Split(rawIds, ",") {
// 			if v, err := strconv.ParseUint(strings.TrimSpace(part), 10, 64); err == nil && v > 0 {
// 				ids = append(ids, uint(v))
// 			}
// 		}
// 		if len(ids) == 0 {
// 			c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Pilih minimal 1 pengeluaran untuk dicetak/ekspor."})
// 			return
// 		}
// 		ec.DB.Table("expenses").Select(ec.baseSelectSQL()).Where("id IN ?", ids).Order(orderSQL).Scan(&rows)
// 		if len(rows) == 0 {
// 			c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Pilih minimal 1 pengeluaran untuk dicetak/ekspor."})
// 			return
// 		}

// 		for _, r := range rows {
// 			if r.KbdNo != nil && strings.TrimSpace(*r.KbdNo) != "" {
// 				kbdNo = strings.TrimSpace(*r.KbdNo)
// 				break
// 			}
// 		}
// 		if kbdNo == "" {
// 			for _, r := range rows {
// 				if strings.Contains(strings.ToUpper(r.ReferenceNo), "KBD") {
// 					kbdNo = strings.TrimSpace(r.ReferenceNo)
// 					break
// 				}
// 			}
// 		}
// 		if kbdNo == "" {
// 			kbdNo = ec.generateKbdNumber(ec.DB)
// 		}

// 		needsSync := false
// 		for _, r := range rows {
// 			if r.KbdNo == nil || strings.TrimSpace(*r.KbdNo) != kbdNo {
// 				needsSync = true
// 				break
// 			}
// 		}
// 		if needsSync && (ec.canAction(c, "C") || ec.canAction(c, "U")) {
// 			ec.DB.Table("expenses").Where("id IN ?", ids).Update("kbd_no", kbdNo)
// 			for i := range rows {
// 				k := kbdNo
// 				rows[i].KbdNo = &k
// 			}
// 			ec.clearRelatedCaches()
// 		}
// 	}

// 	isReimbursement := requestedMode == "reimbursement"
// 	if !isReimbursement && requestedMode != "regular" {
// 		for _, r := range rows {
// 			if (r.KbdType != nil && *r.KbdType == "reimbursement") ||
// 				(r.ReimbursementTitle != nil && strings.TrimSpace(*r.ReimbursementTitle) != "") {
// 				isReimbursement = true
// 				break
// 			}
// 		}
// 	}

// 	kbdType := "regular"
// 	reportTitle := "ANGGARAN DANA"
// 	if isReimbursement {
// 		kbdType = "reimbursement"
// 		reportTitle = "ANGGARAN DANA REIMBURSEMENT"
// 	}

// 	contactMap, accMap := ec.loadRelationMaps(ec.DB)
// 	formattedExpenses := make([]gin.H, 0, len(rows))
// 	var total float64

// 	type reimbSection struct {
// 		Title    string  `json:"title"`
// 		Subtotal float64 `json:"subtotal"`
// 		Items    []gin.H `json:"items"`
// 	}
// 	sectionOrderKeys := []string{}
// 	sectionBuckets := map[string]*reimbSection{}

// 	for _, r := range rows {
// 		f := ec.formatExpenseRow(r, contactMap, accMap)
// 		formattedExpenses = append(formattedExpenses, f)
// 		net := r.Amount + r.PpnAmount - r.PphAmount
// 		total += net

// 		if isReimbursement {
// 			title := "Pengeluaran Lainnya"
// 			if r.ReimbursementTitle != nil && strings.TrimSpace(*r.ReimbursementTitle) != "" {
// 				title = strings.TrimSpace(*r.ReimbursementTitle)
// 			}
// 			if _, exists := sectionBuckets[title]; !exists {
// 				sectionOrderKeys = append(sectionOrderKeys, title)
// 				sectionBuckets[title] = &reimbSection{Title: title, Items: []gin.H{}}
// 			}
// 			if net > 0 {
// 				sectionBuckets[title].Subtotal += net
// 			}
// 			sectionBuckets[title].Items = append(sectionBuckets[title].Items, f)
// 		}
// 	}

// 	sections := make([]reimbSection, 0, len(sectionOrderKeys))
// 	for _, k := range sectionOrderKeys {
// 		sections = append(sections, *sectionBuckets[k])
// 	}

// 	creatorName := "Nita"
// 	if uidVal, exists := c.Get("user_id"); exists {
// 		var u models.User
// 		if err := ec.DB.Select("full_name, name").Where("id = ?", uidVal).First(&u).Error; err == nil {
// 			if strings.TrimSpace(u.FullName) != "" {
// 				creatorName = strings.TrimSpace(u.FullName)
// 			} else if strings.TrimSpace(u.Name) != "" {
// 				creatorName = strings.TrimSpace(u.Name)
// 			}
// 		}
// 	}
// 	dateStr := formatDateID(time.Now())

// 	if format == "csv" {
// 		var buf bytes.Buffer
// 		w := csv.NewWriter(&buf)
// 		_ = w.Write([]string{"PT. MEKATATA PERKASA MAKMUR"})
// 		_ = w.Write([]string{reportTitle})
// 		_ = w.Write([]string{"No. " + kbdNo})
// 		_ = w.Write([]string{})
// 		_ = w.Write([]string{"Keperluan :"})

// 		if isReimbursement && len(sections) > 0 {
// 			for sIdx, sec := range sections {
// 				letter := string(rune('A' + (sIdx % 26)))
// 				_ = w.Write([]string{letter + ".", sec.Title})
// 				for iIdx, item := range sec.Items {
// 					netPaid := item["amount"].(float64) + item["ppn_amount"].(float64) - item["pph_amount"].(float64)
// 					_ = w.Write([]string{strconv.Itoa(iIdx + 1), fmt.Sprint(item["description"]), "Rp", fmt.Sprintf("%.0f", netPaid)})
// 				}
// 				_ = w.Write([]string{"", "Subtotal " + sec.Title, "Rp", fmt.Sprintf("%.0f", sec.Subtotal)})
// 				_ = w.Write([]string{})
// 			}
// 		} else {
// 			for i, r := range rows {
// 				netPaid := r.Amount + r.PpnAmount - r.PphAmount
// 				_ = w.Write([]string{strconv.Itoa(i + 1), r.Description, "Rp", fmt.Sprintf("%.0f", netPaid)})
// 			}
// 			_ = w.Write([]string{})
// 		}

// 		_ = w.Write([]string{"", "TOTAL", "Rp", fmt.Sprintf("%.0f", total)})
// 		_ = w.Write([]string{})
// 		_ = w.Write([]string{"Surabaya, " + dateStr})
// 		_ = w.Write([]string{"Dibuat Oleh", "Finance", "Mengetahui"})
// 		_ = w.Write([]string{})
// 		_ = w.Write([]string{})
// 		_ = w.Write([]string{creatorName, "Melisa", "Reynold Tomy Harijanto"})
// 		w.Flush()

// 		safeKbd := strings.ReplaceAll(kbdNo, "/", "-")
// 		prefix := "KBD_"
// 		if isReimbursement {
// 			prefix = "KBD_Reimbursement_"
// 		}
// 		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s%s.csv", prefix, safeKbd))
// 		c.Data(http.StatusOK, "text/csv; charset=utf-8", buf.Bytes())
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data": gin.H{
// 			"expenses":    formattedExpenses,
// 			"sections":    sections,
// 			"kbdType":     kbdType,
// 			"kbdNo":       kbdNo,
// 			"total":       total,
// 			"dateStr":     dateStr,
// 			"creatorName": creatorName,
// 			"reportTitle": reportTitle,
// 		},
// 	})
// }

// controllers/expense_controller.go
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
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"accounting-be/models"
)

type ExpenseController struct {
	DB *gorm.DB

	schemaOnce   sync.Once
	hasTaxCols   bool
	hasReimbCols bool
	cacheMu      sync.RWMutex
	cacheVer     int64
	indexCache   map[string]*expenseIndexCacheEntry
}

const expenseModuleName = "Biaya"

type expenseIndexCacheEntry struct {
	data      gin.H
	expiresAt time.Time
}

type expenseRow struct {
	ID                 uint    `json:"id" gorm:"column:id"`
	Date               string  `json:"date" gorm:"column:date"`
	KbdNo              *string `json:"kbd_no" gorm:"column:kbd_no"`
	ReferenceNo        string  `json:"reference_no" gorm:"column:reference_no"`
	ContactID          *uint   `json:"contact_id" gorm:"column:contact_id"`
	AccountCode        string  `json:"account_code" gorm:"column:account_code"`
	PaymentCode        *string `json:"payment_code" gorm:"column:payment_code"`
	Status             *string `json:"status" gorm:"column:status"`
	PaidAt             *string `json:"paid_at" gorm:"column:paid_at"`
	PaymentProof       *string `json:"payment_proof" gorm:"column:payment_proof"`
	Amount             float64 `json:"amount" gorm:"column:amount"`
	PpnAmount          float64 `json:"ppn_amount" gorm:"column:ppn_amount"`
	PphAmount          float64 `json:"pph_amount" gorm:"column:pph_amount"`
	Description        string  `json:"description" gorm:"column:description"`
	PpnAccountCode     *string `json:"ppn_account_code" gorm:"column:ppn_account_code"`
	PphAccountCode     *string `json:"pph_account_code" gorm:"column:pph_account_code"`
	KbdType            *string `json:"kbd_type" gorm:"column:kbd_type"`
	ReimbursementTitle *string `json:"reimbursement_title" gorm:"column:reimbursement_title"`
	SectionOrder       int     `json:"section_order" gorm:"column:section_order"`
}

type ExpenseInput struct {
	Date               string  `json:"date" binding:"required"`
	KbdNo              string  `json:"kbd_no" binding:"omitempty,max=50"`
	KbdType            string  `json:"kbd_type" binding:"omitempty,oneof=regular reimbursement"`
	ReimbursementTitle string  `json:"reimbursement_title" binding:"omitempty,max=150"`
	ReferenceNo        string  `json:"reference_no" binding:"omitempty,max=50"`
	ContactID          *uint   `json:"contact_id"`
	AccountCode        string  `json:"account_code" binding:"required"`
	PaymentCode        string  `json:"payment_code"`
	PaidAt             string  `json:"paid_at"`
	Amount             float64 `json:"amount" binding:"required,gte=1"`
	PpnAmount          float64 `json:"ppn_amount" binding:"gte=0"`
	PpnAccountCode     string  `json:"ppn_account_code"`
	PphAmount          float64 `json:"pph_amount" binding:"gte=0"`
	PphAccountCode     string  `json:"pph_account_code"`
	Description        string  `json:"description" binding:"required"`
}

type ReimbursementItemInput struct {
	Date           string  `json:"date"`
	AccountCode    string  `json:"account_code" binding:"required"`
	Description    string  `json:"description" binding:"required"`
	ReferenceNo    string  `json:"reference_no" binding:"omitempty,max=50"`
	Amount         float64 `json:"amount" binding:"required,gte=1"`
	PpnAmount      float64 `json:"ppn_amount" binding:"gte=0"`
	PpnAccountCode string  `json:"ppn_account_code"`
	PphAmount      float64 `json:"pph_amount" binding:"gte=0"`
	PphAccountCode string  `json:"pph_account_code"`
}

type ReimbursementSectionInput struct {
	Title string                   `json:"title" binding:"required,max=150"`
	Items []ReimbursementItemInput `json:"items" binding:"required,min=1,dive"`
}

type ReimbursementStoreInput struct {
	Date        string                      `json:"date" binding:"required"`
	KbdNo       string                      `json:"kbd_no" binding:"omitempty,max=50"`
	ReferenceNo string                      `json:"reference_no" binding:"omitempty,max=50"`
	Sections    []ReimbursementSectionInput `json:"sections" binding:"required,min=1,dive"`
}

func (ec *ExpenseController) detectSchemaColumns() {
	ec.schemaOnce.Do(func() {
		m := ec.DB.Migrator()
		ec.hasTaxCols = m.HasColumn("expenses", "ppn_account_code") && m.HasColumn("expenses", "pph_account_code")
		ec.hasReimbCols = m.HasColumn("expenses", "kbd_type") &&
			m.HasColumn("expenses", "reimbursement_title") &&
			m.HasColumn("expenses", "section_order")
	})
}

func (ec *ExpenseController) clearRelatedCaches() {
	ec.cacheMu.Lock()
	ec.cacheVer++
	ec.indexCache = make(map[string]*expenseIndexCacheEntry)
	ec.cacheMu.Unlock()
}

func (ec *ExpenseController) canAction(c *gin.Context, action string) bool {
	role := ""
	if r, exists := c.Get("role"); exists {
		role = fmt.Sprint(r)
	}
	if role == "" {
		return true
	}
	rolePerms := getCachedRolePermissions(ec.DB, false)
	if len(rolePerms) == 0 {
		return true
	}
	modPerms, ok := rolePerms[role]
	if !ok {
		return false
	}
	actions, ok := modPerms[expenseModuleName]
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

func (ec *ExpenseController) denyUnless(c *gin.Context, actions []string, msg string) bool {
	for _, a := range actions {
		if ec.canAction(c, a) {
			return false
		}
	}
	c.JSON(http.StatusForbidden, gin.H{
		"status":  "error",
		"message": msg,
	})
	return true
}

func (ec *ExpenseController) expensePermissions(c *gin.Context) gin.H {
	return gin.H{
		"can_create": ec.canAction(c, "C"),
		"can_read":   ec.canAction(c, "R"),
		"can_update": ec.canAction(c, "U"),
		"can_delete": ec.canAction(c, "D"),
	}
}

func (ec *ExpenseController) baseSelectSQL() string {
	ec.detectSchemaColumns()
	cols := []string{
		"id",
		"COALESCE(DATE_FORMAT(date, '%Y-%m-%d'), '') AS date",
		"kbd_no",
		"COALESCE(reference_no, '') AS reference_no",
		"contact_id",
		"account_code",
		"payment_code",
		"status",
		"CASE WHEN paid_at IS NOT NULL THEN DATE_FORMAT(paid_at, '%Y-%m-%d') ELSE NULL END AS paid_at",
		"payment_proof",
		"COALESCE(amount, 0) AS amount",
		"COALESCE(ppn_amount, 0) AS ppn_amount",
		"COALESCE(pph_amount, 0) AS pph_amount",
		"COALESCE(description, '') AS description",
	}
	if ec.hasTaxCols {
		cols = append(cols, "ppn_account_code", "pph_account_code")
	}
	if ec.hasReimbCols {
		cols = append(cols, "kbd_type", "reimbursement_title", "COALESCE(section_order, 0) AS section_order")
	}
	return strings.Join(cols, ", ")
}

func resolveProofURL(path *string) *string {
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

func savePaymentProofFile(c *gin.Context) (*string, error) {
	file, err := c.FormFile("payment_proof")
	if err != nil {
		return nil, nil // opsional jika tidak ada file
	}
	if file.Size > 5*1024*1024 {
		return nil, errors.New("ukuran file bukti pembayaran maksimal 5 MB")
	}
	ext := strings.ToLower(filepath.Ext(file.Filename))
	allowed := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true, ".pdf": true}
	if !allowed[ext] {
		return nil, errors.New("format bukti pembayaran harus jpg, jpeg, png, webp, atau pdf")
	}

	uploadDir := filepath.Join("uploads", "expense_payment_proofs")
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return nil, err
	}

	filename := fmt.Sprintf("proof_%d%s", time.Now().UnixNano(), ext)
	fullPath := filepath.Join(uploadDir, filename)
	if err := c.SaveUploadedFile(file, fullPath); err != nil {
		return nil, err
	}

	relPath := filepath.ToSlash(filepath.Join("expense_payment_proofs", filename))
	return &relPath, nil
}

func deleteProofFileIfUnused(db *gorm.DB, relPath *string) {
	if relPath == nil || strings.TrimSpace(*relPath) == "" {
		return
	}
	var count int64
	db.Table("expenses").Where("payment_proof = ?", *relPath).Count(&count)
	if count == 0 {
		_ = os.Remove(filepath.Join("uploads", filepath.FromSlash(*relPath)))
	}
}

func (ec *ExpenseController) formatExpenseRow(r expenseRow, contactMap map[uint]string, accMap map[string]string) gin.H {
	kbdType := "regular"
	if r.KbdType != nil && strings.TrimSpace(*r.KbdType) != "" {
		kbdType = *r.KbdType
	}

	var contactObj interface{}
	if r.ContactID != nil {
		if name, ok := contactMap[*r.ContactID]; ok {
			contactObj = gin.H{"id": *r.ContactID, "name": name}
		}
	}

	var accObj interface{}
	if name, ok := accMap[r.AccountCode]; ok {
		accObj = gin.H{"code": r.AccountCode, "name": name}
	}

	var payAccObj interface{}
	if r.PaymentCode != nil && *r.PaymentCode != "" {
		if name, ok := accMap[*r.PaymentCode]; ok {
			payAccObj = gin.H{"code": *r.PaymentCode, "name": name}
		}
	}

	var ppnAccObj interface{}
	if r.PpnAccountCode != nil && *r.PpnAccountCode != "" {
		if name, ok := accMap[*r.PpnAccountCode]; ok {
			ppnAccObj = gin.H{"code": *r.PpnAccountCode, "name": name}
		}
	}

	var pphAccObj interface{}
	if r.PphAccountCode != nil && *r.PphAccountCode != "" {
		if name, ok := accMap[*r.PphAccountCode]; ok {
			pphAccObj = gin.H{"code": *r.PphAccountCode, "name": name}
		}
	}

	return gin.H{
		"id":                  r.ID,
		"date":                r.Date,
		"kbd_no":              r.KbdNo,
		"reference_no":        r.ReferenceNo,
		"contact_id":          r.ContactID,
		"account_code":        r.AccountCode,
		"payment_code":        r.PaymentCode,
		"status":              r.Status,
		"paid_at":             r.PaidAt,
		"payment_proof":       r.PaymentProof,
		"payment_proof_url":   resolveProofURL(r.PaymentProof),
		"amount":              r.Amount,
		"ppn_amount":          r.PpnAmount,
		"pph_amount":          r.PphAmount,
		"ppn_account_code":    r.PpnAccountCode,
		"pph_account_code":    r.PphAccountCode,
		"kbd_type":            kbdType,
		"reimbursement_title": r.ReimbursementTitle,
		"section_order":       r.SectionOrder,
		"description":         r.Description,
		"contact":             contactObj,
		"account":             accObj,
		"payment_account":     payAccObj,
		"ppn_account":         ppnAccObj,
		"pph_account":         pphAccObj,
	}
}

func (ec *ExpenseController) loadRelationMaps(db *gorm.DB) (map[uint]string, map[string]string) {
	contactMap := make(map[uint]string)
	var contacts []struct {
		ID   uint
		Name string
	}
	db.Table("contacts").Select("id, name").Scan(&contacts)
	for _, ct := range contacts {
		contactMap[ct.ID] = ct.Name
	}

	accMap := make(map[string]string)
	var accounts []struct {
		Code string
		Name string
	}
	db.Table("accounts").Select("code, name").Scan(&accounts)
	for _, a := range accounts {
		accMap[a.Code] = a.Name
	}
	return contactMap, accMap
}

// --- RESOLUSI AKUN PPN & PPH (CoA Terbaru) ---
func (ec *ExpenseController) resolvePpnAccountCode(db *gorm.DB, requested string) string {
	code := strings.TrimSpace(requested)
	if code != "" {
		var acc models.Account
		if err := db.Select("code").Where("code = ? AND is_header = ?", code, false).First(&acc).Error; err == nil {
			return acc.Code
		}
	}

	var ppnMasukan models.Account
	if err := db.Select("code").Where("is_header = ? AND LOWER(name) LIKE ?", false, "%ppn masukan%").Order("code ASC").First(&ppnMasukan).Error; err == nil {
		return ppnMasukan.Code
	}

	var anyPpn models.Account
	if err := db.Select("code").Where("is_header = ? AND LOWER(name) LIKE ?", false, "%ppn%").Order("code ASC").First(&anyPpn).Error; err == nil {
		return anyPpn.Code
	}
	return ""
}

func (ec *ExpenseController) resolvePphAccountCode(db *gorm.DB, requested, expenseAccCode, description string) string {
	code := strings.TrimSpace(requested)
	if code != "" {
		var acc models.Account
		if err := db.Select("code").Where("code = ? AND is_header = ?", code, false).First(&acc).Error; err == nil {
			return acc.Code
		}
	}

	descLower := strings.ToLower(description)
	expCode := strings.TrimSpace(expenseAccCode)

	var preferred []string
	if strings.HasPrefix(expCode, "531") || expCode == "539.002" ||
		strings.Contains(descLower, "komisi") ||
		strings.Contains(descLower, "gaji") ||
		strings.Contains(descLower, "lembur") ||
		strings.Contains(descLower, "pph 21") {
		preferred = []string{"216.001", "216.003"}
	} else if expCode == "513.010" || expCode == "532.004" ||
		strings.Contains(descLower, "sewa") ||
		strings.Contains(descLower, "4(2)") ||
		strings.Contains(descLower, "4 (2)") {
		preferred = []string{"216.006", "216.003"}
	} else {
		preferred = []string{"216.003", "216.001"}
	}

	for _, pref := range preferred {
		var found models.Account
		if err := db.Select("code").Where("code = ? AND is_header = ?", pref, false).First(&found).Error; err == nil {
			return found.Code
		}
	}

	var anyPph models.Account
	if err := db.Select("code").
		Where("is_header = ? AND LOWER(name) LIKE ? AND code LIKE '216%'", false, "%pph%").
		Order("code ASC").
		First(&anyPph).Error; err == nil {
		return anyPph.Code
	}
	return ""
}

// --- JURNAL PSAK ---
func (ec *ExpenseController) buildExpenseEntries(
	db *gorm.DB,
	journalID uint,
	expenseAccCode string,
	amount float64,
	ppn float64,
	ppnAccCode string,
	pph float64,
	pphAccCode string,
	paymentAccCode string,
	description string,
) ([]models.JournalEntry, error) {
	round2 := func(v float64) float64 { return math.Round(v*100) / 100 }
	netAmount := round2(amount + ppn - pph)

	entries := []models.JournalEntry{
		{
			JournalID:   journalID,
			AccountCode: expenseAccCode,
			Debit:       round2(amount),
			Credit:      0,
		},
	}

	if ppn > 0 {
		resolvedPpn := ec.resolvePpnAccountCode(db, ppnAccCode)
		if resolvedPpn == "" {
			return nil, errors.New("Akun PPN (PPN Masukan 116.006 / Utang PPN 216.005) tidak ditemukan di CoA.")
		}
		entries = append(entries, models.JournalEntry{
			JournalID:   journalID,
			AccountCode: resolvedPpn,
			Debit:       round2(ppn),
			Credit:      0,
		})
	}

	if pph > 0 {
		resolvedPph := ec.resolvePphAccountCode(db, pphAccCode, expenseAccCode, description)
		if resolvedPph == "" {
			return nil, errors.New("Akun Utang PPh (216.001–216.007) tidak ditemukan di CoA.")
		}
		entries = append(entries, models.JournalEntry{
			JournalID:   journalID,
			AccountCode: resolvedPph,
			Debit:       0,
			Credit:      round2(pph),
		})
	}

	if netAmount > 0 {
		entries = append(entries, models.JournalEntry{
			JournalID:   journalID,
			AccountCode: paymentAccCode,
			Debit:       0,
			Credit:      netAmount,
		})
	}

	return entries, nil
}

func (ec *ExpenseController) deleteExpenseJournals(tx *gorm.DB, expenseID uint) error {
	var journalIDs []uint
	tx.Table("journals").
		Where("reference_no LIKE ? OR reference_no LIKE ?", fmt.Sprintf("EXP-%%-%d", expenseID), fmt.Sprintf("PAY-EXP-%%-%d", expenseID)).
		Pluck("id", &journalIDs)

	if len(journalIDs) > 0 {
		if err := tx.Where("journal_id IN ?", journalIDs).Delete(&models.JournalEntry{}).Error; err != nil {
			return err
		}
		if err := tx.Where("id IN ?", journalIDs).Delete(&models.Journal{}).Error; err != nil {
			return err
		}
	}
	return nil
}

func (ec *ExpenseController) settleSingleExpense(
	tx *gorm.DB,
	exp expenseRow,
	paymentCode string,
	paidAt string,
	paymentProofPath *string,
) (float64, error) {
	ec.detectSchemaColumns()

	netAmount := math.Round((exp.Amount+exp.PpnAmount-exp.PphAmount)*100) / 100

	var ppnAccCode, pphAccCode *string
	if exp.PpnAmount > 0 {
		req := ""
		if exp.PpnAccountCode != nil {
			req = *exp.PpnAccountCode
		}
		resolved := ec.resolvePpnAccountCode(tx, req)
		if resolved == "" {
			return 0, errors.New("Akun PPN (PPN Masukan 116.006 / Utang PPN 216.005) belum tersedia di CoA.")
		}
		ppnAccCode = &resolved
	}
	if exp.PphAmount > 0 {
		req := ""
		if exp.PphAccountCode != nil {
			req = *exp.PphAccountCode
		}
		resolved := ec.resolvePphAccountCode(tx, req, exp.AccountCode, exp.Description)
		if resolved == "" {
			return 0, errors.New("Akun Utang PPh (216.001–216.007) belum tersedia di CoA.")
		}
		pphAccCode = &resolved
	}

	updateData := map[string]interface{}{
		"payment_code": paymentCode,
		"status":       "Lunas",
		"paid_at":      paidAt,
		"updated_at":   time.Now(),
	}
	if ec.hasTaxCols {
		updateData["ppn_account_code"] = ppnAccCode
		updateData["pph_account_code"] = pphAccCode
	}
	if paymentProofPath != nil && *paymentProofPath != "" {
		updateData["payment_proof"] = *paymentProofPath
	}

	if err := tx.Table("expenses").Where("id = ?", exp.ID).Updates(updateData).Error; err != nil {
		return 0, err
	}

	if err := ec.deleteExpenseJournals(tx, exp.ID); err != nil {
		return 0, err
	}

	if exp.Amount > 0 {
		prefix := "Biaya: "
		if exp.ReimbursementTitle != nil && strings.TrimSpace(*exp.ReimbursementTitle) != "" {
			prefix = fmt.Sprintf("Reimbursement [%s]: ", strings.TrimSpace(*exp.ReimbursementTitle))
		}
		jDesc := prefix + exp.Description
		if exp.KbdNo != nil && strings.TrimSpace(*exp.KbdNo) != "" {
			jDesc += " (KBD: " + strings.TrimSpace(*exp.KbdNo) + ")"
		} else if strings.TrimSpace(exp.ReferenceNo) != "" {
			jDesc += " (Ref: " + strings.TrimSpace(exp.ReferenceNo) + ")"
		}

		parsedPaidAt, err := time.Parse("2006-01-02", paidAt)
		if err != nil {
			parsedPaidAt = time.Now()
		}

		journal := models.Journal{
			Date:        parsedPaidAt,
			Description: jDesc,
			ReferenceNo: fmt.Sprintf("EXP-%s-%d", parsedPaidAt.Format("20060102"), exp.ID),
		}
		if err := tx.Create(&journal).Error; err != nil {
			return 0, err
		}

		ppnStr, pphStr := "", ""
		if ppnAccCode != nil {
			ppnStr = *ppnAccCode
		}
		if pphAccCode != nil {
			pphStr = *pphAccCode
		}

		entries, err := ec.buildExpenseEntries(
			tx,
			journal.ID,
			exp.AccountCode,
			exp.Amount,
			exp.PpnAmount,
			ppnStr,
			exp.PphAmount,
			pphStr,
			paymentCode,
			exp.Description,
		)
		if err != nil {
			return 0, err
		}
		if err := tx.Create(&entries).Error; err != nil {
			return 0, err
		}
	}

	if netAmount < 0 {
		return 0, nil
	}
	return netAmount, nil
}

func formatDateID(t time.Time) string {
	months := map[time.Month]string{
		time.January: "Januari", time.February: "Februari", time.March: "Maret",
		time.April: "April", time.May: "Mei", time.June: "Juni",
		time.July: "Juli", time.August: "Agustus", time.September: "September",
		time.October: "Oktober", time.November: "November", time.December: "Desember",
	}
	return fmt.Sprintf("%02d %s %d", t.Day(), months[t.Month()], t.Year())
}

// --- GENERATE NOMOR KBD ---
func (ec *ExpenseController) generateKbdNumber(db *gorm.DB) string {
	now := time.Now()
	roman := map[time.Month]string{
		time.January: "I", time.February: "II", time.March: "III", time.April: "IV",
		time.May: "V", time.June: "VI", time.July: "VII", time.August: "VIII",
		time.September: "IX", time.October: "X", time.November: "XI", time.December: "XII",
	}
	suffix := fmt.Sprintf("/KBD-MPM/%s/%d", roman[now.Month()], now.Year())

	var existing []string
	db.Table("expenses").
		Where("kbd_no IS NOT NULL AND kbd_no LIKE ?", "%"+suffix).
		Distinct("kbd_no").
		Pluck("kbd_no", &existing)

	maxSeq := 0
	for _, code := range existing {
		parts := strings.Split(code, "/")
		if len(parts) > 0 {
			if seq, err := strconv.Atoi(strings.TrimSpace(parts[0])); err == nil && seq > maxSeq {
				maxSeq = seq
			}
		}
	}
	return fmt.Sprintf("%03d%s", maxSeq+1, suffix)
}

// GET /api/expenses?start_date=...&end_date=...
func (ec *ExpenseController) GetExpenses(c *gin.Context) {
	if ec.denyUnless(c, []string{"R"}, "Akses ditolak: Anda tidak memiliki izin melihat data Biaya.") {
		return
	}

	startDate := strings.TrimSpace(c.Query("start_date"))
	endDate := strings.TrimSpace(c.Query("end_date"))
	refresh := parseBoolQuery(c.Query("refresh"))

	sum := md5.Sum([]byte(startDate + "|" + endDate))
	ec.cacheMu.RLock()
	cacheKey := fmt.Sprintf("api_web_expenses_v%d_index_%s", ec.cacheVer, hex.EncodeToString(sum[:]))
	var cached *expenseIndexCacheEntry
	if !refresh && ec.indexCache != nil {
		if entry, ok := ec.indexCache[cacheKey]; ok && time.Now().Before(entry.expiresAt) {
			cached = entry
		}
	}
	ec.cacheMu.RUnlock()

	var payload gin.H
	if cached != nil {
		payload = cached.data
	} else {
		q := ec.DB.Table("expenses").Select(ec.baseSelectSQL())
		if startDate != "" {
			q = q.Where("date >= ?", startDate)
		}
		if endDate != "" {
			if parsedEnd, err := time.Parse("2006-01-02", endDate); err == nil {
				nextDay := parsedEnd.AddDate(0, 0, 1).Format("2006-01-02")
				q = q.Where("date < ?", nextDay)
			}
		}

		var rows []expenseRow
		if err := q.Order("date DESC, id DESC").Scan(&rows).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal mengambil data biaya: " + err.Error()})
			return
		}

		contactMap, accMap := ec.loadRelationMaps(ec.DB)
		formatted := make([]gin.H, 0, len(rows))
		for _, r := range rows {
			formatted = append(formatted, ec.formatExpenseRow(r, contactMap, accMap))
		}

		type idName struct {
			ID   uint   `json:"id"`
			Name string `json:"name"`
		}
		var contacts []idName
		ec.DB.Table("contacts").Select("id, name").Order("name ASC").Scan(&contacts)

		type codeName struct {
			Code string `json:"code"`
			Name string `json:"name"`
		}
		var accounts []codeName
		ec.DB.Table("accounts").
			Select("code, name").
			Where("is_header = ? AND (code LIKE '5%' OR code LIKE '111%' OR code LIKE '112%' OR code LIKE '116%' OR code LIKE '216%' OR LOWER(name) LIKE '%ppn%' OR LOWER(name) LIKE '%pph%')", false).
			Order("code ASC").
			Scan(&accounts)

		expenseAccounts, paymentAccounts, ppnAccounts, pphAccounts := []codeName{}, []codeName{}, []codeName{}, []codeName{}
		for _, a := range accounts {
			lower := strings.ToLower(a.Name)
			if strings.HasPrefix(a.Code, "5") {
				expenseAccounts = append(expenseAccounts, a)
			}
			if strings.HasPrefix(a.Code, "111") || strings.HasPrefix(a.Code, "112") {
				paymentAccounts = append(paymentAccounts, a)
			}
			if strings.Contains(lower, "ppn") || strings.HasPrefix(a.Code, "116") {
				ppnAccounts = append(ppnAccounts, a)
			}
			if strings.Contains(lower, "pph") && strings.HasPrefix(a.Code, "216") {
				pphAccounts = append(pphAccounts, a)
			}
		}

		var sdOut, edOut interface{}
		if startDate != "" {
			sdOut = startDate
		}
		if endDate != "" {
			edOut = endDate
		}

		payload = gin.H{
			"expenses":        formatted,
			"contacts":        contacts,
			"expenseAccounts": expenseAccounts,
			"paymentAccounts": paymentAccounts,
			"ppnAccounts":     ppnAccounts,
			"pphAccounts":     pphAccounts,
			"startDate":       sdOut,
			"endDate":         edOut,
		}

		ec.cacheMu.Lock()
		if ec.indexCache == nil {
			ec.indexCache = make(map[string]*expenseIndexCacheEntry)
		}
		ec.indexCache[cacheKey] = &expenseIndexCacheEntry{
			data:      payload,
			expiresAt: time.Now().Add(60 * time.Second),
		}
		ec.cacheMu.Unlock()
	}

	// Copy map agar permissions selalu fresh per role
	respData := gin.H{}
	for k, v := range payload {
		respData[k] = v
	}
	respData["permissions"] = ec.expensePermissions(c)

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   respData,
	})
}

// TAHAP 1 (BIASA): POST /api/expenses
func (ec *ExpenseController) CreateExpense(c *gin.Context) {
	if ec.denyUnless(c, []string{"C"}, "Akses ditolak: Anda tidak memiliki izin mencatat pengeluaran Biaya.") {
		return
	}

	var input ExpenseInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Data tidak valid: " + err.Error()})
		return
	}

	if _, err := time.Parse("2006-01-02", input.Date); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Format tanggal tidak valid (gunakan YYYY-MM-DD)."})
		return
	}

	netAmount := input.Amount + input.PpnAmount - input.PphAmount
	if netAmount < 0 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Potongan PPh tidak boleh melebihi total nominal biaya + PPN."})
		return
	}

	var resolvedPpn, resolvedPph *string
	if input.PpnAmount > 0 {
		code := ec.resolvePpnAccountCode(ec.DB, input.PpnAccountCode)
		if code == "" {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Akun PPN (PPN Masukan 116.006 / Utang PPN 216.005) tidak ditemukan di CoA."})
			return
		}
		resolvedPpn = &code
	}
	if input.PphAmount > 0 {
		code := ec.resolvePphAccountCode(ec.DB, input.PphAccountCode, input.AccountCode, input.Description)
		if code == "" {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Akun Utang PPh (216.001–216.007) tidak ditemukan di CoA."})
			return
		}
		resolvedPph = &code
	}

	kbdNo := strings.TrimSpace(input.KbdNo)
	refNo := strings.TrimSpace(input.ReferenceNo)
	if kbdNo == "" && refNo != "" && strings.Contains(strings.ToUpper(refNo), "KBD") {
		kbdNo = refNo
	}

	ec.detectSchemaColumns()
	createData := map[string]interface{}{
		"date":          input.Date,
		"kbd_no":        nullableTrimmedString(kbdNo),
		"reference_no":  refNo,
		"contact_id":    input.ContactID,
		"account_code":  input.AccountCode,
		"payment_code":  nil,
		"status":        "Belum Dibayar",
		"paid_at":       nil,
		"payment_proof": nil,
		"amount":        input.Amount,
		"ppn_amount":    input.PpnAmount,
		"pph_amount":    input.PphAmount,
		"description":   strings.TrimSpace(input.Description),
		"created_at":    time.Now(),
		"updated_at":    time.Now(),
	}
	if ec.hasTaxCols {
		createData["ppn_account_code"] = resolvedPpn
		createData["pph_account_code"] = resolvedPph
	}
	if ec.hasReimbCols {
		reimbTitle := strings.TrimSpace(input.ReimbursementTitle)
		kbdType := input.KbdType
		if kbdType == "" {
			if reimbTitle != "" {
				kbdType = "reimbursement"
			} else {
				kbdType = "regular"
			}
		}
		createData["kbd_type"] = kbdType
		createData["reimbursement_title"] = nullableTrimmedString(reimbTitle)
		createData["section_order"] = 0
	}

	if err := ec.DB.Table("expenses").Create(&createData).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal mencatat pengeluaran biaya: " + err.Error()})
		return
	}

	var created expenseRow
	ec.DB.Table("expenses").Select(ec.baseSelectSQL()).Order("id DESC").First(&created)
	ec.clearRelatedCaches()

	contactMap, accMap := ec.loadRelationMaps(ec.DB)
	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": "Biaya berhasil dicatat (Menunggu Pembayaran). Jurnal akan terbentuk otomatis saat dibayar.",
		"data":    ec.formatExpenseRow(created, contactMap, accMap),
	})
}

// TAHAP 1 (REIMBURSEMENT MULTI-JUDUL & MULTI-ITEM): POST /api/expenses/reimbursement
func (ec *ExpenseController) CreateReimbursement(c *gin.Context) {
	if ec.denyUnless(c, []string{"C"}, "Akses ditolak: Anda tidak memiliki izin mencatat pengeluaran Reimbursement.") {
		return
	}

	ec.detectSchemaColumns()
	if !ec.hasReimbCols {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"status":  "error",
			"message": "Kolom kbd_type, reimbursement_title, dan section_order belum tersedia di tabel expenses.",
		})
		return
	}

	var input ReimbursementStoreInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Data tidak valid: " + err.Error()})
		return
	}

	kbdNo := strings.TrimSpace(input.KbdNo)
	globalRefNo := strings.TrimSpace(input.ReferenceNo)

	var createdIDs []uint
	var grandNetTotal float64
	sectionCount := 0

	err := ec.DB.Transaction(func(tx *gorm.DB) error {
		if kbdNo == "" {
			kbdNo = ec.generateKbdNumber(tx)
		}

		var baseOrder int
		tx.Table("expenses").Select("COALESCE(MAX(section_order), 0)").Where("kbd_no = ?", kbdNo).Scan(&baseOrder)

		for sIdx, sec := range input.Sections {
			title := strings.TrimSpace(sec.Title)
			if title == "" {
				return errors.New("Setiap bagian/kelompok reimbursement wajib memiliki judul.")
			}
			secOrder := baseOrder + sIdx + 1
			sectionCount++

			for iIdx, item := range sec.Items {
				itemDate := strings.TrimSpace(item.Date)
				if itemDate == "" {
					itemDate = input.Date
				}
				netAmount := math.Round((item.Amount+item.PpnAmount-item.PphAmount)*100) / 100
				if netAmount < 0 {
					return fmt.Errorf("Potongan PPh melebihi DPP + PPN pada bagian %q item #%d.", title, iIdx+1)
				}

				var resolvedPpn, resolvedPph *string
				if item.PpnAmount > 0 {
					code := ec.resolvePpnAccountCode(tx, item.PpnAccountCode)
					if code == "" {
						return errors.New("Akun PPN (PPN Masukan 116.006 / Utang PPN 216.005) tidak ditemukan di CoA.")
					}
					resolvedPpn = &code
				}
				if item.PphAmount > 0 {
					code := ec.resolvePphAccountCode(tx, item.PphAccountCode, item.AccountCode, item.Description)
					if code == "" {
						return errors.New("Akun Utang PPh (216.001–216.007) tidak ditemukan di CoA.")
					}
					resolvedPph = &code
				}

				itemRef := strings.TrimSpace(item.ReferenceNo)
				if itemRef == "" {
					itemRef = globalRefNo
				}

				rowPayload := map[string]interface{}{
					"date":                itemDate,
					"kbd_no":              kbdNo,
					"kbd_type":            "reimbursement",
					"reimbursement_title": title,
					"section_order":       secOrder,
					"reference_no":        itemRef,
					"contact_id":          nil,
					"account_code":        item.AccountCode,
					"payment_code":        nil,
					"status":              "Belum Dibayar",
					"paid_at":             nil,
					"payment_proof":       nil,
					"amount":              item.Amount,
					"ppn_amount":          item.PpnAmount,
					"pph_amount":          item.PphAmount,
					"description":         strings.TrimSpace(item.Description),
					"created_at":          time.Now(),
					"updated_at":          time.Now(),
				}
				if ec.hasTaxCols {
					rowPayload["ppn_account_code"] = resolvedPpn
					rowPayload["pph_account_code"] = resolvedPph
				}

				if err := tx.Table("expenses").Create(&rowPayload).Error; err != nil {
					return err
				}
				var lastID uint
				tx.Raw("SELECT LAST_INSERT_ID()").Scan(&lastID)
				createdIDs = append(createdIDs, lastID)
				grandNetTotal += netAmount
			}
		}
		return nil
	})

	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": err.Error()})
		return
	}

	ec.clearRelatedCaches()

	var rows []expenseRow
	ec.DB.Table("expenses").Select(ec.baseSelectSQL()).Where("id IN ?", createdIDs).Order("section_order ASC, id ASC").Scan(&rows)
	contactMap, accMap := ec.loadRelationMaps(ec.DB)
	formatted := make([]gin.H, 0, len(rows))
	for _, r := range rows {
		formatted = append(formatted, ec.formatExpenseRow(r, contactMap, accMap))
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": fmt.Sprintf("Reimbursement KBD %s (%d judul bagian, %d pengeluaran) berhasil dicatat!", kbdNo, sectionCount, len(rows)),
		"data": gin.H{
			"kbdNo":        kbdNo,
			"sectionCount": sectionCount,
			"count":        len(rows),
			"total":        grandNetTotal,
			"expenses":     formatted,
		},
	})
}

// TAHAP 2 (SATUAN): POST /api/expenses/:id/pay
func (ec *ExpenseController) PayExpense(c *gin.Context) {
	if ec.denyUnless(c, []string{"C", "U"}, "Akses ditolak: Anda tidak memiliki izin memproses pembayaran Biaya.") {
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID biaya tidak valid."})
		return
	}

	paymentCode := strings.TrimSpace(c.PostForm("payment_code"))
	paidAt := strings.TrimSpace(c.PostForm("paid_at"))
	if paymentCode == "" || paidAt == "" {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "payment_code dan paid_at wajib diisi."})
		return
	}

	uploadedPath, uploadErr := savePaymentProofFile(c)
	if uploadErr != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": uploadErr.Error()})
		return
	}

	var bankName string
	err = ec.DB.Transaction(func(tx *gorm.DB) error {
		var exp expenseRow
		if err := tx.Table("expenses").Clauses(clause.Locking{Strength: "UPDATE"}).Select(ec.baseSelectSQL()).Where("id = ?", id).First(&exp).Error; err != nil {
			return errors.New("Pengeluaran biaya tidak ditemukan.")
		}
		if exp.Status != nil && *exp.Status == "Lunas" {
			return errors.New("Pengeluaran biaya ini sudah berstatus Lunas.")
		}

		var bankAcc models.Account
		if err := tx.Select("code, name").Where("code = ?", paymentCode).First(&bankAcc).Error; err != nil {
			return errors.New("Akun pembayaran tidak ditemukan di CoA.")
		}
		bankName = bankAcc.Name

		_, err := ec.settleSingleExpense(tx, exp, paymentCode, paidAt, uploadedPath)
		return err
	})

	if err != nil {
		if uploadedPath != nil {
			_ = os.Remove(filepath.Join("uploads", filepath.FromSlash(*uploadedPath)))
		}
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": err.Error()})
		return
	}

	ec.clearRelatedCaches()

	var fresh expenseRow
	ec.DB.Table("expenses").Select(ec.baseSelectSQL()).Where("id = ?", id).First(&fresh)
	contactMap, accMap := ec.loadRelationMaps(ec.DB)

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": fmt.Sprintf("Pembayaran biaya berhasil dicatat via %s (Lunas)!", bankName),
		"data":    ec.formatExpenseRow(fresh, contactMap, accMap),
	})
}

// TAHAP 2 (PER NO. KBD SEKALIGUS): POST /api/expenses/pay-kbd
func (ec *ExpenseController) PayByKbd(c *gin.Context) {
	if ec.denyUnless(c, []string{"C", "U"}, "Akses ditolak: Anda tidak memiliki izin melunasi KBD Biaya.") {
		return
	}

	kbdNo := strings.TrimSpace(c.PostForm("kbd_no"))
	paymentCode := strings.TrimSpace(c.PostForm("payment_code"))
	paidAt := strings.TrimSpace(c.PostForm("paid_at"))
	if kbdNo == "" || paymentCode == "" || paidAt == "" {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "kbd_no, payment_code, dan paid_at wajib diisi."})
		return
	}

	uploadedPath, uploadErr := savePaymentProofFile(c)
	if uploadErr != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": uploadErr.Error()})
		return
	}

	var totalPaid float64
	var paidCount int
	var bankName string

	err := ec.DB.Transaction(func(tx *gorm.DB) error {
		var unpaid []expenseRow
		if err := tx.Table("expenses").
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Select(ec.baseSelectSQL()).
			Where("kbd_no = ? AND (status IS NULL OR status != 'Lunas')", kbdNo).
			Order("date ASC, id ASC").
			Scan(&unpaid).Error; err != nil {
			return err
		}

		if len(unpaid) == 0 {
			return fmt.Errorf("Tidak ada item biaya yang menunggu pembayaran pada No. KBD %s.", kbdNo)
		}

		var bankAcc models.Account
		if err := tx.Select("code, name").Where("code = ?", paymentCode).First(&bankAcc).Error; err != nil {
			return errors.New("Akun pembayaran tidak ditemukan di CoA.")
		}
		bankName = bankAcc.Name

		for _, exp := range unpaid {
			net, err := ec.settleSingleExpense(tx, exp, paymentCode, paidAt, uploadedPath)
			if err != nil {
				return err
			}
			totalPaid += net
			paidCount++
		}
		return nil
	})

	if err != nil {
		if uploadedPath != nil {
			_ = os.Remove(filepath.Join("uploads", filepath.FromSlash(*uploadedPath)))
		}
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": err.Error()})
		return
	}

	ec.clearRelatedCaches()

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": fmt.Sprintf("Pelunasan KBD %s (%d item, Total Rp %s) berhasil dicatat via %s!", kbdNo, paidCount, formatRupiahID(totalPaid), bankName),
		"data": gin.H{
			"kbd_no":            kbdNo,
			"paid_count":        paidCount,
			"total_paid":        totalPaid,
			"payment_proof_url": resolveProofURL(uploadedPath),
		},
	})
}

// UPLOAD BUKTI SUSULAN (SATUAN): POST /api/expenses/:id/upload-proof
func (ec *ExpenseController) UploadProof(c *gin.Context) {
	if ec.denyUnless(c, []string{"C", "U"}, "Akses ditolak: Anda tidak memiliki izin mengunggah bukti pembayaran Biaya.") {
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID biaya tidak valid."})
		return
	}

	uploadedPath, uploadErr := savePaymentProofFile(c)
	if uploadErr != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": uploadErr.Error()})
		return
	}
	if uploadedPath == nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "File payment_proof wajib diunggah."})
		return
	}

	var oldProof *string
	err = ec.DB.Transaction(func(tx *gorm.DB) error {
		var exp expenseRow
		if err := tx.Table("expenses").Clauses(clause.Locking{Strength: "UPDATE"}).Select(ec.baseSelectSQL()).Where("id = ?", id).First(&exp).Error; err != nil {
			return errors.New("Biaya tidak ditemukan.")
		}
		isPaid := (exp.Status != nil && *exp.Status == "Lunas") ||
			((exp.Status == nil || *exp.Status == "") && exp.PaymentCode != nil && *exp.PaymentCode != "")
		if !isPaid {
			return errors.New("Biaya ini belum dilunasi. Gunakan tombol Bayar untuk melunasi sekaligus mengunggah bukti.")
		}

		oldProof = exp.PaymentProof
		return tx.Table("expenses").Where("id = ?", id).Update("payment_proof", *uploadedPath).Error
	})

	if err != nil {
		_ = os.Remove(filepath.Join("uploads", filepath.FromSlash(*uploadedPath)))
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": err.Error()})
		return
	}

	if oldProof != nil && *oldProof != *uploadedPath {
		deleteProofFileIfUnused(ec.DB, oldProof)
	}

	ec.clearRelatedCaches()
	var fresh expenseRow
	ec.DB.Table("expenses").Select(ec.baseSelectSQL()).Where("id = ?", id).First(&fresh)
	contactMap, accMap := ec.loadRelationMaps(ec.DB)

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Bukti pembayaran berhasil diunggah!",
		"data":    ec.formatExpenseRow(fresh, contactMap, accMap),
	})
}

// UPLOAD BUKTI SUSULAN (PER KBD): POST /api/expenses/upload-proof-kbd
func (ec *ExpenseController) UploadProofByKbd(c *gin.Context) {
	if ec.denyUnless(c, []string{"C", "U"}, "Akses ditolak: Anda tidak memiliki izin mengunggah bukti pembayaran KBD.") {
		return
	}

	kbdNo := strings.TrimSpace(c.PostForm("kbd_no"))
	if kbdNo == "" {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "kbd_no wajib diisi."})
		return
	}

	uploadedPath, uploadErr := savePaymentProofFile(c)
	if uploadErr != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": uploadErr.Error()})
		return
	}
	if uploadedPath == nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "File payment_proof wajib diunggah."})
		return
	}

	var updatedCount int
	var oldPaths []*string

	err := ec.DB.Transaction(func(tx *gorm.DB) error {
		var paid []expenseRow
		if err := tx.Table("expenses").
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Select(ec.baseSelectSQL()).
			Where("kbd_no = ? AND (status = 'Lunas' OR (status IS NULL AND payment_code IS NOT NULL))", kbdNo).
			Scan(&paid).Error; err != nil {
			return err
		}

		if len(paid) == 0 {
			return fmt.Errorf("Tidak ada item biaya berstatus Lunas pada No. KBD %s.", kbdNo)
		}

		ids := make([]uint, 0, len(paid))
		for _, p := range paid {
			ids = append(ids, p.ID)
			if p.PaymentProof != nil && *p.PaymentProof != "" {
				oldPaths = append(oldPaths, p.PaymentProof)
			}
		}
		updatedCount = len(ids)
		return tx.Table("expenses").Where("id IN ?", ids).Update("payment_proof", *uploadedPath).Error
	})

	if err != nil {
		_ = os.Remove(filepath.Join("uploads", filepath.FromSlash(*uploadedPath)))
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": err.Error()})
		return
	}

	for _, oldP := range oldPaths {
		if *oldP != *uploadedPath {
			deleteProofFileIfUnused(ec.DB, oldP)
		}
	}

	ec.clearRelatedCaches()

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": fmt.Sprintf("Bukti pembayaran untuk KBD %s (%d item Lunas) berhasil diunggah!", kbdNo, updatedCount),
		"data": gin.H{
			"kbd_no":            kbdNo,
			"updated_count":     updatedCount,
			"payment_proof_url": resolveProofURL(uploadedPath),
		},
	})
}

// PUT /api/expenses/:id
func (ec *ExpenseController) UpdateExpense(c *gin.Context) {
	if ec.denyUnless(c, []string{"U"}, "Akses ditolak: Anda tidak memiliki izin mengubah catatan Biaya.") {
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID biaya tidak valid."})
		return
	}

	var input ExpenseInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Data tidak valid: " + err.Error()})
		return
	}

	if input.Amount+input.PpnAmount-input.PphAmount < 0 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Potongan PPh tidak boleh melebihi total nominal biaya + PPN."})
		return
	}

	ec.detectSchemaColumns()

	err = ec.DB.Transaction(func(tx *gorm.DB) error {
		var exp expenseRow
		if err := tx.Table("expenses").Clauses(clause.Locking{Strength: "UPDATE"}).Select(ec.baseSelectSQL()).Where("id = ?", id).First(&exp).Error; err != nil {
			return errors.New("Catatan biaya tidak ditemukan.")
		}

		isPaid := exp.Status != nil && *exp.Status == "Lunas"

		reqPpn := strings.TrimSpace(input.PpnAccountCode)
		if reqPpn == "" && exp.PpnAccountCode != nil {
			reqPpn = *exp.PpnAccountCode
		}
		reqPph := strings.TrimSpace(input.PphAccountCode)
		if reqPph == "" && exp.PphAccountCode != nil {
			reqPph = *exp.PphAccountCode
		}

		var resolvedPpn, resolvedPph *string
		if input.PpnAmount > 0 {
			code := ec.resolvePpnAccountCode(tx, reqPpn)
			if code == "" {
				return errors.New("Akun PPN (PPN Masukan 116.006 / Utang PPN 216.005) tidak ditemukan di CoA.")
			}
			resolvedPpn = &code
		}
		if input.PphAmount > 0 {
			code := ec.resolvePphAccountCode(tx, reqPph, input.AccountCode, input.Description)
			if code == "" {
				return errors.New("Akun Utang PPh (216.001–216.007) tidak ditemukan di CoA.")
			}
			resolvedPph = &code
		}

		kbdNo := strings.TrimSpace(input.KbdNo)
		if kbdNo == "" && exp.KbdNo != nil {
			kbdNo = strings.TrimSpace(*exp.KbdNo)
		}
		refNo := strings.TrimSpace(input.ReferenceNo)
		if kbdNo == "" && refNo != "" && strings.Contains(strings.ToUpper(refNo), "KBD") {
			kbdNo = refNo
		}

		var effectivePayCode, effectivePaidAt *string
		if isPaid {
			pc := strings.TrimSpace(input.PaymentCode)
			if pc == "" && exp.PaymentCode != nil {
				pc = *exp.PaymentCode
			}
			if pc != "" {
				effectivePayCode = &pc
			}
			pa := strings.TrimSpace(input.PaidAt)
			if pa == "" && exp.PaidAt != nil {
				pa = *exp.PaidAt
			}
			if pa == "" {
				pa = input.Date
			}
			effectivePaidAt = &pa
		}

		updateData := map[string]interface{}{
			"date":         input.Date,
			"kbd_no":       nullableTrimmedString(kbdNo),
			"reference_no": refNo,
			"contact_id":   input.ContactID,
			"account_code": input.AccountCode,
			"payment_code": effectivePayCode,
			"paid_at":      effectivePaidAt,
			"amount":       input.Amount,
			"ppn_amount":   input.PpnAmount,
			"pph_amount":   input.PphAmount,
			"description":  strings.TrimSpace(input.Description),
			"updated_at":   time.Now(),
		}
		if ec.hasTaxCols {
			updateData["ppn_account_code"] = resolvedPpn
			updateData["pph_account_code"] = resolvedPph
		}
		effectiveReimbTitle := ""
		if exp.ReimbursementTitle != nil {
			effectiveReimbTitle = strings.TrimSpace(*exp.ReimbursementTitle)
		}
		if ec.hasReimbCols {
			if strings.TrimSpace(input.ReimbursementTitle) != "" {
				effectiveReimbTitle = strings.TrimSpace(input.ReimbursementTitle)
				updateData["reimbursement_title"] = effectiveReimbTitle
			}
			if input.KbdType != "" {
				updateData["kbd_type"] = input.KbdType
			} else if effectiveReimbTitle != "" {
				updateData["kbd_type"] = "reimbursement"
			}
		}

		if err := tx.Table("expenses").Where("id = ?", id).Updates(updateData).Error; err != nil {
			return err
		}

		if err := ec.deleteExpenseJournals(tx, uint(id)); err != nil {
			return err
		}

		if isPaid && effectivePayCode != nil && *effectivePayCode != "" {
			prefix := "Biaya: "
			if effectiveReimbTitle != "" {
				prefix = fmt.Sprintf("Reimbursement [%s]: ", effectiveReimbTitle)
			}
			jDesc := prefix + strings.TrimSpace(input.Description)
			if kbdNo != "" {
				jDesc += fmt.Sprintf(" (KBD: %s)", kbdNo)
			} else if refNo != "" {
				jDesc += fmt.Sprintf(" (Ref: %s)", refNo)
			}

			jDateStr := input.Date
			if effectivePaidAt != nil && *effectivePaidAt != "" {
				jDateStr = *effectivePaidAt
			}
			parsedJDate, _ := time.Parse("2006-01-02", jDateStr)

			journal := models.Journal{
				Date:        parsedJDate,
				Description: jDesc,
				ReferenceNo: fmt.Sprintf("EXP-%s-%d", parsedJDate.Format("20060102"), id),
			}
			if err := tx.Create(&journal).Error; err != nil {
				return err
			}

			ppnStr, pphStr := "", ""
			if resolvedPpn != nil {
				ppnStr = *resolvedPpn
			}
			if resolvedPph != nil {
				pphStr = *resolvedPph
			}
			entries, err := ec.buildExpenseEntries(
				tx, journal.ID, input.AccountCode, input.Amount,
				input.PpnAmount, ppnStr, input.PphAmount, pphStr,
				*effectivePayCode, input.Description,
			)
			if err != nil {
				return err
			}
			if err := tx.Create(&entries).Error; err != nil {
				return err
			}
		}
		return nil
	})

	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": err.Error()})
		return
	}

	ec.clearRelatedCaches()
	var fresh expenseRow
	ec.DB.Table("expenses").Select(ec.baseSelectSQL()).Where("id = ?", id).First(&fresh)
	contactMap, accMap := ec.loadRelationMaps(ec.DB)

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Catatan biaya dan jurnal akuntansinya berhasil diperbarui.",
		"data":    ec.formatExpenseRow(fresh, contactMap, accMap),
	})
}

// DELETE /api/expenses/:id
func (ec *ExpenseController) DeleteExpense(c *gin.Context) {
	if ec.denyUnless(c, []string{"D"}, "Akses ditolak: Anda tidak memiliki izin menghapus catatan Biaya.") {
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID biaya tidak valid."})
		return
	}

	var proofPath *string
	err = ec.DB.Transaction(func(tx *gorm.DB) error {
		var exp expenseRow
		if err := tx.Table("expenses").Clauses(clause.Locking{Strength: "UPDATE"}).Select(ec.baseSelectSQL()).Where("id = ?", id).First(&exp).Error; err != nil {
			return errors.New("Catatan biaya tidak ditemukan.")
		}
		proofPath = exp.PaymentProof

		if err := ec.deleteExpenseJournals(tx, uint(id)); err != nil {
			return err
		}
		return tx.Table("expenses").Where("id = ?", id).Delete(nil).Error
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal menghapus catatan biaya: " + err.Error()})
		return
	}

	deleteProofFileIfUnused(ec.DB, proofPath)
	ec.clearRelatedCaches()

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Catatan biaya dan seluruh jurnal terkait berhasil dihapus.",
	})
}

// GET /api/expenses/export-kbd?ids=1,2&format=csv|json&mode=regular|reimbursement
// atau GET /api/expenses/export-kbd?kbd_no=001/KBD-MPM/XII/2026&format=csv|json
func (ec *ExpenseController) ExportKbd(c *gin.Context) {
	if ec.denyUnless(c, []string{"R"}, "Akses ditolak: Anda tidak memiliki izin mencetak/mengekspor KBD Biaya.") {
		return
	}

	ec.detectSchemaColumns()
	kbdNoParam := strings.TrimSpace(c.Query("kbd_no"))
	rawIds := strings.TrimSpace(c.Query("ids"))
	format := c.DefaultQuery("format", "json")
	requestedMode := strings.ToLower(strings.TrimSpace(c.Query("mode")))

	orderSQL := "date ASC, id ASC"
	if ec.hasReimbCols {
		orderSQL = "section_order ASC, date ASC, id ASC"
	}

	var rows []expenseRow
	kbdNo := ""

	if kbdNoParam != "" {
		ec.DB.Table("expenses").Select(ec.baseSelectSQL()).Where("kbd_no = ?", kbdNoParam).Order(orderSQL).Scan(&rows)
		if len(rows) == 0 {
			c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": fmt.Sprintf("Data pengeluaran untuk No. KBD %s tidak ditemukan.", kbdNoParam)})
			return
		}
		kbdNo = kbdNoParam
	} else {
		var ids []uint
		for _, part := range strings.Split(rawIds, ",") {
			if v, err := strconv.ParseUint(strings.TrimSpace(part), 10, 64); err == nil && v > 0 {
				ids = append(ids, uint(v))
			}
		}
		if len(ids) == 0 {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Pilih minimal 1 pengeluaran untuk dicetak/ekspor."})
			return
		}
		ec.DB.Table("expenses").Select(ec.baseSelectSQL()).Where("id IN ?", ids).Order(orderSQL).Scan(&rows)
		if len(rows) == 0 {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Pilih minimal 1 pengeluaran untuk dicetak/ekspor."})
			return
		}

		for _, r := range rows {
			if r.KbdNo != nil && strings.TrimSpace(*r.KbdNo) != "" {
				kbdNo = strings.TrimSpace(*r.KbdNo)
				break
			}
		}
		if kbdNo == "" {
			for _, r := range rows {
				if strings.Contains(strings.ToUpper(r.ReferenceNo), "KBD") {
					kbdNo = strings.TrimSpace(r.ReferenceNo)
					break
				}
			}
		}
		if kbdNo == "" {
			kbdNo = ec.generateKbdNumber(ec.DB)
		}

		needsSync := false
		for _, r := range rows {
			if r.KbdNo == nil || strings.TrimSpace(*r.KbdNo) != kbdNo {
				needsSync = true
				break
			}
		}
		if needsSync && (ec.canAction(c, "C") || ec.canAction(c, "U")) {
			ec.DB.Table("expenses").Where("id IN ?", ids).Update("kbd_no", kbdNo)
			for i := range rows {
				k := kbdNo
				rows[i].KbdNo = &k
			}
			ec.clearRelatedCaches()
		}
	}

	isReimbursement := requestedMode == "reimbursement"
	if !isReimbursement && requestedMode != "regular" {
		for _, r := range rows {
			if (r.KbdType != nil && *r.KbdType == "reimbursement") ||
				(r.ReimbursementTitle != nil && strings.TrimSpace(*r.ReimbursementTitle) != "") {
				isReimbursement = true
				break
			}
		}
	}

	kbdType := "regular"
	reportTitle := "ANGGARAN DANA"
	if isReimbursement {
		kbdType = "reimbursement"
		reportTitle = "ANGGARAN DANA REIMBURSEMENT"
	}

	contactMap, accMap := ec.loadRelationMaps(ec.DB)
	formattedExpenses := make([]gin.H, 0, len(rows))
	var total float64

	type reimbSection struct {
		Title    string  `json:"title"`
		Subtotal float64 `json:"subtotal"`
		Items    []gin.H `json:"items"`
	}
	sectionOrderKeys := []string{}
	sectionBuckets := map[string]*reimbSection{}

	for _, r := range rows {
		f := ec.formatExpenseRow(r, contactMap, accMap)
		formattedExpenses = append(formattedExpenses, f)
		net := r.Amount + r.PpnAmount - r.PphAmount
		total += net

		if isReimbursement {
			title := "Pengeluaran Lainnya"
			if r.ReimbursementTitle != nil && strings.TrimSpace(*r.ReimbursementTitle) != "" {
				title = strings.TrimSpace(*r.ReimbursementTitle)
			}
			if _, exists := sectionBuckets[title]; !exists {
				sectionOrderKeys = append(sectionOrderKeys, title)
				sectionBuckets[title] = &reimbSection{Title: title, Items: []gin.H{}}
			}
			if net > 0 {
				sectionBuckets[title].Subtotal += net
			}
			sectionBuckets[title].Items = append(sectionBuckets[title].Items, f)
		}
	}

	sections := make([]reimbSection, 0, len(sectionOrderKeys))
	for _, k := range sectionOrderKeys {
		sections = append(sections, *sectionBuckets[k])
	}

	creatorName := "Nita"
	if uidVal, exists := c.Get("user_id"); exists {
		var u models.User
		if err := ec.DB.Select("full_name, name").Where("id = ?", uidVal).First(&u).Error; err == nil {
			if strings.TrimSpace(u.FullName) != "" {
				creatorName = strings.TrimSpace(u.FullName)
			} else if strings.TrimSpace(u.Name) != "" {
				creatorName = strings.TrimSpace(u.Name)
			}
		}
	}
	dateStr := formatDateID(time.Now())

	if format == "csv" {
		var buf bytes.Buffer
		w := csv.NewWriter(&buf)
		_ = w.Write([]string{"PT. MEKATATA PERKASA MAKMUR"})
		_ = w.Write([]string{reportTitle})
		_ = w.Write([]string{"No. " + kbdNo})
		_ = w.Write([]string{})
		_ = w.Write([]string{"Keperluan :"})

		if isReimbursement && len(sections) > 0 {
			for sIdx, sec := range sections {
				letter := string(rune('A' + (sIdx % 26)))
				_ = w.Write([]string{letter + ".", sec.Title})
				for iIdx, item := range sec.Items {
					netPaid := item["amount"].(float64) + item["ppn_amount"].(float64) - item["pph_amount"].(float64)
					_ = w.Write([]string{strconv.Itoa(iIdx + 1), fmt.Sprint(item["description"]), "Rp", fmt.Sprintf("%.0f", netPaid)})
				}
				_ = w.Write([]string{"", "Subtotal " + sec.Title, "Rp", fmt.Sprintf("%.0f", sec.Subtotal)})
				_ = w.Write([]string{})
			}
		} else {
			for i, r := range rows {
				netPaid := r.Amount + r.PpnAmount - r.PphAmount
				_ = w.Write([]string{strconv.Itoa(i + 1), r.Description, "Rp", fmt.Sprintf("%.0f", netPaid)})
			}
			_ = w.Write([]string{})
		}

		_ = w.Write([]string{"", "TOTAL", "Rp", fmt.Sprintf("%.0f", total)})
		_ = w.Write([]string{})
		_ = w.Write([]string{"Surabaya, " + dateStr})
		_ = w.Write([]string{"Dibuat Oleh", "Finance", "Mengetahui"})
		_ = w.Write([]string{})
		_ = w.Write([]string{})
		_ = w.Write([]string{creatorName, "Melisa", "Reynold Tomy Harijanto"})
		w.Flush()

		safeKbd := strings.ReplaceAll(kbdNo, "/", "-")
		prefix := "KBD_"
		if isReimbursement {
			prefix = "KBD_Reimbursement_"
		}
		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s%s.csv", prefix, safeKbd))
		c.Data(http.StatusOK, "text/csv; charset=utf-8", buf.Bytes())
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"expenses":    formattedExpenses,
			"sections":    sections,
			"kbdType":     kbdType,
			"kbdNo":       kbdNo,
			"total":       total,
			"dateStr":     dateStr,
			"creatorName": creatorName,
			"reportTitle": reportTitle,
		},
	})
}
