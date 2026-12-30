// // controllers/account_controller.go
// package controllers

// import (
// 	"net/http"
// 	"strings" // Ini yang sebelumnya hilang
// 	"accounting-be/models" // Sesuaikan dengan nama modul Anda
// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"
// )

// type AccountController struct {
// 	DB *gorm.DB
// }

// // // GET /api/accounts - Untuk mensuplai data Accounts.tsx
// // func (ac *AccountController) GetChartOfAccounts(c *gin.Context) {
// // 	var accounts []models.Account
	
// // 	// Mengambil seluruh data akun diurutkan berdasarkan kode (agar hierarki rapi)
// // 	if err := ac.DB.Order("code asc").Find(&accounts).Error; err != nil {
// // 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data akun"})
// // 		return
// // 	}

// // 	// TODO: Logika kalkulasi Debit/Kredit dan Sisa Saldo dinamis 
// // 	// akan disisipkan di sini pada tahap selanjutnya melalui query SUM(journal_entries)

// // 	c.JSON(http.StatusOK, gin.H{
// // 		"status": "success",
// // 		"data":   accounts,
// // 	})
// // }

// func (ac *AccountController) GetChartOfAccounts(c *gin.Context) {
// 	var accounts []models.Account
	
// 	// Ambil data akun diurutkan berdasarkan kode
// 	if err := ac.DB.Order("code asc").Find(&accounts).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data akun"})
// 		return
// 	}

// 	// 1. Ambil total Debit dan Kredit dari seluruh Jurnal, dikelompokkan per Akun
// 	type AccountSum struct {
// 		AccountCode string
// 		TotalDebit  float64
// 		TotalCredit float64
// 	}
// 	var sums []AccountSum
// 	ac.DB.Model(&models.JournalEntry{}).
// 		Select("account_code, SUM(debit) as total_debit, SUM(credit) as total_credit").
// 		Group("account_code").
// 		Find(&sums)

// 	// 2. Buat Hash Map untuk pencarian data instan (O(1))
// 	sumMap := make(map[string]AccountSum)
// 	for _, s := range sums {
// 		sumMap[s.AccountCode] = s
// 	}

// 	// 3. Gabungkan data Master Akun dengan hasil kalkulasi Saldo
// 	var response []map[string]interface{}

// 	for _, acc := range accounts {
// 		var debit, kredit, sisa float64

// 		if acc.IsHeader {
// 			// ROLLUP: Jika ini Header, otomatis jumlahkan semua transaksi dari sub-akunnya
// 			// (Misal: Header "11" akan menarik total dari "111", "112", dst)
// 			for _, s := range sums {
// 				if strings.HasPrefix(s.AccountCode, acc.Code) {
// 					debit += s.TotalDebit
// 					kredit += s.TotalCredit
// 				}
// 			}
// 		} else {
// 			// Jika ini detail transaksi biasa, langsung ambil nominal dari Map
// 			if s, exists := sumMap[acc.Code]; exists {
// 				debit = s.TotalDebit
// 				kredit = s.TotalCredit
// 			}
// 		}

// 		// 4. Hitung SISA SALDO berdasarkan aturan Normal Balance Akuntansi
// 		if acc.NormalBalance == "D" {
// 			sisa = debit - kredit
// 		} else if acc.NormalBalance == "K" {
// 			sisa = kredit - debit
// 		} else {
// 			// Untuk Header yang normal balancenya "-", gunakan nilai absolut
// 			sisa = debit - kredit
// 			if sisa < 0 {
// 				sisa = -sisa
// 			}
// 		}

// 		// 5. Susun format JSON (Hanya kirim field angka jika bernilai > 0 agar UI rapi)
// 		item := map[string]interface{}{
// 			"code":     acc.Code,
// 			"name":     acc.Name,
// 			"isHeader": acc.IsHeader,
// 			"pos":      acc.NormalBalance,
// 			"level":    acc.Level,
// 		}
// 		if debit > 0 { item["debit"] = debit }
// 		if kredit > 0 { item["kredit"] = kredit }
// 		if sisa > 0 { item["sisa"] = sisa }

// 		response = append(response, item)
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data":   response,
// 	})
// }

// // GET /api/banks - Untuk mensuplai dropdown di TabelMutasiBank.tsx
// func (ac *AccountController) GetBanks(c *gin.Context) {
// 	var banks []models.Account
	
// 	// Filter pintar: Asumsi semua akun bank memiliki kode awalan "11" dan bukan header
// 	if err := ac.DB.Where("code LIKE ? AND is_header = ?", "11%", false).Find(&banks).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data bank"})
// 		return
// 	}

// 	// Format data agar persis sesuai ekspektasi array state daftarBank di React
// 	var responseData []map[string]interface{}
// 	for _, bank := range banks {
// 		responseData = append(responseData, map[string]interface{}{
// 			"id":   bank.Code,
// 			"nama": bank.Name,
// 			// Anda bisa menambahkan field 'account_number' khusus di tabel accounts jika diperlukan
// 			"rek":  "", 
// 		})
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data":   responseData,
// 	})
// }

// // controllers/account_controller.go
// package controllers

// import (
// 	"net/http"
// 	"strings"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"

// 	"accounting-be/models"
// )

// type AccountController struct {
// 	DB *gorm.DB
// }

// func (ac *AccountController) GetChartOfAccounts(c *gin.Context) {
// 	var accounts []models.Account
	
// 	if err := ac.DB.Order("code asc").Find(&accounts).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data akun"})
// 		return
// 	}

// 	type AccountSum struct {
// 		AccountCode string
// 		TotalDebit  float64
// 		TotalCredit float64
// 	}
// 	var sums []AccountSum
// 	ac.DB.Model(&models.JournalEntry{}).
// 		Select("account_code, SUM(debit) as total_debit, SUM(credit) as total_credit").
// 		Group("account_code").
// 		Find(&sums)

// 	sumMap := make(map[string]AccountSum)
// 	for _, s := range sums {
// 		sumMap[s.AccountCode] = s
// 	}

// 	var response []map[string]interface{}

// 	for _, acc := range accounts {
// 		var debit, kredit, sisa float64

// 		if acc.IsHeader {
// 			for _, s := range sums {
// 				if strings.HasPrefix(s.AccountCode, acc.Code) {
// 					debit += s.TotalDebit
// 					kredit += s.TotalCredit
// 				}
// 			}
// 		} else {
// 			if s, exists := sumMap[acc.Code]; exists {
// 				debit = s.TotalDebit
// 				kredit = s.TotalCredit
// 			}
// 		}

// 		// Perbaikan operator pengurangan yang sebelumnya hilang
// 		if acc.NormalBalance == "D" {
// 			sisa = debit - kredit
// 		} else if acc.NormalBalance == "K" {
// 			sisa = kredit - debit
// 		} else {
// 			sisa = debit - kredit
// 			if sisa < 0 {
// 				sisa = -sisa
// 			}
// 		}

// 		item := map[string]interface{}{
// 			"code":     acc.Code,
// 			"name":     acc.Name,
// 			"isHeader": acc.IsHeader,
// 			"pos":      acc.NormalBalance,
// 			"level":    acc.Level,
// 		}
// 		if debit > 0 { item["debit"] = debit }
// 		if kredit > 0 { item["kredit"] = kredit }
// 		if sisa > 0 { item["sisa"] = sisa }

// 		response = append(response, item)
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data":   response,
// 	})
// }

// func (ac *AccountController) GetBanks(c *gin.Context) {
// 	var banks []models.Account
	
// 	if err := ac.DB.Where("code LIKE ? AND is_header = ?", "11%", false).Find(&banks).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data bank"})
// 		return
// 	}

// 	var responseData []map[string]interface{}
// 	for _, bank := range banks {
// 		responseData = append(responseData, map[string]interface{}{
// 			"id":   bank.Code,
// 			"nama": bank.Name,
// 			"rek":  "", 
// 		})
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data":   responseData,
// 	})
// }

// // Struktur input JSON untuk Tambah Akun
// type AccountInput struct {
// 	Code          string `json:"code" binding:"required"`
// 	Name          string `json:"name" binding:"required"`
// 	IsHeader      bool   `json:"isHeader"`
// 	NormalBalance string `json:"pos" binding:"required"`
// 	Level         int    `json:"level"`
// }

// // POST /api/accounts - Logika Simpan Akun Baru
// func (ac *AccountController) CreateAccount(c *gin.Context) {
// 	var input AccountInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
// 		return
// 	}

// 	// Validasi apakah kode akun sudah ada
// 	var existing models.Account
// 	if err := ac.DB.Where("code = ?", input.Code).First(&existing).Error; err == nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Kode akun sudah terdaftar!"})
// 		return
// 	}

// 	account := models.Account{
// 		Code:          input.Code,
// 		Name:          input.Name,
// 		IsHeader:      input.IsHeader,
// 		NormalBalance: input.NormalBalance,
// 		Level:         input.Level,
// 	}

// 	if err := ac.DB.Create(&account).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan akun baru"})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "Akun berhasil ditambahkan",
// 	})
// }

// controllers/account_controller.go
// package controllers

// import (
// 	"net/http"

// 	// "strings"
// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"

// 	"accounting-be/models"
// )

// type AccountController struct {
// 	DB *gorm.DB
// }

// func (ac *AccountController) GetChartOfAccounts(c *gin.Context) {
// 	var accounts []models.Account
	
// 	if err := ac.DB.Order("code asc").Find(&accounts).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data akun"})
// 		return
// 	}

// 	type AccountSum struct {
// 		AccountCode string
// 		TotalDebit  float64
// 		TotalCredit float64
// 	}
// 	var sums []AccountSum
// 	ac.DB.Model(&models.JournalEntry{}).
// 		Select("account_code, SUM(debit) as total_debit, SUM(credit) as total_credit").
// 		Group("account_code").
// 		Find(&sums)

// 	sumMap := make(map[string]AccountSum)
// 	for _, s := range sums {
// 		sumMap[s.AccountCode] = s
// 	}

// 	var response []map[string]interface{}

// 	// for _, acc := range accounts {
// 	// 	var debit, kredit, sisa float64

// 	// 	if acc.IsHeader {
// 	// 		for _, s := range sums {
// 	// 			if strings.HasPrefix(s.AccountCode, acc.Code) {
// 	// 				debit += s.TotalDebit
// 	// 				kredit += s.TotalCredit
// 	// 			}
// 	// 		}
// 	// 	} else {
// 	// 		if s, exists := sumMap[acc.Code]; exists {
// 	// 			debit = s.TotalDebit
// 	// 			kredit = s.TotalCredit
// 	// 		}
// 	// 	}

// 	// 	if acc.NormalBalance == "D" {
// 	// 		sisa = debit - kredit
// 	// 	} else if acc.NormalBalance == "K" {
// 	// 		sisa = kredit - debit
// 	// 	} else {
// 	// 		sisa = debit - kredit
// 	// 		if sisa < 0 {
// 	// 			sisa = -sisa
// 	// 		}
// 	// 	}

// 	// 	item := map[string]interface{}{
// 	// 		"code":     acc.Code,
// 	// 		"name":     acc.Name,
// 	// 		"isHeader": acc.IsHeader,
// 	// 		"pos":      acc.NormalBalance,
// 	// 		"level":    acc.Level,
// 	// 	}
// 	// 	if debit > 0 { item["debit"] = debit }
// 	// 	if kredit > 0 { item["kredit"] = kredit }
// 	// 	if sisa > 0 { item["sisa"] = sisa }

// 	// 	response = append(response, item)
// 	// }

// 	// c.JSON(http.StatusOK, gin.H{
// 	// 	"status": "success",
// 	// 	"data":   response,
// 	// })
	
// 	for i, acc := range accounts {
// 		var debit, kredit, sisa float64

// 		if acc.IsHeader {
// 			// LOGIKA BARU: Jumlahkan nilai dari akun anak berdasarkan LEVEL, bukan Prefix String
// 			for j := i + 1; j < len(accounts); j++ {
// 				child := accounts[j]
				
// 				// Jika bertemu dengan akun sejajar (level sama) atau induk lain (level lebih kecil), berhenti.
// 				if child.Level <= acc.Level {
// 					break 
// 				}
				
// 				// Hanya jumlahkan nominal jika anak tersebut adalah Akun Detail
// 				if !child.IsHeader {
// 					if s, exists := sumMap[child.Code]; exists {
// 						debit += s.TotalDebit
// 						kredit += s.TotalCredit
// 					}
// 				}
// 			}
// 		} else {
// 			// Jika ini akun detail, langsung ambil saldonya
// 			if s, exists := sumMap[acc.Code]; exists {
// 				debit = s.TotalDebit
// 				kredit = s.TotalCredit
// 			}
// 		}

// 		// Hitung Sisa Saldo sesuai Pos Normal Balance
// 		// if acc.NormalBalance == "D" {
// 		// 	sisa = debit - kredit
// 		// } else if acc.NormalBalance == "K" {
// 		// 	sisa = kredit - debit
// 		// } else {
// 		// 	sisa = debit - kredit
// 		// 	if sisa < 0 {
// 		// 		sisa = -sisa // Absolutkan jika netral
// 		// 	}
// 		// }

// 		// item := map[string]interface{}{
// 		// 	"code":     acc.Code,
// 		// 	"name":     acc.Name,
// 		// 	"isHeader": acc.IsHeader,
// 		// 	"pos":      acc.NormalBalance,
// 		// 	"level":    acc.Level,
// 		// }
// 		// if debit > 0 { item["debit"] = debit }
// 		// if kredit > 0 { item["kredit"] = kredit }
// 		// if sisa > 0 { item["sisa"] = sisa }

// 		// response = append(response, item)
		
// 		if acc.NormalBalance == "D" {
// 			sisa = debit - kredit
// 		} else if acc.NormalBalance == "K" {
// 			sisa = kredit - debit
// 		} else {
// 			sisa = debit - kredit // Netral
// 		}

// 		item := map[string]interface{}{
// 			"code":     acc.Code,
// 			"name":     acc.Name,
// 			"isHeader": acc.IsHeader,
// 			"pos":      acc.NormalBalance,
// 			"level":    acc.Level,
// 		}
		
// 		if debit > 0 { item["debit"] = debit }
// 		if kredit > 0 { item["kredit"] = kredit }
// 		// Jangan diblokir dengan sisa > 0, karena saldo bank bisa minus!
// 		item["sisa"] = sisa 

// 		response = append(response, item)
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data":   response,
// 	})
// }

// func (ac *AccountController) GetBanks(c *gin.Context) {
// 	var banks []models.Account
	
// 	if err := ac.DB.Where("code LIKE ? AND is_header = ?", "11%", false).Find(&banks).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data bank"})
// 		return
// 	}

// 	var responseData []map[string]interface{}
// 	for _, bank := range banks {
// 		responseData = append(responseData, map[string]interface{}{
// 			"id":   bank.Code,
// 			"nama": bank.Name,
// 			"rek":  "", 
// 		})
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data":   responseData,
// 	})
// }

// type AccountInput struct {
// 	Code          string `json:"code" binding:"required"`
// 	Name          string `json:"name" binding:"required"`
// 	IsHeader      bool   `json:"isHeader"`
// 	NormalBalance string `json:"pos" binding:"required"`
// 	Level         int    `json:"level"`
// }

// func (ac *AccountController) CreateAccount(c *gin.Context) {
// 	var input AccountInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
// 		return
// 	}

// 	var existing models.Account
// 	if err := ac.DB.Where("code = ?", input.Code).First(&existing).Error; err == nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Kode akun sudah terdaftar!"})
// 		return
// 	}

// 	account := models.Account{
// 		Code:          input.Code,
// 		Name:          input.Name,
// 		IsHeader:      input.IsHeader,
// 		NormalBalance: input.NormalBalance,
// 		Level:         input.Level,
// 	}

// 	if err := ac.DB.Create(&account).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan akun baru"})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "Akun berhasil ditambahkan",
// 	})
// }

// // === FUNGSI BARU: UPDATE AKUN ===
// func (ac *AccountController) UpdateAccount(c *gin.Context) {
// 	code := c.Param("code")
// 	var input AccountInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
// 		return
// 	}

// 	var account models.Account
// 	if err := ac.DB.Where("code = ?", code).First(&account).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Akun tidak ditemukan"})
// 		return
// 	}

// 	account.Name = input.Name
// 	account.IsHeader = input.IsHeader
// 	account.NormalBalance = input.NormalBalance
// 	account.Level = input.Level

// 	if err := ac.DB.Save(&account).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui akun"})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Akun berhasil diperbarui"})
// }

// // === FUNGSI BARU: DELETE AKUN ===
// func (ac *AccountController) DeleteAccount(c *gin.Context) {
// 	code := c.Param("code")

// 	// Proteksi: Cek apakah akun sudah dipakai di Jurnal
// 	var count int64
// 	ac.DB.Model(&models.JournalEntry{}).Where("account_code = ?", code).Count(&count)
// 	if count > 0 {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Akun tidak bisa dihapus karena sudah memiliki riwayat transaksi jurnal!"})
// 		return
// 	}

// 	if err := ac.DB.Where("code = ?", code).Delete(&models.Account{}).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus akun"})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Akun berhasil dihapus"})
// }

// // controllers/account_controller.go
// package controllers

// import (
// 	"net/http"
// 	"strings"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"

// 	"accounting-be/models"
// )

// type AccountController struct {
// 	DB *gorm.DB
// }

// func (ac *AccountController) GetChartOfAccounts(c *gin.Context) {
// 	var accounts []models.Account

// 	if err := ac.DB.Order("code asc").Find(&accounts).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data akun"})
// 		return
// 	}

// 	type AccountSum struct {
// 		AccountCode string
// 		TotalDebit  float64
// 		TotalCredit float64
// 	}
// 	var sums []AccountSum
// 	ac.DB.Model(&models.JournalEntry{}).
// 		Select("account_code, SUM(debit) as total_debit, SUM(credit) as total_credit").
// 		Group("account_code").
// 		Find(&sums)

// 	sumMap := make(map[string]AccountSum)
// 	for _, s := range sums {
// 		sumMap[s.AccountCode] = s
// 	}

// 	response := make([]map[string]interface{}, 0, len(accounts))
// 	var grandTotalDebit float64
// 	var grandTotalKredit float64

// 	for i, acc := range accounts {
// 		var debit, kredit, sisa float64

// 		if acc.IsHeader {
// 			// Jumlahkan nilai dari akun anak berdasarkan LEVEL
// 			for j := i + 1; j < len(accounts); j++ {
// 				child := accounts[j]
// 				if child.Level <= acc.Level {
// 					break
// 				}
// 				if !child.IsHeader {
// 					if s, exists := sumMap[child.Code]; exists {
// 						debit += s.TotalDebit
// 						kredit += s.TotalCredit
// 					}
// 				}
// 			}
// 		} else {
// 			if s, exists := sumMap[acc.Code]; exists {
// 				debit = s.TotalDebit
// 				kredit = s.TotalCredit
// 			}
// 			// Hanya akun detail yang masuk Grand Total agar tidak double-counting
// 			grandTotalDebit += debit
// 			grandTotalKredit += kredit
// 		}

// 		// Hitung Sisa Saldo sesuai Pos Normal Balance (sama persis dengan Laravel)
// 		if acc.NormalBalance == "D" {
// 			sisa = debit - kredit
// 		} else if acc.NormalBalance == "K" {
// 			sisa = kredit - debit
// 		} else {
// 			// Kelompok 3 (Kewajiban), 4 (Modal), 5 (Pendapatan), 21 (Akum. Penyusutan) bersaldo normal Kredit
// 			if strings.HasPrefix(acc.Code, "3") ||
// 				strings.HasPrefix(acc.Code, "4") ||
// 				strings.HasPrefix(acc.Code, "5") ||
// 				strings.HasPrefix(acc.Code, "21") {
// 				sisa = kredit - debit
// 			} else {
// 				sisa = debit - kredit
// 			}
// 		}

// 		item := map[string]interface{}{
// 			"code":     acc.Code,
// 			"name":     acc.Name,
// 			"isHeader": acc.IsHeader,
// 			"pos":      acc.NormalBalance,
// 			"level":    acc.Level,
// 			"debit":    nil,
// 			"kredit":   nil,
// 			"sisa":     sisa,
// 		}

// 		if debit > 0 {
// 			item["debit"] = debit
// 		}
// 		if kredit > 0 {
// 			item["kredit"] = kredit
// 		}

// 		response = append(response, item)
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":           "success",
// 		"data":             response,
// 		"grandTotalDebit":  grandTotalDebit,
// 		"grandTotalKredit": grandTotalKredit,
// 	})
// }

// func (ac *AccountController) GetBanks(c *gin.Context) {
// 	var banks []models.Account

// 	if err := ac.DB.Where("(code LIKE ? OR code LIKE ?) AND is_header = ?", "10%", "11%", false).Find(&banks).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data bank"})
// 		return
// 	}

// 	responseData := make([]map[string]interface{}, 0, len(banks))
// 	for _, bank := range banks {
// 		responseData = append(responseData, map[string]interface{}{
// 			"id":   bank.Code,
// 			"code": bank.Code,
// 			"nama": bank.Name,
// 			"name": bank.Name,
// 			"rek":  "",
// 		})
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data":   responseData,
// 	})
// }

// type AccountInput struct {
// 	Code          string `json:"code" binding:"required"`
// 	Name          string `json:"name" binding:"required"`
// 	IsHeader      bool   `json:"isHeader"`
// 	NormalBalance string `json:"pos" binding:"required,oneof=D K -"`
// 	Level         int    `json:"level"`
// }

// type AccountUpdateInput struct {
// 	Name          string `json:"name" binding:"required"`
// 	IsHeader      bool   `json:"isHeader"`
// 	NormalBalance string `json:"pos" binding:"required,oneof=D K -"`
// 	Level         int    `json:"level"`
// }

// func (ac *AccountController) CreateAccount(c *gin.Context) {
// 	var input AccountInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
// 		return
// 	}

// 	var existing models.Account
// 	if err := ac.DB.Where("code = ?", input.Code).First(&existing).Error; err == nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Kode akun sudah terdaftar!"})
// 		return
// 	}

// 	account := models.Account{
// 		Code:          input.Code,
// 		Name:          input.Name,
// 		IsHeader:      input.IsHeader,
// 		NormalBalance: input.NormalBalance,
// 		Level:         input.Level,
// 	}

// 	if err := ac.DB.Create(&account).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan akun baru"})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "Akun berhasil ditambahkan",
// 		"account": account,
// 	})
// }

// func (ac *AccountController) UpdateAccount(c *gin.Context) {
// 	code := c.Param("code")
// 	var input AccountUpdateInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
// 		return
// 	}

// 	var account models.Account
// 	if err := ac.DB.Where("code = ?", code).First(&account).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Akun tidak ditemukan"})
// 		return
// 	}

// 	account.Name = input.Name
// 	account.IsHeader = input.IsHeader
// 	account.NormalBalance = input.NormalBalance
// 	account.Level = input.Level

// 	if err := ac.DB.Save(&account).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui akun"})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "Akun berhasil diperbarui",
// 		"account": account,
// 	})
// }

// func (ac *AccountController) DeleteAccount(c *gin.Context) {
// 	code := c.Param("code")

// 	// Proteksi: Cek apakah akun sudah dipakai di Jurnal
// 	var count int64
// 	ac.DB.Model(&models.JournalEntry{}).Where("account_code = ?", code).Count(&count)
// 	if count > 0 {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Akun tidak bisa dihapus karena sudah memiliki riwayat transaksi jurnal!"})
// 		return
// 	}

// 	if err := ac.DB.Where("code = ?", code).Delete(&models.Account{}).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus akun"})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "Akun berhasil dihapus",
// 	})
// }

// // controllers/account_controller.go
// package controllers

// import (
// 	"fmt"
// 	"net/http"
// 	"strings"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"

// 	"accounting-be/models"
// )

// type AccountController struct {
// 	DB *gorm.DB
// }

// type coaQueryRow struct {
// 	Code          string
// 	Name          string
// 	IsHeader      bool
// 	NormalBalance string
// 	Level         int
// 	TotalDebit    float64
// 	TotalCredit   float64
// }

// type coaRawRow struct {
// 	Code     string
// 	Name     string
// 	IsHeader bool
// 	Pos      string
// 	Level    int
// 	Debit    float64
// 	Kredit   float64
// }

// // GET /api/accounts
// // 1 Query SQL (LEFT JOIN agregasi jurnal) + single-pass stack O(N) untuk roll-up saldo header
// func (ac *AccountController) GetChartOfAccounts(c *gin.Context) {
// 	var rows []coaQueryRow

// 	query := `
// 		SELECT
// 			a.code,
// 			a.name,
// 			a.is_header,
// 			a.normal_balance,
// 			a.level,
// 			COALESCE(je.total_debit, 0) AS total_debit,
// 			COALESCE(je.total_credit, 0) AS total_credit
// 		FROM accounts a
// 		LEFT JOIN (
// 			SELECT
// 				account_code,
// 				COALESCE(SUM(debit), 0) AS total_debit,
// 				COALESCE(SUM(credit), 0) AS total_credit
// 			FROM journal_entries
// 			GROUP BY account_code
// 		) je ON a.code = je.account_code
// 		ORDER BY a.code ASC
// 	`

// 	if err := ac.DB.Raw(query).Scan(&rows).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{
// 			"status": "error",
// 			"error":  "Gagal mengambil data akun",
// 		})
// 		return
// 	}

// 	rawRows := make([]coaRawRow, len(rows))
// 	headerStack := make([]int, 0)
// 	var grandTotalDebit float64
// 	var grandTotalKredit float64

// 	for idx, acc := range rows {
// 		debit := 0.0
// 		kredit := 0.0
// 		if !acc.IsHeader {
// 			debit = acc.TotalDebit
// 			kredit = acc.TotalCredit
// 		}

// 		// Tutup header yang levelnya >= level baris saat ini
// 		for len(headerStack) > 0 && rawRows[headerStack[len(headerStack)-1]].Level >= acc.Level {
// 			headerStack = headerStack[:len(headerStack)-1]
// 		}

