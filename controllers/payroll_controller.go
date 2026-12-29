// controllers/payroll_controller.go
// package controllers

// import (
// 	"fmt"
// 	"math"
// 	"net/http"
// 	"strings"
// 	"time"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"
// 	"gorm.io/gorm/clause"

// 	"accounting-be/models"
// )

// type PayrollController struct {
// 	DB *gorm.DB
// }

// type EmployeeInput struct {
// 	NIK         string  `json:"nik" binding:"required,max=50"`
// 	Name        string  `json:"name" binding:"required,max=150"`
// 	Position    string  `json:"position" binding:"required,max=100"`
// 	BasicSalary float64 `json:"basic_salary" binding:"gte=0"`
// 	HasBpjs     *bool   `json:"has_bpjs" binding:"required"`
// 	BankAccount string  `json:"bank_account" binding:"max=100"`
// 	AbsentDays  int     `json:"absent_days" binding:"gte=0,lte=31"`
// }

// func roundMoney(val float64) float64 {
// 	return math.Round(val*100) / 100
// }

// func formatPayrollMonthYearID(t time.Time) string {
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
// 	return fmt.Sprintf("%s %d", months[t.Month()], t.Year())
// }

// // GET /api/payroll (Master Karyawan + Riwayat Penggajian + Statistik HRD)
// func (pc *PayrollController) GetPayrollOverview(c *gin.Context) {
// 	var employees []models.Employee
// 	if err := pc.DB.Order("name ASC").Find(&employees).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data karyawan: " + err.Error()})
// 		return
// 	}

// 	var payrolls []models.Payroll
// 	if err := pc.DB.
// 		Preload("Details", func(db *gorm.DB) *gorm.DB {
// 			return db.Order("id ASC")
// 		}).
// 		Preload("Details.Employee").
// 		Order("period_year DESC, period_month DESC, id DESC").
// 		Find(&payrolls).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil riwayat penggajian: " + err.Error()})
// 		return
// 	}

// 	var estimasiGajiPokok float64
// 	var estimasiPotongan float64

// 	for _, emp := range employees {
// 		estimasiGajiPokok += emp.BasicSalary
// 		bpjs := 0.0
// 		if emp.HasBpjs {
// 			bpjs = emp.BasicSalary * 0.03
// 		}
// 		absen := float64(emp.AbsentDays) * (emp.BasicSalary / 22.0) // Asumsi 22 hari kerja/bulan
// 		estimasiPotongan += bpjs + absen
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":              "success",
// 		"employees":           employees,
// 		"payrolls":            payrolls,
// 		"total_employees":     len(employees),
// 		"estimasi_gaji_pokok": roundMoney(estimasiGajiPokok),
// 		"estimasi_potongan":   roundMoney(estimasiPotongan),
// 	})
// }

// // POST /api/payroll/employees
// func (pc *PayrollController) StoreEmployee(c *gin.Context) {
// 	var input EmployeeInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Data karyawan tidak valid: " + err.Error()})
// 		return
// 	}

// 	nik := strings.ToUpper(strings.TrimSpace(input.NIK))
// 	var existingCount int64
// 	pc.DB.Model(&models.Employee{}).Where("nik = ?", nik).Count(&existingCount)
// 	if existingCount > 0 {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "Gagal menambahkan karyawan. NIK sudah terdaftar di sistem."})
// 		return
// 	}

// 	emp := models.Employee{
// 		NIK:         nik,
// 		Name:        strings.TrimSpace(input.Name),
// 		Position:    strings.TrimSpace(input.Position),
// 		BasicSalary: roundMoney(input.BasicSalary),
// 		HasBpjs:     *input.HasBpjs,
// 		BankAccount: strings.TrimSpace(input.BankAccount),
// 		AbsentDays:  input.AbsentDays,
// 	}

// 	if err := pc.DB.Create(&emp).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menambahkan karyawan: " + err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusCreated, gin.H{
// 		"status":  "success",
// 		"message": "Data Karyawan Baru berhasil ditambahkan ke dalam sistem HRD.",
// 		"data":    emp,
// 	})
// }

// // PUT /api/payroll/employees/:id
// func (pc *PayrollController) UpdateEmployee(c *gin.Context) {
// 	id := c.Param("id")
// 	var emp models.Employee
// 	if err := pc.DB.First(&emp, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Data karyawan tidak ditemukan."})
// 		return
// 	}

