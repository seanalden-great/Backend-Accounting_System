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

// controllers/account_controller.go
package controllers

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"accounting-be/models"
)

type AccountController struct {
	DB *gorm.DB
}

type coaQueryRow struct {
	Code          string
	Name          string
	IsHeader      bool
	NormalBalance string
	Level         int
	TotalDebit    float64
	TotalCredit   float64
}

type coaRawRow struct {
	Code     string
	Name     string
	IsHeader bool
	Pos      string
	Level    int
	Debit    float64
	Kredit   float64
}

// GET /api/accounts
// 1 Query SQL (LEFT JOIN agregasi jurnal) + single-pass stack O(N) untuk roll-up saldo header
func (ac *AccountController) GetChartOfAccounts(c *gin.Context) {
	var rows []coaQueryRow

	query := `
		SELECT
			a.code,
			a.name,
			a.is_header,
			a.normal_balance,
			a.level,
			COALESCE(je.total_debit, 0) AS total_debit,
			COALESCE(je.total_credit, 0) AS total_credit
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
	`

	if err := ac.DB.Raw(query).Scan(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "error",
			"error":  "Gagal mengambil data akun",
		})
		return
	}

	rawRows := make([]coaRawRow, len(rows))
	headerStack := make([]int, 0)
	var grandTotalDebit float64
	var grandTotalKredit float64

	for idx, acc := range rows {
		debit := 0.0
		kredit := 0.0
		if !acc.IsHeader {
			debit = acc.TotalDebit
			kredit = acc.TotalCredit
		}

		// Tutup header yang levelnya >= level baris saat ini
		for len(headerStack) > 0 && rawRows[headerStack[len(headerStack)-1]].Level >= acc.Level {
			headerStack = headerStack[:len(headerStack)-1]
		}

		rawRows[idx] = coaRawRow{
			Code:     acc.Code,
			Name:     acc.Name,
			IsHeader: acc.IsHeader,
			Pos:      acc.NormalBalance,
			Level:    acc.Level,
			Debit:    debit,
			Kredit:   kredit,
		}

		if acc.IsHeader {
			headerStack = append(headerStack, idx)
		} else {
			// Akumulasikan saldo detail ke seluruh parent header yang sedang terbuka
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
		if row.Pos == "D" {
			sisa = row.Debit - row.Kredit
		} else if row.Pos == "K" {
			sisa = row.Kredit - row.Debit
		} else {
			// Kelompok 3 (Kewajiban), 4 (Modal), 5 (Pendapatan), 21 (Akum. Penyusutan) bersaldo normal Kredit
			if strings.HasPrefix(row.Code, "3") ||
				strings.HasPrefix(row.Code, "4") ||
				strings.HasPrefix(row.Code, "5") ||
				strings.HasPrefix(row.Code, "21") {
				sisa = row.Kredit - row.Debit
			} else {
				sisa = row.Debit - row.Kredit
			}
		}

		item := map[string]interface{}{
			"code":     row.Code,
			"name":     row.Name,
			"isHeader": row.IsHeader,
			"pos":      row.Pos,
			"level":    row.Level,
			"debit":    nil,
			"kredit":   nil,
			"sisa":     sisa,
		}

		if row.Debit > 0 {
			item["debit"] = row.Debit
		}
		if row.Kredit > 0 {
			item["kredit"] = row.Kredit
		}

		response = append(response, item)
	}

	c.JSON(http.StatusOK, gin.H{
		"status":           "success",
		"data":             response,
		"grandTotalDebit":  grandTotalDebit,
		"grandTotalKredit": grandTotalKredit,
	})
}

