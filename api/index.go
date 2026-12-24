// // api/index.go
// package api

// import (
// 	"net/http"

// 	"github.com/gin-gonic/gin"

// 	"accounting-be/config"
// 	"accounting-be/controllers"
// )

// var app *gin.Engine

// func init() {
// 	// Inisialisasi Database MySQL saat mesin Vercel menyala
// 	config.ConnectDatabase()

// 	gin.SetMode(gin.ReleaseMode)
// 	app = gin.Default()

// 	app.Use(func(c *gin.Context) {
// 		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
// 		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
// 		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
// 		if c.Request.Method == "OPTIONS" {
// 			c.AbortWithStatus(204)
// 			return
// 		}
// 		c.Next()
// 	})

// 	// Inisialisasi Controller dengan injeksi koneksi Database
// 	accountController := controllers.AccountController{DB: config.DB}
// 	journalController := controllers.JournalController{DB: config.DB}
// 	productController := controllers.ProductController{DB: config.DB}
// 	categoryController := controllers.CategoryController{DB: config.DB}
// 	contactController := controllers.ContactController{DB: config.DB}
// 	purchaseController := controllers.PurchaseController{DB: config.DB}
// 	saleController := controllers.SaleController{DB: config.DB}
// 	reportController := controllers.ReportController{DB: config.DB}
// 	expenseController := controllers.ExpenseController{DB: config.DB}
// 	invController := controllers.InventoryController{DB: config.DB}
// 	settingController := controllers.SettingController{DB: config.DB}
// 	assetController := controllers.FixedAssetController{DB: config.DB}
// 	faqController := controllers.FAQController{DB: config.DB}

// 	// 1. Beritahu Gin untuk memuat semua file HTML di dalam folder templates
// 	app.LoadHTMLGlob("templates/*")

// 	// 2. Buat rute Root ("/") untuk menampilkan halaman Welcome
// 	app.GET("/", func(c *gin.Context) {
// 		c.HTML(http.StatusOK, "welcome.tmpl", gin.H{
// 			"title": "Welcome to Go ERP Backend",
// 		})
// 	})

// 	api := app.Group("/api")
// 	{
// 		api.GET("/ping", func(c *gin.Context) {
// 			c.JSON(http.StatusOK, gin.H{
// 				"status":  "success",
// 				"message": "Backend Go (Gin) dengan GORM MySQL berjalan di Vercel!",
// 			})
// 		})

// 		// Mengambil data langsung dari MySQL via Controller
// 		api.GET("/accounts", accountController.GetChartOfAccounts)
// 		api.POST("/accounts", accountController.CreateAccount)
// 		api.GET("/banks", accountController.GetBanks)
// 		api.GET("/journals/mutations", journalController.GetBankMutations)
// 		api.POST("/journals", journalController.CreateJournal)

// 		// Routes Produk
// 		api.GET("/products", productController.GetProducts)
// 		api.POST("/products", productController.CreateProduct)
// 		api.PUT("/products/:id", productController.UpdateProduct)
// 		api.DELETE("/products/:id", productController.DeleteProduct)

// 		api.GET("/categories", categoryController.GetCategories)
// 		api.POST("/categories", categoryController.CreateCategory)
// 		api.PUT("/categories/:id", categoryController.UpdateCategory)
// 		api.DELETE("/categories/:id", categoryController.DeleteCategory)

// 		// Routes Kontak (Customer & Supplier)
// 		api.GET("/contacts", contactController.GetContacts)
// 		api.POST("/contacts", contactController.CreateContact)
// 		api.PUT("/contacts/:id", contactController.UpdateContact)
// 		api.DELETE("/contacts/:id", contactController.DeleteContact)

// 		// Routes Pembelian
// 		api.GET("/purchases", purchaseController.GetPurchases)
// 		api.POST("/purchases", purchaseController.CreatePurchase)
// 		api.PUT("/purchases/:id/receive", purchaseController.ReceivePurchase)
// 		api.PUT("/purchases/:id/bill", purchaseController.CreateBill)

// 		api.GET("/sales", saleController.GetSales)
// 		api.POST("/sales", saleController.CreateSale)
// 		api.PUT("/sales/:id/deliver", saleController.DeliverSale)
// 		api.PUT("/sales/:id/invoice", saleController.CreateInvoice)

// 		api.GET("/reports", reportController.GetFinancialReport)

// 		api.GET("/expenses", expenseController.GetExpenses)
// 		api.POST("/expenses", expenseController.CreateExpense)
// 		api.DELETE("/expenses/:id", expenseController.DeleteExpense)