// 	var input EmployeeInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Data karyawan tidak valid: " + err.Error()})
// 		return
// 	}

// 	nik := strings.ToUpper(strings.TrimSpace(input.NIK))
// 	var dupCount int64
// 	pc.DB.Model(&models.Employee{}).Where("nik = ? AND id != ?", nik, emp.ID).Count(&dupCount)
// 	if dupCount > 0 {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "Gagal memperbarui data karyawan. NIK sudah digunakan karyawan lain."})
// 		return
// 	}

// 	emp.NIK = nik
// 	emp.Name = strings.TrimSpace(input.Name)
// 	emp.Position = strings.TrimSpace(input.Position)
// 	emp.BasicSalary = roundMoney(input.BasicSalary)
// 	emp.HasBpjs = *input.HasBpjs
// 	emp.BankAccount = strings.TrimSpace(input.BankAccount)
// 	emp.AbsentDays = input.AbsentDays

// 	if err := pc.DB.Save(&emp).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui data karyawan: " + err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "Data Karyawan berhasil diperbarui.",
// 		"data":    emp,
// 	})
// }

// // DELETE /api/payroll/employees/:id
// func (pc *PayrollController) DestroyEmployee(c *gin.Context) {
// 	id := c.Param("id")
// 	var emp models.Employee
// 	if err := pc.DB.First(&emp, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Data karyawan tidak ditemukan."})
// 		return
// 	}

// 	var detailCount int64
// 	pc.DB.Model(&models.PayrollDetail{}).Where("employee_id = ?", emp.ID).Count(&detailCount)
// 	if detailCount > 0 {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menghapus karyawan. Data sudah terikat dengan riwayat penggajian."})
// 		return
// 	}

// 	if err := pc.DB.Delete(&emp).Error; err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menghapus karyawan. Data mungkin sudah terikat dengan riwayat penggajian."})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "Data Karyawan berhasil dihapus dari sistem HRD.",
// 	})
// }

// // POST /api/payroll/process (Proses Penggajian Bulan Ini + Jurnal Otomatis + Reset Absen)
// func (pc *PayrollController) ProcessPayroll(c *gin.Context) {
// 	now := time.Now()
// 	month := int(now.Month())
// 	year := now.Year()

// 	tx := pc.DB.Begin()
// 	if tx.Error != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memulai transaksi database."})
// 		return
// 	}

// 	// 1. Cegah proses gaji 2x di bulan yang sama
// 	var existingCount int64
// 	tx.Model(&models.Payroll{}).
// 		Where("period_month = ? AND period_year = ?", month, year).
// 		Count(&existingCount)

// 	if existingCount > 0 {
// 		tx.Rollback()
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "Gaji bulan ini sudah diproses!"})
// 		return
// 	}

// 	var employees []models.Employee
// 	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Order("name ASC").Find(&employees).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membaca data karyawan."})
// 		return
// 	}

// 	if len(employees) == 0 {
// 		tx.Rollback()
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Tidak ada karyawan aktif untuk diproses."})
// 		return
// 	}

// 	// 2. Validasi Akun Akuntansi CoA sebelum membuat record
// 	// var salaryExpenseAcc, bankAcc, payableAcc models.Account

// 	// // Beban Gaji (awalan 6 fallback 5, non-header)
// 	// if err := tx.Where("code LIKE ? AND is_header = ?", "6%", false).Order("code ASC").First(&salaryExpenseAcc).Error; err != nil {
// 	// 	tx.Where("code LIKE ? AND is_header = ?", "5%", false).Order("code ASC").First(&salaryExpenseAcc)
// 	// }

// 	// // Kas/Bank Utama (awalan 10 fallback 11, non-header)
// 	// if err := tx.Where("code LIKE ? AND is_header = ?", "10%", false).Order("code ASC").First(&bankAcc).Error; err != nil {
// 	// 	tx.Where("code LIKE ? AND is_header = ?", "11%", false).Order("code ASC").First(&bankAcc)
// 	// }

// 	// // Hutang BPJS / Potongan (awalan 2, non-header)
// 	// tx.Where("code LIKE ? AND is_header = ?", "2%", false).Order("code ASC").First(&payableAcc)