func (ac *AccountController) GetBanks(c *gin.Context) {
	var banks []models.Account

	if err := ac.DB.Where("(code LIKE ? OR code LIKE ?) AND is_header = ?", "10%", "11%", false).
		Order("code asc").
		Find(&banks).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data bank"})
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

type AccountInput struct {
	Code          string `json:"code" binding:"required,max=50"`
	Name          string `json:"name" binding:"required"`
	IsHeader      bool   `json:"isHeader"`
	NormalBalance string `json:"pos" binding:"required,oneof=D K -"`
	Level         int    `json:"level" binding:"min=0,max=10"`
}

type AccountUpdateInput struct {
	Code          string `json:"code" binding:"omitempty,max=50"`
	Name          string `json:"name" binding:"required"`
	IsHeader      bool   `json:"isHeader"`
	NormalBalance string `json:"pos" binding:"required,oneof=D K -"`
	Level         int    `json:"level" binding:"min=0,max=10"`
}

// POST /api/accounts
func (ac *AccountController) CreateAccount(c *gin.Context) {
	var input AccountInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"success": false,
			"error":   "Format data tidak valid: " + err.Error(),
		})
		return
	}

	input.Code = strings.TrimSpace(input.Code)
	input.Name = strings.TrimSpace(input.Name)

	var existing models.Account
	if err := ac.DB.Where("code = ?", input.Code).First(&existing).Error; err == nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"status":  "error",
			"success": false,
			"error":   "Kode akun sudah terdaftar!",
		})
		return
	}

	account := models.Account{
		Code:          input.Code,
		Name:          input.Name,
		IsHeader:      input.IsHeader,
		NormalBalance: input.NormalBalance,
		Level:         input.Level,
	}

	if err := ac.DB.Create(&account).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"success": false,
			"error":   "Gagal menyimpan akun baru: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"success": true,
		"message": "Akun berhasil ditambahkan.",
		"data":    account,
		"account": account,
	})
}

// cascadeAccountCodeUpdate menyinkronkan perubahan kode akun CoA ke seluruh tabel transaksi & jurnal terkait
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

	// Deteksi otomatis tabel/kolom lain yang memiliki Foreign Key ke accounts(code) di MySQL/MariaDB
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
			for _, c := range cols {
				if c == ref.ColumnName {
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
	oldCode := strings.TrimSpace(c.Param("code"))

	var input AccountUpdateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "error",
			"error":  "Format data tidak valid: " + err.Error(),
		})
		return
	}

	var account models.Account
	if err := ac.DB.Where("code = ?", oldCode).First(&account).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status": "error",
			"error":  "Akun tidak ditemukan",
		})
		return
	}

	newCode := strings.TrimSpace(input.Code)
	if newCode == "" {
		newCode = oldCode
	}
	codeChanged := newCode != oldCode

	// Cek keunikan jika kode diubah
	if codeChanged {
		var conflict models.Account
		if err := ac.DB.Where("code = ?", newCode).First(&conflict).Error; err == nil {
			c.JSON(http.StatusUnprocessableEntity, gin.H{
				"status": "error",
				"error":  fmt.Sprintf("Kode akun %s sudah digunakan!", newCode),
			})
			return
		}
	}

	isMySQL := ac.DB.Dialector.Name() == "mysql"

	err := ac.DB.Transaction(func(tx *gorm.DB) error {
		if codeChanged && isMySQL {
			if err := tx.Exec("SET FOREIGN_KEY_CHECKS=0").Error; err != nil {
				return err
			}
			defer tx.Exec("SET FOREIGN_KEY_CHECKS=1")
		}

		updateFields := map[string]interface{}{
			"code":           newCode,
			"name":           strings.TrimSpace(input.Name),
			"is_header":      input.IsHeader,
			"normal_balance": input.NormalBalance,
			"level":          input.Level,
		}

		if err := tx.Table("accounts").Where("code = ?", oldCode).Updates(updateFields).Error; err != nil {
			return err
		}

		if codeChanged {
			if err := ac.cascadeAccountCodeUpdate(tx, oldCode, newCode); err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "error",
			"error":  "Gagal memperbarui akun: " + err.Error(),
		})
		return
	}

	var updatedAccount models.Account
	ac.DB.Where("code = ?", newCode).First(&updatedAccount)

	msg := "Akun berhasil diperbarui."
	if codeChanged {
		msg = fmt.Sprintf("Kode akun berhasil diubah dari %s menjadi %s beserta seluruh data terkaitnya.", oldCode, newCode)
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": msg,
		"data":    updatedAccount,
		"account": updatedAccount,
	})
}

// DELETE /api/accounts/:code
func (ac *AccountController) DeleteAccount(c *gin.Context) {
	code := strings.TrimSpace(c.Param("code"))

	// Cek apakah akun memiliki riwayat jurnal (berhenti di baris pertama dengan Limit(1))
	var existingEntry models.JournalEntry
	if err := ac.DB.Select("id").Where("account_code = ?", code).Limit(1).First(&existingEntry).Error; err == nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"status": "error",
			"error":  "Akun tidak bisa dihapus karena memiliki riwayat jurnal!",
		})
		return
	}

	var account models.Account
	if err := ac.DB.Where("code = ?", code).First(&account).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status": "error",
			"error":  "Akun tidak ditemukan",
		})
		return
	}

	if err := ac.DB.Where("code = ?", code).Delete(&models.Account{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "error",
			"error":  "Gagal menghapus akun: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Akun berhasil dihapus.",
	})
}