// 		api.GET("/inventory/adjustments", invController.GetAdjustments)
// 		api.POST("/inventory/adjust", invController.AdjustStock)

// 		api.GET("/settings", settingController.GetSettings)
// 		api.PUT("/settings", settingController.UpdateSettings)

// 		api.GET("/fixed-assets", assetController.GetAssets)
// 		api.POST("/fixed-assets", assetController.CreateAsset)
// 		api.PUT("/fixed-assets/:id/depreciate", assetController.DepreciateAsset)

// 		api.GET("/faqs", faqController.GetFAQs)
// 		api.POST("/faqs", faqController.CreateFAQ)
// 		api.DELETE("/faqs/:id", faqController.DeleteFAQ)
// 	}
// }

// func Handler(w http.ResponseWriter, r *http.Request) {
// 	app.ServeHTTP(w, r)
// }

// // api/index.go
// package api

// import (
// 	"embed"
// 	"html/template"
// 	"net/http"

// 	"github.com/gin-gonic/gin"

// 	"accounting-be/config"
// 	"accounting-be/controllers"
// )

// //go:embed templates/*
// var tmplFS embed.FS

// var app *gin.Engine

// func init() {
// 	// Inisialisasi Database MySQL
// 	config.ConnectDatabase()

// 	gin.SetMode(gin.ReleaseMode)
// 	app = gin.Default()

// 	app.Use(func(c *gin.Context) {
// 		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
// 		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
// 		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
// 		if c.Request.Method == "OPTIONS" {
// 			c.AbortWithStatus(204)
// 			return
// 		}
// 		c.Next()
// 	})

// 	// Setup Template menggunakan go:embed agar aman di Vercel
// 	templ := template.Must(template.New("").ParseFS(tmplFS, "templates/*.tmpl"))
// 	app.SetHTMLTemplate(templ)

// 	// Inisialisasi Controller
// 	accountController := controllers.AccountController{DB: config.DB}
// 	journalController := controllers.JournalController{DB: config.DB}
// 	productController := controllers.ProductController{DB: config.DB}
// 	categoryController := controllers.CategoryController{DB: config.DB}
// 	contactController := controllers.ContactController{DB: config.DB}
// 	purchaseController := controllers.PurchaseController{DB: config.DB}
// 	saleController := controllers.SaleController{DB: config.DB}
// 	reportController := controllers.ReportController{DB: config.DB}
// 	expenseController := controllers.ExpenseController{DB: config.DB}
// 	invController := controllers.InventoryController{DB: config.DB}
// 	settingController := controllers.SettingController{DB: config.DB}
// 	assetController := controllers.FixedAssetController{DB: config.DB}
// 	faqController := controllers.FAQController{DB: config.DB}

// 	// Buat rute Root ("/") untuk halaman Welcome
// 	app.GET("/", func(c *gin.Context) {
// 		c.HTML(http.StatusOK, "welcome.tmpl", gin.H{
// 			"title": "Welcome to Go ERP Backend",
// 		})
// 	})

// 	api := app.Group("/api")
// 	{
// 		api.GET("/ping", func(c *gin.Context) {
// 			c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Backend Go berjalan di Vercel!"})
// 		})

// 		api.GET("/accounts", accountController.GetChartOfAccounts)
// 		api.POST("/accounts", accountController.CreateAccount)
// 		api.GET("/banks", accountController.GetBanks)
// 		api.GET("/journals/mutations", journalController.GetBankMutations)
// 		api.POST("/journals", journalController.CreateJournal)

// 		api.GET("/products", productController.GetProducts)
// 		api.POST("/products", productController.CreateProduct)
// 		api.PUT("/products/:id", productController.UpdateProduct)
// 		api.DELETE("/products/:id", productController.DeleteProduct)

// 		api.GET("/categories", categoryController.GetCategories)
// 		api.POST("/categories", categoryController.CreateCategory)
// 		api.PUT("/categories/:id", categoryController.UpdateCategory)
// 		api.DELETE("/categories/:id", categoryController.DeleteCategory)

// 		api.GET("/contacts", contactController.GetContacts)
// 		api.POST("/contacts", contactController.CreateContact)
// 		api.PUT("/contacts/:id", contactController.UpdateContact)
// 		api.DELETE("/contacts/:id", contactController.DeleteContact)