// 	// if salaryExpenseAcc.Code == "" || bankAcc.Code == "" {
// 	// 	tx.Rollback()
// 	// 	c.JSON(http.StatusUnprocessableEntity, gin.H{
// 	// 		"error": "Konfigurasi Akun Gagal: Akun Beban Gaji (6xx/5xx) atau Akun Kas/Bank (10x/11x) tidak ditemukan di CoA.",
// 	// 	})
// 	// 	return
// 	// }

// 	// 2. Validasi Akun Akuntansi CoA sebelum membuat record (CoA baru: 5=Beban, 111/112=Kas/Bank, 21x/2=Hutang)
// 	var salaryExpenseAcc, bankAcc, payableAcc models.Account

// 	// Beban Gaji / Imbalan Kerja Karyawan (prioritas 520.002, fallback 520%, lalu 5%)
// 	for _, prefix := range []string{"520.002%", "520%", "5%"} {
// 		if err := tx.Where("code LIKE ? AND is_header = ?", prefix, false).Order("code ASC").First(&salaryExpenseAcc).Error; err == nil && salaryExpenseAcc.Code != "" {
// 			break
// 		}
// 	}

// 	// Kas/Bank Utama (prioritas 111% Kas, fallback 112% Bank)
// 	for _, prefix := range []string{"111%", "112%"} {
// 		if err := tx.Where("code LIKE ? AND is_header = ?", prefix, false).Order("code ASC").First(&bankAcc).Error; err == nil && bankAcc.Code != "" {
// 			break
// 		}
// 	}

// 	// Hutang BPJS / Potongan Karyawan (prioritas 213.001, fallback 212.001, 21%, 2%)
// 	for _, prefix := range []string{"213.001%", "212.001%", "21%", "2%"} {
// 		if err := tx.Where("code LIKE ? AND is_header = ?", prefix, false).Order("code ASC").First(&payableAcc).Error; err == nil && payableAcc.Code != "" {
// 			break
// 		}
// 	}