// 		rawRows[idx] = coaRawRow{
// 			Code:     acc.Code,
// 			Name:     acc.Name,
// 			IsHeader: acc.IsHeader,
// 			Pos:      acc.NormalBalance,
// 			Level:    acc.Level,
// 			Debit:    debit,
// 			Kredit:   kredit,
// 		}

// 		if acc.IsHeader {
// 			headerStack = append(headerStack, idx)
// 		} else {
// 			// Akumulasikan saldo detail ke seluruh parent header yang sedang terbuka
// 			for _, headerIdx := range headerStack {
// 				rawRows[headerIdx].Debit += debit
// 				rawRows[headerIdx].Kredit += kredit
// 			}
// 			grandTotalDebit += debit
// 			grandTotalKredit += kredit
// 		}
// 	}

// 	response := make([]map[string]interface{}, 0, len(rawRows))
// 	for _, row := range rawRows {
// 		var sisa float64
// 		if row.Pos == "D" {
// 			sisa = row.Debit - row.Kredit
// 		} else if row.Pos == "K" {
// 			sisa = row.Kredit - row.Debit
// 		} else {
// 			// Kelompok 3 (Kewajiban), 4 (Modal), 5 (Pendapatan), 21 (Akum. Penyusutan) bersaldo normal Kredit
// 			if strings.HasPrefix(row.Code, "3") ||
// 				strings.HasPrefix(row.Code, "4") ||
// 				strings.HasPrefix(row.Code, "5") ||
// 				strings.HasPrefix(row.Code, "21") {
// 				sisa = row.Kredit - row.Debit
// 			} else {
// 				sisa = row.Debit - row.Kredit
// 			}
// 		}

// 		item := map[string]interface{}{
// 			"code":     row.Code,
// 			"name":     row.Name,
// 			"isHeader": row.IsHeader,
// 			"pos":      row.Pos,
// 			"level":    row.Level,
// 			"debit":    nil,
// 			"kredit":   nil,
// 			"sisa":     sisa,
// 		}

// 		if row.Debit > 0 {
// 			item["debit"] = row.Debit
// 		}
// 		if row.Kredit > 0 {
// 			item["kredit"] = row.Kredit
// 		}

// 		response = append(response, item)
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":           "success",
// 		"data":             response,
// 		"grandTotalDebit":  grandTotalDebit,
// 		"grandTotalKredit": grandTotalKredit,
// 	})
// }

// func (ac *AccountController) GetBanks(c *gin.Context) {
// 	var banks []models.Account

// 	if err := ac.DB.Where("(code LIKE ? OR code LIKE ?) AND is_header = ?", "10%", "11%", false).
// 		Order("code asc").
// 		Find(&banks).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data bank"})
// 		return
// 	}

// 	responseData := make([]map[string]interface{}, 0, len(banks))
// 	for _, bank := range banks {
// 		responseData = append(responseData, map[string]interface{}{
// 			"id":   bank.Code,
// 			"code": bank.Code,
// 			"nama": bank.Name,
// 			"name": bank.Name,
// 			"rek":  "",
// 		})
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data":   responseData,
// 	})
// }

// type AccountInput struct {
// 	Code          string `json:"code" binding:"required,max=50"`
// 	Name          string `json:"name" binding:"required"`
// 	IsHeader      bool   `json:"isHeader"`
// 	NormalBalance string `json:"pos" binding:"required,oneof=D K -"`
// 	Level         int    `json:"level" binding:"min=0,max=10"`
// }

// type AccountUpdateInput struct {
// 	Code          string `json:"code" binding:"omitempty,max=50"`
// 	Name          string `json:"name" binding:"required"`
// 	IsHeader      bool   `json:"isHeader"`
// 	NormalBalance string `json:"pos" binding:"required,oneof=D K -"`
// 	Level         int    `json:"level" binding:"min=0,max=10"`
// }

// // POST /api/accounts
// func (ac *AccountController) CreateAccount(c *gin.Context) {
// 	var input AccountInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{
// 			"status":  "error",
// 			"success": false,
// 			"error":   "Format data tidak valid: " + err.Error(),
// 		})
// 		return
// 	}

// 	input.Code = strings.TrimSpace(input.Code)
// 	input.Name = strings.TrimSpace(input.Name)

// 	var existing models.Account
// 	if err := ac.DB.Where("code = ?", input.Code).First(&existing).Error; err == nil {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{
// 			"status":  "error",
// 			"success": false,
// 			"error":   "Kode akun sudah terdaftar!",
// 		})
// 		return
// 	}

// 	account := models.Account{
// 		Code:          input.Code,
// 		Name:          input.Name,
// 		IsHeader:      input.IsHeader,
// 		NormalBalance: input.NormalBalance,
// 		Level:         input.Level,
// 	}

// 	if err := ac.DB.Create(&account).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{
// 			"status":  "error",
// 			"success": false,
// 			"error":   "Gagal menyimpan akun baru: " + err.Error(),
// 		})
// 		return
// 	}

// 	c.JSON(http.StatusCreated, gin.H{
// 		"status":  "success",
// 		"success": true,
// 		"message": "Akun berhasil ditambahkan.",
// 		"data":    account,
// 		"account": account,
// 	})
// }

// // cascadeAccountCodeUpdate menyinkronkan perubahan kode akun CoA ke seluruh tabel transaksi & jurnal terkait
// func (ac *AccountController) cascadeAccountCodeUpdate(tx *gorm.DB, oldCode, newCode string) error {
// 	targets := map[string][]string{
// 		"journal_entries":   {"account_code"},
// 		"expenses":          {"account_code", "payment_code"},
// 		"sales":             {"payment_account_code"},
// 		"sale_payments":     {"payment_account_code"},
// 		"purchases":         {"payment_account_code"},
// 		"purchase_payments": {"payment_account_code"},
// 		"fixed_assets": {
// 			"asset_account_code",
// 			"depreciation_account_code",
// 			"accumulated_depreciation_account_code",
// 			"payment_account_code",
// 		},
// 		"payrolls": {"payment_account_code", "expense_account_code"},
// 	}

// 	// Deteksi otomatis tabel/kolom lain yang memiliki Foreign Key ke accounts(code) di MySQL/MariaDB
// 	if tx.Dialector.Name() == "mysql" {
// 		type fkRef struct {
// 			TableName  string `gorm:"column:table_name"`
// 			ColumnName string `gorm:"column:column_name"`
// 		}
// 		var fkRefs []fkRef
// 		_ = tx.Raw(`
// 			SELECT TABLE_NAME AS table_name, COLUMN_NAME AS column_name
// 			FROM INFORMATION_SCHEMA.KEY_COLUMN_USAGE
// 			WHERE TABLE_SCHEMA = DATABASE()
// 			  AND REFERENCED_TABLE_NAME = 'accounts'
// 			  AND REFERENCED_COLUMN_NAME = 'code'
// 		`).Scan(&fkRefs).Error

// 		for _, ref := range fkRefs {
// 			cols := targets[ref.TableName]
// 			exists := false
// 			for _, c := range cols {
// 				if c == ref.ColumnName {
// 					exists = true
// 					break
// 				}
// 			}
// 			if !exists {
// 				targets[ref.TableName] = append(cols, ref.ColumnName)
// 			}
// 		}
// 	}

// 	migrator := tx.Migrator()
// 	for table, columns := range targets {
// 		if !migrator.HasTable(table) {
// 			continue
// 		}
// 		for _, column := range columns {
// 			if !migrator.HasColumn(table, column) {
// 				continue
// 			}
// 			if err := tx.Table(table).
// 				Where(fmt.Sprintf("`%s` = ?", column), oldCode).
// 				Update(column, newCode).Error; err != nil {
// 				return err
// 			}
// 		}
// 	}

// 	return nil
// }

// // PUT /api/accounts/:code
// func (ac *AccountController) UpdateAccount(c *gin.Context) {
// 	oldCode := strings.TrimSpace(c.Param("code"))

// 	var input AccountUpdateInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{
// 			"status": "error",
// 			"error":  "Format data tidak valid: " + err.Error(),
// 		})
// 		return
// 	}

// 	var account models.Account
// 	if err := ac.DB.Where("code = ?", oldCode).First(&account).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{
// 			"status": "error",
// 			"error":  "Akun tidak ditemukan",
// 		})
// 		return
// 	}

// 	newCode := strings.TrimSpace(input.Code)
// 	if newCode == "" {
// 		newCode = oldCode
// 	}
// 	codeChanged := newCode != oldCode

// 	// Cek keunikan jika kode diubah
// 	if codeChanged {
// 		var conflict models.Account
// 		if err := ac.DB.Where("code = ?", newCode).First(&conflict).Error; err == nil {
// 			c.JSON(http.StatusUnprocessableEntity, gin.H{
// 				"status": "error",
// 				"error":  fmt.Sprintf("Kode akun %s sudah digunakan!", newCode),
// 			})
// 			return
// 		}
// 	}

// 	isMySQL := ac.DB.Dialector.Name() == "mysql"

// 	err := ac.DB.Transaction(func(tx *gorm.DB) error {
// 		if codeChanged && isMySQL {
// 			if err := tx.Exec("SET FOREIGN_KEY_CHECKS=0").Error; err != nil {
// 				return err
// 			}
// 			defer tx.Exec("SET FOREIGN_KEY_CHECKS=1")
// 		}

// 		updateFields := map[string]interface{}{
// 			"code":           newCode,
// 			"name":           strings.TrimSpace(input.Name),
// 			"is_header":      input.IsHeader,
// 			"normal_balance": input.NormalBalance,
// 			"level":          input.Level,
// 		}

// 		if err := tx.Table("accounts").Where("code = ?", oldCode).Updates(updateFields).Error; err != nil {
// 			return err
// 		}

// 		if codeChanged {
// 			if err := ac.cascadeAccountCodeUpdate(tx, oldCode, newCode); err != nil {
// 				return err
// 			}
// 		}

// 		return nil
// 	})

// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{
// 			"status": "error",
// 			"error":  "Gagal memperbarui akun: " + err.Error(),
// 		})
// 		return
// 	}

// 	var updatedAccount models.Account
// 	ac.DB.Where("code = ?", newCode).First(&updatedAccount)

// 	msg := "Akun berhasil diperbarui."
// 	if codeChanged {
// 		msg = fmt.Sprintf("Kode akun berhasil diubah dari %s menjadi %s beserta seluruh data terkaitnya.", oldCode, newCode)
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": msg,
// 		"data":    updatedAccount,
// 		"account": updatedAccount,
// 	})
// }

// // DELETE /api/accounts/:code
// func (ac *AccountController) DeleteAccount(c *gin.Context) {
// 	code := strings.TrimSpace(c.Param("code"))

// 	// Cek apakah akun memiliki riwayat jurnal (berhenti di baris pertama dengan Limit(1))
// 	var existingEntry models.JournalEntry
// 	if err := ac.DB.Select("id").Where("account_code = ?", code).Limit(1).First(&existingEntry).Error; err == nil {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{
// 			"status": "error",
// 			"error":  "Akun tidak bisa dihapus karena memiliki riwayat jurnal!",
// 		})
// 		return
// 	}

// 	var account models.Account
// 	if err := ac.DB.Where("code = ?", code).First(&account).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{
// 			"status": "error",
// 			"error":  "Akun tidak ditemukan",
// 		})
// 		return
// 	}

// 	if err := ac.DB.Where("code = ?", code).Delete(&models.Account{}).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{
// 			"status": "error",
// 			"error":  "Gagal menghapus akun: " + err.Error(),
// 		})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "Akun berhasil dihapus.",
// 	})
// }

// // controllers/account_controller.go
// package controllers

// import (
// 	"fmt"
// 	"html"
// 	"math"
// 	"net/http"
// 	"strings"
// 	"sync"
// 	"time"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"

// 	"accounting-be/models"
// )

// type AccountController struct {
// 	DB *gorm.DB

// 	schemaOnce    sync.Once
// 	hasExcludeCol bool

// 	cacheMu     sync.RWMutex
// 	coaCache    *coaCacheData
// 	coaCacheExp time.Time
// }

// const accountModuleName = "Akun CoA"

// type coaCacheData struct {
// 	Response         []map[string]interface{}
// 	GrandTotalDebit  float64
// 	GrandTotalKredit float64
// }

// type coaQueryRow struct {
// 	Code              string  `gorm:"column:code"`
// 	Name              string  `gorm:"column:name"`
// 	IsHeader          bool    `gorm:"column:is_header"`
// 	NormalBalance     string  `gorm:"column:normal_balance"`
// 	Level             int     `gorm:"column:level"`
// 	TotalDebit        float64 `gorm:"column:total_debit"`
// 	TotalCredit       float64 `gorm:"column:total_credit"`
// 	ExcludeFromReport bool    `gorm:"column:exclude_from_report"`
// }

// type coaRawRow struct {
// 	Code              string
// 	Name              string
// 	IsHeader          bool
// 	Pos               string
// 	Level             int
// 	Debit             float64
// 	Kredit            float64
// 	ExcludeFromReport bool
// }

// func (ac *AccountController) supportsExcludeReportColumn() bool {
// 	ac.schemaOnce.Do(func() {
// 		ac.hasExcludeCol = ac.DB.Migrator().HasColumn("accounts", "exclude_from_report")
// 	})
// 	return ac.hasExcludeCol
// }

// func (ac *AccountController) clearRelatedCaches() {
// 	ac.cacheMu.Lock()
// 	ac.coaCache = nil
// 	ac.coaCacheExp = time.Time{}
// 	ac.cacheMu.Unlock()
// }

// func (ac *AccountController) canAction(c *gin.Context, action string) bool {
// 	role := ""
// 	if r, exists := c.Get("role"); exists {
// 		role = fmt.Sprint(r)
// 	}
// 	if role == "" {
// 		return true
// 	}
// 	rolePerms := getCachedRolePermissions(ac.DB, false)
// 	if len(rolePerms) == 0 {
// 		return true
// 	}
// 	modPerms, ok := rolePerms[role]
// 	if !ok {
// 		return false
// 	}
// 	actions, ok := modPerms[accountModuleName]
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

// // 1 Query SQL (LEFT JOIN agregasi jurnal) + single-pass stack O(N) untuk roll-up saldo header
// func (ac *AccountController) buildCoaData() (*coaCacheData, error) {
// 	excludeSelect := "0 AS exclude_from_report"
// 	if ac.supportsExcludeReportColumn() {
// 		excludeSelect = "COALESCE(a.exclude_from_report, 0) AS exclude_from_report"
// 	}

// 	query := fmt.Sprintf(`
// 		SELECT
// 			a.code,
// 			a.name,
// 			a.is_header,
// 			a.normal_balance,
// 			a.level,
// 			COALESCE(je.total_debit, 0) AS total_debit,
// 			COALESCE(je.total_credit, 0) AS total_credit,
// 			%s
// 		FROM accounts a
// 		LEFT JOIN (
// 			SELECT
// 				account_code,
// 				COALESCE(SUM(debit), 0) AS total_debit,
// 				COALESCE(SUM(credit), 0) AS total_credit
// 			FROM journal_entries
// 			GROUP BY account_code
// 		) je ON a.code = je.account_code
// 		ORDER BY a.code ASC
// 	`, excludeSelect)

// 	var rows []coaQueryRow
// 	if err := ac.DB.Raw(query).Scan(&rows).Error; err != nil {
// 		return nil, err
// 	}

// 	rawRows := make([]coaRawRow, len(rows))
// 	headerStack := make([]int, 0)
// 	var grandTotalDebit, grandTotalKredit float64

// 	for idx, acc := range rows {
// 		debit, kredit := 0.0, 0.0
// 		if !acc.IsHeader {
// 			debit = acc.TotalDebit
// 			kredit = acc.TotalCredit
// 		}

// 		// Tutup header yang levelnya >= level baris saat ini
// 		for len(headerStack) > 0 && rawRows[headerStack[len(headerStack)-1]].Level >= acc.Level {
// 			headerStack = headerStack[:len(headerStack)-1]
// 		}

// 		rawRows[idx] = coaRawRow{
// 			Code:              acc.Code,
// 			Name:              acc.Name,
// 			IsHeader:          acc.IsHeader,
// 			Pos:               acc.NormalBalance,
// 			Level:             acc.Level,
// 			Debit:             debit,
// 			Kredit:            kredit,
// 			ExcludeFromReport: acc.ExcludeFromReport,
// 		}

// 		if acc.IsHeader {
// 			headerStack = append(headerStack, idx)
// 		} else {
// 			for _, headerIdx := range headerStack {
// 				rawRows[headerIdx].Debit += debit
// 				rawRows[headerIdx].Kredit += kredit
// 			}
// 			grandTotalDebit += debit
// 			grandTotalKredit += kredit
// 		}
// 	}

// 	response := make([]map[string]interface{}, 0, len(rawRows))
// 	for _, row := range rawRows {
// 		var sisa float64
// 		if row.Pos == "D" {
// 			sisa = row.Debit - row.Kredit
// 		} else if row.Pos == "K" {
// 			sisa = row.Kredit - row.Debit
// 		} else {
// 			if strings.HasPrefix(row.Code, "3") ||
// 				strings.HasPrefix(row.Code, "4") ||
// 				strings.HasPrefix(row.Code, "5") ||
// 				strings.HasPrefix(row.Code, "21") {
// 				sisa = row.Kredit - row.Debit
// 			} else {
// 				sisa = row.Debit - row.Kredit
// 			}
// 		}

// 		item := map[string]interface{}{
// 			"code":              row.Code,
// 			"name":              row.Name,
// 			"isHeader":          row.IsHeader,
// 			"pos":               row.Pos,
// 			"level":             row.Level,
// 			"debit":             nil,
// 			"kredit":            nil,
// 			"sisa":              sisa,
// 			"excludeFromReport": row.ExcludeFromReport,
// 		}
// 		if row.Debit > 0 {
// 			item["debit"] = row.Debit
// 		}
// 		if row.Kredit > 0 {
// 			item["kredit"] = row.Kredit
// 		}
// 		response = append(response, item)
// 	}

// 	return &coaCacheData{
// 		Response:         response,
// 		GrandTotalDebit:  grandTotalDebit,
// 		GrandTotalKredit: grandTotalKredit,
// 	}, nil
// }

// func (ac *AccountController) getCachedCoaData(forceRefresh bool) (*coaCacheData, error) {
// 	now := time.Now()
// 	if !forceRefresh {
// 		ac.cacheMu.RLock()
// 		if ac.coaCache != nil && now.Before(ac.coaCacheExp) {
// 			cached := ac.coaCache
// 			ac.cacheMu.RUnlock()
// 			return cached, nil
// 		}
// 		ac.cacheMu.RUnlock()
// 	}

// 	data, err := ac.buildCoaData()
// 	if err != nil {
// 		return nil, err
// 	}

// 	ac.cacheMu.Lock()
// 	ac.coaCache = data
// 	ac.coaCacheExp = now.Add(60 * time.Second)
// 	ac.cacheMu.Unlock()

// 	return data, nil
// }