// 		api.GET("/purchases", purchaseController.GetPurchases)
// 		api.POST("/purchases", purchaseController.CreatePurchase)
// 		api.PUT("/purchases/:id/receive", purchaseController.ReceivePurchase)
// 		api.PUT("/purchases/:id/bill", purchaseController.CreateBill)

// 		api.GET("/sales", saleController.GetSales)
// 		api.POST("/sales", saleController.CreateSale)
// 		api.PUT("/sales/:id/deliver", saleController.DeliverSale)
// 		api.PUT("/sales/:id/invoice", saleController.CreateInvoice)

// 		api.GET("/reports", reportController.GetFinancialReport)

// 		api.GET("/expenses", expenseController.GetExpenses)
// 		api.POST("/expenses", expenseController.CreateExpense)
// 		api.DELETE("/expenses/:id", expenseController.DeleteExpense)

// 		api.GET("/inventory/adjustments", invController.GetAdjustments)
// 		api.POST("/inventory/adjust", invController.AdjustStock)

// 		api.GET("/settings", settingController.GetSettings)
// 		api.PUT("/settings", settingController.UpdateSettings)

// 		api.GET("/fixed-assets", assetController.GetAssets)
// 		api.POST("/fixed-assets", assetController.CreateAsset)
// 		api.PUT("/fixed-assets/:id/depreciate", assetController.DepreciateAsset)

// 		api.GET("/faqs", faqController.GetFAQs)
// 		api.POST("/faqs", faqController.CreateFAQ)
// 		api.DELETE("/faqs/:id", faqController.DeleteFAQ)
// 	}
// }

// func Handler(w http.ResponseWriter, r *http.Request) {
// 	app.ServeHTTP(w, r)
// }

// api/index.go
package api

import (
	"embed"
	"html/template"
	"net/http"
	// Tambahkan package sync
	"sync"

	"github.com/gin-gonic/gin"

	"accounting-be/config"
	// <--- Jangan lupa import middleware
	"accounting-be/controllers"
	"accounting-be/middleware"
)

//go:embed templates/*
var tmplFS embed.FS

var app *gin.Engine
var initOnce sync.Once // Variabel untuk memastikan inisialisasi hanya berjalan 1 kali