// 	if salaryExpenseAcc.Code == "" || bankAcc.Code == "" {
// 		tx.Rollback()
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{
// 			"error": "Konfigurasi Akun Gagal: Akun Beban Gaji (5xx) atau Akun Kas/Bank (111/112) tidak ditemukan di CoA.",
// 		})
// 		return
// 	}

// 	// 3. Buat Induk Payroll
// 	payroll := models.Payroll{
// 		PeriodMonth: month,
// 		PeriodYear:  year,
// 		Status:      "Dibayar",
// 	}
// 	if err := tx.Create(&payroll).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat header penggajian: " + err.Error()})
// 		return
// 	}

// 	var totalGross, totalDeduction, totalNet float64

// 	// 4. Hitung & simpan slip per karyawan + reset absensi menjadi 0
// 	for _, emp := range employees {
// 		bpjsDeduct := 0.0
// 		if emp.HasBpjs {
// 			bpjsDeduct = roundMoney(emp.BasicSalary * 0.03)
// 		}

// 		// Potongan absensi (asumsi 22 hari kerja/bulan), dibatasi maksimal sisa gaji agar THP tidak negatif
// 		absenceDeduct := roundMoney(float64(emp.AbsentDays) * (emp.BasicSalary / 22.0))
// 		maxAbsence := roundMoney(emp.BasicSalary - bpjsDeduct)
// 		if maxAbsence < 0 {
// 			maxAbsence = 0
// 		}
// 		if absenceDeduct > maxAbsence {
// 			absenceDeduct = maxAbsence
// 		}

// 		net := roundMoney(emp.BasicSalary - bpjsDeduct - absenceDeduct)

// 		detail := models.PayrollDetail{
// 			PayrollID:        payroll.ID,
// 			EmployeeID:       emp.ID,
// 			BasicSalary:      emp.BasicSalary,
// 			Allowance:        0,
// 			BpjsDeduction:    bpjsDeduct,
// 			AbsenceDeduction: absenceDeduct,
// 			TaxDeduction:     0,
// 			NetSalary:        net,
// 		}
// 		if err := tx.Create(&detail).Error; err != nil {
// 			tx.Rollback()
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan slip gaji karyawan: " + err.Error()})
// 			return
// 		}

// 		totalGross = roundMoney(totalGross + emp.BasicSalary)
// 		totalDeduction = roundMoney(totalDeduction + bpjsDeduct + absenceDeduct)
// 		totalNet = roundMoney(totalNet + net)

// 		// Reset absensi karyawan untuk bulan berikutnya
// 		if err := tx.Model(&models.Employee{}).Where("id = ?", emp.ID).Update("absent_days", 0).Error; err != nil {
// 			tx.Rollback()
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mereset absensi karyawan."})
// 			return
// 		}
// 	}

// 	// 5. Catat Jurnal Akuntansi Otomatis (Debit: Beban Gaji | Kredit: Bank + Hutang Potongan)
// 	journalCode := fmt.Sprintf("PAY-%s-%d", now.Format("20060102"), payroll.ID)
// 	journal := models.Journal{
// 		Date:        now,
// 		Description: "Beban Gaji Karyawan Periode " + formatPayrollMonthYearID(now),
// 		ReferenceNo: journalCode,
// 	}
// 	if err := tx.Create(&journal).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat jurnal penggajian: " + err.Error()})
// 		return
// 	}

// 	if totalGross > 0 {
// 		if err := tx.Create(&models.JournalEntry{
// 			JournalID:   journal.ID,
// 			AccountCode: salaryExpenseAcc.Code,
// 			Debit:       totalGross,
// 			Credit:      0,
// 		}).Error; err != nil {
// 			tx.Rollback()
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat debit beban gaji."})
// 			return
// 		}
// 	}

// 	if totalNet > 0 {
// 		if err := tx.Create(&models.JournalEntry{
// 			JournalID:   journal.ID,
// 			AccountCode: bankAcc.Code,
// 			Debit:       0,
// 			Credit:      totalNet,
// 		}).Error; err != nil {
// 			tx.Rollback()
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat kredit kas/bank."})
// 			return
// 		}
// 	}

// 	if totalDeduction > 0 {
// 		creditCode := payableAcc.Code
// 		if creditCode == "" {
// 			// Fallback aman ke bank agar jurnal tidak pernah tidak seimbang
// 			creditCode = bankAcc.Code
// 		}
// 		if err := tx.Create(&models.JournalEntry{
// 			JournalID:   journal.ID,
// 			AccountCode: creditCode,
// 			Debit:       0,
// 			Credit:      totalDeduction,
// 		}).Error; err != nil {
// 			tx.Rollback()
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat kredit potongan gaji."})
// 			return
// 		}
// 	}

// 	// 6. Perbarui total & journal_id pada header Payroll
// 	journalID := journal.ID
// 	payroll.TotalGross = totalGross
// 	payroll.TotalDeduction = totalDeduction
// 	payroll.TotalNet = totalNet
// 	payroll.JournalID = &journalID

// 	if err := tx.Save(&payroll).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui ringkasan penggajian."})
// 		return
// 	}

// 	if err := tx.Commit().Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan transaksi penggajian: " + err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusCreated, gin.H{
// 		"status":       "success",
// 		"message":      fmt.Sprintf("Gaji bulan ini berhasil diproses & dijurnal otomatis (Kode: %s)!", journalCode),
// 		"journal_code": journalCode,
// 		"data":         payroll,
// 	})
// }

// // GET /api/payroll/:id/slip/:employee_id (Data Slip Gaji Per Karyawan)
// func (pc *PayrollController) GetPayrollSlip(c *gin.Context) {
// 	payrollID := c.Param("id")
// 	employeeID := c.Param("employee_id")

// 	var payroll models.Payroll
// 	if err := pc.DB.First(&payroll, payrollID).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Data periode penggajian tidak ditemukan."})
// 		return
// 	}

// 	var detail models.PayrollDetail
// 	if err := pc.DB.Preload("Employee").
// 		Where("payroll_id = ? AND employee_id = ?", payrollID, employeeID).
// 		First(&detail).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Slip gaji karyawan tidak ditemukan."})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"payroll": payroll,
// 		"detail":  detail,
// 	})
// }

// controllers/payroll_controller.go
package controllers

import (
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"accounting-be/models"
)

type PayrollController struct {
	DB *gorm.DB
}

type EmployeeInput struct {
	NIK         string  `json:"nik" binding:"required,max=50"`
	Name        string  `json:"name" binding:"required,max=150"`
	Position    string  `json:"position" binding:"required,max=100"`
	BasicSalary float64 `json:"basic_salary" binding:"gte=0"`
	HasBpjs     *bool   `json:"has_bpjs" binding:"required"`
	BankAccount string  `json:"bank_account" binding:"max=100"`
	AbsentDays  int     `json:"absent_days" binding:"gte=0,lte=31"`
}

func roundMoney(val float64) float64 {
	return math.Round(val*100) / 100
}

func formatPayrollMonthYearID(t time.Time) string {
	months := map[time.Month]string{
		time.January:   "Januari",
		time.February:  "Februari",
		time.March:     "Maret",
		time.April:     "April",
		time.May:       "Mei",
		time.June:      "Juni",
		time.July:      "Juli",
		time.August:    "Agustus",
		time.September: "September",
		time.October:   "Oktober",
		time.November:  "November",
		time.December:  "Desember",
	}
	return fmt.Sprintf("%s %d", months[t.Month()], t.Year())
}

// GET /api/payroll (Master Karyawan + Riwayat Penggajian + Statistik HRD)
func (pc *PayrollController) GetPayrollOverview(c *gin.Context) {
	var employees []models.Employee
	if err := pc.DB.Order("name ASC").Find(&employees).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data karyawan: " + err.Error()})
		return
	}

	var payrolls []models.Payroll
	if err := pc.DB.
		Preload("Details", func(db *gorm.DB) *gorm.DB {
			return db.Order("id ASC")
		}).
		Preload("Details.Employee").
		Order("period_year DESC, period_month DESC, id DESC").
		Find(&payrolls).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil riwayat penggajian: " + err.Error()})
		return
	}

	var estimasiGajiPokok float64
	var estimasiPotongan float64

	for _, emp := range employees {
		estimasiGajiPokok += emp.BasicSalary
		bpjs := 0.0
		if emp.HasBpjs {
			bpjs = emp.BasicSalary * 0.03
		}
		absen := float64(emp.AbsentDays) * (emp.BasicSalary / 22.0) // Asumsi 22 hari kerja/bulan
		estimasiPotongan += bpjs + absen
	}

	c.JSON(http.StatusOK, gin.H{
		"status":              "success",
		"employees":           employees,
		"payrolls":            payrolls,
		"total_employees":     len(employees),
		"estimasi_gaji_pokok": roundMoney(estimasiGajiPokok),
		"estimasi_potongan":   roundMoney(estimasiPotongan),
	})
}