// // GET /api/accounts
// func (ac *AccountController) GetChartOfAccounts(c *gin.Context) {
// 	data, err := ac.getCachedCoaData(parseBoolQuery(c.Query("refresh")))
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{
// 			"status":  "error",
// 			"message": "Gagal mengambil data akun.",
// 			"error":   "Gagal mengambil data akun.",
// 		})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data": gin.H{
// 			"accounts":         data.Response,
// 			"grandTotalDebit":  data.GrandTotalDebit,
// 			"grandTotalKredit": data.GrandTotalKredit,
// 			"permissions": gin.H{
// 				"can_create": ac.canAction(c, "C"),
// 				"can_update": ac.canAction(c, "U"),
// 				"can_delete": ac.canAction(c, "D"),
// 			},
// 		},
// 	})
// }

// // GET /api/banks
// func (ac *AccountController) GetBanks(c *gin.Context) {
// 	var banks []models.Account
// 	if err := ac.DB.Where("(code LIKE ? OR code LIKE ?) AND is_header = ?", "10%", "11%", false).
// 		Order("code ASC").
// 		Find(&banks).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "error": "Gagal mengambil data bank"})
// 		return
// 	}

// 	responseData := make([]map[string]interface{}, 0, len(banks))
// 	for _, bank := range banks {
// 		responseData = append(responseData, map[string]interface{}{
// 			"id":   bank.Code,
// 			"code": bank.Code,
// 			"nama": bank.Name,
// 			"name": bank.Name,
// 			"rek":  "",
// 		})
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data":   responseData,
// 	})
// }

// // Mendukung payload gaya Laravel (is_header, normal_balance) maupun Go lama (isHeader, pos)
// type AccountPayload struct {
// 	Code              string `json:"code"`
// 	Name              string `json:"name"`
// 	IsHeader          *bool  `json:"is_header"`
// 	IsHeaderCamel     *bool  `json:"isHeader"`
// 	NormalBalance     string `json:"normal_balance"`
// 	Pos               string `json:"pos"`
// 	Level             *int   `json:"level"`
// 	ExcludeFromReport *bool  `json:"exclude_from_report"`
// }

// func (p *AccountPayload) resolvedIsHeader() bool {
// 	if p.IsHeader != nil {
// 		return *p.IsHeader
// 	}
// 	if p.IsHeaderCamel != nil {
// 		return *p.IsHeaderCamel
// 	}
// 	return false
// }

// func (p *AccountPayload) resolvedNormalBalance() string {
// 	nb := strings.TrimSpace(p.NormalBalance)
// 	if nb == "" {
// 		nb = strings.TrimSpace(p.Pos)
// 	}
// 	return nb
// }

// // POST /api/accounts
// func (ac *AccountController) CreateAccount(c *gin.Context) {
// 	if !ac.canAction(c, "C") {
// 		c.JSON(http.StatusForbidden, gin.H{
// 			"status":  "error",
// 			"success": false,
// 			"message": "Akses ditolak: Anda tidak memiliki izin menambah akun CoA.",
// 		})
// 		return
// 	}

// 	var input AccountPayload
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{
// 			"status":  "error",
// 			"success": false,
// 			"message": "Format data tidak valid: " + err.Error(),
// 		})
// 		return
// 	}

// 	code := strings.TrimSpace(input.Code)
// 	name := strings.TrimSpace(input.Name)
// 	nb := input.resolvedNormalBalance()
// 	level := 0
// 	if input.Level != nil {
// 		level = *input.Level
// 	}

// 	if code == "" || name == "" || (nb != "D" && nb != "K" && nb != "-") || level < 0 || level > 10 {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{
// 			"status":  "error",
// 			"success": false,
// 			"message": "Pastikan code, name, normal_balance (D/K/-), dan level (0-10) valid.",
// 		})
// 		return
// 	}

// 	var existingCount int64
// 	ac.DB.Table("accounts").Where("code = ?", code).Count(&existingCount)
// 	if existingCount > 0 {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{
// 			"status":  "error",
// 			"success": false,
// 			"message": "Kode akun sudah terdaftar!",
// 		})
// 		return
// 	}

// 	record := map[string]interface{}{
// 		"code":           code,
// 		"name":           name,
// 		"is_header":      input.resolvedIsHeader(),
// 		"normal_balance": nb,
// 		"level":          level,
// 	}
// 	if ac.supportsExcludeReportColumn() {
// 		ex := false
// 		if input.ExcludeFromReport != nil {
// 			ex = *input.ExcludeFromReport
// 		}
// 		record["exclude_from_report"] = ex
// 	}

// 	if err := ac.DB.Table("accounts").Create(&record).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{
// 			"status":  "error",
// 			"success": false,
// 			"message": "Gagal menyimpan akun: " + err.Error(),
// 		})
// 		return
// 	}

// 	ac.clearRelatedCaches()

// 	c.JSON(http.StatusCreated, gin.H{
// 		"status":  "success",
// 		"success": true,
// 		"message": "Akun berhasil ditambahkan.",
// 		"data":    record,
// 		"account": record,
// 	})
// }

// func (ac *AccountController) cascadeAccountCodeUpdate(tx *gorm.DB, oldCode, newCode string) error {
// 	targets := map[string][]string{
// 		"journal_entries":   {"account_code"},
// 		"expenses":          {"account_code", "payment_code"},
// 		"sales":             {"payment_account_code"},
// 		"sale_payments":     {"payment_account_code"},
// 		"purchases":         {"payment_account_code"},
// 		"purchase_payments": {"payment_account_code"},
// 		"fixed_assets": {
// 			"asset_account_code",
// 			"depreciation_account_code",
// 			"accumulated_depreciation_account_code",
// 			"payment_account_code",
// 		},
// 		"payrolls": {"payment_account_code", "expense_account_code"},
// 	}

// 	if tx.Dialector.Name() == "mysql" {
// 		type fkRef struct {
// 			TableName  string `gorm:"column:table_name"`
// 			ColumnName string `gorm:"column:column_name"`
// 		}
// 		var fkRefs []fkRef
// 		_ = tx.Raw(`
// 			SELECT TABLE_NAME AS table_name, COLUMN_NAME AS column_name
// 			FROM INFORMATION_SCHEMA.KEY_COLUMN_USAGE
// 			WHERE TABLE_SCHEMA = DATABASE()
// 			  AND REFERENCED_TABLE_NAME = 'accounts'
// 			  AND REFERENCED_COLUMN_NAME = 'code'
// 		`).Scan(&fkRefs).Error

// 		for _, ref := range fkRefs {
// 			cols := targets[ref.TableName]
// 			exists := false
// 			for _, col := range cols {
// 				if col == ref.ColumnName {
// 					exists = true
// 					break
// 				}
// 			}
// 			if !exists {
// 				targets[ref.TableName] = append(cols, ref.ColumnName)
// 			}
// 		}
// 	}

// 	migrator := tx.Migrator()
// 	for table, columns := range targets {
// 		if !migrator.HasTable(table) {
// 			continue
// 		}
// 		for _, column := range columns {
// 			if !migrator.HasColumn(table, column) {
// 				continue
// 			}
// 			if err := tx.Table(table).
// 				Where(fmt.Sprintf("`%s` = ?", column), oldCode).
// 				Update(column, newCode).Error; err != nil {
// 				return err
// 			}
// 		}
// 	}
// 	return nil
// }

// // PUT /api/accounts/:code
// func (ac *AccountController) UpdateAccount(c *gin.Context) {
// 	if !ac.canAction(c, "U") {
// 		c.JSON(http.StatusForbidden, gin.H{
// 			"status":  "error",
// 			"message": "Akses ditolak: Anda tidak memiliki izin mengubah akun CoA.",
// 		})
// 		return
// 	}

// 	oldCode := strings.TrimSpace(c.Param("code"))
// 	var account models.Account
// 	if err := ac.DB.Where("code = ?", oldCode).First(&account).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{
// 			"status":  "error",
// 			"message": "Akun tidak ditemukan.",
// 		})
// 		return
// 	}

// 	var input AccountPayload
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{
// 			"status":  "error",
// 			"message": "Format data tidak valid: " + err.Error(),
// 		})
// 		return
// 	}

// 	newCode := strings.TrimSpace(input.Code)
// 	if newCode == "" {
// 		newCode = oldCode
// 	}
// 	name := strings.TrimSpace(input.Name)
// 	nb := input.resolvedNormalBalance()
// 	level := account.Level
// 	if input.Level != nil {
// 		level = *input.Level
// 	}

// 	if name == "" || (nb != "D" && nb != "K" && nb != "-") || level < 0 || level > 10 || len(newCode) > 50 {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{
// 			"status":  "error",
// 			"message": "Pastikan code, name, normal_balance (D/K/-), dan level (0-10) valid.",
// 		})
// 		return
// 	}

// 	codeChanged := newCode != oldCode
// 	if codeChanged {
// 		var conflict int64
// 		ac.DB.Table("accounts").Where("code = ?", newCode).Count(&conflict)
// 		if conflict > 0 {
// 			c.JSON(http.StatusUnprocessableEntity, gin.H{
// 				"status":  "error",
// 				"message": fmt.Sprintf("Kode akun %s sudah digunakan!", newCode),
// 			})
// 			return
// 		}
// 	}

// 	isMySQL := ac.DB.Dialector.Name() == "mysql"
// 	err := ac.DB.Transaction(func(tx *gorm.DB) error {
// 		if codeChanged && isMySQL {
// 			if err := tx.Exec("SET FOREIGN_KEY_CHECKS=0").Error; err != nil {
// 				return err
// 			}
// 			defer tx.Exec("SET FOREIGN_KEY_CHECKS=1")
// 		}

// 		updateFields := map[string]interface{}{
// 			"code":           newCode,
// 			"name":           name,
// 			"is_header":      input.resolvedIsHeader(),
// 			"normal_balance": nb,
// 			"level":          level,
// 		}
// 		if ac.supportsExcludeReportColumn() && input.ExcludeFromReport != nil {
// 			updateFields["exclude_from_report"] = *input.ExcludeFromReport
// 		}

// 		if err := tx.Table("accounts").Where("code = ?", oldCode).Updates(updateFields).Error; err != nil {
// 			return err
// 		}
// 		if codeChanged {
// 			return ac.cascadeAccountCodeUpdate(tx, oldCode, newCode)
// 		}
// 		return nil
// 	})

// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{
// 			"status":  "error",
// 			"message": "Gagal memperbarui akun: " + err.Error(),
// 		})
// 		return
// 	}

// 	ac.clearRelatedCaches()

// 	var updatedAccount models.Account
// 	ac.DB.Where("code = ?", newCode).First(&updatedAccount)

// 	msg := "Akun berhasil diperbarui."
// 	if codeChanged {
// 		msg = fmt.Sprintf("Kode akun berhasil diubah dari %s menjadi %s beserta seluruh data terkaitnya.", oldCode, newCode)
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": msg,
// 		"data":    updatedAccount,
// 		"account": updatedAccount,
// 	})
// }

// // DELETE /api/accounts/:code
// func (ac *AccountController) DeleteAccount(c *gin.Context) {
// 	if !ac.canAction(c, "D") {
// 		c.JSON(http.StatusForbidden, gin.H{
// 			"status":  "error",
// 			"message": "Akses ditolak: Anda tidak memiliki izin menghapus akun CoA.",
// 		})
// 		return
// 	}

// 	code := strings.TrimSpace(c.Param("code"))

// 	var existingEntry models.JournalEntry
// 	if err := ac.DB.Select("id").Where("account_code = ?", code).Limit(1).First(&existingEntry).Error; err == nil {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{
// 			"status":  "error",
// 			"message": "Akun tidak bisa dihapus karena memiliki riwayat jurnal!",
// 		})
// 		return
// 	}

// 	var account models.Account
// 	if err := ac.DB.Where("code = ?", code).First(&account).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{
// 			"status":  "error",
// 			"message": "Akun tidak ditemukan.",
// 		})
// 		return
// 	}

// 	if err := ac.DB.Where("code = ?", code).Delete(&models.Account{}).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{
// 			"status":  "error",
// 			"message": "Gagal menghapus akun: " + err.Error(),
// 		})
// 		return
// 	}

// 	ac.clearRelatedCaches()

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "Akun berhasil dihapus.",
// 	})
// }

// // =========================================================================
// // TOGGLE ABAIKAN DI LAPORAN (POST /api/accounts/:code/toggle-report-exclude)
// // =========================================================================
// func (ac *AccountController) resolveSubtreeAccountCodes(account models.Account, detailOnly bool) []string {
// 	if !account.IsHeader {
// 		return []string{account.Code}
// 	}

// 	var allAccounts []struct {
// 		Code     string
// 		IsHeader bool
// 		Level    int
// 	}
// 	ac.DB.Table("accounts").Select("code, is_header, level").Order("code ASC").Scan(&allAccounts)

// 	codes := []string{account.Code}
// 	collecting := false
// 	for _, row := range allAccounts {
// 		if row.Code == account.Code {
// 			collecting = true
// 			continue
// 		}
// 		if !collecting {
// 			continue
// 		}
// 		if row.Level <= account.Level {
// 			break
// 		}
// 		if !detailOnly || !row.IsHeader {
// 			codes = append(codes, row.Code)
// 		}
// 	}
// 	return codes
// }

// func (ac *AccountController) ToggleReportExclude(c *gin.Context) {
// 	if !ac.canAction(c, "U") {
// 		c.JSON(http.StatusForbidden, gin.H{
// 			"status":  "error",
// 			"message": "Akses ditolak: Anda tidak memiliki izin mengubah pengaturan laporan akun CoA.",
// 		})
// 		return
// 	}

// 	if !ac.supportsExcludeReportColumn() {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{
// 			"status":  "error",
// 			"message": "Kolom exclude_from_report belum tersedia di tabel accounts. Jalankan SQL migrasi terlebih dahulu.",
// 		})
// 		return
// 	}

// 	code := strings.TrimSpace(c.Param("code"))
// 	var accRow struct {
// 		Code              string
// 		Name              string
// 		IsHeader          bool
// 		Level             int
// 		ExcludeFromReport bool
// 	}
// 	if err := ac.DB.Table("accounts").
// 		Select("code, name, is_header, level, COALESCE(exclude_from_report, 0) AS exclude_from_report").
// 		Where("code = ?", code).First(&accRow).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Akun tidak ditemukan."})
// 		return
// 	}

// 	var body struct {
// 		ExcludeFromReport *bool `json:"exclude_from_report"`
// 	}
// 	_ = c.ShouldBindJSON(&body)

// 	nextState := !accRow.ExcludeFromReport
// 	if body.ExcludeFromReport != nil {
// 		nextState = *body.ExcludeFromReport
// 	}

// 	affectedCodes := ac.resolveSubtreeAccountCodes(models.Account{
// 		Code: accRow.Code, IsHeader: accRow.IsHeader, Level: accRow.Level,
// 	}, false)

// 	err := ac.DB.Transaction(func(tx *gorm.DB) error {
// 		val := 0
// 		if nextState {
// 			val = 1
// 		}
// 		return tx.Table("accounts").Where("code IN ?", affectedCodes).Update("exclude_from_report", val).Error
// 	})
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{
// 			"status":  "error",
// 			"message": "Gagal memperbarui status pengabaian akun: " + err.Error(),
// 		})
// 		return
// 	}

// 	ac.clearRelatedCaches()

// 	extraInfo := ""
// 	if len(affectedCodes) > 1 {
// 		extraInfo = fmt.Sprintf(" (beserta %d sub-akun)", len(affectedCodes)-1)
// 	}
// 	msg := fmt.Sprintf("Akun [%s] %s%s kini diikutsertakan kembali di Laporan Keuangan.", accRow.Code, accRow.Name, extraInfo)
// 	if nextState {
// 		msg = fmt.Sprintf("Akun [%s] %s%s kini diabaikan dari perhitungan Laporan Keuangan (tetap aktif di Jurnal & modul lainnya).", accRow.Code, accRow.Name, extraInfo)
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": msg,
// 		"data": gin.H{
// 			"code":                accRow.Code,
// 			"exclude_from_report": nextState,
// 			"affected_codes":      affectedCodes,
// 		},
// 	})
// }

// // =========================================================================
// // DETAIL AKTIVITAS AKUN (GET /api/accounts/:code/activities)
// // =========================================================================
// func resolveEffectiveNormalBalance(code, pos string) string {
// 	if pos == "D" || pos == "K" {
// 		return pos
// 	}
// 	if strings.HasPrefix(code, "3") || strings.HasPrefix(code, "4") ||
// 		strings.HasPrefix(code, "5") || strings.HasPrefix(code, "21") {
// 		return "K"
// 	}
// 	return "D"
// }

// func detectActivitySource(refNo, description string) string {
// 	ref := strings.ToUpper(strings.TrimSpace(refNo))
// 	desc := strings.ToLower(strings.TrimSpace(description))

// 	switch {
// 	case strings.HasPrefix(ref, "PAY-EXP-") || strings.HasPrefix(ref, "EXP-") || strings.Contains(ref, "KBD"):
// 		return "Biaya / KBD"
// 	case strings.Contains(ref, "/GKP/"):
// 		return "Pembayaran Penjualan"
// 	case strings.Contains(ref, "/SJ/"):
// 		return "Pengiriman Penjualan"
// 	case strings.Contains(ref, "/SO/"):
// 		return "Penjualan"
// 	case strings.Contains(ref, "/PI/"):
// 		return "Pembayaran Pembelian"
// 	case strings.HasPrefix(ref, "RCV-P-"):
// 		return "Penerimaan Pembelian"
// 	case strings.Contains(ref, "/PO/"):
// 		return "Pembelian"
// 	case strings.Contains(ref, "/RET/"):
// 		return "Retur"
// 	case strings.HasPrefix(ref, "MEM-") || strings.HasPrefix(ref, "JU-") || strings.HasPrefix(ref, "OB-"):
// 		return "Jurnal Memorial"
// 	case strings.HasPrefix(ref, "ADJ-BNK-"):
// 		return "Rekonsiliasi Bank"
// 	case strings.HasPrefix(ref, "IN-") || strings.HasPrefix(ref, "ADJ-"):
// 		return "Inventori / Stok"
// 	case strings.HasPrefix(ref, "PAYROLL-") || strings.HasPrefix(ref, "GAJI-"):
// 		return "Penggajian"
// 	case strings.HasPrefix(ref, "DEPR-") || strings.HasPrefix(ref, "DPR-") || strings.HasPrefix(ref, "FA-") || strings.HasPrefix(ref, "AST-"):
// 		return "Aset Tetap"
// 	case strings.Contains(desc, "saldo awal"):
// 		return "Saldo Awal"
// 	default:
// 		return "Jurnal Umum / Mutasi"
// 	}
// }

// func (ac *AccountController) GetAccountActivities(c *gin.Context) {
// 	if !ac.canAction(c, "R") {
// 		c.JSON(http.StatusForbidden, gin.H{
// 			"status":  "error",
// 			"message": "Akses ditolak: Anda tidak memiliki izin melihat detail aktivitas akun CoA.",
// 		})
// 		return
// 	}

// 	code := strings.TrimSpace(c.Param("code"))
// 	var account models.Account
// 	if err := ac.DB.Where("code = ?", code).First(&account).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Akun tidak ditemukan."})
// 		return
// 	}

// 	startDate := strings.TrimSpace(c.Query("start_date"))
// 	endDate := strings.TrimSpace(c.Query("end_date"))
// 	targetCodes := ac.resolveSubtreeAccountCodes(account, true)
// 	effectiveNormal := resolveEffectiveNormalBalance(account.Code, account.NormalBalance)

// 	// 1. Saldo Awal
// 	openingBalance := 0.0
// 	if startDate != "" {
// 		var op struct {
// 			TotalDebit  float64 `gorm:"column:total_debit"`
// 			TotalCredit float64 `gorm:"column:total_credit"`
// 		}
// 		ac.DB.Table("journal_entries je").
// 			Select("COALESCE(SUM(je.debit), 0) AS total_debit, COALESCE(SUM(je.credit), 0) AS total_credit").
// 			Joins("JOIN journals j ON je.journal_id = j.id").
// 			Where("je.account_code IN ? AND j.date < ?", targetCodes, startDate).
// 			Scan(&op)

// 		if effectiveNormal == "K" {
// 			openingBalance = op.TotalCredit - op.TotalDebit
// 		} else {
// 			openingBalance = op.TotalDebit - op.TotalCredit
// 		}
// 	}

// 	// 2. Aktivitas jurnal kronologis
// 	type rawActRow struct {
// 		EntryID      uint    `gorm:"column:entry_id"`
// 		JournalID    uint    `gorm:"column:journal_id"`
// 		AccountCode  string  `gorm:"column:account_code"`
// 		AccountName  string  `gorm:"column:account_name"`
// 		Debit        float64 `gorm:"column:debit"`
// 		Credit       float64 `gorm:"column:credit"`
// 		IsReconciled bool    `gorm:"column:is_reconciled"`
// 		Date         string  `gorm:"column:date"`
// 		ReferenceNo  string  `gorm:"column:reference_no"`
// 		Description  string  `gorm:"column:description"`
// 	}
// 	eq := ac.DB.Table("journal_entries je").
// 		Select(`
// 			je.id AS entry_id,
// 			je.journal_id,
// 			je.account_code,
// 			COALESCE(a.name, '-') AS account_name,
// 			je.debit,
// 			je.credit,
// 			COALESCE(je.is_reconciled, 0) AS is_reconciled,
// 			COALESCE(DATE_FORMAT(j.date, '%Y-%m-%d'), '') AS date,
// 			COALESCE(j.reference_no, '') AS reference_no,
// 			COALESCE(j.description, '-') AS description
// 		`).
// 		Joins("JOIN journals j ON je.journal_id = j.id").
// 		Joins("LEFT JOIN accounts a ON je.account_code = a.code").
// 		Where("je.account_code IN ?", targetCodes)

// 	if startDate != "" {
// 		eq = eq.Where("j.date >= ?", startDate)
// 	}
// 	if endDate != "" {
// 		eq = eq.Where("j.date <= ?", endDate)
// 	}

// 	var rawEntries []rawActRow
// 	eq.Order("j.date ASC, j.id ASC, je.id ASC").Scan(&rawEntries)

// 	// 3. Batch-load contra accounts (tanpa N+1)
// 	jIDSet := map[uint]bool{}
// 	journalIDs := make([]uint, 0, len(rawEntries))
// 	for _, r := range rawEntries {
// 		if !jIDSet[r.JournalID] {
// 			jIDSet[r.JournalID] = true
// 			journalIDs = append(journalIDs, r.JournalID)
// 		}
// 	}

// 	type sibRow struct {
// 		ID          uint    `gorm:"column:id"`
// 		JournalID   uint    `gorm:"column:journal_id"`
// 		AccountCode string  `gorm:"column:account_code"`
// 		AccountName string  `gorm:"column:account_name"`
// 		Debit       float64 `gorm:"column:debit"`
// 		Credit      float64 `gorm:"column:credit"`
// 	}
// 	entriesByJournal := map[uint][]gin.H{}
// 	if len(journalIDs) > 0 {
// 		var sibs []sibRow
// 		ac.DB.Table("journal_entries je").
// 			Select("je.id, je.journal_id, je.account_code, COALESCE(a.name, '-') AS account_name, je.debit, je.credit").
// 			Joins("LEFT JOIN accounts a ON je.account_code = a.code").
// 			Where("je.journal_id IN ?", journalIDs).
// 			Order("je.id ASC").Scan(&sibs)

// 		for _, s := range sibs {
// 			entriesByJournal[s.JournalID] = append(entriesByJournal[s.JournalID], gin.H{
// 				"id":           s.ID,
// 				"account_code": s.AccountCode,
// 				"account_name": s.AccountName,
// 				"debit":        s.Debit,
// 				"credit":       s.Credit,
// 			})
// 		}
// 	}

// 	// 4. Hitung running balance
// 	runningBalance := openingBalance
// 	totalDebit, totalCredit := 0.0, 0.0
// 	activities := make([]gin.H, 0, len(rawEntries))

// 	for _, r := range rawEntries {
// 		totalDebit += r.Debit
// 		totalCredit += r.Credit
// 		if effectiveNormal == "K" {
// 			runningBalance += r.Credit - r.Debit
// 		} else {
// 			runningBalance += r.Debit - r.Credit
// 		}

// 		contras := []gin.H{}
// 		for _, s := range entriesByJournal[r.JournalID] {
// 			if s["id"].(uint) != r.EntryID {
// 				contras = append(contras, s)
// 			}
// 		}

// 		ref := r.ReferenceNo
// 		if ref == "" {
// 			ref = fmt.Sprintf("JRN-%d", r.JournalID)
// 		}

// 		activities = append(activities, gin.H{
// 			"entry_id":        r.EntryID,
// 			"journal_id":      r.JournalID,
// 			"date":            r.Date,
// 			"reference_no":    ref,
// 			"description":     r.Description,
// 			"source":          detectActivitySource(r.ReferenceNo, r.Description),
// 			"account_code":    r.AccountCode,
// 			"account_name":    r.AccountName,
// 			"debit":           r.Debit,
// 			"credit":          r.Credit,
// 			"running_balance": runningBalance,
// 			"is_reconciled":   r.IsReconciled,
// 			"contra_accounts": contras,
// 		})
// 	}

// 	// 5. Deteksi biaya Belum Dibayar (pendingExpenses)
// 	pendingExpenses := []gin.H{}
// 	migrator := ac.DB.Migrator()
// 	if migrator.HasTable("expenses") {
// 		hasTaxCols := migrator.HasColumn("expenses", "ppn_account_code") && migrator.HasColumn("expenses", "pph_account_code")
// 		hasReimbCol := migrator.HasColumn("expenses", "reimbursement_title")

// 		reimbSelect := "NULL AS reimbursement_title"
// 		if hasReimbCol {
// 			reimbSelect = "reimbursement_title"
// 		}

// 		expQ := ac.DB.Table("expenses").
// 			Select(fmt.Sprintf(`
// 				id,
// 				COALESCE(DATE_FORMAT(date, '%%Y-%%m-%%d'), '') AS date,
// 				kbd_no,
// 				COALESCE(reference_no, '') AS reference_no,
// 				account_code,
// 				COALESCE(NULLIF(status, ''), 'Belum Dibayar') AS status,
// 				COALESCE(amount, 0) AS amount,
// 				COALESCE(ppn_amount, 0) AS ppn_amount,
// 				COALESCE(pph_amount, 0) AS pph_amount,
// 				COALESCE(description, '') AS description,
// 				%s
// 			`, reimbSelect)).
// 			Where("(status IS NULL OR status != 'Lunas')")

// 		if hasTaxCols {
// 			expQ = expQ.Where("(account_code IN ? OR payment_code IN ? OR ppn_account_code IN ? OR pph_account_code IN ?)", targetCodes, targetCodes, targetCodes, targetCodes)
// 		} else {
// 			expQ = expQ.Where("(account_code IN ? OR payment_code IN ?)", targetCodes, targetCodes)
// 		}
// 		if startDate != "" {
// 			expQ = expQ.Where("date >= ?", startDate)
// 		}
// 		if endDate != "" {
// 			expQ = expQ.Where("date <= ?", endDate)
// 		}

// 		type pendExpRow struct {
// 			ID                 uint    `gorm:"column:id"`
// 			Date               string  `gorm:"column:date"`
// 			KbdNo              *string `gorm:"column:kbd_no"`
// 			ReferenceNo        string  `gorm:"column:reference_no"`
// 			AccountCode        string  `gorm:"column:account_code"`
// 			Status             string  `gorm:"column:status"`
// 			Amount             float64 `gorm:"column:amount"`
// 			PpnAmount          float64 `gorm:"column:ppn_amount"`
// 			PphAmount          float64 `gorm:"column:pph_amount"`
// 			Description        string  `gorm:"column:description"`
// 			ReimbursementTitle *string `gorm:"column:reimbursement_title"`
// 		}
// 		var pRows []pendExpRow
// 		expQ.Order("date DESC, id DESC").Scan(&pRows)

// 		for _, e := range pRows {
// 			pendingExpenses = append(pendingExpenses, gin.H{
// 				"id":                  e.ID,
// 				"date":                e.Date,
// 				"kbd_no":              e.KbdNo,
// 				"reference_no":        e.ReferenceNo,
// 				"account_code":        e.AccountCode,
// 				"status":              e.Status,
// 				"amount":              e.Amount,
// 				"ppn_amount":          e.PpnAmount,
// 				"pph_amount":          e.PphAmount,
// 				"net_amount":          math.Max(0, e.Amount+e.PpnAmount-e.PphAmount),
// 				"description":         e.Description,
// 				"reimbursement_title": e.ReimbursementTitle,
// 			})
// 		}
// 	}

// 	childCount := 0
// 	if account.IsHeader && len(targetCodes) > 1 {
// 		childCount = len(targetCodes) - 1
// 	}

// 	var sdOut, edOut interface{}
// 	if startDate != "" {
// 		sdOut = startDate
// 	}
// 	if endDate != "" {
// 		edOut = endDate
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data": gin.H{
// 			"account": gin.H{
// 				"code":           account.Code,
// 				"name":           account.Name,
// 				"isHeader":       account.IsHeader,
// 				"pos":            account.NormalBalance,
// 				"effectivePos":   effectiveNormal,
// 				"level":          account.Level,
// 				"childCodeCount": childCount,
// 			},
// 			"filter": gin.H{
// 				"start_date": sdOut,
// 				"end_date":   edOut,
// 			},
// 			"summary": gin.H{
// 				"opening_balance": openingBalance,
// 				"total_debit":     totalDebit,
// 				"total_credit":    totalCredit,
// 				"ending_balance":  runningBalance,
// 				"activity_count":  len(activities),
// 			},
// 			"activities":      activities,
// 			"pendingExpenses": pendingExpenses,
// 		},
// 	})
// }

// // =========================================================================
// // EXPORT COA (GET /api/accounts/export?type=internal|pajak&format=csv|json)
// // =========================================================================
// func (ac *AccountController) ExportAccounts(c *gin.Context) {
// 	reportType := c.DefaultQuery("type", "internal")
// 	format := c.DefaultQuery("format", "json")

// 	data, err := ac.getCachedCoaData(parseBoolQuery(c.Query("refresh")))
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal mengekspor data CoA."})
// 		return
// 	}

// 	reportName := "CHART OF ACCOUNTS (INTERNAL)"
// 	if reportType == "pajak" {
// 		reportName = "CHART OF ACCOUNTS (PAJAK)"
// 	}

// 	if format == "csv" {
// 		var sb strings.Builder
// 		sb.WriteString(`<html xmlns:x="urn:schemas-microsoft-com:office:excel"><head><meta http-equiv="Content-Type" content="text/html; charset=utf-8"></head><body>`)
// 		sb.WriteString(`<table border="0"><tr><th colspan="6" style="font-size:16px; font-weight:bold; text-align:center;">PT. MEKATATA PERKASA MAKMUR</th></tr>`)
// 		sb.WriteString(`<tr><th colspan="6" style="font-size:14px; font-weight:bold; text-align:center;">` + html.EscapeString(reportName) + `</th></tr>`)
// 		sb.WriteString(`<tr><td colspan="6"></td></tr></table>`)

// 		sb.WriteString(`<table border="1" style="font-family: Arial, sans-serif; font-size: 12px; border-collapse: collapse;">`)
// 		sb.WriteString(`<thead style="background-color: #e2e8f0;">`)
// 		sb.WriteString(`<tr><th rowspan="2" style="padding:8px; text-align:center;">CoA</th><th rowspan="2" style="padding:8px; text-align:center;">Nama Account</th><th rowspan="2" style="padding:8px; text-align:center;">Pos</th><th colspan="2" style="padding:8px; text-align:center;">Saldo</th><th rowspan="2" style="padding:8px; text-align:center;">SISA SALDO</th></tr>`)
// 		sb.WriteString(`<tr><th style="padding:8px; text-align:center; background-color: #f1f5f9;">D</th><th style="padding:8px; text-align:center; background-color: #f1f5f9;">K</th></tr></thead><tbody>`)

// 		for _, acc := range data.Response {
// 			fontWeight := "font-weight:normal;"
// 			if isH, ok := acc["isHeader"].(bool); ok && isH {
// 				fontWeight = "font-weight:bold;"
// 			}
// 			lvl, _ := acc["level"].(int)
// 			indent := fmt.Sprintf("%dpx", lvl*15)

// 			debitStr := ""
// 			if d, ok := acc["debit"].(float64); ok && d > 0 {
// 				debitStr = "Rp " + formatRupiahID(d)
// 			}
// 			kreditStr := ""
// 			if k, ok := acc["kredit"].(float64); ok && k > 0 {
// 				kreditStr = "Rp " + formatRupiahID(k)
// 			}

// 			sisa, _ := acc["sisa"].(float64)
// 			balColor := "#1d4ed8"
// 			balStr := ""
// 			if sisa > 0 {
// 				balStr = "Rp " + formatRupiahID(sisa)
// 			} else if sisa < 0 {
// 				balColor = "#dc2626"
// 				balStr = "(Rp " + formatRupiahID(math.Abs(sisa)) + ")"
// 			}

// 			sb.WriteString(`<tr><td style="padding:8px; ` + fontWeight + `">` + html.EscapeString(fmt.Sprint(acc["code"])) + `</td>`)
// 			sb.WriteString(`<td style="padding:8px; padding-left:` + indent + `; ` + fontWeight + `">` + html.EscapeString(fmt.Sprint(acc["name"])) + `</td>`)
// 			sb.WriteString(`<td style="padding:8px; text-align:center;">` + html.EscapeString(fmt.Sprint(acc["pos"])) + `</td>`)
// 			sb.WriteString(`<td style="padding:8px; text-align:right;">` + debitStr + `</td>`)
// 			sb.WriteString(`<td style="padding:8px; text-align:right;">` + kreditStr + `</td>`)
// 			sb.WriteString(`<td style="padding:8px; text-align:right; font-weight:bold; color:` + balColor + `;">` + balStr + `</td></tr>`)
// 		}

// 		isBalanced := math.Abs(data.GrandTotalDebit-data.GrandTotalKredit) < 0.01
// 		statusText, statusColor := "TIDAK SEIMBANG", "#ef4444"
// 		if isBalanced {
// 			statusText, statusColor = "SEIMBANG (BALANCE)", "#10b981"
// 		}

// 		sb.WriteString(`<tr style="background-color: #1e293b; color: white; font-weight: bold;">`)
// 		sb.WriteString(`<td colspan="3" style="padding:8px; text-align:right;">TOTAL NERACA SALDO (MUTASI DETAIL)</td>`)
// 		sb.WriteString(`<td style="padding:8px; text-align:right;">Rp ` + formatRupiahID(data.GrandTotalDebit) + `</td>`)
// 		sb.WriteString(`<td style="padding:8px; text-align:right;">Rp ` + formatRupiahID(data.GrandTotalKredit) + `</td>`)
// 		sb.WriteString(`<td style="padding:8px; text-align:center; color: ` + statusColor + `;">` + statusText + `</td>`)
// 		sb.WriteString(`</tr></tbody></table></body></html>`)

// 		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=CoA_%s.xls", reportType))
// 		c.Header("Pragma", "no-cache")
// 		c.Header("Cache-Control", "must-revalidate, post-check=0, pre-check=0")
// 		c.Header("Expires", "0")
// 		c.Data(http.StatusOK, "application/vnd.ms-excel; charset=utf-8", []byte(sb.String()))
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data": gin.H{
// 			"reportName":       reportName,
// 			"accounts":         data.Response,
// 			"grandTotalDebit":  data.GrandTotalDebit,
// 			"grandTotalKredit": data.GrandTotalKredit,
// 		},
// 	})
// }

// // controllers/account_controller.go
// package controllers

// import (
// 	"fmt"
// 	"html"
// 	"math"
// 	"net/http"
// 	"strings"
// 	"sync"
// 	"time"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"

// 	"accounting-be/models"
// )

// type AccountController struct {
// 	DB *gorm.DB

// 	schemaOnce    sync.Once
// 	hasExcludeCol bool

// 	cacheMu     sync.RWMutex
// 	coaCache    *coaCacheData
// 	coaCacheExp time.Time
// }

// const accountModuleName = "Akun CoA"

// type coaCacheData struct {
// 	Response         []map[string]interface{}
// 	GrandTotalDebit  float64
// 	GrandTotalKredit float64
// }

// type coaQueryRow struct {
// 	Code              string  `gorm:"column:code"`
// 	Name              string  `gorm:"column:name"`
// 	IsHeader          bool    `gorm:"column:is_header"`
// 	NormalBalance     string  `gorm:"column:normal_balance"`
// 	Level             int     `gorm:"column:level"`
// 	TotalDebit        float64 `gorm:"column:total_debit"`
// 	TotalCredit       float64 `gorm:"column:total_credit"`
// 	ExcludeFromReport bool    `gorm:"column:exclude_from_report"`
// }

// type coaRawRow struct {
// 	Code              string
// 	Name              string
// 	IsHeader          bool
// 	Pos               string
// 	Level             int
// 	Debit             float64
// 	Kredit            float64
// 	ExcludeFromReport bool
// }

// func (ac *AccountController) supportsExcludeReportColumn() bool {
// 	ac.schemaOnce.Do(func() {
// 		ac.hasExcludeCol = ac.DB.Migrator().HasColumn("accounts", "exclude_from_report")
// 	})
// 	return ac.hasExcludeCol
// }

// func (ac *AccountController) clearRelatedCaches() {
// 	ac.cacheMu.Lock()
// 	ac.coaCache = nil
// 	ac.coaCacheExp = time.Time{}
// 	ac.cacheMu.Unlock()
// }

// func (ac *AccountController) canAction(c *gin.Context, action string) bool {
// 	role := ""
// 	if r, exists := c.Get("role"); exists {
// 		role = fmt.Sprint(r)
// 	}
// 	if role == "" {
// 		return true
// 	}
// 	rolePerms := getCachedRolePermissions(ac.DB, false)
// 	if len(rolePerms) == 0 {
// 		return true
// 	}
// 	modPerms, ok := rolePerms[role]
// 	if !ok {
// 		return false
// 	}
// 	actions, ok := modPerms[accountModuleName]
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

// // 1 Query SQL (LEFT JOIN agregasi jurnal) + single-pass stack O(N) untuk roll-up saldo header
// func (ac *AccountController) buildCoaData() (*coaCacheData, error) {
// 	excludeSelect := "0 AS exclude_from_report"
// 	if ac.supportsExcludeReportColumn() {
// 		excludeSelect = "COALESCE(a.exclude_from_report, 0) AS exclude_from_report"
// 	}

// 	query := fmt.Sprintf(`
// 		SELECT
// 			a.code,
// 			a.name,
// 			a.is_header,
// 			a.normal_balance,
// 			a.level,
// 			COALESCE(je.total_debit, 0) AS total_debit,
// 			COALESCE(je.total_credit, 0) AS total_credit,
// 			%s
// 		FROM accounts a
// 		LEFT JOIN (
// 			SELECT
// 				account_code,
// 				COALESCE(SUM(debit), 0) AS total_debit,
// 				COALESCE(SUM(credit), 0) AS total_credit
// 			FROM journal_entries
// 			GROUP BY account_code
// 		) je ON a.code = je.account_code
// 		ORDER BY a.code ASC
// 	`, excludeSelect)

// 	var rows []coaQueryRow
// 	if err := ac.DB.Raw(query).Scan(&rows).Error; err != nil {
// 		return nil, err
// 	}

// 	rawRows := make([]coaRawRow, len(rows))
// 	headerStack := make([]int, 0)
// 	var grandTotalDebit, grandTotalKredit float64

// 	for idx, acc := range rows {
// 		debit, kredit := 0.0, 0.0
// 		if !acc.IsHeader {
// 			debit = acc.TotalDebit
// 			kredit = acc.TotalCredit
// 		}

// 		// Tutup header yang levelnya >= level baris saat ini
// 		for len(headerStack) > 0 && rawRows[headerStack[len(headerStack)-1]].Level >= acc.Level {
// 			headerStack = headerStack[:len(headerStack)-1]
// 		}

// 		rawRows[idx] = coaRawRow{
// 			Code:              acc.Code,
// 			Name:              acc.Name,
// 			IsHeader:          acc.IsHeader,
// 			Pos:               acc.NormalBalance,
// 			Level:             acc.Level,
// 			Debit:             debit,
// 			Kredit:            kredit,
// 			ExcludeFromReport: acc.ExcludeFromReport,
// 		}

// 		if acc.IsHeader {
// 			headerStack = append(headerStack, idx)
// 		} else {
// 			for _, headerIdx := range headerStack {
// 				rawRows[headerIdx].Debit += debit
// 				rawRows[headerIdx].Kredit += kredit
// 			}
// 			grandTotalDebit += debit
// 			grandTotalKredit += kredit
// 		}
// 	}

// 	response := make([]map[string]interface{}, 0, len(rawRows))
// 	for _, row := range rawRows {
// 		var sisa float64
// 		if row.Pos == "D" {
// 			sisa = row.Debit - row.Kredit
// 		} else if row.Pos == "K" {
// 			sisa = row.Kredit - row.Debit
// 		} else {
// 			// Fallback CoA baru: 2 (Liabilitas), 3 (Modal), 4 selain 412 (Pendapatan), 121.2 (Akum. Penyusutan) bersaldo normal Kredit
// 			if strings.HasPrefix(row.Code, "2") ||
// 				strings.HasPrefix(row.Code, "3") ||
// 				(strings.HasPrefix(row.Code, "4") && !strings.HasPrefix(row.Code, "412")) ||
// 				strings.HasPrefix(row.Code, "121.2") {
// 				sisa = row.Kredit - row.Debit
// 			} else {
// 				sisa = row.Debit - row.Kredit
// 			}
// 		}

// 		item := map[string]interface{}{
// 			"code":              row.Code,
// 			"name":              row.Name,
// 			"isHeader":          row.IsHeader,
// 			"pos":               row.Pos,
// 			"level":             row.Level,
// 			"debit":             nil,
// 			"kredit":            nil,
// 			"sisa":              sisa,
// 			"excludeFromReport": row.ExcludeFromReport,
// 		}
// 		if row.Debit > 0 {
// 			item["debit"] = row.Debit
// 		}
// 		if row.Kredit > 0 {
// 			item["kredit"] = row.Kredit
// 		}
// 		response = append(response, item)
// 	}

// 	return &coaCacheData{
// 		Response:         response,
// 		GrandTotalDebit:  grandTotalDebit,
// 		GrandTotalKredit: grandTotalKredit,
// 	}, nil
// }

// func (ac *AccountController) getCachedCoaData(forceRefresh bool) (*coaCacheData, error) {
// 	now := time.Now()
// 	if !forceRefresh {
// 		ac.cacheMu.RLock()
// 		if ac.coaCache != nil && now.Before(ac.coaCacheExp) {
// 			cached := ac.coaCache
// 			ac.cacheMu.RUnlock()
// 			return cached, nil
// 		}
// 		ac.cacheMu.RUnlock()
// 	}

// 	data, err := ac.buildCoaData()
// 	if err != nil {
// 		return nil, err
// 	}

// 	ac.cacheMu.Lock()
// 	ac.coaCache = data
// 	ac.coaCacheExp = now.Add(60 * time.Second)
// 	ac.cacheMu.Unlock()

// 	return data, nil
// }

// // GET /api/accounts
// func (ac *AccountController) GetChartOfAccounts(c *gin.Context) {
// 	data, err := ac.getCachedCoaData(parseBoolQuery(c.Query("refresh")))
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{
// 			"status":  "error",
// 			"message": "Gagal mengambil data akun.",
// 			"error":   "Gagal mengambil data akun.",
// 		})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data": gin.H{
// 			"accounts":         data.Response,
// 			"grandTotalDebit":  data.GrandTotalDebit,
// 			"grandTotalKredit": data.GrandTotalKredit,
// 			"permissions": gin.H{
// 				"can_create": ac.canAction(c, "C"),
// 				"can_update": ac.canAction(c, "U"),
// 				"can_delete": ac.canAction(c, "D"),
// 			},
// 		},
// 	})
// }

// // GET /api/banks (CoA baru: 111% Kas & 112% Bank)
// func (ac *AccountController) GetBanks(c *gin.Context) {
// 	var banks []models.Account
// 	if err := ac.DB.Where("(code LIKE ? OR code LIKE ?) AND is_header = ?", "111%", "112%", false).
// 		Order("code ASC").
// 		Find(&banks).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "error": "Gagal mengambil data bank"})
// 		return
// 	}

// 	responseData := make([]map[string]interface{}, 0, len(banks))
// 	for _, bank := range banks {
// 		responseData = append(responseData, map[string]interface{}{
// 			"id":   bank.Code,
// 			"code": bank.Code,
// 			"nama": bank.Name,
// 			"name": bank.Name,
// 			"rek":  "",
// 		})
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data":   responseData,
// 	})
// }

// // Mendukung payload gaya Laravel (is_header, normal_balance) maupun Go lama (isHeader, pos)
// type AccountPayload struct {
// 	Code              string `json:"code"`
// 	Name              string `json:"name"`
// 	IsHeader          *bool  `json:"is_header"`
// 	IsHeaderCamel     *bool  `json:"isHeader"`
// 	NormalBalance     string `json:"normal_balance"`
// 	Pos               string `json:"pos"`
// 	Level             *int   `json:"level"`
// 	ExcludeFromReport *bool  `json:"exclude_from_report"`
// }

// func (p *AccountPayload) resolvedIsHeader() bool {
// 	if p.IsHeader != nil {
// 		return *p.IsHeader
// 	}
// 	if p.IsHeaderCamel != nil {
// 		return *p.IsHeaderCamel
// 	}
// 	return false
// }

// func (p *AccountPayload) resolvedNormalBalance() string {
// 	nb := strings.TrimSpace(p.NormalBalance)
// 	if nb == "" {
// 		nb = strings.TrimSpace(p.Pos)
// 	}
// 	return nb
// }

// // POST /api/accounts
// func (ac *AccountController) CreateAccount(c *gin.Context) {
// 	if !ac.canAction(c, "C") {
// 		c.JSON(http.StatusForbidden, gin.H{
// 			"status":  "error",
// 			"success": false,
// 			"message": "Akses ditolak: Anda tidak memiliki izin menambah akun CoA.",
// 		})
// 		return
// 	}

// 	var input AccountPayload
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{
// 			"status":  "error",
// 			"success": false,
// 			"message": "Format data tidak valid: " + err.Error(),
// 		})
// 		return
// 	}

// 	code := strings.TrimSpace(input.Code)
// 	name := strings.TrimSpace(input.Name)
// 	nb := input.resolvedNormalBalance()
// 	level := 0
// 	if input.Level != nil {
// 		level = *input.Level
// 	}

// 	if code == "" || name == "" || (nb != "D" && nb != "K" && nb != "-") || level < 0 || level > 10 {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{
// 			"status":  "error",
// 			"success": false,
// 			"message": "Pastikan code, name, normal_balance (D/K/-), dan level (0-10) valid.",
// 		})
// 		return
// 	}

// 	var existingCount int64
// 	ac.DB.Table("accounts").Where("code = ?", code).Count(&existingCount)
// 	if existingCount > 0 {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{
// 			"status":  "error",
// 			"success": false,
// 			"message": "Kode akun sudah terdaftar!",
// 		})
// 		return
// 	}

// 	record := map[string]interface{}{
// 		"code":           code,
// 		"name":           name,
// 		"is_header":      input.resolvedIsHeader(),
// 		"normal_balance": nb,
// 		"level":          level,
// 	}
// 	if ac.supportsExcludeReportColumn() {
// 		ex := false
// 		if input.ExcludeFromReport != nil {
// 			ex = *input.ExcludeFromReport
// 		}
// 		record["exclude_from_report"] = ex
// 	}

// 	if err := ac.DB.Table("accounts").Create(&record).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{
// 			"status":  "error",
// 			"success": false,
// 			"message": "Gagal menyimpan akun: " + err.Error(),
// 		})
// 		return
// 	}

// 	ac.clearRelatedCaches()

// 	c.JSON(http.StatusCreated, gin.H{
// 		"status":  "success",
// 		"success": true,
// 		"message": "Akun berhasil ditambahkan.",
// 		"data":    record,
// 		"account": record,
// 	})
// }

// func (ac *AccountController) cascadeAccountCodeUpdate(tx *gorm.DB, oldCode, newCode string) error {
// 	targets := map[string][]string{
// 		"journal_entries":   {"account_code"},
// 		"expenses":          {"account_code", "payment_code"},
// 		"sales":             {"payment_account_code"},
// 		"sale_payments":     {"payment_account_code"},
// 		"purchases":         {"payment_account_code"},
// 		"purchase_payments": {"payment_account_code"},
// 		"fixed_assets": {
// 			"asset_account_code",
// 			"depreciation_account_code",
// 			"accumulated_depreciation_account_code",
// 			"payment_account_code",
// 		},
// 		"payrolls": {"payment_account_code", "expense_account_code"},
// 	}

// 	if tx.Dialector.Name() == "mysql" {
// 		type fkRef struct {
// 			TableName  string `gorm:"column:table_name"`
// 			ColumnName string `gorm:"column:column_name"`
// 		}
// 		var fkRefs []fkRef
// 		_ = tx.Raw(`
// 			SELECT TABLE_NAME AS table_name, COLUMN_NAME AS column_name
// 			FROM INFORMATION_SCHEMA.KEY_COLUMN_USAGE
// 			WHERE TABLE_SCHEMA = DATABASE()
// 			  AND REFERENCED_TABLE_NAME = 'accounts'
// 			  AND REFERENCED_COLUMN_NAME = 'code'
// 		`).Scan(&fkRefs).Error

// 		for _, ref := range fkRefs {
// 			cols := targets[ref.TableName]
// 			exists := false
// 			for _, col := range cols {
// 				if col == ref.ColumnName {
// 					exists = true
// 					break
// 				}
// 			}
// 			if !exists {
// 				targets[ref.TableName] = append(cols, ref.ColumnName)
// 			}
// 		}
// 	}

// 	migrator := tx.Migrator()
// 	for table, columns := range targets {
// 		if !migrator.HasTable(table) {
// 			continue
// 		}
// 		for _, column := range columns {
// 			if !migrator.HasColumn(table, column) {
// 				continue
// 			}
// 			if err := tx.Table(table).
// 				Where(fmt.Sprintf("`%s` = ?", column), oldCode).
// 				Update(column, newCode).Error; err != nil {
// 				return err
// 			}
// 		}
// 	}
// 	return nil
// }

// // PUT /api/accounts/:code
// func (ac *AccountController) UpdateAccount(c *gin.Context) {
// 	if !ac.canAction(c, "U") {
// 		c.JSON(http.StatusForbidden, gin.H{
// 			"status":  "error",
// 			"message": "Akses ditolak: Anda tidak memiliki izin mengubah akun CoA.",
// 		})
// 		return
// 	}

// 	oldCode := strings.TrimSpace(c.Param("code"))
// 	var account models.Account
// 	if err := ac.DB.Where("code = ?", oldCode).First(&account).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{
// 			"status":  "error",
// 			"message": "Akun tidak ditemukan.",
// 		})
// 		return
// 	}

// 	var input AccountPayload
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{
// 			"status":  "error",
// 			"message": "Format data tidak valid: " + err.Error(),
// 		})
// 		return
// 	}

// 	newCode := strings.TrimSpace(input.Code)
// 	if newCode == "" {
// 		newCode = oldCode
// 	}
// 	name := strings.TrimSpace(input.Name)
// 	nb := input.resolvedNormalBalance()
// 	level := account.Level
// 	if input.Level != nil {
// 		level = *input.Level
// 	}

// 	if name == "" || (nb != "D" && nb != "K" && nb != "-") || level < 0 || level > 10 || len(newCode) > 50 {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{
// 			"status":  "error",
// 			"message": "Pastikan code, name, normal_balance (D/K/-), dan level (0-10) valid.",
// 		})
// 		return
// 	}

// 	codeChanged := newCode != oldCode
// 	if codeChanged {
// 		var conflict int64
// 		ac.DB.Table("accounts").Where("code = ?", newCode).Count(&conflict)
// 		if conflict > 0 {
// 			c.JSON(http.StatusUnprocessableEntity, gin.H{
// 				"status":  "error",
// 				"message": fmt.Sprintf("Kode akun %s sudah digunakan!", newCode),
// 			})
// 			return
// 		}
// 	}

// 	isMySQL := ac.DB.Dialector.Name() == "mysql"
// 	err := ac.DB.Transaction(func(tx *gorm.DB) error {
// 		if codeChanged && isMySQL {
// 			if err := tx.Exec("SET FOREIGN_KEY_CHECKS=0").Error; err != nil {
// 				return err
// 			}
// 			defer tx.Exec("SET FOREIGN_KEY_CHECKS=1")
// 		}

// 		updateFields := map[string]interface{}{
// 			"code":           newCode,
// 			"name":           name,
// 			"is_header":      input.resolvedIsHeader(),
// 			"normal_balance": nb,
// 			"level":          level,
// 		}
// 		if ac.supportsExcludeReportColumn() && input.ExcludeFromReport != nil {
// 			updateFields["exclude_from_report"] = *input.ExcludeFromReport
// 		}

// 		if err := tx.Table("accounts").Where("code = ?", oldCode).Updates(updateFields).Error; err != nil {
// 			return err
// 		}
// 		if codeChanged {
// 			return ac.cascadeAccountCodeUpdate(tx, oldCode, newCode)
// 		}
// 		return nil
// 	})

// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{
// 			"status":  "error",
// 			"message": "Gagal memperbarui akun: " + err.Error(),
// 		})
// 		return
// 	}

// 	ac.clearRelatedCaches()

// 	var updatedAccount models.Account
// 	ac.DB.Where("code = ?", newCode).First(&updatedAccount)

// 	msg := "Akun berhasil diperbarui."
// 	if codeChanged {
// 		msg = fmt.Sprintf("Kode akun berhasil diubah dari %s menjadi %s beserta seluruh data terkaitnya.", oldCode, newCode)
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": msg,
// 		"data":    updatedAccount,
// 		"account": updatedAccount,
// 	})
// }

// // DELETE /api/accounts/:code
// func (ac *AccountController) DeleteAccount(c *gin.Context) {
// 	if !ac.canAction(c, "D") {
// 		c.JSON(http.StatusForbidden, gin.H{
// 			"status":  "error",
// 			"message": "Akses ditolak: Anda tidak memiliki izin menghapus akun CoA.",
// 		})
// 		return
// 	}

// 	code := strings.TrimSpace(c.Param("code"))

// 	var existingEntry models.JournalEntry
// 	if err := ac.DB.Select("id").Where("account_code = ?", code).Limit(1).First(&existingEntry).Error; err == nil {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{
// 			"status":  "error",
// 			"message": "Akun tidak bisa dihapus karena memiliki riwayat jurnal!",
// 		})
// 		return
// 	}

// 	var account models.Account
// 	if err := ac.DB.Where("code = ?", code).First(&account).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{
// 			"status":  "error",
// 			"message": "Akun tidak ditemukan.",
// 		})
// 		return
// 	}

// 	if err := ac.DB.Where("code = ?", code).Delete(&models.Account{}).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{
// 			"status":  "error",
// 			"message": "Gagal menghapus akun: " + err.Error(),
// 		})
// 		return
// 	}

// 	ac.clearRelatedCaches()

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "Akun berhasil dihapus.",
// 	})
// }

// // =========================================================================
// // TOGGLE ABAIKAN DI LAPORAN (POST /api/accounts/:code/toggle-report-exclude)
// // =========================================================================
// func (ac *AccountController) resolveSubtreeAccountCodes(account models.Account, detailOnly bool) []string {
// 	if !account.IsHeader {
// 		return []string{account.Code}
// 	}

// 	var allAccounts []struct {
// 		Code     string
// 		IsHeader bool
// 		Level    int
// 	}
// 	ac.DB.Table("accounts").Select("code, is_header, level").Order("code ASC").Scan(&allAccounts)

// 	codes := []string{account.Code}
// 	collecting := false
// 	for _, row := range allAccounts {
// 		if row.Code == account.Code {
// 			collecting = true
// 			continue
// 		}
// 		if !collecting {
// 			continue
// 		}
// 		if row.Level <= account.Level {
// 			break
// 		}
// 		if !detailOnly || !row.IsHeader {
// 			codes = append(codes, row.Code)
// 		}
// 	}
// 	return codes
// }

// func (ac *AccountController) ToggleReportExclude(c *gin.Context) {
// 	if !ac.canAction(c, "U") {
// 		c.JSON(http.StatusForbidden, gin.H{
// 			"status":  "error",
// 			"message": "Akses ditolak: Anda tidak memiliki izin mengubah pengaturan laporan akun CoA.",
// 		})
// 		return
// 	}

// 	if !ac.supportsExcludeReportColumn() {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{
// 			"status":  "error",
// 			"message": "Kolom exclude_from_report belum tersedia di tabel accounts. Jalankan SQL migrasi terlebih dahulu.",
// 		})
// 		return
// 	}

// 	code := strings.TrimSpace(c.Param("code"))
// 	var accRow struct {
// 		Code              string
// 		Name              string
// 		IsHeader          bool
// 		Level             int
// 		ExcludeFromReport bool
// 	}
// 	if err := ac.DB.Table("accounts").
// 		Select("code, name, is_header, level, COALESCE(exclude_from_report, 0) AS exclude_from_report").
// 		Where("code = ?", code).First(&accRow).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Akun tidak ditemukan."})
// 		return
// 	}

// 	var body struct {
// 		ExcludeFromReport *bool `json:"exclude_from_report"`
// 	}
// 	_ = c.ShouldBindJSON(&body)

// 	nextState := !accRow.ExcludeFromReport
// 	if body.ExcludeFromReport != nil {
// 		nextState = *body.ExcludeFromReport
// 	}

// 	affectedCodes := ac.resolveSubtreeAccountCodes(models.Account{
// 		Code: accRow.Code, IsHeader: accRow.IsHeader, Level: accRow.Level,
// 	}, false)

// 	err := ac.DB.Transaction(func(tx *gorm.DB) error {
// 		val := 0
// 		if nextState {
// 			val = 1
// 		}
// 		return tx.Table("accounts").Where("code IN ?", affectedCodes).Update("exclude_from_report", val).Error
// 	})
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{
// 			"status":  "error",
// 			"message": "Gagal memperbarui status pengabaian akun: " + err.Error(),
// 		})
// 		return
// 	}

// 	ac.clearRelatedCaches()

// 	extraInfo := ""
// 	if len(affectedCodes) > 1 {
// 		extraInfo = fmt.Sprintf(" (beserta %d sub-akun)", len(affectedCodes)-1)
// 	}
// 	msg := fmt.Sprintf("Akun [%s] %s%s kini diikutsertakan kembali di Laporan Keuangan.", accRow.Code, accRow.Name, extraInfo)
// 	if nextState {
// 		msg = fmt.Sprintf("Akun [%s] %s%s kini diabaikan dari perhitungan Laporan Keuangan (tetap aktif di Jurnal & modul lainnya).", accRow.Code, accRow.Name, extraInfo)
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": msg,
// 		"data": gin.H{
// 			"code":                accRow.Code,
// 			"exclude_from_report": nextState,
// 			"affected_codes":      affectedCodes,
// 		},
// 	})
// }

// // =========================================================================
// // DETAIL AKTIVITAS AKUN (GET /api/accounts/:code/activities)
// // =========================================================================
// func resolveEffectiveNormalBalance(code, pos string) string {
// 	if pos == "D" || pos == "K" {
// 		return pos
// 	}
// 	if strings.HasPrefix(code, "2") ||
// 		strings.HasPrefix(code, "3") ||
// 		(strings.HasPrefix(code, "4") && !strings.HasPrefix(code, "412")) ||
// 		strings.HasPrefix(code, "121.2") {
// 		return "K"
// 	}
// 	return "D"
// }

// func detectActivitySource(refNo, description string) string {
// 	ref := strings.ToUpper(strings.TrimSpace(refNo))
// 	desc := strings.ToLower(strings.TrimSpace(description))

// 	switch {
// 	case strings.HasPrefix(ref, "PAY-EXP-") || strings.HasPrefix(ref, "EXP-") || strings.Contains(ref, "KBD"):
// 		return "Biaya / KBD"
// 	case strings.Contains(ref, "/GKP/"):
// 		return "Pembayaran Penjualan"
// 	case strings.Contains(ref, "/SJ/"):
// 		return "Pengiriman Penjualan"
// 	case strings.Contains(ref, "/SO/"):
// 		return "Penjualan"
// 	case strings.Contains(ref, "/PI/"):
// 		return "Pembayaran Pembelian"
// 	case strings.HasPrefix(ref, "RCV-P-"):
// 		return "Penerimaan Pembelian"
// 	case strings.Contains(ref, "/PO/"):
// 		return "Pembelian"
// 	case strings.Contains(ref, "/RET/"):
// 		return "Retur"
// 	case strings.HasPrefix(ref, "MEM-") || strings.HasPrefix(ref, "JU-") || strings.HasPrefix(ref, "OB-"):
// 		return "Jurnal Memorial"
// 	case strings.HasPrefix(ref, "ADJ-BNK-"):
// 		return "Rekonsiliasi Bank"
// 	case strings.HasPrefix(ref, "IN-") || strings.HasPrefix(ref, "ADJ-"):
// 		return "Inventori / Stok"
// 	case strings.HasPrefix(ref, "PAYROLL-") || strings.HasPrefix(ref, "GAJI-"):
// 		return "Penggajian"
// 	case strings.HasPrefix(ref, "DEPR-") || strings.HasPrefix(ref, "DPR-") || strings.HasPrefix(ref, "FA-") || strings.HasPrefix(ref, "AST-"):
// 		return "Aset Tetap"
// 	case strings.Contains(desc, "saldo awal"):
// 		return "Saldo Awal"
// 	default:
// 		return "Jurnal Umum / Mutasi"
// 	}
// }

// func (ac *AccountController) GetAccountActivities(c *gin.Context) {
// 	if !ac.canAction(c, "R") {
// 		c.JSON(http.StatusForbidden, gin.H{
// 			"status":  "error",
// 			"message": "Akses ditolak: Anda tidak memiliki izin melihat detail aktivitas akun CoA.",
// 		})
// 		return
// 	}

// 	code := strings.TrimSpace(c.Param("code"))
// 	var account models.Account
// 	if err := ac.DB.Where("code = ?", code).First(&account).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Akun tidak ditemukan."})
// 		return
// 	}

// 	startDate := strings.TrimSpace(c.Query("start_date"))
// 	endDate := strings.TrimSpace(c.Query("end_date"))
// 	targetCodes := ac.resolveSubtreeAccountCodes(account, true)
// 	effectiveNormal := resolveEffectiveNormalBalance(account.Code, account.NormalBalance)

// 	// 1. Saldo Awal
// 	openingBalance := 0.0
// 	if startDate != "" {
// 		var op struct {
// 			TotalDebit  float64 `gorm:"column:total_debit"`
// 			TotalCredit float64 `gorm:"column:total_credit"`
// 		}
// 		ac.DB.Table("journal_entries je").
// 			Select("COALESCE(SUM(je.debit), 0) AS total_debit, COALESCE(SUM(je.credit), 0) AS total_credit").
// 			Joins("JOIN journals j ON je.journal_id = j.id").
// 			Where("je.account_code IN ? AND j.date < ?", targetCodes, startDate).
// 			Scan(&op)

// 		if effectiveNormal == "K" {
// 			openingBalance = op.TotalCredit - op.TotalDebit
// 		} else {
// 			openingBalance = op.TotalDebit - op.TotalCredit
// 		}
// 	}

// 	// 2. Aktivitas jurnal kronologis
// 	type rawActRow struct {
// 		EntryID      uint    `gorm:"column:entry_id"`
// 		JournalID    uint    `gorm:"column:journal_id"`
// 		AccountCode  string  `gorm:"column:account_code"`
// 		AccountName  string  `gorm:"column:account_name"`
// 		Debit        float64 `gorm:"column:debit"`
// 		Credit       float64 `gorm:"column:credit"`
// 		IsReconciled bool    `gorm:"column:is_reconciled"`
// 		Date         string  `gorm:"column:date"`
// 		ReferenceNo  string  `gorm:"column:reference_no"`
// 		Description  string  `gorm:"column:description"`
// 	}
// 	eq := ac.DB.Table("journal_entries je").
// 		Select(`
// 			je.id AS entry_id,
// 			je.journal_id,
// 			je.account_code,
// 			COALESCE(a.name, '-') AS account_name,
// 			je.debit,
// 			je.credit,
// 			COALESCE(je.is_reconciled, 0) AS is_reconciled,
// 			COALESCE(DATE_FORMAT(j.date, '%Y-%m-%d'), '') AS date,
// 			COALESCE(j.reference_no, '') AS reference_no,
// 			COALESCE(j.description, '-') AS description
// 		`).
// 		Joins("JOIN journals j ON je.journal_id = j.id").
// 		Joins("LEFT JOIN accounts a ON je.account_code = a.code").
// 		Where("je.account_code IN ?", targetCodes)

// 	if startDate != "" {
// 		eq = eq.Where("j.date >= ?", startDate)
// 	}
// 	if endDate != "" {
// 		eq = eq.Where("j.date <= ?", endDate)
// 	}

// 	var rawEntries []rawActRow
// 	eq.Order("j.date ASC, j.id ASC, je.id ASC").Scan(&rawEntries)

// 	// 3. Batch-load contra accounts (tanpa N+1)
// 	jIDSet := map[uint]bool{}
// 	journalIDs := make([]uint, 0, len(rawEntries))
// 	for _, r := range rawEntries {
// 		if !jIDSet[r.JournalID] {
// 			jIDSet[r.JournalID] = true
// 			journalIDs = append(journalIDs, r.JournalID)
// 		}
// 	}

// 	type sibRow struct {
// 		ID          uint    `gorm:"column:id"`
// 		JournalID   uint    `gorm:"column:journal_id"`
// 		AccountCode string  `gorm:"column:account_code"`
// 		AccountName string  `gorm:"column:account_name"`
// 		Debit       float64 `gorm:"column:debit"`
// 		Credit      float64 `gorm:"column:credit"`
// 	}
// 	entriesByJournal := map[uint][]gin.H{}
// 	if len(journalIDs) > 0 {
// 		var sibs []sibRow
// 		ac.DB.Table("journal_entries je").
// 			Select("je.id, je.journal_id, je.account_code, COALESCE(a.name, '-') AS account_name, je.debit, je.credit").
// 			Joins("LEFT JOIN accounts a ON je.account_code = a.code").
// 			Where("je.journal_id IN ?", journalIDs).
// 			Order("je.id ASC").Scan(&sibs)

// 		for _, s := range sibs {
// 			entriesByJournal[s.JournalID] = append(entriesByJournal[s.JournalID], gin.H{
// 				"id":           s.ID,
// 				"account_code": s.AccountCode,
// 				"account_name": s.AccountName,
// 				"debit":        s.Debit,
// 				"credit":       s.Credit,
// 			})
// 		}
// 	}

// 	// 4. Hitung running balance
// 	runningBalance := openingBalance
// 	totalDebit, totalCredit := 0.0, 0.0
// 	activities := make([]gin.H, 0, len(rawEntries))

// 	for _, r := range rawEntries {
// 		totalDebit += r.Debit
// 		totalCredit += r.Credit
// 		if effectiveNormal == "K" {
// 			runningBalance += r.Credit - r.Debit
// 		} else {
// 			runningBalance += r.Debit - r.Credit
// 		}

// 		contras := []gin.H{}
// 		for _, s := range entriesByJournal[r.JournalID] {
// 			if s["id"].(uint) != r.EntryID {
// 				contras = append(contras, s)
// 			}
// 		}

// 		ref := r.ReferenceNo
// 		if ref == "" {
// 			ref = fmt.Sprintf("JRN-%d", r.JournalID)
// 		}

// 		activities = append(activities, gin.H{
// 			"entry_id":        r.EntryID,
// 			"journal_id":      r.JournalID,
// 			"date":            r.Date,
// 			"reference_no":    ref,
// 			"description":     r.Description,
// 			"source":          detectActivitySource(r.ReferenceNo, r.Description),
// 			"account_code":    r.AccountCode,
// 			"account_name":    r.AccountName,
// 			"debit":           r.Debit,
// 			"credit":          r.Credit,
// 			"running_balance": runningBalance,
// 			"is_reconciled":   r.IsReconciled,
// 			"contra_accounts": contras,
// 		})
// 	}

// 	// 5. Deteksi biaya Belum Dibayar (pendingExpenses)
// 	pendingExpenses := []gin.H{}
// 	migrator := ac.DB.Migrator()
// 	if migrator.HasTable("expenses") {
// 		hasTaxCols := migrator.HasColumn("expenses", "ppn_account_code") && migrator.HasColumn("expenses", "pph_account_code")
// 		hasReimbCol := migrator.HasColumn("expenses", "reimbursement_title")

// 		reimbSelect := "NULL AS reimbursement_title"
// 		if hasReimbCol {
// 			reimbSelect = "reimbursement_title"
// 		}

// 		expQ := ac.DB.Table("expenses").
// 			Select(fmt.Sprintf(`
// 				id,
// 				COALESCE(DATE_FORMAT(date, '%%Y-%%m-%%d'), '') AS date,
// 				kbd_no,
// 				COALESCE(reference_no, '') AS reference_no,
// 				account_code,
// 				COALESCE(NULLIF(status, ''), 'Belum Dibayar') AS status,
// 				COALESCE(amount, 0) AS amount,
// 				COALESCE(ppn_amount, 0) AS ppn_amount,
// 				COALESCE(pph_amount, 0) AS pph_amount,
// 				COALESCE(description, '') AS description,
// 				%s
// 			`, reimbSelect)).
// 			Where("(status IS NULL OR status != 'Lunas')")

// 		if hasTaxCols {
// 			expQ = expQ.Where("(account_code IN ? OR payment_code IN ? OR ppn_account_code IN ? OR pph_account_code IN ?)", targetCodes, targetCodes, targetCodes, targetCodes)
// 		} else {
// 			expQ = expQ.Where("(account_code IN ? OR payment_code IN ?)", targetCodes, targetCodes)
// 		}
// 		if startDate != "" {
// 			expQ = expQ.Where("date >= ?", startDate)
// 		}
// 		if endDate != "" {
// 			expQ = expQ.Where("date <= ?", endDate)
// 		}

// 		type pendExpRow struct {
// 			ID                 uint    `gorm:"column:id"`
// 			Date               string  `gorm:"column:date"`
// 			KbdNo              *string `gorm:"column:kbd_no"`
// 			ReferenceNo        string  `gorm:"column:reference_no"`
// 			AccountCode        string  `gorm:"column:account_code"`
// 			Status             string  `gorm:"column:status"`
// 			Amount             float64 `gorm:"column:amount"`
// 			PpnAmount          float64 `gorm:"column:ppn_amount"`
// 			PphAmount          float64 `gorm:"column:pph_amount"`
// 			Description        string  `gorm:"column:description"`
// 			ReimbursementTitle *string `gorm:"column:reimbursement_title"`
// 		}
// 		var pRows []pendExpRow
// 		expQ.Order("date DESC, id DESC").Scan(&pRows)

// 		for _, e := range pRows {
// 			pendingExpenses = append(pendingExpenses, gin.H{
// 				"id":                  e.ID,
// 				"date":                e.Date,
// 				"kbd_no":              e.KbdNo,
// 				"reference_no":        e.ReferenceNo,
// 				"account_code":        e.AccountCode,
// 				"status":              e.Status,
// 				"amount":              e.Amount,
// 				"ppn_amount":          e.PpnAmount,
// 				"pph_amount":          e.PphAmount,
// 				"net_amount":          math.Max(0, e.Amount+e.PpnAmount-e.PphAmount),
// 				"description":         e.Description,
// 				"reimbursement_title": e.ReimbursementTitle,
// 			})
// 		}
// 	}

// 	childCount := 0
// 	if account.IsHeader && len(targetCodes) > 1 {
// 		childCount = len(targetCodes) - 1
// 	}

// 	var sdOut, edOut interface{}
// 	if startDate != "" {
// 		sdOut = startDate
// 	}
// 	if endDate != "" {
// 		edOut = endDate
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data": gin.H{
// 			"account": gin.H{
// 				"code":           account.Code,
// 				"name":           account.Name,
// 				"isHeader":       account.IsHeader,
// 				"pos":            account.NormalBalance,
// 				"effectivePos":   effectiveNormal,
// 				"level":          account.Level,
// 				"childCodeCount": childCount,
// 			},
// 			"filter": gin.H{
// 				"start_date": sdOut,
// 				"end_date":   edOut,
// 			},
// 			"summary": gin.H{
// 				"opening_balance": openingBalance,
// 				"total_debit":     totalDebit,
// 				"total_credit":    totalCredit,
// 				"ending_balance":  runningBalance,
// 				"activity_count":  len(activities),
// 			},
// 			"activities":      activities,
// 			"pendingExpenses": pendingExpenses,
// 		},
// 	})
// }

// // =========================================================================
// // EXPORT COA (GET /api/accounts/export?type=internal|pajak&format=csv|json)
// // =========================================================================
// func (ac *AccountController) ExportAccounts(c *gin.Context) {
// 	reportType := c.DefaultQuery("type", "internal")
// 	format := c.DefaultQuery("format", "json")

// 	data, err := ac.getCachedCoaData(parseBoolQuery(c.Query("refresh")))
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal mengekspor data CoA."})
// 		return
// 	}

// 	reportName := "CHART OF ACCOUNTS (INTERNAL)"
// 	if reportType == "pajak" {
// 		reportName = "CHART OF ACCOUNTS (PAJAK)"
// 	}

// 	if format == "csv" {
// 		var sb strings.Builder
// 		sb.WriteString(`<html xmlns:x="urn:schemas-microsoft-com:office:excel"><head><meta http-equiv="Content-Type" content="text/html; charset=utf-8"></head><body>`)
// 		sb.WriteString(`<table border="0"><tr><th colspan="6" style="font-size:16px; font-weight:bold; text-align:center;">PT. MEKATATA PERKASA MAKMUR</th></tr>`)
// 		sb.WriteString(`<tr><th colspan="6" style="font-size:14px; font-weight:bold; text-align:center;">` + html.EscapeString(reportName) + `</th></tr>`)
// 		sb.WriteString(`<tr><td colspan="6"></td></tr></table>`)

// 		sb.WriteString(`<table border="1" style="font-family: Arial, sans-serif; font-size: 12px; border-collapse: collapse;">`)
// 		sb.WriteString(`<thead style="background-color: #e2e8f0;">`)
// 		sb.WriteString(`<tr><th rowspan="2" style="padding:8px; text-align:center;">CoA</th><th rowspan="2" style="padding:8px; text-align:center;">Nama Account</th><th rowspan="2" style="padding:8px; text-align:center;">Pos</th><th colspan="2" style="padding:8px; text-align:center;">Saldo</th><th rowspan="2" style="padding:8px; text-align:center;">SISA SALDO</th></tr>`)
// 		sb.WriteString(`<tr><th style="padding:8px; text-align:center; background-color: #f1f5f9;">D</th><th style="padding:8px; text-align:center; background-color: #f1f5f9;">K</th></tr></thead><tbody>`)

// 		for _, acc := range data.Response {
// 			fontWeight := "font-weight:normal;"
// 			if isH, ok := acc["isHeader"].(bool); ok && isH {
// 				fontWeight = "font-weight:bold;"
// 			}
// 			lvl, _ := acc["level"].(int)
// 			indent := fmt.Sprintf("%dpx", lvl*15)

// 			debitStr := ""
// 			if d, ok := acc["debit"].(float64); ok && d > 0 {
// 				debitStr = "Rp " + formatRupiahID(d)
// 			}
// 			kreditStr := ""
// 			if k, ok := acc["kredit"].(float64); ok && k > 0 {
// 				kreditStr = "Rp " + formatRupiahID(k)
// 			}

// 			sisa, _ := acc["sisa"].(float64)
// 			balColor := "#1d4ed8"
// 			balStr := ""
// 			if sisa > 0 {
// 				balStr = "Rp " + formatRupiahID(sisa)
// 			} else if sisa < 0 {
// 				balColor = "#dc2626"
// 				balStr = "(Rp " + formatRupiahID(math.Abs(sisa)) + ")"
// 			}

// 			sb.WriteString(`<tr><td style="padding:8px; ` + fontWeight + `">` + html.EscapeString(fmt.Sprint(acc["code"])) + `</td>`)
// 			sb.WriteString(`<td style="padding:8px; padding-left:` + indent + `; ` + fontWeight + `">` + html.EscapeString(fmt.Sprint(acc["name"])) + `</td>`)
// 			sb.WriteString(`<td style="padding:8px; text-align:center;">` + html.EscapeString(fmt.Sprint(acc["pos"])) + `</td>`)
// 			sb.WriteString(`<td style="padding:8px; text-align:right;">` + debitStr + `</td>`)
// 			sb.WriteString(`<td style="padding:8px; text-align:right;">` + kreditStr + `</td>`)
// 			sb.WriteString(`<td style="padding:8px; text-align:right; font-weight:bold; color:` + balColor + `;">` + balStr + `</td></tr>`)
// 		}

// 		isBalanced := math.Abs(data.GrandTotalDebit-data.GrandTotalKredit) < 0.01
// 		statusText, statusColor := "TIDAK SEIMBANG", "#ef4444"
// 		if isBalanced {
// 			statusText, statusColor = "SEIMBANG (BALANCE)", "#10b981"
// 		}

// 		sb.WriteString(`<tr style="background-color: #1e293b; color: white; font-weight: bold;">`)
// 		sb.WriteString(`<td colspan="3" style="padding:8px; text-align:right;">TOTAL NERACA SALDO (MUTASI DETAIL)</td>`)
// 		sb.WriteString(`<td style="padding:8px; text-align:right;">Rp ` + formatRupiahID(data.GrandTotalDebit) + `</td>`)
// 		sb.WriteString(`<td style="padding:8px; text-align:right;">Rp ` + formatRupiahID(data.GrandTotalKredit) + `</td>`)
// 		sb.WriteString(`<td style="padding:8px; text-align:center; color: ` + statusColor + `;">` + statusText + `</td>`)
// 		sb.WriteString(`</tr></tbody></table></body></html>`)

// 		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=CoA_%s.xls", reportType))
// 		c.Header("Pragma", "no-cache")
// 		c.Header("Cache-Control", "must-revalidate, post-check=0, pre-check=0")
// 		c.Header("Expires", "0")
// 		c.Data(http.StatusOK, "application/vnd.ms-excel; charset=utf-8", []byte(sb.String()))
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data": gin.H{
// 			"reportName":       reportName,
// 			"accounts":         data.Response,
// 			"grandTotalDebit":  data.GrandTotalDebit,
// 			"grandTotalKredit": data.GrandTotalKredit,
// 		},
// 	})
// }

// // controllers/account_controller.go
// package controllers

// import (
// 	"fmt"
// 	"html"
// 	"math"
// 	"net/http"
// 	"strings"
// 	"sync"
// 	"time"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"

// 	"accounting-be/models"
// )

// type AccountController struct {
// 	DB *gorm.DB

// 	schemaOnce    sync.Once
// 	hasExcludeCol bool

// 	cacheMu     sync.RWMutex
// 	coaCache    *coaCacheData
// 	coaCacheExp time.Time
// }

// const accountModuleName = "Akun CoA"

// type coaCacheData struct {
// 	Response         []map[string]interface{}
// 	GrandTotalDebit  float64
// 	GrandTotalKredit float64
// }

// type coaQueryRow struct {
// 	Code              string  `gorm:"column:code"`
// 	Name              string  `gorm:"column:name"`
// 	IsHeader          bool    `gorm:"column:is_header"`
// 	NormalBalance     string  `gorm:"column:normal_balance"`
// 	Level             int     `gorm:"column:level"`
// 	TotalDebit        float64 `gorm:"column:total_debit"`
// 	TotalCredit       float64 `gorm:"column:total_credit"`
// 	ExcludeFromReport bool    `gorm:"column:exclude_from_report"`
// }

// type coaRawRow struct {
// 	Code              string
// 	Name              string
// 	IsHeader          bool
// 	Pos               string
// 	Level             int
// 	Debit             float64
// 	Kredit            float64
// 	ExcludeFromReport bool
// }

// func (ac *AccountController) supportsExcludeReportColumn() bool {
// 	ac.schemaOnce.Do(func() {
// 		ac.hasExcludeCol = ac.DB.Migrator().HasColumn("accounts", "exclude_from_report")
// 	})
// 	return ac.hasExcludeCol
// }

// func (ac *AccountController) clearRelatedCaches() {
// 	ac.cacheMu.Lock()
// 	ac.coaCache = nil
// 	ac.coaCacheExp = time.Time{}
// 	ac.cacheMu.Unlock()
// }

// func (ac *AccountController) canAction(c *gin.Context, action string) bool {
// 	role := ""
// 	if r, exists := c.Get("role"); exists {
// 		role = fmt.Sprint(r)
// 	}
// 	if role == "" {
// 		return true
// 	}
// 	rolePerms := getCachedRolePermissions(ac.DB, false)
// 	if len(rolePerms) == 0 {
// 		return true
// 	}
// 	modPerms, ok := rolePerms[role]
// 	if !ok {
// 		return false
// 	}
// 	actions, ok := modPerms[accountModuleName]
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

// // 1 Query SQL (LEFT JOIN agregasi jurnal) + single-pass stack O(N) untuk roll-up saldo header
// func (ac *AccountController) buildCoaData() (*coaCacheData, error) {
// 	excludeSelect := "0 AS exclude_from_report"
// 	if ac.supportsExcludeReportColumn() {
// 		excludeSelect = "COALESCE(a.exclude_from_report, 0) AS exclude_from_report"
// 	}

// 	query := fmt.Sprintf(`
// 		SELECT
// 			a.code,
// 			a.name,
// 			a.is_header,
// 			a.normal_balance,
// 			a.level,
// 			COALESCE(je.total_debit, 0) AS total_debit,
// 			COALESCE(je.total_credit, 0) AS total_credit,
// 			%s
// 		FROM accounts a
// 		LEFT JOIN (
// 			SELECT
// 				account_code,
// 				COALESCE(SUM(debit), 0) AS total_debit,
// 				COALESCE(SUM(credit), 0) AS total_credit
// 			FROM journal_entries
// 			GROUP BY account_code
// 		) je ON a.code = je.account_code
// 		ORDER BY a.code ASC
// 	`, excludeSelect)

// 	var rows []coaQueryRow
// 	if err := ac.DB.Raw(query).Scan(&rows).Error; err != nil {
// 		return nil, err
// 	}

// 	rawRows := make([]coaRawRow, len(rows))
// 	headerStack := make([]int, 0)
// 	var grandTotalDebit, grandTotalKredit float64

// 	for idx, acc := range rows {
// 		debit, kredit := 0.0, 0.0
// 		if !acc.IsHeader {
// 			debit = acc.TotalDebit
// 			kredit = acc.TotalCredit
// 		}

// 		// Tutup header yang levelnya >= level baris saat ini
// 		for len(headerStack) > 0 && rawRows[headerStack[len(headerStack)-1]].Level >= acc.Level {
// 			headerStack = headerStack[:len(headerStack)-1]
// 		}

// 		rawRows[idx] = coaRawRow{
// 			Code:              acc.Code,
// 			Name:              acc.Name,
// 			IsHeader:          acc.IsHeader,
// 			Pos:               acc.NormalBalance,
// 			Level:             acc.Level,
// 			Debit:             debit,
// 			Kredit:            kredit,
// 			ExcludeFromReport: acc.ExcludeFromReport,
// 		}

// 		if acc.IsHeader {
// 			headerStack = append(headerStack, idx)
// 		} else {
// 			for _, headerIdx := range headerStack {
// 				rawRows[headerIdx].Debit += debit
// 				rawRows[headerIdx].Kredit += kredit
// 			}
// 			grandTotalDebit += debit
// 			grandTotalKredit += kredit
// 		}
// 	}

// 	response := make([]map[string]interface{}, 0, len(rawRows))
// 	for _, row := range rawRows {
// 		var sisa float64
// 		if resolveEffectiveNormalBalance(row.Code, row.Pos) == "K" {
// 			sisa = row.Kredit - row.Debit
// 		} else {
// 			sisa = row.Debit - row.Kredit
// 		}

// 		item := map[string]interface{}{
// 			"code":              row.Code,
// 			"name":              row.Name,
// 			"isHeader":          row.IsHeader,
// 			"pos":               row.Pos,
// 			"level":             row.Level,
// 			"debit":             nil,
// 			"kredit":            nil,
// 			"sisa":              sisa,
// 			"excludeFromReport": row.ExcludeFromReport,
// 		}
// 		if row.Debit > 0 {
// 			item["debit"] = row.Debit
// 		}
// 		if row.Kredit > 0 {
// 			item["kredit"] = row.Kredit
// 		}
// 		response = append(response, item)
// 	}

// 	return &coaCacheData{
// 		Response:         response,
// 		GrandTotalDebit:  grandTotalDebit,
// 		GrandTotalKredit: grandTotalKredit,
// 	}, nil
// }

// func (ac *AccountController) getCachedCoaData(forceRefresh bool) (*coaCacheData, error) {
// 	now := time.Now()
// 	if !forceRefresh {
// 		ac.cacheMu.RLock()
// 		if ac.coaCache != nil && now.Before(ac.coaCacheExp) {
// 			cached := ac.coaCache
// 			ac.cacheMu.RUnlock()
// 			return cached, nil
// 		}
// 		ac.cacheMu.RUnlock()
// 	}

// 	data, err := ac.buildCoaData()
// 	if err != nil {
// 		return nil, err
// 	}

// 	ac.cacheMu.Lock()
// 	ac.coaCache = data
// 	ac.coaCacheExp = now.Add(60 * time.Second)
// 	ac.cacheMu.Unlock()

// 	return data, nil
// }

// // GET /api/accounts
// func (ac *AccountController) GetChartOfAccounts(c *gin.Context) {
// 	data, err := ac.getCachedCoaData(parseBoolQuery(c.Query("refresh")))
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{
// 			"status":  "error",
// 			"message": "Gagal mengambil data akun.",
// 			"error":   "Gagal mengambil data akun.",
// 		})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data": gin.H{
// 			"accounts":         data.Response,
// 			"grandTotalDebit":  data.GrandTotalDebit,
// 			"grandTotalKredit": data.GrandTotalKredit,
// 			"permissions": gin.H{
// 				"can_create": ac.canAction(c, "C"),
// 				"can_update": ac.canAction(c, "U"),
// 				"can_delete": ac.canAction(c, "D"),
// 			},
// 		},
// 	})
// }

// // GET /api/banks (CoA baru: 111% Kas & 112% Bank)
// func (ac *AccountController) GetBanks(c *gin.Context) {
// 	var banks []models.Account
// 	if err := ac.DB.Where("(code LIKE ? OR code LIKE ?) AND is_header = ?", "111%", "112%", false).
// 		Order("code ASC").
// 		Find(&banks).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "error": "Gagal mengambil data bank"})
// 		return
// 	}

// 	responseData := make([]map[string]interface{}, 0, len(banks))
// 	for _, bank := range banks {
// 		responseData = append(responseData, map[string]interface{}{
// 			"id":   bank.Code,
// 			"code": bank.Code,
// 			"nama": bank.Name,
// 			"name": bank.Name,
// 			"rek":  "",
// 		})
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data":   responseData,
// 	})
// }

// // Mendukung payload gaya Laravel (is_header, normal_balance) maupun Go lama (isHeader, pos)
// type AccountPayload struct {
// 	Code              string `json:"code"`
// 	Name              string `json:"name"`
// 	IsHeader          *bool  `json:"is_header"`
// 	IsHeaderCamel     *bool  `json:"isHeader"`
// 	NormalBalance     string `json:"normal_balance"`
// 	Pos               string `json:"pos"`
// 	Level             *int   `json:"level"`
// 	ExcludeFromReport *bool  `json:"exclude_from_report"`
// }

// func (p *AccountPayload) resolvedIsHeader() bool {
// 	if p.IsHeader != nil {
// 		return *p.IsHeader
// 	}
// 	if p.IsHeaderCamel != nil {
// 		return *p.IsHeaderCamel
// 	}
// 	return false
// }

// func (p *AccountPayload) resolvedNormalBalance() string {
// 	nb := strings.TrimSpace(p.NormalBalance)
// 	if nb == "" {
// 		nb = strings.TrimSpace(p.Pos)
// 	}
// 	return nb
// }

// // POST /api/accounts
// func (ac *AccountController) CreateAccount(c *gin.Context) {
// 	if !ac.canAction(c, "C") {
// 		c.JSON(http.StatusForbidden, gin.H{
// 			"status":  "error",
// 			"success": false,
// 			"message": "Akses ditolak: Anda tidak memiliki izin menambah akun CoA.",
// 		})
// 		return
// 	}

// 	var input AccountPayload
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{
// 			"status":  "error",
// 			"success": false,
// 			"message": "Format data tidak valid: " + err.Error(),
// 		})
// 		return
// 	}

// 	code := strings.TrimSpace(input.Code)
// 	name := strings.TrimSpace(input.Name)
// 	nb := input.resolvedNormalBalance()
// 	level := 0
// 	if input.Level != nil {
// 		level = *input.Level
// 	}

// 	if code == "" || name == "" || (nb != "D" && nb != "K" && nb != "-") || level < 0 || level > 10 {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{
// 			"status":  "error",
// 			"success": false,
// 			"message": "Pastikan code, name, normal_balance (D/K/-), dan level (0-10) valid.",
// 		})
// 		return
// 	}

// 	var existingCount int64
// 	ac.DB.Table("accounts").Where("code = ?", code).Count(&existingCount)
// 	if existingCount > 0 {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{
// 			"status":  "error",
// 			"success": false,
// 			"message": "Kode akun sudah terdaftar!",
// 		})
// 		return
// 	}

// 	record := map[string]interface{}{
// 		"code":           code,
// 		"name":           name,
// 		"is_header":      input.resolvedIsHeader(),
// 		"normal_balance": nb,
// 		"level":          level,
// 	}
// 	if ac.supportsExcludeReportColumn() {
// 		ex := false
// 		if input.ExcludeFromReport != nil {
// 			ex = *input.ExcludeFromReport
// 		}
// 		record["exclude_from_report"] = ex
// 	}

// 	if err := ac.DB.Table("accounts").Create(&record).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{
// 			"status":  "error",
// 			"success": false,
// 			"message": "Gagal menyimpan akun: " + err.Error(),
// 		})
// 		return
// 	}

// 	ac.clearRelatedCaches()

// 	c.JSON(http.StatusCreated, gin.H{
// 		"status":  "success",
// 		"success": true,
// 		"message": "Akun berhasil ditambahkan.",
// 		"data":    record,
// 		"account": record,
// 	})
// }

// func (ac *AccountController) cascadeAccountCodeUpdate(tx *gorm.DB, oldCode, newCode string) error {
// 	targets := map[string][]string{
// 		"journal_entries":   {"account_code"},
// 		"expenses":          {"account_code", "payment_code"},
// 		"sales":             {"payment_account_code"},
// 		"sale_payments":     {"payment_account_code"},
// 		"purchases":         {"payment_account_code"},
// 		"purchase_payments": {"payment_account_code"},
// 		"fixed_assets": {
// 			"asset_account_code",
// 			"depreciation_account_code",
// 			"accumulated_depreciation_account_code",
// 			"payment_account_code",
// 		},
// 		"payrolls": {"payment_account_code", "expense_account_code"},
// 	}

// 	if tx.Dialector.Name() == "mysql" {
// 		type fkRef struct {
// 			TableName  string `gorm:"column:table_name"`
// 			ColumnName string `gorm:"column:column_name"`
// 		}
// 		var fkRefs []fkRef
// 		_ = tx.Raw(`
// 			SELECT TABLE_NAME AS table_name, COLUMN_NAME AS column_name
// 			FROM INFORMATION_SCHEMA.KEY_COLUMN_USAGE
// 			WHERE TABLE_SCHEMA = DATABASE()
// 			  AND REFERENCED_TABLE_NAME = 'accounts'
// 			  AND REFERENCED_COLUMN_NAME = 'code'
// 		`).Scan(&fkRefs).Error

// 		for _, ref := range fkRefs {
// 			cols := targets[ref.TableName]
// 			exists := false
// 			for _, col := range cols {
// 				if col == ref.ColumnName {
// 					exists = true
// 					break
// 				}
// 			}
// 			if !exists {
// 				targets[ref.TableName] = append(cols, ref.ColumnName)
// 			}
// 		}
// 	}

// 	migrator := tx.Migrator()
// 	for table, columns := range targets {
// 		if !migrator.HasTable(table) {
// 			continue
// 		}
// 		for _, column := range columns {
// 			if !migrator.HasColumn(table, column) {
// 				continue
// 			}
// 			if err := tx.Table(table).
// 				Where(fmt.Sprintf("`%s` = ?", column), oldCode).
// 				Update(column, newCode).Error; err != nil {
// 				return err
// 			}
// 		}
// 	}
// 	return nil
// }

// // PUT /api/accounts/:code
// func (ac *AccountController) UpdateAccount(c *gin.Context) {
// 	if !ac.canAction(c, "U") {
// 		c.JSON(http.StatusForbidden, gin.H{
// 			"status":  "error",
// 			"message": "Akses ditolak: Anda tidak memiliki izin mengubah akun CoA.",
// 		})
// 		return
// 	}

// 	oldCode := strings.TrimSpace(c.Param("code"))
// 	var account models.Account
// 	if err := ac.DB.Where("code = ?", oldCode).First(&account).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{
// 			"status":  "error",
// 			"message": "Akun tidak ditemukan.",
// 		})
// 		return
// 	}

// 	var input AccountPayload
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{
// 			"status":  "error",
// 			"message": "Format data tidak valid: " + err.Error(),
// 		})
// 		return
// 	}

// 	newCode := strings.TrimSpace(input.Code)
// 	if newCode == "" {
// 		newCode = oldCode
// 	}
// 	name := strings.TrimSpace(input.Name)
// 	nb := input.resolvedNormalBalance()
// 	level := account.Level
// 	if input.Level != nil {
// 		level = *input.Level
// 	}

// 	if name == "" || (nb != "D" && nb != "K" && nb != "-") || level < 0 || level > 10 || len(newCode) > 50 {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{
// 			"status":  "error",
// 			"message": "Pastikan code, name, normal_balance (D/K/-), dan level (0-10) valid.",
// 		})
// 		return
// 	}

// 	codeChanged := newCode != oldCode
// 	if codeChanged {
// 		var conflict int64
// 		ac.DB.Table("accounts").Where("code = ?", newCode).Count(&conflict)
// 		if conflict > 0 {
// 			c.JSON(http.StatusUnprocessableEntity, gin.H{
// 				"status":  "error",
// 				"message": fmt.Sprintf("Kode akun %s sudah digunakan!", newCode),
// 			})
// 			return
// 		}
// 	}

// 	isMySQL := ac.DB.Dialector.Name() == "mysql"
// 	err := ac.DB.Transaction(func(tx *gorm.DB) error {
// 		if codeChanged && isMySQL {
// 			if err := tx.Exec("SET FOREIGN_KEY_CHECKS=0").Error; err != nil {
// 				return err
// 			}
// 			defer tx.Exec("SET FOREIGN_KEY_CHECKS=1")
// 		}

// 		updateFields := map[string]interface{}{
// 			"code":           newCode,
// 			"name":           name,
// 			"is_header":      input.resolvedIsHeader(),
// 			"normal_balance": nb,
// 			"level":          level,
// 		}
// 		if ac.supportsExcludeReportColumn() && input.ExcludeFromReport != nil {
// 			updateFields["exclude_from_report"] = *input.ExcludeFromReport
// 		}

// 		if err := tx.Table("accounts").Where("code = ?", oldCode).Updates(updateFields).Error; err != nil {
// 			return err
// 		}
// 		if codeChanged {
// 			return ac.cascadeAccountCodeUpdate(tx, oldCode, newCode)
// 		}
// 		return nil
// 	})

// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{
// 			"status":  "error",
// 			"message": "Gagal memperbarui akun: " + err.Error(),
// 		})
// 		return
// 	}

// 	ac.clearRelatedCaches()

// 	var updatedAccount models.Account
// 	ac.DB.Where("code = ?", newCode).First(&updatedAccount)

// 	msg := "Akun berhasil diperbarui."
// 	if codeChanged {
// 		msg = fmt.Sprintf("Kode akun berhasil diubah dari %s menjadi %s beserta seluruh data terkaitnya.", oldCode, newCode)
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": msg,
// 		"data":    updatedAccount,
// 		"account": updatedAccount,
// 	})
// }

// // DELETE /api/accounts/:code
// func (ac *AccountController) DeleteAccount(c *gin.Context) {
// 	if !ac.canAction(c, "D") {
// 		c.JSON(http.StatusForbidden, gin.H{
// 			"status":  "error",
// 			"message": "Akses ditolak: Anda tidak memiliki izin menghapus akun CoA.",
// 		})
// 		return
// 	}

// 	code := strings.TrimSpace(c.Param("code"))

// 	var existingEntry models.JournalEntry
// 	if err := ac.DB.Select("id").Where("account_code = ?", code).Limit(1).First(&existingEntry).Error; err == nil {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{
// 			"status":  "error",
// 			"message": "Akun tidak bisa dihapus karena memiliki riwayat jurnal!",
// 		})
// 		return
// 	}

// 	var account models.Account
// 	if err := ac.DB.Where("code = ?", code).First(&account).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{
// 			"status":  "error",
// 			"message": "Akun tidak ditemukan.",
// 		})
// 		return
// 	}

// 	if err := ac.DB.Where("code = ?", code).Delete(&models.Account{}).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{
// 			"status":  "error",
// 			"message": "Gagal menghapus akun: " + err.Error(),
// 		})
// 		return
// 	}

// 	ac.clearRelatedCaches()

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "Akun berhasil dihapus.",
// 	})
// }

// // =========================================================================
// // TOGGLE ABAIKAN DI LAPORAN (POST /api/accounts/:code/toggle-report-exclude)
// // =========================================================================
// func (ac *AccountController) resolveSubtreeAccountCodes(account models.Account, detailOnly bool) []string {
// 	if !account.IsHeader {
// 		return []string{account.Code}
// 	}

// 	var allAccounts []struct {
// 		Code     string
// 		IsHeader bool
// 		Level    int
// 	}
// 	ac.DB.Table("accounts").Select("code, is_header, level").Order("code ASC").Scan(&allAccounts)

// 	codes := []string{account.Code}
// 	collecting := false
// 	for _, row := range allAccounts {
// 		if row.Code == account.Code {
// 			collecting = true
// 			continue
// 		}
// 		if !collecting {
// 			continue
// 		}
// 		if row.Level <= account.Level {
// 			break
// 		}
// 		if !detailOnly || !row.IsHeader {
// 			codes = append(codes, row.Code)
// 		}
// 	}
// 	return codes
// }

// func (ac *AccountController) ToggleReportExclude(c *gin.Context) {
// 	if !ac.canAction(c, "U") {
// 		c.JSON(http.StatusForbidden, gin.H{
// 			"status":  "error",
// 			"message": "Akses ditolak: Anda tidak memiliki izin mengubah pengaturan laporan akun CoA.",
// 		})
// 		return
// 	}

// 	if !ac.supportsExcludeReportColumn() {
// 		c.JSON(http.StatusUnprocessableEntity, gin.H{
// 			"status":  "error",
// 			"message": "Kolom exclude_from_report belum tersedia di tabel accounts. Jalankan SQL migrasi terlebih dahulu.",
// 		})
// 		return
// 	}

// 	code := strings.TrimSpace(c.Param("code"))
// 	var accRow struct {
// 		Code              string
// 		Name              string
// 		IsHeader          bool
// 		Level             int
// 		ExcludeFromReport bool
// 	}
// 	if err := ac.DB.Table("accounts").
// 		Select("code, name, is_header, level, COALESCE(exclude_from_report, 0) AS exclude_from_report").
// 		Where("code = ?", code).First(&accRow).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Akun tidak ditemukan."})
// 		return
// 	}

// 	var body struct {
// 		ExcludeFromReport *bool `json:"exclude_from_report"`
// 	}
// 	_ = c.ShouldBindJSON(&body)

// 	nextState := !accRow.ExcludeFromReport
// 	if body.ExcludeFromReport != nil {
// 		nextState = *body.ExcludeFromReport
// 	}

// 	affectedCodes := ac.resolveSubtreeAccountCodes(models.Account{
// 		Code: accRow.Code, IsHeader: accRow.IsHeader, Level: accRow.Level,
// 	}, false)

// 	err := ac.DB.Transaction(func(tx *gorm.DB) error {
// 		val := 0
// 		if nextState {
// 			val = 1
// 		}
// 		return tx.Table("accounts").Where("code IN ?", affectedCodes).Update("exclude_from_report", val).Error
// 	})
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{
// 			"status":  "error",
// 			"message": "Gagal memperbarui status pengabaian akun: " + err.Error(),
// 		})
// 		return
// 	}

// 	ac.clearRelatedCaches()

// 	extraInfo := ""
// 	if len(affectedCodes) > 1 {
// 		extraInfo = fmt.Sprintf(" (beserta %d sub-akun)", len(affectedCodes)-1)
// 	}
// 	msg := fmt.Sprintf("Akun [%s] %s%s kini diikutsertakan kembali di Laporan Keuangan.", accRow.Code, accRow.Name, extraInfo)
// 	if nextState {
// 		msg = fmt.Sprintf("Akun [%s] %s%s kini diabaikan dari perhitungan Laporan Keuangan (tetap aktif di Jurnal & modul lainnya).", accRow.Code, accRow.Name, extraInfo)
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": msg,
// 		"data": gin.H{
// 			"code":                accRow.Code,
// 			"exclude_from_report": nextState,
// 			"affected_codes":      affectedCodes,
// 		},
// 	})
// }

// // =========================================================================
// // DETAIL AKTIVITAS AKUN (GET /api/accounts/:code/activities)
// // =========================================================================
// func resolveEffectiveNormalBalance(code, pos string) string {
// 	if pos == "D" || pos == "K" {
// 		return pos
// 	}
// 	// Fallback CoA terbaru:
// 	// Kredit (K): Liabilitas (2), Modal (3), Pendapatan (4 selain Retur 412 & Potongan 413),
// 	// serta kontra aset: Cadangan Piutang (114.2), Akum. Penyusutan (121.2), Akum. Amortisasi (123.2).
// 	if strings.HasPrefix(code, "2") ||
// 		strings.HasPrefix(code, "3") ||
// 		(strings.HasPrefix(code, "4") && !strings.HasPrefix(code, "412") && !strings.HasPrefix(code, "413")) ||
// 		strings.HasPrefix(code, "114.2") ||
// 		strings.HasPrefix(code, "121.2") ||
// 		strings.HasPrefix(code, "123.2") {
// 		return "K"
// 	}
// 	return "D"
// }

// func detectActivitySource(refNo, description string) string {
// 	ref := strings.ToUpper(strings.TrimSpace(refNo))
// 	desc := strings.ToLower(strings.TrimSpace(description))

// 	switch {
// 	case strings.HasPrefix(ref, "PAY-EXP-") || strings.HasPrefix(ref, "EXP-") || strings.Contains(ref, "KBD"):
// 		return "Biaya / KBD"
// 	case strings.Contains(ref, "/GKP/"):
// 		return "Pembayaran Penjualan"
// 	case strings.Contains(ref, "/SJ/"):
// 		return "Pengiriman Penjualan"
// 	case strings.Contains(ref, "/SO/"):
// 		return "Penjualan"
// 	case strings.Contains(ref, "/PI/"):
// 		return "Pembayaran Pembelian"
// 	case strings.HasPrefix(ref, "RCV-P-"):
// 		return "Penerimaan Pembelian"
// 	case strings.Contains(ref, "/PO/"):
// 		return "Pembelian"
// 	case strings.Contains(ref, "/RET/"):
// 		return "Retur"
// 	case strings.HasPrefix(ref, "MEM-") || strings.HasPrefix(ref, "JU-") || strings.HasPrefix(ref, "OB-"):
// 		return "Jurnal Memorial"
// 	case strings.HasPrefix(ref, "ADJ-BNK-"):
// 		return "Rekonsiliasi Bank"
// 	case strings.HasPrefix(ref, "IN-") || strings.HasPrefix(ref, "ADJ-"):
// 		return "Inventori / Stok"
// 	case strings.HasPrefix(ref, "PAYROLL-") || strings.HasPrefix(ref, "GAJI-"):
// 		return "Penggajian"
// 	case strings.HasPrefix(ref, "DEPR-") || strings.HasPrefix(ref, "DPR-") || strings.HasPrefix(ref, "FA-") || strings.HasPrefix(ref, "AST-"):
// 		return "Aset Tetap"
// 	case strings.Contains(desc, "saldo awal"):
// 		return "Saldo Awal"
// 	default:
// 		return "Jurnal Umum / Mutasi"
// 	}
// }

// func (ac *AccountController) GetAccountActivities(c *gin.Context) {
// 	if !ac.canAction(c, "R") {
// 		c.JSON(http.StatusForbidden, gin.H{
// 			"status":  "error",
// 			"message": "Akses ditolak: Anda tidak memiliki izin melihat detail aktivitas akun CoA.",
// 		})
// 		return
// 	}

// 	code := strings.TrimSpace(c.Param("code"))
// 	var account models.Account
// 	if err := ac.DB.Where("code = ?", code).First(&account).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Akun tidak ditemukan."})
// 		return
// 	}

// 	startDate := strings.TrimSpace(c.Query("start_date"))
// 	endDate := strings.TrimSpace(c.Query("end_date"))
// 	targetCodes := ac.resolveSubtreeAccountCodes(account, true)
// 	effectiveNormal := resolveEffectiveNormalBalance(account.Code, account.NormalBalance)

// 	// 1. Saldo Awal
// 	openingBalance := 0.0
// 	if startDate != "" {
// 		var op struct {
// 			TotalDebit  float64 `gorm:"column:total_debit"`
// 			TotalCredit float64 `gorm:"column:total_credit"`
// 		}
// 		ac.DB.Table("journal_entries je").
// 			Select("COALESCE(SUM(je.debit), 0) AS total_debit, COALESCE(SUM(je.credit), 0) AS total_credit").
// 			Joins("JOIN journals j ON je.journal_id = j.id").
// 			Where("je.account_code IN ? AND j.date < ?", targetCodes, startDate).
// 			Scan(&op)

// 		if effectiveNormal == "K" {
// 			openingBalance = op.TotalCredit - op.TotalDebit
// 		} else {
// 			openingBalance = op.TotalDebit - op.TotalCredit
// 		}
// 	}

// 	// 2. Aktivitas jurnal kronologis
// 	type rawActRow struct {
// 		EntryID      uint    `gorm:"column:entry_id"`
// 		JournalID    uint    `gorm:"column:journal_id"`
// 		AccountCode  string  `gorm:"column:account_code"`
// 		AccountName  string  `gorm:"column:account_name"`
// 		Debit        float64 `gorm:"column:debit"`
// 		Credit       float64 `gorm:"column:credit"`
// 		IsReconciled bool    `gorm:"column:is_reconciled"`
// 		Date         string  `gorm:"column:date"`
// 		ReferenceNo  string  `gorm:"column:reference_no"`
// 		Description  string  `gorm:"column:description"`
// 	}
// 	eq := ac.DB.Table("journal_entries je").
// 		Select(`
// 			je.id AS entry_id,
// 			je.journal_id,
// 			je.account_code,
// 			COALESCE(a.name, '-') AS account_name,
// 			je.debit,
// 			je.credit,
// 			COALESCE(je.is_reconciled, 0) AS is_reconciled,
// 			COALESCE(DATE_FORMAT(j.date, '%Y-%m-%d'), '') AS date,
// 			COALESCE(j.reference_no, '') AS reference_no,
// 			COALESCE(j.description, '-') AS description
// 		`).
// 		Joins("JOIN journals j ON je.journal_id = j.id").
// 		Joins("LEFT JOIN accounts a ON je.account_code = a.code").
// 		Where("je.account_code IN ?", targetCodes)

// 	if startDate != "" {
// 		eq = eq.Where("j.date >= ?", startDate)
// 	}
// 	if endDate != "" {
// 		eq = eq.Where("j.date <= ?", endDate)
// 	}

// 	var rawEntries []rawActRow
// 	eq.Order("j.date ASC, j.id ASC, je.id ASC").Scan(&rawEntries)

// 	// 3. Batch-load contra accounts (tanpa N+1)
// 	jIDSet := map[uint]bool{}
// 	journalIDs := make([]uint, 0, len(rawEntries))
// 	for _, r := range rawEntries {
// 		if !jIDSet[r.JournalID] {
// 			jIDSet[r.JournalID] = true
// 			journalIDs = append(journalIDs, r.JournalID)
// 		}
// 	}

// 	type sibRow struct {
// 		ID          uint    `gorm:"column:id"`
// 		JournalID   uint    `gorm:"column:journal_id"`
// 		AccountCode string  `gorm:"column:account_code"`
// 		AccountName string  `gorm:"column:account_name"`
// 		Debit       float64 `gorm:"column:debit"`
// 		Credit      float64 `gorm:"column:credit"`
// 	}
// 	entriesByJournal := map[uint][]gin.H{}
// 	if len(journalIDs) > 0 {
// 		var sibs []sibRow
// 		ac.DB.Table("journal_entries je").
// 			Select("je.id, je.journal_id, je.account_code, COALESCE(a.name, '-') AS account_name, je.debit, je.credit").
// 			Joins("LEFT JOIN accounts a ON je.account_code = a.code").
// 			Where("je.journal_id IN ?", journalIDs).
// 			Order("je.id ASC").Scan(&sibs)

// 		for _, s := range sibs {
// 			entriesByJournal[s.JournalID] = append(entriesByJournal[s.JournalID], gin.H{
// 				"id":           s.ID,
// 				"account_code": s.AccountCode,
// 				"account_name": s.AccountName,
// 				"debit":        s.Debit,
// 				"credit":       s.Credit,
// 			})
// 		}
// 	}

// 	// 4. Hitung running balance
// 	runningBalance := openingBalance
// 	totalDebit, totalCredit := 0.0, 0.0
// 	activities := make([]gin.H, 0, len(rawEntries))

// 	for _, r := range rawEntries {
// 		totalDebit += r.Debit
// 		totalCredit += r.Credit
// 		if effectiveNormal == "K" {
// 			runningBalance += r.Credit - r.Debit
// 		} else {
// 			runningBalance += r.Debit - r.Credit
// 		}

// 		contras := []gin.H{}
// 		for _, s := range entriesByJournal[r.JournalID] {
// 			if s["id"].(uint) != r.EntryID {
// 				contras = append(contras, s)
// 			}
// 		}

// 		ref := r.ReferenceNo
// 		if ref == "" {
// 			ref = fmt.Sprintf("JRN-%d", r.JournalID)
// 		}

// 		activities = append(activities, gin.H{
// 			"entry_id":        r.EntryID,
// 			"journal_id":      r.JournalID,
// 			"date":            r.Date,
// 			"reference_no":    ref,
// 			"description":     r.Description,
// 			"source":          detectActivitySource(r.ReferenceNo, r.Description),
// 			"account_code":    r.AccountCode,
// 			"account_name":    r.AccountName,
// 			"debit":           r.Debit,
// 			"credit":          r.Credit,
// 			"running_balance": runningBalance,
// 			"is_reconciled":   r.IsReconciled,
// 			"contra_accounts": contras,
// 		})
// 	}

// 	// 5. Deteksi biaya Belum Dibayar (pendingExpenses)
// 	pendingExpenses := []gin.H{}
// 	migrator := ac.DB.Migrator()
// 	if migrator.HasTable("expenses") {
// 		hasTaxCols := migrator.HasColumn("expenses", "ppn_account_code") && migrator.HasColumn("expenses", "pph_account_code")
// 		hasReimbCol := migrator.HasColumn("expenses", "reimbursement_title")

// 		reimbSelect := "NULL AS reimbursement_title"
// 		if hasReimbCol {
// 			reimbSelect = "reimbursement_title"
// 		}

// 		expQ := ac.DB.Table("expenses").
// 			Select(fmt.Sprintf(`
// 				id,
// 				COALESCE(DATE_FORMAT(date, '%%Y-%%m-%%d'), '') AS date,
// 				kbd_no,
// 				COALESCE(reference_no, '') AS reference_no,
// 				account_code,
// 				COALESCE(NULLIF(status, ''), 'Belum Dibayar') AS status,
// 				COALESCE(amount, 0) AS amount,
// 				COALESCE(ppn_amount, 0) AS ppn_amount,
// 				COALESCE(pph_amount, 0) AS pph_amount,
// 				COALESCE(description, '') AS description,
// 				%s
// 			`, reimbSelect)).
// 			Where("(status IS NULL OR status != 'Lunas')")

// 		if hasTaxCols {
// 			expQ = expQ.Where("(account_code IN ? OR payment_code IN ? OR ppn_account_code IN ? OR pph_account_code IN ?)", targetCodes, targetCodes, targetCodes, targetCodes)
// 		} else {
// 			expQ = expQ.Where("(account_code IN ? OR payment_code IN ?)", targetCodes, targetCodes)
// 		}
// 		if startDate != "" {
// 			expQ = expQ.Where("date >= ?", startDate)
// 		}
// 		if endDate != "" {
// 			expQ = expQ.Where("date <= ?", endDate)
// 		}

// 		type pendExpRow struct {
// 			ID                 uint    `gorm:"column:id"`
// 			Date               string  `gorm:"column:date"`
// 			KbdNo              *string `gorm:"column:kbd_no"`
// 			ReferenceNo        string  `gorm:"column:reference_no"`
// 			AccountCode        string  `gorm:"column:account_code"`
// 			Status             string  `gorm:"column:status"`
// 			Amount             float64 `gorm:"column:amount"`
// 			PpnAmount          float64 `gorm:"column:ppn_amount"`
// 			PphAmount          float64 `gorm:"column:pph_amount"`
// 			Description        string  `gorm:"column:description"`
// 			ReimbursementTitle *string `gorm:"column:reimbursement_title"`
// 		}
// 		var pRows []pendExpRow
// 		expQ.Order("date DESC, id DESC").Scan(&pRows)

// 		for _, e := range pRows {
// 			pendingExpenses = append(pendingExpenses, gin.H{
// 				"id":                  e.ID,
// 				"date":                e.Date,
// 				"kbd_no":              e.KbdNo,
// 				"reference_no":        e.ReferenceNo,
// 				"account_code":        e.AccountCode,
// 				"status":              e.Status,
// 				"amount":              e.Amount,
// 				"ppn_amount":          e.PpnAmount,
// 				"pph_amount":          e.PphAmount,
// 				"net_amount":          math.Max(0, e.Amount+e.PpnAmount-e.PphAmount),
// 				"description":         e.Description,
// 				"reimbursement_title": e.ReimbursementTitle,
// 			})
// 		}
// 	}

// 	childCount := 0
// 	if account.IsHeader && len(targetCodes) > 1 {
// 		childCount = len(targetCodes) - 1
// 	}

// 	var sdOut, edOut interface{}
// 	if startDate != "" {
// 		sdOut = startDate
// 	}
// 	if endDate != "" {
// 		edOut = endDate
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data": gin.H{
// 			"account": gin.H{
// 				"code":           account.Code,
// 				"name":           account.Name,
// 				"isHeader":       account.IsHeader,
// 				"pos":            account.NormalBalance,
// 				"effectivePos":   effectiveNormal,
// 				"level":          account.Level,
// 				"childCodeCount": childCount,
// 			},
// 			"filter": gin.H{
// 				"start_date": sdOut,
// 				"end_date":   edOut,
// 			},
// 			"summary": gin.H{
// 				"opening_balance": openingBalance,
// 				"total_debit":     totalDebit,
// 				"total_credit":    totalCredit,
// 				"ending_balance":  runningBalance,
// 				"activity_count":  len(activities),
// 			},
// 			"activities":      activities,
// 			"pendingExpenses": pendingExpenses,
// 		},
// 	})
// }

// // =========================================================================
// // EXPORT COA (GET /api/accounts/export?type=internal|pajak&format=csv|json)
// // =========================================================================
// func (ac *AccountController) ExportAccounts(c *gin.Context) {
// 	reportType := c.DefaultQuery("type", "internal")
// 	format := c.DefaultQuery("format", "json")

// 	data, err := ac.getCachedCoaData(parseBoolQuery(c.Query("refresh")))
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal mengekspor data CoA."})
// 		return
// 	}

// 	reportName := "CHART OF ACCOUNTS (INTERNAL)"
// 	if reportType == "pajak" {
// 		reportName = "CHART OF ACCOUNTS (PAJAK)"
// 	}

// 	if format == "csv" {
// 		var sb strings.Builder
// 		sb.WriteString(`<html xmlns:x="urn:schemas-microsoft-com:office:excel"><head><meta http-equiv="Content-Type" content="text/html; charset=utf-8"></head><body>`)
// 		sb.WriteString(`<table border="0"><tr><th colspan="6" style="font-size:16px; font-weight:bold; text-align:center;">PT. MEKATATA PERKASA MAKMUR</th></tr>`)
// 		sb.WriteString(`<tr><th colspan="6" style="font-size:14px; font-weight:bold; text-align:center;">` + html.EscapeString(reportName) + `</th></tr>`)
// 		sb.WriteString(`<tr><td colspan="6"></td></tr></table>`)

// 		sb.WriteString(`<table border="1" style="font-family: Arial, sans-serif; font-size: 12px; border-collapse: collapse;">`)
// 		sb.WriteString(`<thead style="background-color: #e2e8f0;">`)
// 		sb.WriteString(`<tr><th rowspan="2" style="padding:8px; text-align:center;">CoA</th><th rowspan="2" style="padding:8px; text-align:center;">Nama Account</th><th rowspan="2" style="padding:8px; text-align:center;">Pos</th><th colspan="2" style="padding:8px; text-align:center;">Saldo</th><th rowspan="2" style="padding:8px; text-align:center;">SISA SALDO</th></tr>`)
// 		sb.WriteString(`<tr><th style="padding:8px; text-align:center; background-color: #f1f5f9;">D</th><th style="padding:8px; text-align:center; background-color: #f1f5f9;">K</th></tr></thead><tbody>`)

// 		for _, acc := range data.Response {
// 			fontWeight := "font-weight:normal;"
// 			if isH, ok := acc["isHeader"].(bool); ok && isH {
// 				fontWeight = "font-weight:bold;"
// 			}
// 			lvl, _ := acc["level"].(int)
// 			indent := fmt.Sprintf("%dpx", lvl*15)

// 			debitStr := ""
// 			if d, ok := acc["debit"].(float64); ok && d > 0 {
// 				debitStr = "Rp " + formatRupiahID(d)
// 			}
// 			kreditStr := ""
// 			if k, ok := acc["kredit"].(float64); ok && k > 0 {
// 				kreditStr = "Rp " + formatRupiahID(k)
// 			}

// 			sisa, _ := acc["sisa"].(float64)
// 			balColor := "#1d4ed8"
// 			balStr := ""
// 			if sisa > 0 {
// 				balStr = "Rp " + formatRupiahID(sisa)
// 			} else if sisa < 0 {
// 				balColor = "#dc2626"
// 				balStr = "(Rp " + formatRupiahID(math.Abs(sisa)) + ")"
// 			}

// 			sb.WriteString(`<tr><td style="padding:8px; ` + fontWeight + `">` + html.EscapeString(fmt.Sprint(acc["code"])) + `</td>`)
// 			sb.WriteString(`<td style="padding:8px; padding-left:` + indent + `; ` + fontWeight + `">` + html.EscapeString(fmt.Sprint(acc["name"])) + `</td>`)
// 			sb.WriteString(`<td style="padding:8px; text-align:center;">` + html.EscapeString(fmt.Sprint(acc["pos"])) + `</td>`)
// 			sb.WriteString(`<td style="padding:8px; text-align:right;">` + debitStr + `</td>`)
// 			sb.WriteString(`<td style="padding:8px; text-align:right;">` + kreditStr + `</td>`)
// 			sb.WriteString(`<td style="padding:8px; text-align:right; font-weight:bold; color:` + balColor + `;">` + balStr + `</td></tr>`)
// 		}

// 		isBalanced := math.Abs(data.GrandTotalDebit-data.GrandTotalKredit) < 0.01
// 		statusText, statusColor := "TIDAK SEIMBANG", "#ef4444"
// 		if isBalanced {
// 			statusText, statusColor = "SEIMBANG (BALANCE)", "#10b981"
// 		}

// 		sb.WriteString(`<tr style="background-color: #1e293b; color: white; font-weight: bold;">`)
// 		sb.WriteString(`<td colspan="3" style="padding:8px; text-align:right;">TOTAL NERACA SALDO (MUTASI DETAIL)</td>`)
// 		sb.WriteString(`<td style="padding:8px; text-align:right;">Rp ` + formatRupiahID(data.GrandTotalDebit) + `</td>`)
// 		sb.WriteString(`<td style="padding:8px; text-align:right;">Rp ` + formatRupiahID(data.GrandTotalKredit) + `</td>`)
// 		sb.WriteString(`<td style="padding:8px; text-align:center; color: ` + statusColor + `;">` + statusText + `</td>`)
// 		sb.WriteString(`</tr></tbody></table></body></html>`)

// 		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=CoA_%s.xls", reportType))
// 		c.Header("Pragma", "no-cache")
// 		c.Header("Cache-Control", "must-revalidate, post-check=0, pre-check=0")
// 		c.Header("Expires", "0")
// 		c.Data(http.StatusOK, "application/vnd.ms-excel; charset=utf-8", []byte(sb.String()))
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data": gin.H{
// 			"reportName":       reportName,
// 			"accounts":         data.Response,
// 			"grandTotalDebit":  data.GrandTotalDebit,
// 			"grandTotalKredit": data.GrandTotalKredit,
// 		},
// 	})
// }

// controllers/account_controller.go
package controllers

import (
	"fmt"
	"html"
	"math"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"accounting-be/models"
)

type AccountController struct {
	DB *gorm.DB

	schemaOnce    sync.Once
	hasExcludeCol bool

	cacheMu     sync.RWMutex
	coaCache    *coaCacheData
	coaCacheExp time.Time
}

const accountModuleName = "Akun CoA"

type coaCacheData struct {
	Response         []map[string]interface{}
	GrandTotalDebit  float64
	GrandTotalKredit float64
}

type coaQueryRow struct {
	Code              string  `gorm:"column:code"`
	Name              string  `gorm:"column:name"`
	IsHeader          bool    `gorm:"column:is_header"`
	NormalBalance     string  `gorm:"column:normal_balance"`
	Level             int     `gorm:"column:level"`
	TotalDebit        float64 `gorm:"column:total_debit"`
	TotalCredit       float64 `gorm:"column:total_credit"`
	ExcludeFromReport bool    `gorm:"column:exclude_from_report"`
}

type coaRawRow struct {
	Code              string
	Name              string
	IsHeader          bool
	Pos               string
	Level             int
	Debit             float64
	Kredit            float64
	ExcludeFromReport bool
}

func (ac *AccountController) supportsExcludeReportColumn() bool {
	ac.schemaOnce.Do(func() {
		ac.hasExcludeCol = ac.DB.Migrator().HasColumn("accounts", "exclude_from_report")
	})
	return ac.hasExcludeCol
}

func (ac *AccountController) clearRelatedCaches() {
	ac.cacheMu.Lock()
	ac.coaCache = nil
	ac.coaCacheExp = time.Time{}
	ac.cacheMu.Unlock()
}

func (ac *AccountController) canAction(c *gin.Context, action string) bool {
	role := ""
	if r, exists := c.Get("role"); exists {
		role = fmt.Sprint(r)
	}
	if role == "" {
		return true
	}
	rolePerms := getCachedRolePermissions(ac.DB, false)
	if len(rolePerms) == 0 {
		return true
	}
	modPerms, ok := rolePerms[role]
	if !ok {
		return false
	}
	actions, ok := modPerms[accountModuleName]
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

// 1 Query SQL (LEFT JOIN agregasi jurnal) + single-pass stack O(N) untuk roll-up saldo header
func (ac *AccountController) buildCoaData() (*coaCacheData, error) {
	excludeSelect := "0 AS exclude_from_report"
	if ac.supportsExcludeReportColumn() {
		excludeSelect = "COALESCE(a.exclude_from_report, 0) AS exclude_from_report"
	}

	query := fmt.Sprintf(`
		SELECT
			a.code,
			a.name,
			a.is_header,
			a.normal_balance,
			a.level,
			COALESCE(je.total_debit, 0) AS total_debit,
			COALESCE(je.total_credit, 0) AS total_credit,
			%s
		FROM accounts a
		LEFT JOIN (
			SELECT
				account_code,
				COALESCE(SUM(debit), 0) AS total_debit,
				COALESCE(SUM(credit), 0) AS total_credit
			FROM journal_entries
			GROUP BY account_code
		) je ON a.code = je.account_code
		ORDER BY a.code ASC
	`, excludeSelect)

	var rows []coaQueryRow
	if err := ac.DB.Raw(query).Scan(&rows).Error; err != nil {
		return nil, err
	}

	rawRows := make([]coaRawRow, len(rows))
	headerStack := make([]int, 0)
	var grandTotalDebit, grandTotalKredit float64

	for idx, acc := range rows {
		debit, kredit := 0.0, 0.0
		if !acc.IsHeader {
			debit = acc.TotalDebit
			kredit = acc.TotalCredit
		}

		// Tutup header yang levelnya >= level baris saat ini
		for len(headerStack) > 0 && rawRows[headerStack[len(headerStack)-1]].Level >= acc.Level {
			headerStack = headerStack[:len(headerStack)-1]
		}

		rawRows[idx] = coaRawRow{
			Code:              acc.Code,
			Name:              acc.Name,
			IsHeader:          acc.IsHeader,
			Pos:               acc.NormalBalance,
			Level:             acc.Level,
			Debit:             debit,
			Kredit:            kredit,
			ExcludeFromReport: acc.ExcludeFromReport,
		}

		if acc.IsHeader {
			headerStack = append(headerStack, idx)
		} else {
			for _, headerIdx := range headerStack {
				rawRows[headerIdx].Debit += debit
				rawRows[headerIdx].Kredit += kredit
			}
			grandTotalDebit += debit
			grandTotalKredit += kredit
		}
	}

	response := make([]map[string]interface{}, 0, len(rawRows))
	for _, row := range rawRows {
		var sisa float64
		if resolveEffectiveNormalBalance(row.Code, row.Pos) == "K" {
			sisa = row.Kredit - row.Debit
		} else {
			sisa = row.Debit - row.Kredit
		}

		item := map[string]interface{}{
			"code":              row.Code,
			"name":              row.Name,
			"isHeader":          row.IsHeader,
			"pos":               row.Pos,
			"level":             row.Level,
			"debit":             nil,
			"kredit":            nil,
			"sisa":              sisa,
			"excludeFromReport": row.ExcludeFromReport,
		}
		if row.Debit > 0 {
			item["debit"] = row.Debit
		}
		if row.Kredit > 0 {
			item["kredit"] = row.Kredit
		}
		response = append(response, item)
	}

	return &coaCacheData{
		Response:         response,
		GrandTotalDebit:  grandTotalDebit,
		GrandTotalKredit: grandTotalKredit,
	}, nil
}

func (ac *AccountController) getCachedCoaData(forceRefresh bool) (*coaCacheData, error) {
	now := time.Now()
	if !forceRefresh {
		ac.cacheMu.RLock()
		if ac.coaCache != nil && now.Before(ac.coaCacheExp) {
			cached := ac.coaCache
			ac.cacheMu.RUnlock()
			return cached, nil
		}
		ac.cacheMu.RUnlock()
	}

	data, err := ac.buildCoaData()
	if err != nil {
		return nil, err
	}

	ac.cacheMu.Lock()
	ac.coaCache = data
	ac.coaCacheExp = now.Add(60 * time.Second)
	ac.cacheMu.Unlock()

	return data, nil
}

// GET /api/accounts
func (ac *AccountController) GetChartOfAccounts(c *gin.Context) {
	data, err := ac.getCachedCoaData(parseBoolQuery(c.Query("refresh")))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal mengambil data akun.",
			"error":   "Gagal mengambil data akun.",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"accounts":         data.Response,
			"grandTotalDebit":  data.GrandTotalDebit,
			"grandTotalKredit": data.GrandTotalKredit,
			"permissions": gin.H{
				"can_create": ac.canAction(c, "C"),
				"can_update": ac.canAction(c, "U"),
				"can_delete": ac.canAction(c, "D"),
			},
		},
	})
}

// GET /api/banks (CoA baru: 111% Kas & 112% Bank)
func (ac *AccountController) GetBanks(c *gin.Context) {
	var banks []models.Account
	if err := ac.DB.Where("(code LIKE ? OR code LIKE ?) AND is_header = ?", "111%", "112%", false).
		Order("code ASC").
		Find(&banks).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "error": "Gagal mengambil data bank"})
		return
	}

	responseData := make([]map[string]interface{}, 0, len(banks))
	for _, bank := range banks {
		responseData = append(responseData, map[string]interface{}{
			"id":   bank.Code,
			"code": bank.Code,
			"nama": bank.Name,
			"name": bank.Name,
			"rek":  "",
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   responseData,
	})
}

// Mendukung payload gaya Laravel (is_header, normal_balance) maupun Go lama (isHeader, pos)
type AccountPayload struct {
	Code              string `json:"code"`
	Name              string `json:"name"`
	IsHeader          *bool  `json:"is_header"`
	IsHeaderCamel     *bool  `json:"isHeader"`
	NormalBalance     string `json:"normal_balance"`
	Pos               string `json:"pos"`
	Level             *int   `json:"level"`
	ExcludeFromReport *bool  `json:"exclude_from_report"`
}

func (p *AccountPayload) resolvedIsHeader() bool {
	if p.IsHeader != nil {
		return *p.IsHeader
	}
	if p.IsHeaderCamel != nil {
		return *p.IsHeaderCamel
	}
	return false
}

func (p *AccountPayload) resolvedNormalBalance() string {
	nb := strings.TrimSpace(p.NormalBalance)
	if nb == "" {
		nb = strings.TrimSpace(p.Pos)
	}
	return nb
}

// POST /api/accounts
func (ac *AccountController) CreateAccount(c *gin.Context) {
	if !ac.canAction(c, "C") {
		c.JSON(http.StatusForbidden, gin.H{
			"status":  "error",
			"success": false,
			"message": "Akses ditolak: Anda tidak memiliki izin menambah akun CoA.",
		})
		return
	}

	var input AccountPayload
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"success": false,
			"message": "Format data tidak valid: " + err.Error(),
		})
		return
	}

	code := strings.TrimSpace(input.Code)
	name := strings.TrimSpace(input.Name)
	nb := input.resolvedNormalBalance()
	level := 0
	if input.Level != nil {
		level = *input.Level
	}

	if code == "" || name == "" || (nb != "D" && nb != "K" && nb != "-") || level < 0 || level > 10 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"status":  "error",
			"success": false,
			"message": "Pastikan code, name, normal_balance (D/K/-), dan level (0-10) valid.",
		})
		return
	}

	var existingCount int64
	ac.DB.Table("accounts").Where("code = ?", code).Count(&existingCount)
	if existingCount > 0 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"status":  "error",
			"success": false,
			"message": "Kode akun sudah terdaftar!",
		})
		return
	}

	record := map[string]interface{}{
		"code":           code,
		"name":           name,
		"is_header":      input.resolvedIsHeader(),
		"normal_balance": nb,
		"level":          level,
	}
	if ac.supportsExcludeReportColumn() {
		ex := false
		if input.ExcludeFromReport != nil {
			ex = *input.ExcludeFromReport
		}
		record["exclude_from_report"] = ex
	}

	if err := ac.DB.Table("accounts").Create(&record).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"success": false,
			"message": "Gagal menyimpan akun: " + err.Error(),
		})
		return
	}

	ac.clearRelatedCaches()

	_ = RecordAuditLog(ac.DB, c, AuditLogParams{
		Action:      "TAMBAH",
		Module:      accountModuleName,
		TableName:   "accounts",
		Description: fmt.Sprintf("Menambahkan akun CoA baru [%s] %s", code, name),
		NewData:     record,
	})

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"success": true,
		"message": "Akun berhasil ditambahkan.",
		"data":    record,
		"account": record,
	})
}