// Kita ubah nama fungsi dari init() menjadi setupApp()
func setupApp() {
	// 1. Inisialisasi Database MySQL secara tertunda
	config.ConnectDatabase()

	gin.SetMode(gin.ReleaseMode)
	app = gin.Default()

	app.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// 2. Setup Template menggunakan go:embed
	templ := template.Must(template.New("").ParseFS(tmplFS, "templates/*.tmpl"))
	app.SetHTMLTemplate(templ)

	// 3. Inisialisasi Controller
	dashboardController := controllers.DashboardController{DB: config.DB}
	authController := controllers.AuthController{DB: config.DB}
	accountController := controllers.AccountController{DB: config.DB}
	// journalController := controllers.JournalController{DB: config.DB}
	productController := controllers.ProductController{DB: config.DB}
	categoryController := controllers.CategoryController{DB: config.DB}
	contactController := controllers.ContactController{DB: config.DB}
	purchaseController := controllers.PurchaseController{DB: config.DB}
	saleController := controllers.SaleController{DB: config.DB}
	reportController := controllers.ReportController{DB: config.DB}
	expenseController := controllers.ExpenseController{DB: config.DB}
	// invController := controllers.InventoryController{DB: config.DB}
	settingController := controllers.SettingController{DB: config.DB}
	assetController := controllers.FixedAssetController{DB: config.DB}
	// faqController := controllers.FAQController{DB: config.DB}
	// 3. Inisialisasi Controller
	approvalController := controllers.ApprovalController{DB: config.DB}
	warehouseCtrl := &controllers.WarehouseController{DB: config.DB}
	inventoryCtrl := &controllers.InventoryController{DB: config.DB}

	journalCtrl := &controllers.JournalController{DB: config.DB}

	payrollCtrl := &controllers.PayrollController{DB: config.DB}

	profileCtrl := &controllers.ProfileController{DB: config.DB}

	faqCtrl := &controllers.FAQController{DB: config.DB}

	// 4. Daftarkan Routes
	app.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "welcome.tmpl", gin.H{
			"title": "Welcome to Go ERP Backend",
		})
	})

	// === RUTE TERBUKA (TIDAK BUTUH LOGIN) ===
	authRoutes := app.Group("/api/auth")
	{
		authRoutes.POST("/login", authController.Login)
		authRoutes.POST("/register", authController.Register) // Opsional: Beri proteksi terpisah nanti
	}

	api := app.Group("/api")
	api.Use(middleware.JWTAuthMiddleware()) // <--- PASANG SATPAM DI SINI
	{
		api.GET("/ping", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Backend Go berjalan di Vercel!"})
		})

		api.GET("/dashboard", dashboardController.GetDashboard)

		api.GET("/accounts", accountController.GetChartOfAccounts)
		api.POST("/accounts", accountController.CreateAccount)
		api.PUT("/accounts/:code", accountController.UpdateAccount)
		api.DELETE("/accounts/:code", accountController.DeleteAccount)

		api.GET("/banks", accountController.GetBanks)
		// api.GET("/journals/mutations", journalController.GetBankMutations)
		// api.POST("/journals", journalController.CreateJournal)

		api.GET("/journals/mutations", journalCtrl.GetBankMutations)
		api.POST("/journals", journalCtrl.CreateJournal)
		api.GET("/journals/ledger", journalCtrl.GetGeneralLedger)
		api.GET("/journals/reconciliation", journalCtrl.GetReconciliation)
		api.POST("/journals/reconciliation/save", journalCtrl.SaveReconciliation)
		api.POST("/journals/reconciliation/adjust", journalCtrl.ReconciliationAdjust)

		// api.GET("/products", productController.GetProducts)
		// api.POST("/products", productController.CreateProduct)
		// api.PUT("/products/:id", productController.UpdateProduct)
		// api.DELETE("/products/:id", productController.DeleteProduct)

		api.GET("/products", productController.GetProducts)
		api.GET("/products/:id", productController.GetProductDetail)
		api.POST("/products", productController.CreateProduct)
		api.PUT("/products/:id", productController.UpdateProduct)
		api.DELETE("/products/:id", productController.DeleteProduct)

		api.GET("/categories", categoryController.GetCategories)
		api.POST("/categories", categoryController.CreateCategory)
		api.PUT("/categories/:id", categoryController.UpdateCategory)
		api.DELETE("/categories/:id", categoryController.DeleteCategory)

		api.GET("/contacts", contactController.GetContacts)
		api.POST("/contacts", contactController.CreateContact)
		api.PUT("/contacts/:id", contactController.UpdateContact)
		api.DELETE("/contacts/:id", contactController.DeleteContact)

		// api.GET("/purchases", purchaseController.GetPurchases)
		// api.POST("/purchases", purchaseController.CreatePurchase)
		// api.PUT("/purchases/:id/receive", purchaseController.ReceivePurchase)
		// api.PUT("/purchases/:id/bill", purchaseController.CreateBill)

		api.GET("/purchases", purchaseController.GetPurchases)
		api.POST("/purchases", purchaseController.CreatePurchase)
		api.POST("/purchases/:id/convert", purchaseController.ConvertToPO)
		api.POST("/purchases/:id/approve", purchaseController.ApprovePurchase)
		api.POST("/purchases/:id/reject", purchaseController.RejectPurchase)
		api.PUT("/purchases/:id/receive", purchaseController.ReceivePurchase)
		api.PUT("/purchases/:id/bill", purchaseController.CreateBill)
		api.POST("/purchases/:id/return", purchaseController.ProcessReturn)
		api.GET("/purchases/aging", purchaseController.GetPayableAging)
		api.GET("/purchases/overview", purchaseController.GetPurchasesOverview)

		// api.GET("/sales", saleController.GetSales)
		// api.POST("/sales", saleController.CreateSale)
		// api.PUT("/sales/:id/deliver", saleController.DeliverSale)
		// api.PUT("/sales/:id/invoice", saleController.CreateInvoice)

		api.GET("/sales", saleController.GetSales)
		api.POST("/sales", saleController.CreateSale)
		api.POST("/sales/:id/convert", saleController.ConvertToSO)
		api.POST("/sales/:id/approve", saleController.ApproveSale)
		api.POST("/sales/:id/reject", saleController.RejectSale)
		api.PUT("/sales/:id/deliver", saleController.DeliverSale)
		api.PUT("/sales/:id/invoice", saleController.CreateInvoice)
		api.POST("/sales/:id/return", saleController.ProcessReturn)
		api.GET("/sales/aging", saleController.GetReceivableAging)
		api.GET("/sales/overview", saleController.GetSalesOverview)

		api.GET("/reports", reportController.GetFinancialReport)

		// api.GET("/expenses", expenseController.GetExpenses)
		// api.POST("/expenses", expenseController.CreateExpense)
		// api.DELETE("/expenses/:id", expenseController.DeleteExpense)

		// api.GET("/expenses", expenseController.GetExpenses)
		// api.POST("/expenses", expenseController.CreateExpense)
		// api.PUT("/expenses/:id", expenseController.UpdateExpense)
		// api.DELETE("/expenses/:id", expenseController.DeleteExpense)
		// api.POST("/expenses/kbd", expenseController.GenerateKbd)

		api.GET("/expenses", expenseController.GetExpenses)
		api.POST("/expenses", expenseController.CreateExpense)
		api.POST("/expenses/reimbursement", expenseController.CreateReimbursement)
		api.POST("/expenses/pay-kbd", expenseController.PayByKbd)
		api.POST("/expenses/upload-proof-kbd", expenseController.UploadProofByKbd)
		api.GET("/expenses/export-kbd", expenseController.ExportKbd)
		api.POST("/expenses/:id/pay", expenseController.PayExpense)
		api.POST("/expenses/:id/upload-proof", expenseController.UploadProof)
		api.PUT("/expenses/:id", expenseController.UpdateExpense)
		api.DELETE("/expenses/:id", expenseController.DeleteExpense)

		// api.GET("/inventory/adjustments", invController.GetAdjustments)
		// api.POST("/inventory/adjust", invController.AdjustStock)

		api.GET("/settings", settingController.GetSettings)
		api.PUT("/settings", settingController.UpdateSettings)

		// Matriks Hak Akses (RBAC)
		api.GET("/settings/roles", settingController.GetRolePermissions)
		api.PUT("/settings/roles", settingController.UpdateRolePermissions)

		// Manajemen Pengguna
		api.GET("/settings/users", settingController.GetUsers)
		api.PUT("/settings/users/:id", settingController.UpdateUserRole)
		api.DELETE("/settings/users/:id", settingController.DeleteUser)

		api.GET("/fixed-assets", assetController.GetAssets)
		api.POST("/fixed-assets", assetController.CreateAsset)
		api.PUT("/fixed-assets/:id/depreciate", assetController.DepreciateAsset)

		// api.GET("/faqs", faqController.GetFAQs)
		// api.POST("/faqs", faqController.CreateFAQ)
		// api.DELETE("/faqs/:id", faqController.DeleteFAQ)

		api.GET("/approvals", approvalController.GetPendingApprovals)

		// Master Gudang
		api.GET("/warehouses", warehouseCtrl.GetWarehouses)
		api.POST("/warehouses", warehouseCtrl.CreateWarehouse)
		api.PUT("/warehouses/:id", warehouseCtrl.UpdateWarehouse)
		api.DELETE("/warehouses/:id", warehouseCtrl.DeleteWarehouse)

		// Stok, Penyesuaian & Mutasi Antar Gudang
		api.GET("/inventory/adjustments", inventoryCtrl.GetAdjustments)
		api.POST("/inventory/adjust", inventoryCtrl.AdjustStock)
		api.PUT("/inventory/:id", inventoryCtrl.UpdateAdjustment)
		api.DELETE("/inventory/:id", inventoryCtrl.DeleteAdjustment)
		api.POST("/inventory/transfer", inventoryCtrl.TransferStock)

		api.GET("/payroll", payrollCtrl.GetPayrollOverview)
		api.POST("/payroll/employees", payrollCtrl.StoreEmployee)
		api.PUT("/payroll/employees/:id", payrollCtrl.UpdateEmployee)
		api.DELETE("/payroll/employees/:id", payrollCtrl.DestroyEmployee)
		api.POST("/payroll/process", payrollCtrl.ProcessPayroll)
		api.GET("/payroll/:id/slip/:employee_id", payrollCtrl.GetPayrollSlip)

		api.GET("/profile", profileCtrl.GetProfile)
		api.PUT("/profile", profileCtrl.UpdateProfile)

		api.GET("/faqs", faqCtrl.GetFAQs)
		api.POST("/faqs", faqCtrl.CreateFAQ)
		api.PUT("/faqs/:id", faqCtrl.UpdateFAQ)
		api.DELETE("/faqs/:id", faqCtrl.DeleteFAQ)
	}
}

// Handler adalah Entry Point Vercel Serverless
func Handler(w http.ResponseWriter, r *http.Request) {
	// initOnce.Do memastikan setupApp() hanya dieksekusi 1 kali seumur hidup container
	// Ini menjamin Environment Variables Vercel 100% sudah tersedia saat fungsi ini berjalan.
	initOnce.Do(func() {
		setupApp()
	})

	app.ServeHTTP(w, r)
}