// POST /api/payroll/employees
func (pc *PayrollController) StoreEmployee(c *gin.Context) {
	var input EmployeeInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data karyawan tidak valid: " + err.Error()})
		return
	}

	nik := strings.ToUpper(strings.TrimSpace(input.NIK))
	var existingCount int64
	pc.DB.Model(&models.Employee{}).Where("nik = ?", nik).Count(&existingCount)
	if existingCount > 0 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "Gagal menambahkan karyawan. NIK sudah terdaftar di sistem."})
		return
	}

	emp := models.Employee{
		NIK:         nik,
		Name:        strings.TrimSpace(input.Name),
		Position:    strings.TrimSpace(input.Position),
		BasicSalary: roundMoney(input.BasicSalary),
		HasBpjs:     *input.HasBpjs,
		BankAccount: strings.TrimSpace(input.BankAccount),
		AbsentDays:  input.AbsentDays,
	}

	if err := pc.DB.Create(&emp).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menambahkan karyawan: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": "Data Karyawan Baru berhasil ditambahkan ke dalam sistem HRD.",
		"data":    emp,
	})
}

// PUT /api/payroll/employees/:id
func (pc *PayrollController) UpdateEmployee(c *gin.Context) {
	id := c.Param("id")
	var emp models.Employee
	if err := pc.DB.First(&emp, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data karyawan tidak ditemukan."})
		return
	}

	var input EmployeeInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data karyawan tidak valid: " + err.Error()})
		return
	}

	nik := strings.ToUpper(strings.TrimSpace(input.NIK))
	var dupCount int64
	pc.DB.Model(&models.Employee{}).Where("nik = ? AND id != ?", nik, emp.ID).Count(&dupCount)
	if dupCount > 0 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "Gagal memperbarui data karyawan. NIK sudah digunakan karyawan lain."})
		return
	}

	emp.NIK = nik
	emp.Name = strings.TrimSpace(input.Name)
	emp.Position = strings.TrimSpace(input.Position)
	emp.BasicSalary = roundMoney(input.BasicSalary)
	emp.HasBpjs = *input.HasBpjs
	emp.BankAccount = strings.TrimSpace(input.BankAccount)
	emp.AbsentDays = input.AbsentDays

	if err := pc.DB.Save(&emp).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui data karyawan: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Data Karyawan berhasil diperbarui.",
		"data":    emp,
	})
}