func (ac *AccountController) cascadeAccountCodeUpdate(tx *gorm.DB, oldCode, newCode string) error {
	targets := map[string][]string{
		"journal_entries":   {"account_code"},
		"expenses":          {"account_code", "payment_code"},
		"sales":             {"payment_account_code"},
		"sale_payments":     {"payment_account_code"},
		"purchases":         {"payment_account_code"},
		"purchase_payments": {"payment_account_code"},
		"fixed_assets": {
			"asset_account_code",
			"depreciation_account_code",
			"accumulated_depreciation_account_code",
			"payment_account_code",
		},
		"payrolls": {"payment_account_code", "expense_account_code"},
	}

	if tx.Dialector.Name() == "mysql" {
		type fkRef struct {
			TableName  string `gorm:"column:table_name"`
			ColumnName string `gorm:"column:column_name"`
		}
		var fkRefs []fkRef
		_ = tx.Raw(`
			SELECT TABLE_NAME AS table_name, COLUMN_NAME AS column_name
			FROM INFORMATION_SCHEMA.KEY_COLUMN_USAGE
			WHERE TABLE_SCHEMA = DATABASE()
			  AND REFERENCED_TABLE_NAME = 'accounts'
			  AND REFERENCED_COLUMN_NAME = 'code'
		`).Scan(&fkRefs).Error

		for _, ref := range fkRefs {
			cols := targets[ref.TableName]
			exists := false
			for _, col := range cols {
				if col == ref.ColumnName {
					exists = true
					break
				}
			}
			if !exists {
				targets[ref.TableName] = append(cols, ref.ColumnName)
			}
		}
	}

	migrator := tx.Migrator()
	for table, columns := range targets {
		if !migrator.HasTable(table) {
			continue
		}
		for _, column := range columns {
			if !migrator.HasColumn(table, column) {
				continue
			}
			if err := tx.Table(table).
				Where(fmt.Sprintf("`%s` = ?", column), oldCode).
				Update(column, newCode).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

// PUT /api/accounts/:code
func (ac *AccountController) UpdateAccount(c *gin.Context) {
	if !ac.canAction(c, "U") {
		c.JSON(http.StatusForbidden, gin.H{
			"status":  "error",
			"message": "Akses ditolak: Anda tidak memiliki izin mengubah akun CoA.",
		})
		return
	}

	oldCode := strings.TrimSpace(c.Param("code"))
	var account models.Account
	if err := ac.DB.Where("code = ?", oldCode).First(&account).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Akun tidak ditemukan.",
		})
		return
	}

	oldSnapshot := map[string]interface{}{
		"code":           account.Code,
		"name":           account.Name,
		"is_header":      account.IsHeader,
		"normal_balance": account.NormalBalance,
		"level":          account.Level,
	}
	if ac.supportsExcludeReportColumn() {
		var oldExclude bool
		ac.DB.Table("accounts").
			Select("COALESCE(exclude_from_report, 0)").
			Where("code = ?", oldCode).
			Scan(&oldExclude)
		oldSnapshot["exclude_from_report"] = oldExclude
	}

	var input AccountPayload
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Format data tidak valid: " + err.Error(),
		})
		return
	}

	newCode := strings.TrimSpace(input.Code)
	if newCode == "" {
		newCode = oldCode
	}
	name := strings.TrimSpace(input.Name)
	nb := input.resolvedNormalBalance()
	level := account.Level
	if input.Level != nil {
		level = *input.Level
	}

	if name == "" || (nb != "D" && nb != "K" && nb != "-") || level < 0 || level > 10 || len(newCode) > 50 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"status":  "error",
			"message": "Pastikan code, name, normal_balance (D/K/-), dan level (0-10) valid.",
		})
		return
	}

	codeChanged := newCode != oldCode
	if codeChanged {
		var conflict int64
		ac.DB.Table("accounts").Where("code = ?", newCode).Count(&conflict)
		if conflict > 0 {
			c.JSON(http.StatusUnprocessableEntity, gin.H{
				"status":  "error",
				"message": fmt.Sprintf("Kode akun %s sudah digunakan!", newCode),
			})
			return
		}
	}

	isMySQL := ac.DB.Dialector.Name() == "mysql"
	updateFields := map[string]interface{}{
		"code":           newCode,
		"name":           name,
		"is_header":      input.resolvedIsHeader(),
		"normal_balance": nb,
		"level":          level,
	}
	if ac.supportsExcludeReportColumn() && input.ExcludeFromReport != nil {
		updateFields["exclude_from_report"] = *input.ExcludeFromReport
	}

	err := ac.DB.Transaction(func(tx *gorm.DB) error {
		if codeChanged && isMySQL {
			if err := tx.Exec("SET FOREIGN_KEY_CHECKS=0").Error; err != nil {
				return err
			}
			defer tx.Exec("SET FOREIGN_KEY_CHECKS=1")
		}

		if err := tx.Table("accounts").Where("code = ?", oldCode).Updates(updateFields).Error; err != nil {
			return err
		}
		if codeChanged {
			return ac.cascadeAccountCodeUpdate(tx, oldCode, newCode)
		}
		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal memperbarui akun: " + err.Error(),
		})
		return
	}

	ac.clearRelatedCaches()

	var updatedAccount models.Account
	ac.DB.Where("code = ?", newCode).First(&updatedAccount)

	newSnapshot := map[string]interface{}{
		"code":           newCode,
		"name":           name,
		"is_header":      input.resolvedIsHeader(),
		"normal_balance": nb,
		"level":          level,
	}
	if ac.supportsExcludeReportColumn() {
		if input.ExcludeFromReport != nil {
			newSnapshot["exclude_from_report"] = *input.ExcludeFromReport
		} else {
			newSnapshot["exclude_from_report"] = oldSnapshot["exclude_from_report"]
		}
	}

	desc := fmt.Sprintf("Memperbarui akun CoA [%s] %s", newCode, name)
	msg := "Akun berhasil diperbarui."
	if codeChanged {
		desc = fmt.Sprintf("Mengubah kode akun CoA dari [%s] menjadi [%s] (%s)", oldCode, newCode, name)
		msg = fmt.Sprintf("Kode akun berhasil diubah dari %s menjadi %s beserta seluruh data terkaitnya.", oldCode, newCode)
	}

	_ = RecordAuditLog(ac.DB, c, AuditLogParams{
		Action:      "UBAH",
		Module:      accountModuleName,
		TableName:   "accounts",
		Description: desc,
		OldData:     oldSnapshot,
		NewData:     newSnapshot,
	})

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": msg,
		"data":    updatedAccount,
		"account": updatedAccount,
	})
}

// DELETE /api/accounts/:code
func (ac *AccountController) DeleteAccount(c *gin.Context) {
	if !ac.canAction(c, "D") {
		c.JSON(http.StatusForbidden, gin.H{
			"status":  "error",
			"message": "Akses ditolak: Anda tidak memiliki izin menghapus akun CoA.",
		})
		return
	}

	code := strings.TrimSpace(c.Param("code"))

	var existingEntry models.JournalEntry
	if err := ac.DB.Select("id").Where("account_code = ?", code).Limit(1).First(&existingEntry).Error; err == nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"status":  "error",
			"message": "Akun tidak bisa dihapus karena memiliki riwayat jurnal!",
		})
		return
	}

	var account models.Account
	if err := ac.DB.Where("code = ?", code).First(&account).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Akun tidak ditemukan.",
		})
		return
	}

	oldSnapshot := map[string]interface{}{
		"code":           account.Code,
		"name":           account.Name,
		"is_header":      account.IsHeader,
		"normal_balance": account.NormalBalance,
		"level":          account.Level,
	}

	if err := ac.DB.Where("code = ?", code).Delete(&models.Account{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal menghapus akun: " + err.Error(),
		})
		return
	}

	ac.clearRelatedCaches()

	_ = RecordAuditLog(ac.DB, c, AuditLogParams{
		Action:      "HAPUS",
		Module:      accountModuleName,
		TableName:   "accounts",
		Description: fmt.Sprintf("Menghapus akun CoA [%s] %s", account.Code, account.Name),
		OldData:     oldSnapshot,
	})

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Akun berhasil dihapus.",
	})
}