// DELETE /api/payroll/employees/:id
func (pc *PayrollController) DestroyEmployee(c *gin.Context) {
	id := c.Param("id")
	var emp models.Employee
	if err := pc.DB.First(&emp, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data karyawan tidak ditemukan."})
		return
	}

	var detailCount int64
	pc.DB.Model(&models.PayrollDetail{}).Where("employee_id = ?", emp.ID).Count(&detailCount)
	if detailCount > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menghapus karyawan. Data sudah terikat dengan riwayat penggajian."})
		return
	}

	if err := pc.DB.Delete(&emp).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menghapus karyawan. Data mungkin sudah terikat dengan riwayat penggajian."})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Data Karyawan berhasil dihapus dari sistem HRD.",
	})
}

// POST /api/payroll/process (Proses Penggajian Bulan Ini + Jurnal Otomatis + Reset Absen)
func (pc *PayrollController) ProcessPayroll(c *gin.Context) {
	now := time.Now()
	month := int(now.Month())
	year := now.Year()

	tx := pc.DB.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memulai transaksi database."})
		return
	}

	// 1. Cegah proses gaji 2x di bulan yang sama
	var existingCount int64
	tx.Model(&models.Payroll{}).
		Where("period_month = ? AND period_year = ?", month, year).
		Count(&existingCount)

	if existingCount > 0 {
		tx.Rollback()
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "Gaji bulan ini sudah diproses!"})
		return
	}

	var employees []models.Employee
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Order("name ASC").Find(&employees).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membaca data karyawan."})
		return
	}

	if len(employees) == 0 {
		tx.Rollback()
		c.JSON(http.StatusBadRequest, gin.H{"error": "Tidak ada karyawan aktif untuk diproses."})
		return
	}

	// 2. Validasi Akun Akuntansi CoA sebelum membuat record
	var salaryExpenseAcc, bankAcc, payableAcc models.Account

	// Biaya Gaji (prioritas 531.001 Gaji Karyawan, fallback 531%, 539.002, lalu 5%)
	for _, prefix := range []string{"531.001%", "531%", "539.002%", "5%"} {
		if err := tx.Where("code LIKE ? AND is_header = ?", prefix, false).Order("code ASC").First(&salaryExpenseAcc).Error; err == nil && salaryExpenseAcc.Code != "" {
			break
		}
	}

	// Kas/Bank Utama (prioritas 111% Kas, fallback 112% Bank)
	for _, prefix := range []string{"111%", "112%"} {
		if err := tx.Where("code LIKE ? AND is_header = ?", prefix, false).Order("code ASC").First(&bankAcc).Error; err == nil && bankAcc.Code != "" {
			break
		}
	}

	// Hutang BPJS / Potongan Karyawan (prioritas 217.008 Hutang BPJS, fallback 215.100, 216.001, 217.001, 21%, 2%)
	for _, prefix := range []string{"217.008%", "215.100%", "216.001%", "217.001%", "21%", "2%"} {
		if err := tx.Where("code LIKE ? AND is_header = ?", prefix, false).Order("code ASC").First(&payableAcc).Error; err == nil && payableAcc.Code != "" {
			break
		}
	}

	if salaryExpenseAcc.Code == "" || bankAcc.Code == "" {
		tx.Rollback()
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"error": "Konfigurasi Akun Gagal: Akun Biaya Gaji (531.x) atau Akun Kas/Bank (111/112) tidak ditemukan di CoA.",
		})
		return
	}

	// 3. Buat Induk Payroll
	payroll := models.Payroll{
		PeriodMonth: month,
		PeriodYear:  year,
		Status:      "Dibayar",
	}
	if err := tx.Create(&payroll).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat header penggajian: " + err.Error()})
		return
	}

	var totalGross, totalDeduction, totalNet float64

	// 4. Hitung & simpan slip per karyawan + reset absensi menjadi 0
	for _, emp := range employees {
		bpjsDeduct := 0.0
		if emp.HasBpjs {
			bpjsDeduct = roundMoney(emp.BasicSalary * 0.03)
		}

		// Potongan absensi (asumsi 22 hari kerja/bulan), dibatasi maksimal sisa gaji agar THP tidak negatif
		absenceDeduct := roundMoney(float64(emp.AbsentDays) * (emp.BasicSalary / 22.0))
		maxAbsence := roundMoney(emp.BasicSalary - bpjsDeduct)
		if maxAbsence < 0 {
			maxAbsence = 0
		}
		if absenceDeduct > maxAbsence {
			absenceDeduct = maxAbsence
		}

		net := roundMoney(emp.BasicSalary - bpjsDeduct - absenceDeduct)

		detail := models.PayrollDetail{
			PayrollID:        payroll.ID,
			EmployeeID:       emp.ID,
			BasicSalary:      emp.BasicSalary,
			Allowance:        0,
			BpjsDeduction:    bpjsDeduct,
			AbsenceDeduction: absenceDeduct,
			TaxDeduction:     0,
			NetSalary:        net,
		}
		if err := tx.Create(&detail).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan slip gaji karyawan: " + err.Error()})
			return
		}

		totalGross = roundMoney(totalGross + emp.BasicSalary)
		totalDeduction = roundMoney(totalDeduction + bpjsDeduct + absenceDeduct)
		totalNet = roundMoney(totalNet + net)

		// Reset absensi karyawan untuk bulan berikutnya
		if err := tx.Model(&models.Employee{}).Where("id = ?", emp.ID).Update("absent_days", 0).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mereset absensi karyawan."})
			return
		}
	}

	// 5. Catat Jurnal Akuntansi Otomatis (Debit: Beban Gaji | Kredit: Bank + Hutang Potongan)
	journalCode := fmt.Sprintf("PAY-%s-%d", now.Format("20060102"), payroll.ID)
	journal := models.Journal{
		Date:        now,
		Description: "Beban Gaji Karyawan Periode " + formatPayrollMonthYearID(now),
		ReferenceNo: journalCode,
	}
	if err := tx.Create(&journal).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat jurnal penggajian: " + err.Error()})
		return
	}

	if totalGross > 0 {
		if err := tx.Create(&models.JournalEntry{
			JournalID:   journal.ID,
			AccountCode: salaryExpenseAcc.Code,
			Debit:       totalGross,
			Credit:      0,
		}).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat debit beban gaji."})
			return
		}
	}

	if totalNet > 0 {
		if err := tx.Create(&models.JournalEntry{
			JournalID:   journal.ID,
			AccountCode: bankAcc.Code,
			Debit:       0,
			Credit:      totalNet,
		}).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat kredit kas/bank."})
			return
		}
	}

	if totalDeduction > 0 {
		creditCode := payableAcc.Code
		if creditCode == "" {
			// Fallback aman ke bank agar jurnal tidak pernah tidak seimbang
			creditCode = bankAcc.Code
		}
		if err := tx.Create(&models.JournalEntry{
			JournalID:   journal.ID,
			AccountCode: creditCode,
			Debit:       0,
			Credit:      totalDeduction,
		}).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat kredit potongan gaji."})
			return
		}
	}

	// 6. Perbarui total & journal_id pada header Payroll
	journalID := journal.ID
	payroll.TotalGross = totalGross
	payroll.TotalDeduction = totalDeduction
	payroll.TotalNet = totalNet
	payroll.JournalID = &journalID

	if err := tx.Save(&payroll).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui ringkasan penggajian."})
		return
	}

	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan transaksi penggajian: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":       "success",
		"message":      fmt.Sprintf("Gaji bulan ini berhasil diproses & dijurnal otomatis (Kode: %s)!", journalCode),
		"journal_code": journalCode,
		"data":         payroll,
	})
}

// GET /api/payroll/:id/slip/:employee_id (Data Slip Gaji Per Karyawan)
func (pc *PayrollController) GetPayrollSlip(c *gin.Context) {
	payrollID := c.Param("id")
	employeeID := c.Param("employee_id")

	var payroll models.Payroll
	if err := pc.DB.First(&payroll, payrollID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data periode penggajian tidak ditemukan."})
		return
	}

	var detail models.PayrollDetail
	if err := pc.DB.Preload("Employee").
		Where("payroll_id = ? AND employee_id = ?", payrollID, employeeID).
		First(&detail).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Slip gaji karyawan tidak ditemukan."})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"payroll": payroll,
		"detail":  detail,
	})
}