// =========================================================================
// TOGGLE ABAIKAN DI LAPORAN (POST /api/accounts/:code/toggle-report-exclude)
// =========================================================================
func (ac *AccountController) resolveSubtreeAccountCodes(account models.Account, detailOnly bool) []string {
	if !account.IsHeader {
		return []string{account.Code}
	}

	var allAccounts []struct {
		Code     string
		IsHeader bool
		Level    int
	}
	ac.DB.Table("accounts").Select("code, is_header, level").Order("code ASC").Scan(&allAccounts)

	codes := []string{account.Code}
	collecting := false
	for _, row := range allAccounts {
		if row.Code == account.Code {
			collecting = true
			continue
		}
		if !collecting {
			continue
		}
		if row.Level <= account.Level {
			break
		}
		if !detailOnly || !row.IsHeader {
			codes = append(codes, row.Code)
		}
	}
	return codes
}

func (ac *AccountController) ToggleReportExclude(c *gin.Context) {
	if !ac.canAction(c, "U") {
		c.JSON(http.StatusForbidden, gin.H{
			"status":  "error",
			"message": "Akses ditolak: Anda tidak memiliki izin mengubah pengaturan laporan akun CoA.",
		})
		return
	}

	if !ac.supportsExcludeReportColumn() {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"status":  "error",
			"message": "Kolom exclude_from_report belum tersedia di tabel accounts. Jalankan SQL migrasi terlebih dahulu.",
		})
		return
	}

	code := strings.TrimSpace(c.Param("code"))
	var accRow struct {
		Code              string
		Name              string
		IsHeader          bool
		Level             int
		ExcludeFromReport bool
	}
	if err := ac.DB.Table("accounts").
		Select("code, name, is_header, level, COALESCE(exclude_from_report, 0) AS exclude_from_report").
		Where("code = ?", code).First(&accRow).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Akun tidak ditemukan."})
		return
	}

	var body struct {
		ExcludeFromReport *bool `json:"exclude_from_report"`
	}
	_ = c.ShouldBindJSON(&body)

	nextState := !accRow.ExcludeFromReport
	if body.ExcludeFromReport != nil {
		nextState = *body.ExcludeFromReport
	}

	affectedCodes := ac.resolveSubtreeAccountCodes(models.Account{
		Code: accRow.Code, IsHeader: accRow.IsHeader, Level: accRow.Level,
	}, false)

	err := ac.DB.Transaction(func(tx *gorm.DB) error {
		val := 0
		if nextState {
			val = 1
		}
		return tx.Table("accounts").Where("code IN ?", affectedCodes).Update("exclude_from_report", val).Error
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal memperbarui status pengabaian akun: " + err.Error(),
		})
		return
	}

	ac.clearRelatedCaches()

	extraInfo := ""
	if len(affectedCodes) > 1 {
		extraInfo = fmt.Sprintf(" (beserta %d sub-akun)", len(affectedCodes)-1)
	}
	msg := fmt.Sprintf("Akun [%s] %s%s kini diikutsertakan kembali di Laporan Keuangan.", accRow.Code, accRow.Name, extraInfo)
	if nextState {
		msg = fmt.Sprintf("Akun [%s] %s%s kini diabaikan dari perhitungan Laporan Keuangan (tetap aktif di Jurnal & modul lainnya).", accRow.Code, accRow.Name, extraInfo)
	}

	_ = RecordAuditLog(ac.DB, c, AuditLogParams{
		Action:      "UBAH",
		Module:      accountModuleName,
		TableName:   "accounts",
		Description: msg,
		OldData: map[string]interface{}{
			"code":                accRow.Code,
			"name":                accRow.Name,
			"exclude_from_report": accRow.ExcludeFromReport,
		},
		NewData: map[string]interface{}{
			"code":                accRow.Code,
			"name":                accRow.Name,
			"exclude_from_report": nextState,
			"updated_count":       len(affectedCodes),
		},
	})

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": msg,
		"data": gin.H{
			"code":                accRow.Code,
			"exclude_from_report": nextState,
			"affected_codes":      affectedCodes,
		},
	})
}

// =========================================================================
// DETAIL AKTIVITAS AKUN (GET /api/accounts/:code/activities)
// =========================================================================
func resolveEffectiveNormalBalance(code, pos string) string {
	if pos == "D" || pos == "K" {
		return pos
	}
	// Fallback CoA terbaru:
	// Kredit (K): Liabilitas (2), Modal (3), Pendapatan (4 selain Retur 412 & Potongan 413),
	// serta kontra aset: Cadangan Piutang (114.2), Akum. Penyusutan (121.2), Akum. Amortisasi (123.2).
	if strings.HasPrefix(code, "2") ||
		strings.HasPrefix(code, "3") ||
		(strings.HasPrefix(code, "4") && !strings.HasPrefix(code, "412") && !strings.HasPrefix(code, "413")) ||
		strings.HasPrefix(code, "114.2") ||
		strings.HasPrefix(code, "121.2") ||
		strings.HasPrefix(code, "123.2") {
		return "K"
	}
	return "D"
}

func detectActivitySource(refNo, description string) string {
	ref := strings.ToUpper(strings.TrimSpace(refNo))
	desc := strings.ToLower(strings.TrimSpace(description))

	switch {
	case strings.HasPrefix(ref, "PAY-EXP-") || strings.HasPrefix(ref, "EXP-") || strings.Contains(ref, "KBD"):
		return "Biaya / KBD"
	case strings.Contains(ref, "/GKP/"):
		return "Pembayaran Penjualan"
	case strings.Contains(ref, "/SJ/"):
		return "Pengiriman Penjualan"
	case strings.Contains(ref, "/SO/"):
		return "Penjualan"
	case strings.Contains(ref, "/PI/"):
		return "Pembayaran Pembelian"
	case strings.HasPrefix(ref, "RCV-P-"):
		return "Penerimaan Pembelian"
	case strings.Contains(ref, "/PO/"):
		return "Pembelian"
	case strings.Contains(ref, "/RET/"):
		return "Retur"
	case strings.HasPrefix(ref, "MEM-") || strings.HasPrefix(ref, "JU-") || strings.HasPrefix(ref, "OB-"):
		return "Jurnal Memorial"
	case strings.HasPrefix(ref, "ADJ-BNK-"):
		return "Rekonsiliasi Bank"
	case strings.HasPrefix(ref, "IN-") || strings.HasPrefix(ref, "ADJ-"):
		return "Inventori / Stok"
	case strings.HasPrefix(ref, "PAYROLL-") || strings.HasPrefix(ref, "GAJI-"):
		return "Penggajian"
	case strings.HasPrefix(ref, "DEPR-") || strings.HasPrefix(ref, "DPR-") || strings.HasPrefix(ref, "FA-") || strings.HasPrefix(ref, "AST-"):
		return "Aset Tetap"
	case strings.Contains(desc, "saldo awal"):
		return "Saldo Awal"
	default:
		return "Jurnal Umum / Mutasi"
	}
}

func (ac *AccountController) GetAccountActivities(c *gin.Context) {
	if !ac.canAction(c, "R") {
		c.JSON(http.StatusForbidden, gin.H{
			"status":  "error",
			"message": "Akses ditolak: Anda tidak memiliki izin melihat detail aktivitas akun CoA.",
		})
		return
	}

	code := strings.TrimSpace(c.Param("code"))
	var account models.Account
	if err := ac.DB.Where("code = ?", code).First(&account).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Akun tidak ditemukan."})
		return
	}

	startDate := strings.TrimSpace(c.Query("start_date"))
	endDate := strings.TrimSpace(c.Query("end_date"))
	targetCodes := ac.resolveSubtreeAccountCodes(account, true)
	effectiveNormal := resolveEffectiveNormalBalance(account.Code, account.NormalBalance)

	// 1. Saldo Awal
	openingBalance := 0.0
	if startDate != "" {
		var op struct {
			TotalDebit  float64 `gorm:"column:total_debit"`
			TotalCredit float64 `gorm:"column:total_credit"`
		}
		ac.DB.Table("journal_entries je").
			Select("COALESCE(SUM(je.debit), 0) AS total_debit, COALESCE(SUM(je.credit), 0) AS total_credit").
			Joins("JOIN journals j ON je.journal_id = j.id").
			Where("je.account_code IN ? AND j.date < ?", targetCodes, startDate).
			Scan(&op)

		if effectiveNormal == "K" {
			openingBalance = op.TotalCredit - op.TotalDebit
		} else {
			openingBalance = op.TotalDebit - op.TotalCredit
		}
	}

	// 2. Aktivitas jurnal kronologis
	type rawActRow struct {
		EntryID      uint    `gorm:"column:entry_id"`
		JournalID    uint    `gorm:"column:journal_id"`
		AccountCode  string  `gorm:"column:account_code"`
		AccountName  string  `gorm:"column:account_name"`
		Debit        float64 `gorm:"column:debit"`
		Credit       float64 `gorm:"column:credit"`
		IsReconciled bool    `gorm:"column:is_reconciled"`
		Date         string  `gorm:"column:date"`
		ReferenceNo  string  `gorm:"column:reference_no"`
		Description  string  `gorm:"column:description"`
	}
	eq := ac.DB.Table("journal_entries je").
		Select(`
			je.id AS entry_id,
			je.journal_id,
			je.account_code,
			COALESCE(a.name, '-') AS account_name,
			je.debit,
			je.credit,
			COALESCE(je.is_reconciled, 0) AS is_reconciled,
			COALESCE(DATE_FORMAT(j.date, '%Y-%m-%d'), '') AS date,
			COALESCE(j.reference_no, '') AS reference_no,
			COALESCE(j.description, '-') AS description
		`).
		Joins("JOIN journals j ON je.journal_id = j.id").
		Joins("LEFT JOIN accounts a ON je.account_code = a.code").
		Where("je.account_code IN ?", targetCodes)

	if startDate != "" {
		eq = eq.Where("j.date >= ?", startDate)
	}
	if endDate != "" {
		eq = eq.Where("j.date <= ?", endDate)
	}

	var rawEntries []rawActRow
	eq.Order("j.date ASC, j.id ASC, je.id ASC").Scan(&rawEntries)

	// 3. Batch-load contra accounts (tanpa N+1)
	jIDSet := map[uint]bool{}
	journalIDs := make([]uint, 0, len(rawEntries))
	for _, r := range rawEntries {
		if !jIDSet[r.JournalID] {
			jIDSet[r.JournalID] = true
			journalIDs = append(journalIDs, r.JournalID)
		}
	}

	type sibRow struct {
		ID          uint    `gorm:"column:id"`
		JournalID   uint    `gorm:"column:journal_id"`
		AccountCode string  `gorm:"column:account_code"`
		AccountName string  `gorm:"column:account_name"`
		Debit       float64 `gorm:"column:debit"`
		Credit      float64 `gorm:"column:credit"`
	}
	entriesByJournal := map[uint][]gin.H{}
	if len(journalIDs) > 0 {
		var sibs []sibRow
		ac.DB.Table("journal_entries je").
			Select("je.id, je.journal_id, je.account_code, COALESCE(a.name, '-') AS account_name, je.debit, je.credit").
			Joins("LEFT JOIN accounts a ON je.account_code = a.code").
			Where("je.journal_id IN ?", journalIDs).
			Order("je.id ASC").Scan(&sibs)

		for _, s := range sibs {
			entriesByJournal[s.JournalID] = append(entriesByJournal[s.JournalID], gin.H{
				"id":           s.ID,
				"account_code": s.AccountCode,
				"account_name": s.AccountName,
				"debit":        s.Debit,
				"credit":       s.Credit,
			})
		}
	}

	// 4. Hitung running balance
	runningBalance := openingBalance
	totalDebit, totalCredit := 0.0, 0.0
	activities := make([]gin.H, 0, len(rawEntries))

	for _, r := range rawEntries {
		totalDebit += r.Debit
		totalCredit += r.Credit
		if effectiveNormal == "K" {
			runningBalance += r.Credit - r.Debit
		} else {
			runningBalance += r.Debit - r.Credit
		}

		contras := []gin.H{}
		for _, s := range entriesByJournal[r.JournalID] {
			if s["id"].(uint) != r.EntryID {
				contras = append(contras, s)
			}
		}

		ref := r.ReferenceNo
		if ref == "" {
			ref = fmt.Sprintf("JRN-%d", r.JournalID)
		}

		activities = append(activities, gin.H{
			"entry_id":        r.EntryID,
			"journal_id":      r.JournalID,
			"date":            r.Date,
			"reference_no":    ref,
			"description":     r.Description,
			"source":          detectActivitySource(r.ReferenceNo, r.Description),
			"account_code":    r.AccountCode,
			"account_name":    r.AccountName,
			"debit":           r.Debit,
			"credit":          r.Credit,
			"running_balance": runningBalance,
			"is_reconciled":   r.IsReconciled,
			"contra_accounts": contras,
		})
	}

	// 5. Deteksi biaya Belum Dibayar (pendingExpenses)
	pendingExpenses := []gin.H{}
	migrator := ac.DB.Migrator()
	if migrator.HasTable("expenses") {
		hasTaxCols := migrator.HasColumn("expenses", "ppn_account_code") && migrator.HasColumn("expenses", "pph_account_code")
		hasReimbCol := migrator.HasColumn("expenses", "reimbursement_title")

		reimbSelect := "NULL AS reimbursement_title"
		if hasReimbCol {
			reimbSelect = "reimbursement_title"
		}

		expQ := ac.DB.Table("expenses").
			Select(fmt.Sprintf(`
				id,
				COALESCE(DATE_FORMAT(date, '%%Y-%%m-%%d'), '') AS date,
				kbd_no,
				COALESCE(reference_no, '') AS reference_no,
				account_code,
				COALESCE(NULLIF(status, ''), 'Belum Dibayar') AS status,
				COALESCE(amount, 0) AS amount,
				COALESCE(ppn_amount, 0) AS ppn_amount,
				COALESCE(pph_amount, 0) AS pph_amount,
				COALESCE(description, '') AS description,
				%s
			`, reimbSelect)).
			Where("(status IS NULL OR status != 'Lunas')")

		if hasTaxCols {
			expQ = expQ.Where("(account_code IN ? OR payment_code IN ? OR ppn_account_code IN ? OR pph_account_code IN ?)", targetCodes, targetCodes, targetCodes, targetCodes)
		} else {
			expQ = expQ.Where("(account_code IN ? OR payment_code IN ?)", targetCodes, targetCodes)
		}
		if startDate != "" {
			expQ = expQ.Where("date >= ?", startDate)
		}
		if endDate != "" {
			expQ = expQ.Where("date <= ?", endDate)
		}

		type pendExpRow struct {
			ID                 uint    `gorm:"column:id"`
			Date               string  `gorm:"column:date"`
			KbdNo              *string `gorm:"column:kbd_no"`
			ReferenceNo        string  `gorm:"column:reference_no"`
			AccountCode        string  `gorm:"column:account_code"`
			Status             string  `gorm:"column:status"`
			Amount             float64 `gorm:"column:amount"`
			PpnAmount          float64 `gorm:"column:ppn_amount"`
			PphAmount          float64 `gorm:"column:pph_amount"`
			Description        string  `gorm:"column:description"`
			ReimbursementTitle *string `gorm:"column:reimbursement_title"`
		}
		var pRows []pendExpRow
		expQ.Order("date DESC, id DESC").Scan(&pRows)

		for _, e := range pRows {
			pendingExpenses = append(pendingExpenses, gin.H{
				"id":                  e.ID,
				"date":                e.Date,
				"kbd_no":              e.KbdNo,
				"reference_no":        e.ReferenceNo,
				"account_code":        e.AccountCode,
				"status":              e.Status,
				"amount":              e.Amount,
				"ppn_amount":          e.PpnAmount,
				"pph_amount":          e.PphAmount,
				"net_amount":          math.Max(0, e.Amount+e.PpnAmount-e.PphAmount),
				"description":         e.Description,
				"reimbursement_title": e.ReimbursementTitle,
			})
		}
	}

	childCount := 0
	if account.IsHeader && len(targetCodes) > 1 {
		childCount = len(targetCodes) - 1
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
			"account": gin.H{
				"code":           account.Code,
				"name":           account.Name,
				"isHeader":       account.IsHeader,
				"pos":            account.NormalBalance,
				"effectivePos":   effectiveNormal,
				"level":          account.Level,
				"childCodeCount": childCount,
			},
			"filter": gin.H{
				"start_date": sdOut,
				"end_date":   edOut,
			},
			"summary": gin.H{
				"opening_balance": openingBalance,
				"total_debit":     totalDebit,
				"total_credit":    totalCredit,
				"ending_balance":  runningBalance,
				"activity_count":  len(activities),
			},
			"activities":      activities,
			"pendingExpenses": pendingExpenses,
		},
	})
}

// =========================================================================
// EXPORT COA (GET /api/accounts/export?type=internal|pajak&format=csv|json)
// =========================================================================
func (ac *AccountController) ExportAccounts(c *gin.Context) {
	reportType := c.DefaultQuery("type", "internal")
	format := c.DefaultQuery("format", "json")

	data, err := ac.getCachedCoaData(parseBoolQuery(c.Query("refresh")))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal mengekspor data CoA."})
		return
	}

	reportName := "CHART OF ACCOUNTS (INTERNAL)"
	if reportType == "pajak" {
		reportName = "CHART OF ACCOUNTS (PAJAK)"
	}

	if format == "csv" {
		var sb strings.Builder
		sb.WriteString(`<html xmlns:x="urn:schemas-microsoft-com:office:excel"><head><meta http-equiv="Content-Type" content="text/html; charset=utf-8"></head><body>`)
		sb.WriteString(`<table border="0"><tr><th colspan="6" style="font-size:16px; font-weight:bold; text-align:center;">PT. MEKATATA PERKASA MAKMUR</th></tr>`)
		sb.WriteString(`<tr><th colspan="6" style="font-size:14px; font-weight:bold; text-align:center;">` + html.EscapeString(reportName) + `</th></tr>`)
		sb.WriteString(`<tr><td colspan="6"></td></tr></table>`)

		sb.WriteString(`<table border="1" style="font-family: Arial, sans-serif; font-size: 12px; border-collapse: collapse;">`)
		sb.WriteString(`<thead style="background-color: #e2e8f0;">`)
		sb.WriteString(`<tr><th rowspan="2" style="padding:8px; text-align:center;">CoA</th><th rowspan="2" style="padding:8px; text-align:center;">Nama Account</th><th rowspan="2" style="padding:8px; text-align:center;">Pos</th><th colspan="2" style="padding:8px; text-align:center;">Saldo</th><th rowspan="2" style="padding:8px; text-align:center;">SISA SALDO</th></tr>`)
		sb.WriteString(`<tr><th style="padding:8px; text-align:center; background-color: #f1f5f9;">D</th><th style="padding:8px; text-align:center; background-color: #f1f5f9;">K</th></tr></thead><tbody>`)

		for _, acc := range data.Response {
			fontWeight := "font-weight:normal;"
			if isH, ok := acc["isHeader"].(bool); ok && isH {
				fontWeight = "font-weight:bold;"
			}
			lvl, _ := acc["level"].(int)
			indent := fmt.Sprintf("%dpx", lvl*15)

			debitStr := ""
			if d, ok := acc["debit"].(float64); ok && d > 0 {
				debitStr = "Rp " + formatRupiahID(d)
			}
			kreditStr := ""
			if k, ok := acc["kredit"].(float64); ok && k > 0 {
				kreditStr = "Rp " + formatRupiahID(k)
			}

			sisa, _ := acc["sisa"].(float64)
			balColor := "#1d4ed8"
			balStr := ""
			if sisa > 0 {
				balStr = "Rp " + formatRupiahID(sisa)
			} else if sisa < 0 {
				balColor = "#dc2626"
				balStr = "(Rp " + formatRupiahID(math.Abs(sisa)) + ")"
			}

			sb.WriteString(`<tr><td style="padding:8px; ` + fontWeight + `">` + html.EscapeString(fmt.Sprint(acc["code"])) + `</td>`)
			sb.WriteString(`<td style="padding:8px; padding-left:` + indent + `; ` + fontWeight + `">` + html.EscapeString(fmt.Sprint(acc["name"])) + `</td>`)
			sb.WriteString(`<td style="padding:8px; text-align:center;">` + html.EscapeString(fmt.Sprint(acc["pos"])) + `</td>`)
			sb.WriteString(`<td style="padding:8px; text-align:right;">` + debitStr + `</td>`)
			sb.WriteString(`<td style="padding:8px; text-align:right;">` + kreditStr + `</td>`)
			sb.WriteString(`<td style="padding:8px; text-align:right; font-weight:bold; color:` + balColor + `;">` + balStr + `</td></tr>`)
		}

		isBalanced := math.Abs(data.GrandTotalDebit-data.GrandTotalKredit) < 0.01
		statusText, statusColor := "TIDAK SEIMBANG", "#ef4444"
		if isBalanced {
			statusText, statusColor = "SEIMBANG (BALANCE)", "#10b981"
		}

		sb.WriteString(`<tr style="background-color: #1e293b; color: white; font-weight: bold;">`)
		sb.WriteString(`<td colspan="3" style="padding:8px; text-align:right;">TOTAL NERACA SALDO (MUTASI DETAIL)</td>`)
		sb.WriteString(`<td style="padding:8px; text-align:right;">Rp ` + formatRupiahID(data.GrandTotalDebit) + `</td>`)
		sb.WriteString(`<td style="padding:8px; text-align:right;">Rp ` + formatRupiahID(data.GrandTotalKredit) + `</td>`)
		sb.WriteString(`<td style="padding:8px; text-align:center; color: ` + statusColor + `;">` + statusText + `</td>`)
		sb.WriteString(`</tr></tbody></table></body></html>`)

		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=CoA_%s.xls", reportType))
		c.Header("Pragma", "no-cache")
		c.Header("Cache-Control", "must-revalidate, post-check=0, pre-check=0")
		c.Header("Expires", "0")
		c.Data(http.StatusOK, "application/vnd.ms-excel; charset=utf-8", []byte(sb.String()))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"reportName":       reportName,
			"accounts":         data.Response,
			"grandTotalDebit":  data.GrandTotalDebit,
			"grandTotalKredit": data.GrandTotalKredit,
		},
	})
}