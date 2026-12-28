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

// // api/index.go
// package api

// import (
// 	"embed"
// 	"html/template"
// 	"net/http"
// 	// Tambahkan package sync
// 	"sync"

// 	"github.com/gin-gonic/gin"

// 	"accounting-be/config"
// 	// <--- Jangan lupa import middleware
// 	"accounting-be/controllers"
// 	"accounting-be/middleware"
// )

// //go:embed templates/*
// var tmplFS embed.FS

// var app *gin.Engine
// var initOnce sync.Once // Variabel untuk memastikan inisialisasi hanya berjalan 1 kali

// // Kita ubah nama fungsi dari init() menjadi setupApp()
// func setupApp() {
// 	// 1. Inisialisasi Database MySQL secara tertunda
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

// 	// 2. Setup Template menggunakan go:embed
// 	templ := template.Must(template.New("").ParseFS(tmplFS, "templates/*.tmpl"))
// 	app.SetHTMLTemplate(templ)

// 	// 3. Inisialisasi Controller
// 	dashboardController := controllers.DashboardController{DB: config.DB}
// 	authController := controllers.AuthController{DB: config.DB}
// 	accountController := controllers.AccountController{DB: config.DB}
// 	// journalController := controllers.JournalController{DB: config.DB}
// 	productController := controllers.ProductController{DB: config.DB}
// 	categoryController := controllers.CategoryController{DB: config.DB}
// 	contactController := controllers.ContactController{DB: config.DB}
// 	purchaseController := controllers.PurchaseController{DB: config.DB}
// 	saleController := controllers.SaleController{DB: config.DB}
// 	reportController := controllers.ReportController{DB: config.DB}
// 	expenseController := controllers.ExpenseController{DB: config.DB}
// 	// invController := controllers.InventoryController{DB: config.DB}
// 	settingController := controllers.SettingController{DB: config.DB}
// 	assetController := controllers.FixedAssetController{DB: config.DB}
// 	// faqController := controllers.FAQController{DB: config.DB}
// 	// 3. Inisialisasi Controller
// 	approvalController := controllers.ApprovalController{DB: config.DB}
// 	warehouseCtrl := &controllers.WarehouseController{DB: config.DB}
// 	inventoryCtrl := &controllers.InventoryController{DB: config.DB}

// 	journalCtrl := &controllers.JournalController{DB: config.DB}

// 	payrollCtrl := &controllers.PayrollController{DB: config.DB}

// 	profileCtrl := &controllers.ProfileController{DB: config.DB}

// 	faqCtrl := &controllers.FAQController{DB: config.DB}

// 	// 4. Daftarkan Routes
// 	app.GET("/", func(c *gin.Context) {
// 		c.HTML(http.StatusOK, "welcome.tmpl", gin.H{
// 			"title": "Welcome to Go ERP Backend",
// 		})
// 	})

// 	// === RUTE TERBUKA (TIDAK BUTUH LOGIN) ===
// 	authRoutes := app.Group("/api/auth")
// 	{
// 		authRoutes.POST("/login", authController.Login)
// 		authRoutes.POST("/register", authController.Register) // Opsional: Beri proteksi terpisah nanti
// 	}

// 	api := app.Group("/api")
// 	api.Use(middleware.JWTAuthMiddleware()) // <--- PASANG SATPAM DI SINI
// 	{
// 		api.GET("/ping", func(c *gin.Context) {
// 			c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Backend Go berjalan di Vercel!"})
// 		})

// 		api.GET("/dashboard", dashboardController.GetDashboard)

// 		api.GET("/accounts", accountController.GetChartOfAccounts)
// 		api.POST("/accounts", accountController.CreateAccount)
// 		api.PUT("/accounts/:code", accountController.UpdateAccount)
// 		api.DELETE("/accounts/:code", accountController.DeleteAccount)

// 		api.GET("/banks", accountController.GetBanks)
// 		// api.GET("/journals/mutations", journalController.GetBankMutations)
// 		// api.POST("/journals", journalController.CreateJournal)

// 		api.GET("/journals/mutations", journalCtrl.GetBankMutations)
// 		api.POST("/journals", journalCtrl.CreateJournal)
// 		api.GET("/journals/ledger", journalCtrl.GetGeneralLedger)
// 		api.GET("/journals/reconciliation", journalCtrl.GetReconciliation)
// 		api.POST("/journals/reconciliation/save", journalCtrl.SaveReconciliation)
// 		api.POST("/journals/reconciliation/adjust", journalCtrl.ReconciliationAdjust)

// 		// api.GET("/products", productController.GetProducts)
// 		// api.POST("/products", productController.CreateProduct)
// 		// api.PUT("/products/:id", productController.UpdateProduct)
// 		// api.DELETE("/products/:id", productController.DeleteProduct)

// 		api.GET("/products", productController.GetProducts)
// 		api.GET("/products/:id", productController.GetProductDetail)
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

// 		// api.GET("/purchases", purchaseController.GetPurchases)
// 		// api.POST("/purchases", purchaseController.CreatePurchase)
// 		// api.PUT("/purchases/:id/receive", purchaseController.ReceivePurchase)
// 		// api.PUT("/purchases/:id/bill", purchaseController.CreateBill)

// 		api.GET("/purchases", purchaseController.GetPurchases)
// 		api.POST("/purchases", purchaseController.CreatePurchase)
// 		api.POST("/purchases/:id/convert", purchaseController.ConvertToPO)
// 		api.POST("/purchases/:id/approve", purchaseController.ApprovePurchase)
// 		api.POST("/purchases/:id/reject", purchaseController.RejectPurchase)
// 		api.PUT("/purchases/:id/receive", purchaseController.ReceivePurchase)
// 		api.PUT("/purchases/:id/bill", purchaseController.CreateBill)
// 		api.POST("/purchases/:id/return", purchaseController.ProcessReturn)
// 		api.GET("/purchases/aging", purchaseController.GetPayableAging)
// 		api.GET("/purchases/overview", purchaseController.GetPurchasesOverview)

// 		// api.GET("/sales", saleController.GetSales)
// 		// api.POST("/sales", saleController.CreateSale)
// 		// api.PUT("/sales/:id/deliver", saleController.DeliverSale)
// 		// api.PUT("/sales/:id/invoice", saleController.CreateInvoice)

// 		api.GET("/sales", saleController.GetSales)
// 		api.POST("/sales", saleController.CreateSale)
// 		api.POST("/sales/:id/convert", saleController.ConvertToSO)
// 		api.POST("/sales/:id/approve", saleController.ApproveSale)
// 		api.POST("/sales/:id/reject", saleController.RejectSale)
// 		api.PUT("/sales/:id/deliver", saleController.DeliverSale)
// 		api.PUT("/sales/:id/invoice", saleController.CreateInvoice)
// 		api.POST("/sales/:id/return", saleController.ProcessReturn)
// 		api.GET("/sales/aging", saleController.GetReceivableAging)
// 		api.GET("/sales/overview", saleController.GetSalesOverview)

// 		api.GET("/reports", reportController.GetFinancialReport)

// 		// api.GET("/expenses", expenseController.GetExpenses)
// 		// api.POST("/expenses", expenseController.CreateExpense)
// 		// api.DELETE("/expenses/:id", expenseController.DeleteExpense)

// 		// api.GET("/expenses", expenseController.GetExpenses)
// 		// api.POST("/expenses", expenseController.CreateExpense)
// 		// api.PUT("/expenses/:id", expenseController.UpdateExpense)
// 		// api.DELETE("/expenses/:id", expenseController.DeleteExpense)
// 		// api.POST("/expenses/kbd", expenseController.GenerateKbd)

// 		api.GET("/expenses", expenseController.GetExpenses)
// 		api.POST("/expenses", expenseController.CreateExpense)
// 		api.POST("/expenses/reimbursement", expenseController.CreateReimbursement)
// 		api.POST("/expenses/pay-kbd", expenseController.PayByKbd)
// 		api.POST("/expenses/upload-proof-kbd", expenseController.UploadProofByKbd)
// 		api.GET("/expenses/export-kbd", expenseController.ExportKbd)
// 		api.POST("/expenses/:id/pay", expenseController.PayExpense)
// 		api.POST("/expenses/:id/upload-proof", expenseController.UploadProof)
// 		api.PUT("/expenses/:id", expenseController.UpdateExpense)
// 		api.DELETE("/expenses/:id", expenseController.DeleteExpense)

// 		// api.GET("/inventory/adjustments", invController.GetAdjustments)
// 		// api.POST("/inventory/adjust", invController.AdjustStock)

// 		api.GET("/settings", settingController.GetSettings)
// 		api.PUT("/settings", settingController.UpdateSettings)

// 		// Matriks Hak Akses (RBAC)
// 		api.GET("/settings/roles", settingController.GetRolePermissions)
// 		api.PUT("/settings/roles", settingController.UpdateRolePermissions)

// 		// Manajemen Pengguna
// 		api.GET("/settings/users", settingController.GetUsers)
// 		api.PUT("/settings/users/:id", settingController.UpdateUserRole)
// 		api.DELETE("/settings/users/:id", settingController.DeleteUser)

// 		api.GET("/fixed-assets", assetController.GetAssets)
// 		api.POST("/fixed-assets", assetController.CreateAsset)
// 		api.PUT("/fixed-assets/:id/depreciate", assetController.DepreciateAsset)

// 		// api.GET("/faqs", faqController.GetFAQs)
// 		// api.POST("/faqs", faqController.CreateFAQ)
// 		// api.DELETE("/faqs/:id", faqController.DeleteFAQ)

// 		api.GET("/approvals", approvalController.GetPendingApprovals)

// 		// Master Gudang
// 		api.GET("/warehouses", warehouseCtrl.GetWarehouses)
// 		api.POST("/warehouses", warehouseCtrl.CreateWarehouse)
// 		api.PUT("/warehouses/:id", warehouseCtrl.UpdateWarehouse)
// 		api.DELETE("/warehouses/:id", warehouseCtrl.DeleteWarehouse)

// 		// Stok, Penyesuaian & Mutasi Antar Gudang
// 		api.GET("/inventory/adjustments", inventoryCtrl.GetAdjustments)
// 		api.POST("/inventory/adjust", inventoryCtrl.AdjustStock)
// 		api.PUT("/inventory/:id", inventoryCtrl.UpdateAdjustment)
// 		api.DELETE("/inventory/:id", inventoryCtrl.DeleteAdjustment)
// 		api.POST("/inventory/transfer", inventoryCtrl.TransferStock)

// 		api.GET("/payroll", payrollCtrl.GetPayrollOverview)
// 		api.POST("/payroll/employees", payrollCtrl.StoreEmployee)
// 		api.PUT("/payroll/employees/:id", payrollCtrl.UpdateEmployee)
// 		api.DELETE("/payroll/employees/:id", payrollCtrl.DestroyEmployee)
// 		api.POST("/payroll/process", payrollCtrl.ProcessPayroll)
// 		api.GET("/payroll/:id/slip/:employee_id", payrollCtrl.GetPayrollSlip)

// 		api.GET("/profile", profileCtrl.GetProfile)
// 		api.PUT("/profile", profileCtrl.UpdateProfile)

// 		api.GET("/faqs", faqCtrl.GetFAQs)
// 		api.POST("/faqs", faqCtrl.CreateFAQ)
// 		api.PUT("/faqs/:id", faqCtrl.UpdateFAQ)
// 		api.DELETE("/faqs/:id", faqCtrl.DeleteFAQ)
// 	}
// }

// // Handler adalah Entry Point Vercel Serverless
// func Handler(w http.ResponseWriter, r *http.Request) {
// 	// initOnce.Do memastikan setupApp() hanya dieksekusi 1 kali seumur hidup container
// 	// Ini menjamin Environment Variables Vercel 100% sudah tersedia saat fungsi ini berjalan.
// 	initOnce.Do(func() {
// 		setupApp()
// 	})

// 	app.ServeHTTP(w, r)
// }

// // api/index.go
// package api

// import (
// 	"embed"
// 	"html/template"
// 	"net/http"
// 	"sync"

// 	"github.com/gin-gonic/gin"

// 	"accounting-be/config"
// 	"accounting-be/controllers"
// 	"accounting-be/middleware"
// )

// //go:embed templates/*
// var tmplFS embed.FS

// var app *gin.Engine
// var initOnce sync.Once

// func setupApp() {
// 	// 1. Inisialisasi Database MySQL secara tertunda
// 	config.ConnectDatabase()

// 	gin.SetMode(gin.ReleaseMode)
// 	app = gin.Default()

// 	// CORS Middleware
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

// 	// 2. Setup Template & Static Uploads
// 	templ := template.Must(template.New("").ParseFS(tmplFS, "templates/*.tmpl"))
// 	app.SetHTMLTemplate(templ)
// 	app.Static("/uploads", "./uploads")

// 	// 3. Inisialisasi Controller (pointer agar mutex/cache tidak ter-copy)
// 	authCtrl := &controllers.AuthController{DB: config.DB}
// 	dashboardCtrl := &controllers.DashboardController{DB: config.DB}
// 	approvalCtrl := &controllers.ApprovalController{DB: config.DB}
// 	auditLogCtrl := &controllers.AuditLogController{DB: config.DB}
// 	accountCtrl := &controllers.AccountController{DB: config.DB}
// 	journalCtrl := &controllers.JournalController{DB: config.DB}
// 	productCtrl := &controllers.ProductController{DB: config.DB}
// 	categoryCtrl := &controllers.CategoryController{DB: config.DB}
// 	contactCtrl := &controllers.ContactController{DB: config.DB}
// 	purchaseCtrl := &controllers.PurchaseController{DB: config.DB}
// 	saleCtrl := &controllers.SaleController{DB: config.DB}
// 	reportCtrl := &controllers.ReportController{DB: config.DB}
// 	expenseCtrl := &controllers.ExpenseController{DB: config.DB}
// 	settingCtrl := &controllers.SettingController{DB: config.DB}
// 	assetCtrl := &controllers.FixedAssetController{DB: config.DB}
// 	warehouseCtrl := &controllers.WarehouseController{DB: config.DB}
// 	inventoryCtrl := &controllers.InventoryController{DB: config.DB}
// 	payrollCtrl := &controllers.PayrollController{DB: config.DB}
// 	profileCtrl := &controllers.ProfileController{DB: config.DB}
// 	faqCtrl := &controllers.FAQController{DB: config.DB}

// 	// 4. Root Welcome Page
// 	app.GET("/", func(c *gin.Context) {
// 		c.HTML(http.StatusOK, "welcome.tmpl", gin.H{
// 			"title": "Welcome to Go ERP Backend",
// 		})
// 	})

// 	// === RUTE TERBUKA (TIDAK BUTUH LOGIN) ===
// 	authRoutes := app.Group("/api/auth")
// 	{
// 		authRoutes.POST("/login", authCtrl.Login)
// 		authRoutes.POST("/register", authCtrl.Register)
// 	}
// 	// Alias kompatibilitas Mobile (/api/login & /api/register)
// 	app.POST("/api/login", authCtrl.Login)
// 	app.POST("/api/register", authCtrl.Register)

// 	// === RUTE TERLINDUNGI (WAJIB BEARER JWT) ===
// 	api := app.Group("/api")
// 	api.Use(middleware.JWTAuthMiddleware())
// 	{
// 		api.GET("/ping", func(c *gin.Context) {
// 			c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Backend Go berjalan di Vercel!"})
// 		})

// 		// --- Auth Session ---
// 		api.GET("/auth/me", authCtrl.Me)
// 		api.POST("/auth/logout", authCtrl.Logout)
// 		api.POST("/logout", authCtrl.Logout) // Alias Mobile

// 		// --- Dashboard, Notifikasi & Kalender ---
// 		api.GET("/dashboard", dashboardCtrl.GetDashboard)
// 		api.GET("/global-notifications", dashboardCtrl.GlobalNotifications)
// 		api.GET("/calendar/feed.ics", dashboardCtrl.CalendarFeed)

// 		// --- Pusat Persetujuan (Approvals) ---
// 		api.GET("/approvals", approvalCtrl.GetPendingApprovals)
// 		api.POST("/approvals/:type/:id/approve", approvalCtrl.Approve)
// 		api.POST("/approvals/:type/:id/reject", approvalCtrl.Reject)

// 		// --- Penjualan (Sales) — Statis di atas :id ---
// 		api.GET("/sales", saleCtrl.GetSales)
// 		api.POST("/sales", saleCtrl.CreateSale)
// 		api.GET("/sales/overview", saleCtrl.GetSalesOverview)
// 		api.GET("/sales/deliveries", saleCtrl.ShowDeliveries)
// 		api.POST("/sales/deliveries", saleCtrl.Deliver)
// 		api.PUT("/sales/deliveries/:id", saleCtrl.UpdateDelivery)
// 		api.DELETE("/sales/deliveries/:id", saleCtrl.DestroyDelivery)
// 		api.POST("/sales/deliveries/:id/return", saleCtrl.ReturnDelivery)
// 		api.GET("/sales/invoices", saleCtrl.ShowInvoices)
// 		api.PUT("/sales/payments/:paymentId", saleCtrl.UpdatePayment)
// 		api.DELETE("/sales/payments/:paymentId", saleCtrl.DestroyPayment)
// 		api.GET("/sales/aging", saleCtrl.GetReceivableAging)
// 		api.GET("/sales/efaktur", saleCtrl.ExportEfaktur)
// 		api.GET("/sales/:id", saleCtrl.ShowSale)
// 		api.PUT("/sales/:id", saleCtrl.UpdateSale)
// 		api.DELETE("/sales/:id", saleCtrl.DeleteSale)
// 		api.POST("/sales/:id/deliver", saleCtrl.DeliverSale)
// 		api.PUT("/sales/:id/deliver", saleCtrl.DeliverSale) // Alias lama
// 		api.POST("/sales/:id/invoice", saleCtrl.CreateInvoice)
// 		api.PUT("/sales/:id/invoice", saleCtrl.CreateInvoice) // Alias lama
// 		api.POST("/sales/:id/approve", saleCtrl.ApproveSale)
// 		api.POST("/sales/:id/reject", saleCtrl.RejectSale)
// 		api.POST("/sales/:id/return", saleCtrl.ProcessReturn)
// 		api.POST("/sales/:id/convert", saleCtrl.ConvertToSO)

// 		// --- Pembelian (Purchases) — Statis di atas :id ---
// 		api.GET("/purchases", purchaseCtrl.GetPurchases)
// 		api.POST("/purchases", purchaseCtrl.CreatePurchase)
// 		api.GET("/purchases/overview", purchaseCtrl.GetPurchasesOverview)
// 		api.GET("/purchases/deliveries", purchaseCtrl.ShowDeliveries)
// 		api.GET("/purchases/bills", purchaseCtrl.ShowBills)
// 		api.PUT("/purchases/payments/:paymentId", purchaseCtrl.UpdatePayment)
// 		api.DELETE("/purchases/payments/:paymentId", purchaseCtrl.DestroyPayment)
// 		api.GET("/purchases/aging", purchaseCtrl.GetPayableAging)
// 		api.GET("/purchases/:id", purchaseCtrl.ShowPurchase)
// 		api.PUT("/purchases/:id", purchaseCtrl.UpdatePurchase)
// 		api.DELETE("/purchases/:id", purchaseCtrl.DeletePurchase)
// 		api.POST("/purchases/:id/receive", purchaseCtrl.ReceivePurchase)
// 		api.PUT("/purchases/:id/receive", purchaseCtrl.ReceivePurchase) // Alias lama
// 		api.DELETE("/purchases/:id/receive", purchaseCtrl.CancelReceive)
// 		api.PUT("/purchases/:id/delivery", purchaseCtrl.UpdateDelivery)
// 		api.POST("/purchases/:id/bill", purchaseCtrl.CreateBill)
// 		api.PUT("/purchases/:id/bill", purchaseCtrl.CreateBill) // Alias lama
// 		api.POST("/purchases/:id/approve", purchaseCtrl.ApprovePurchase)
// 		api.POST("/purchases/:id/reject", purchaseCtrl.RejectPurchase)
// 		api.POST("/purchases/:id/return", purchaseCtrl.ProcessReturn)
// 		api.POST("/purchases/:id/convert", purchaseCtrl.ConvertToPO)

// 		// --- Biaya & KBD (Expenses) — Statis di atas :id ---
// 		api.GET("/expenses", expenseCtrl.GetExpenses)
// 		api.POST("/expenses", expenseCtrl.CreateExpense)
// 		api.POST("/expenses/pay-kbd", expenseCtrl.PayByKbd)
// 		api.POST("/expenses/reimbursement", expenseCtrl.CreateReimbursement)
// 		api.POST("/expenses/upload-proof-kbd", expenseCtrl.UploadProofByKbd)
// 		api.GET("/expenses/export-kbd", expenseCtrl.ExportKbd)
// 		api.POST("/expenses/:id/pay", expenseCtrl.PayExpense)
// 		api.POST("/expenses/:id/upload-proof", expenseCtrl.UploadProof)
// 		api.PUT("/expenses/:id", expenseCtrl.UpdateExpense)
// 		api.DELETE("/expenses/:id", expenseCtrl.DeleteExpense)

// 		// --- Produk & Kartu Stok (Products) — Statis di atas :id ---
// 		api.GET("/products/export", productCtrl.ExportProducts)
// 		api.GET("/products", productCtrl.GetProducts)
// 		api.POST("/products", productCtrl.CreateProduct)
// 		api.GET("/products/:id", productCtrl.GetProductDetail)
// 		api.PUT("/products/:id", productCtrl.UpdateProduct)
// 		api.POST("/products/:id", productCtrl.UpdateProduct) // Kompatibilitas multipart/form-data
// 		api.DELETE("/products/:id", productCtrl.DeleteProduct)
// 		api.GET("/products/:id/export-ledger", productCtrl.ExportLedger)

// 		// --- Inventori (Inventory) — Statis di atas :id ---
// 		api.GET("/inventory/dashboard", inventoryCtrl.Dashboard)
// 		api.GET("/inventory/current-stock", inventoryCtrl.GetCurrentStock)
// 		api.GET("/inventory/stock-in", inventoryCtrl.StockInIndex)
// 		api.POST("/inventory/stock-in", inventoryCtrl.StockIn)
// 		api.GET("/inventory/stock-out", inventoryCtrl.StockOutIndex)
// 		api.POST("/inventory/stock-out", inventoryCtrl.StockOut)
// 		api.GET("/inventory/report", inventoryCtrl.Report)
// 		api.GET("/inventory/report/export", inventoryCtrl.ExportReport)
// 		api.POST("/inventory/adjust", inventoryCtrl.AdjustStock)
// 		api.POST("/inventory/transfer", inventoryCtrl.TransferStock)
// 		api.GET("/inventory/adjustments", inventoryCtrl.GetAdjustments) // Alias lama
// 		api.GET("/inventory", inventoryCtrl.GetAdjustments)
// 		api.POST("/inventory/:id/approve", inventoryCtrl.ApproveAdjustment)
// 		api.PUT("/inventory/:id", inventoryCtrl.UpdateAdjustment)
// 		api.DELETE("/inventory/:id", inventoryCtrl.DeleteAdjustment)

// 		// --- Gudang (Warehouses) ---
// 		api.GET("/warehouses", warehouseCtrl.GetWarehouses)
// 		api.POST("/warehouses", warehouseCtrl.CreateWarehouse)
// 		api.PUT("/warehouses/:id", warehouseCtrl.UpdateWarehouse)
// 		api.DELETE("/warehouses/:id", warehouseCtrl.DeleteWarehouse)

// 		// --- Aset Tetap (Fixed Assets) — Statis di atas :id ---
// 		api.GET("/fixed-assets/export", assetCtrl.ExportAssets)
// 		api.GET("/fixed-assets", assetCtrl.GetAssets)
// 		api.POST("/fixed-assets", assetCtrl.CreateAsset)
// 		api.POST("/fixed-assets/depreciate-all", assetCtrl.DepreciateAll)
// 		api.POST("/fixed-assets/:id/depreciate", assetCtrl.DepreciateAsset)
// 		api.PUT("/fixed-assets/:id/depreciate", assetCtrl.DepreciateAsset) // Alias lama

// 		// --- Kas, Bank & Jurnal (Journals) — Statis di atas :id ---
// 		api.GET("/banks", accountCtrl.GetBanks)
// 		api.GET("/journals/export", journalCtrl.ExportJournals)
// 		api.GET("/journals/ledger", journalCtrl.GetGeneralLedger)
// 		api.GET("/journals/reconciliation", journalCtrl.GetReconciliation)
// 		api.POST("/journals/reconciliation/save", journalCtrl.SaveReconciliation)
// 		api.POST("/journals/reconciliation/adjust", journalCtrl.ReconciliationAdjust)
// 		api.GET("/journals/memorial", journalCtrl.MemorialIndex)
// 		api.GET("/journals/mutations", journalCtrl.GetBankMutations) // Alias lama
// 		api.GET("/journals", journalCtrl.GetBankMutations)
// 		api.POST("/journals", journalCtrl.CreateJournal)
// 		api.PUT("/journals/:id", journalCtrl.UpdateJournal)
// 		api.DELETE("/journals/:id", journalCtrl.DeleteJournal)

// 		// --- Chart of Accounts (Accounts) ---
// 		api.GET("/accounts/export", accountCtrl.ExportAccounts)
// 		api.GET("/accounts", accountCtrl.GetChartOfAccounts)
// 		api.GET("/accounts/:code/activities", accountCtrl.GetAccountActivities)
// 		api.POST("/accounts", accountCtrl.CreateAccount)
// 		api.PUT("/accounts/:code", accountCtrl.UpdateAccount)
// 		api.DELETE("/accounts/:code", accountCtrl.DeleteAccount)
// 		api.POST("/accounts/:code/toggle-report-exclude", accountCtrl.ToggleReportExclude)

// 		// --- Kontak (Contacts) — Statis di atas :id ---
// 		api.GET("/contacts/export", contactCtrl.ExportContacts)
// 		api.GET("/contacts", contactCtrl.GetContacts)
// 		api.POST("/contacts", contactCtrl.CreateContact)
// 		api.PUT("/contacts/:id", contactCtrl.UpdateContact)
// 		api.DELETE("/contacts/:id", contactCtrl.DeleteContact)

// 		// --- Kategori (Categories) ---
// 		api.GET("/categories", categoryCtrl.GetCategories)
// 		api.POST("/categories", categoryCtrl.CreateCategory)
// 		api.PUT("/categories/:id", categoryCtrl.UpdateCategory)
// 		api.DELETE("/categories/:id", categoryCtrl.DeleteCategory)

// 		// --- Penggajian (Payroll) ---
// 		api.GET("/payroll", payrollCtrl.GetPayrollOverview)
// 		api.POST("/payroll/employees", payrollCtrl.StoreEmployee)
// 		api.PUT("/payroll/employees/:id", payrollCtrl.UpdateEmployee)
// 		api.DELETE("/payroll/employees/:id", payrollCtrl.DestroyEmployee)
// 		api.POST("/payroll/process", payrollCtrl.ProcessPayroll)
// 		api.GET("/payroll/:id/slip/:employee_id", payrollCtrl.GetPayrollSlip)

// 		// --- Laporan Keuangan (Reports) ---
// 		api.GET("/reports/export", reportCtrl.ExportReport)
// 		api.GET("/reports", reportCtrl.GetFinancialReport)

// 		// --- Activity / Audit Logs ---
// 		api.GET("/audit-logs", auditLogCtrl.Index)

// 		// --- Pengaturan & RBAC (Settings) ---
// 		api.GET("/settings", settingCtrl.GetSettings)
// 		api.PUT("/settings", settingCtrl.UpdateSettings)
// 		api.GET("/settings/roles", settingCtrl.GetRolePermissions)
// 		api.PUT("/settings/roles", settingCtrl.UpdateRolePermissions)
// 		api.GET("/settings/users", settingCtrl.GetUsers)
// 		api.PUT("/settings/users/:id", settingCtrl.UpdateUserRole)
// 		api.DELETE("/settings/users/:id", settingCtrl.DeleteUser)

// 		// --- FAQ ---
// 		api.GET("/faqs", faqCtrl.GetFAQs)
// 		api.POST("/faqs", faqCtrl.CreateFAQ)
// 		api.PUT("/faqs/:id", faqCtrl.UpdateFAQ)
// 		api.DELETE("/faqs/:id", faqCtrl.DeleteFAQ)

// 		// --- Profil Pengguna ---
// 		api.GET("/profile", profileCtrl.GetProfile)
// 		api.PUT("/profile", profileCtrl.UpdateProfile)
// 		api.PUT("/profile/update", profileCtrl.UpdateProfile) // Alias Mobile
// 	}
// }

// // Handler adalah Entry Point Vercel Serverless
// func Handler(w http.ResponseWriter, r *http.Request) {
// 	initOnce.Do(func() {
// 		setupApp()
// 	})

// 	app.ServeHTTP(w, r)
// }

// api/index.go
package api

import (
	"embed"
	"html/template"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"

	"accounting-be/config"
	"accounting-be/controllers"
	"accounting-be/middleware"
)

//go:embed templates/*
var tmplFS embed.FS

var app *gin.Engine
var initOnce sync.Once

func setupApp() {
	// 1. Inisialisasi Database MySQL secara tertunda
	config.ConnectDatabase()

	gin.SetMode(gin.ReleaseMode)
	app = gin.Default()

	// CORS Middleware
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

	// 2. Setup Template & Static Uploads
	templ := template.Must(template.New("").ParseFS(tmplFS, "templates/*.tmpl"))
	app.SetHTMLTemplate(templ)
	app.Static("/uploads", "./uploads")

	// 3. Inisialisasi Controller (pointer agar mutex/cache tidak ter-copy)
	authCtrl := &controllers.AuthController{DB: config.DB}
	dashboardCtrl := &controllers.DashboardController{DB: config.DB}
	approvalCtrl := &controllers.ApprovalController{DB: config.DB}
	auditLogCtrl := &controllers.AuditLogController{DB: config.DB}
	accountCtrl := &controllers.AccountController{DB: config.DB}
	journalCtrl := &controllers.JournalController{DB: config.DB}
	productCtrl := &controllers.ProductController{DB: config.DB}
	categoryCtrl := &controllers.CategoryController{DB: config.DB}
	contactCtrl := &controllers.ContactController{DB: config.DB}
	purchaseCtrl := &controllers.PurchaseController{DB: config.DB}
	saleCtrl := &controllers.SaleController{DB: config.DB}
	reportCtrl := &controllers.ReportController{DB: config.DB}
	expenseCtrl := &controllers.ExpenseController{DB: config.DB}
	settingCtrl := &controllers.SettingController{DB: config.DB}
	assetCtrl := &controllers.FixedAssetController{DB: config.DB}
	warehouseCtrl := &controllers.WarehouseController{DB: config.DB}
	inventoryCtrl := &controllers.InventoryController{DB: config.DB}
	payrollCtrl := &controllers.PayrollController{DB: config.DB}
	profileCtrl := &controllers.ProfileController{DB: config.DB}
	faqCtrl := &controllers.FAQController{DB: config.DB}
	workspaceCtrl := &controllers.WorkspaceController{DB: config.DB}

	// 4. Root Welcome Page
	app.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "welcome.tmpl", gin.H{
			"title": "Welcome to Go ERP Backend",
		})
	})

	// === RUTE TERBUKA (TIDAK BUTUH LOGIN) ===
	authRoutes := app.Group("/api/auth")
	{
		authRoutes.POST("/login", authCtrl.Login)
		authRoutes.POST("/register", authCtrl.Register)
	}
	app.POST("/api/login", authCtrl.Login)
	app.POST("/api/register", authCtrl.Register)

	// === RUTE TERLINDUNGI (WAJIB BEARER JWT) ===
	api := app.Group("/api")
	api.Use(middleware.JWTAuthMiddleware())
	{
		api.GET("/ping", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Backend Go berjalan di Vercel!"})
		})

		// --- Auth Session ---
		api.GET("/auth/me", authCtrl.Me)
		api.POST("/auth/logout", authCtrl.Logout)
		api.POST("/logout", authCtrl.Logout)

		// --- Dashboard, Notifikasi & Kalender ---
		api.GET("/dashboard", dashboardCtrl.GetDashboard)
		api.GET("/global-notifications", dashboardCtrl.GlobalNotifications)
		api.GET("/calendar/feed.ics", dashboardCtrl.CalendarFeed)

		// --- Pusat Persetujuan (Approvals) ---
		api.GET("/approvals", approvalCtrl.GetPendingApprovals)
		api.POST("/approvals/:type/:id/approve", approvalCtrl.Approve)
		api.POST("/approvals/:type/:id/reject", approvalCtrl.Reject)

		// --- Penjualan (Sales) — Disatukan agar bebas konflik Radix Tree ---
		api.GET("/sales", saleCtrl.GetSales)
		api.POST("/sales", saleCtrl.CreateSale)
		api.GET("/sales/:id", func(c *gin.Context) {
			switch c.Param("id") {
			case "overview":
				saleCtrl.GetSalesOverview(c)
			case "deliveries":
				saleCtrl.ShowDeliveries(c)
			case "invoices":
				saleCtrl.ShowInvoices(c)
			case "aging":
				saleCtrl.GetReceivableAging(c)
			case "efaktur":
				saleCtrl.ExportEfaktur(c)
			default:
				saleCtrl.ShowSale(c)
			}
		})
		api.POST("/sales/:id", func(c *gin.Context) {
			if c.Param("id") == "deliveries" {
				saleCtrl.Deliver(c)
				return
			}
			c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Endpoint tidak ditemukan."})
		})
		api.PUT("/sales/:id", saleCtrl.UpdateSale)
		api.DELETE("/sales/:id", saleCtrl.DeleteSale)
		api.POST("/sales/:id/:action", func(c *gin.Context) {
			switch c.Param("action") {
			case "deliver":
				saleCtrl.DeliverSale(c)
			case "invoice":
				saleCtrl.CreateInvoice(c)
			case "approve":
				saleCtrl.ApproveSale(c)
			case "reject":
				saleCtrl.RejectSale(c)
			case "return":
				saleCtrl.ProcessReturn(c)
			case "convert":
				saleCtrl.ConvertToSO(c)
			default:
				c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Endpoint tidak ditemukan."})
			}
		})
		api.PUT("/sales/:id/:subId", func(c *gin.Context) {
			switch c.Param("id") {
			// case "deliveries":
			// 	c.Params = append(c.Params, gin.Param{Key: "id", Value: c.Param("subId")})
			// 	saleCtrl.UpdateDelivery(c)

			case "deliveries":
				c.Params = gin.Params{{Key: "id", Value: c.Param("subId")}}
				saleCtrl.UpdateDelivery(c)

			// case "payments":
			// 	c.Params = append(c.Params, gin.Param{Key: "paymentId", Value: c.Param("subId")})
			// 	saleCtrl.UpdatePayment(c)

			case "payments":
				c.Params = gin.Params{{Key: "paymentId", Value: c.Param("subId")}}
				saleCtrl.UpdatePayment(c)
			default:
				switch c.Param("subId") {
				case "deliver":
					saleCtrl.DeliverSale(c)
				case "invoice":
					saleCtrl.CreateInvoice(c)
				default:
					c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Endpoint tidak ditemukan."})
				}
			}
		})
		api.DELETE("/sales/:id/:subId", func(c *gin.Context) {
			switch c.Param("id") {
			// case "deliveries":
			// 	c.Params = append(c.Params, gin.Param{Key: "id", Value: c.Param("subId")})
			// 	saleCtrl.DestroyDelivery(c)

			case "deliveries":
				c.Params = gin.Params{{Key: "id", Value: c.Param("subId")}}
				saleCtrl.UpdateDelivery(c)
			// case "payments":
			// 	c.Params = append(c.Params, gin.Param{Key: "paymentId", Value: c.Param("subId")})
			// 	saleCtrl.DestroyPayment(c)

			case "payments":
				c.Params = gin.Params{{Key: "paymentId", Value: c.Param("subId")}}
				saleCtrl.UpdatePayment(c)
			default:
				c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Endpoint tidak ditemukan."})
			}
		})
		// api.POST("/sales/:id/:subId/return", func(c *gin.Context) {
		// 	if c.Param("id") == "deliveries" {
		// 		c.Params = append(c.Params, gin.Param{Key: "id", Value: c.Param("subId")})
		// 		saleCtrl.ReturnDelivery(c)
		// 		return
		// 	}
		// 	c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Endpoint tidak ditemukan."})
		// })

		api.POST("/sales/:id/:action/return", func(c *gin.Context) {
			if c.Param("id") == "deliveries" {
				c.Params = gin.Params{{Key: "id", Value: c.Param("action")}}
				saleCtrl.ReturnDelivery(c)
				return
			}
			c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Endpoint tidak ditemukan."})
		})

		// --- Pembelian (Purchases) — Disatukan agar bebas konflik Radix Tree ---
		api.GET("/purchases", purchaseCtrl.GetPurchases)
		api.POST("/purchases", purchaseCtrl.CreatePurchase)
		api.GET("/purchases/:id", func(c *gin.Context) {
			switch c.Param("id") {
			case "overview":
				purchaseCtrl.GetPurchasesOverview(c)
			case "deliveries":
				purchaseCtrl.ShowDeliveries(c)
			case "bills":
				purchaseCtrl.ShowBills(c)
			case "aging":
				purchaseCtrl.GetPayableAging(c)
			default:
				purchaseCtrl.ShowPurchase(c)
			}
		})
		api.PUT("/purchases/:id", purchaseCtrl.UpdatePurchase)
		api.DELETE("/purchases/:id", purchaseCtrl.DeletePurchase)
		api.POST("/purchases/:id/:action", func(c *gin.Context) {
			switch c.Param("action") {
			case "receive":
				purchaseCtrl.ReceivePurchase(c)
			case "bill":
				purchaseCtrl.CreateBill(c)
			case "approve":
				purchaseCtrl.ApprovePurchase(c)
			case "reject":
				purchaseCtrl.RejectPurchase(c)
			case "return":
				purchaseCtrl.ProcessReturn(c)
			case "convert":
				purchaseCtrl.ConvertToPO(c)
			default:
				c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Endpoint tidak ditemukan."})
			}
		})
		api.PUT("/purchases/:id/:subId", func(c *gin.Context) {
			if c.Param("id") == "payments" {
				c.Params = append(c.Params, gin.Param{Key: "paymentId", Value: c.Param("subId")})
				purchaseCtrl.UpdatePayment(c)
				return
			}
			switch c.Param("subId") {
			case "receive":
				purchaseCtrl.ReceivePurchase(c)
			case "delivery":
				purchaseCtrl.UpdateDelivery(c)
			case "bill":
				purchaseCtrl.CreateBill(c)
			default:
				c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Endpoint tidak ditemukan."})
			}
		})
		api.DELETE("/purchases/:id/:subId", func(c *gin.Context) {
			if c.Param("id") == "payments" {
				c.Params = append(c.Params, gin.Param{Key: "paymentId", Value: c.Param("subId")})
				purchaseCtrl.DestroyPayment(c)
				return
			}
			if c.Param("subId") == "receive" {
				purchaseCtrl.CancelReceive(c)
				return
			}
			c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Endpoint tidak ditemukan."})
		})

		// --- Biaya & KBD (Expenses) — Disatukan agar bebas konflik Radix Tree ---
		api.GET("/expenses", expenseCtrl.GetExpenses)
		api.GET("/expenses/export-kbd", expenseCtrl.ExportKbd)
		api.POST("/expenses", expenseCtrl.CreateExpense)
		api.POST("/expenses/:id", func(c *gin.Context) {
			switch c.Param("id") {
			case "pay-kbd":
				expenseCtrl.PayByKbd(c)
			case "reimbursement":
				expenseCtrl.CreateReimbursement(c)
			case "upload-proof-kbd":
				expenseCtrl.UploadProofByKbd(c)
			default:
				c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Endpoint tidak ditemukan."})
			}
		})
		api.POST("/expenses/:id/:action", func(c *gin.Context) {
			switch c.Param("action") {
			case "pay":
				expenseCtrl.PayExpense(c)
			case "upload-proof":
				expenseCtrl.UploadProof(c)
			default:
				c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Endpoint tidak ditemukan."})
			}
		})
		api.PUT("/expenses/:id", expenseCtrl.UpdateExpense)
		api.DELETE("/expenses/:id", expenseCtrl.DeleteExpense)

		// --- Produk & Kartu Stok (Products) — Disatukan agar bebas konflik ---
		api.GET("/products", productCtrl.GetProducts)
		api.POST("/products", productCtrl.CreateProduct)
		api.GET("/products/:id", func(c *gin.Context) {
			if c.Param("id") == "export" {
				productCtrl.ExportProducts(c)
				return
			}
			productCtrl.GetProductDetail(c)
		})
		api.PUT("/products/:id", productCtrl.UpdateProduct)
		api.POST("/products/:id", productCtrl.UpdateProduct)
		api.DELETE("/products/:id", productCtrl.DeleteProduct)
		api.GET("/products/:id/export-ledger", productCtrl.ExportLedger)

		// --- Inventori (Inventory) — Disatukan agar bebas konflik ---
		api.GET("/inventory", inventoryCtrl.GetAdjustments)
		api.GET("/inventory/dashboard", inventoryCtrl.Dashboard)
		api.GET("/inventory/current-stock", inventoryCtrl.GetCurrentStock)
		api.GET("/inventory/stock-in", inventoryCtrl.StockInIndex)
		api.GET("/inventory/stock-out", inventoryCtrl.StockOutIndex)
		api.GET("/inventory/report", inventoryCtrl.Report)
		api.GET("/inventory/report/export", inventoryCtrl.ExportReport)
		api.GET("/inventory/adjustments", inventoryCtrl.GetAdjustments)
		api.POST("/inventory/:id", func(c *gin.Context) {
			switch c.Param("id") {
			case "stock-in":
				inventoryCtrl.StockIn(c)
			case "stock-out":
				inventoryCtrl.StockOut(c)
			case "adjust":
				inventoryCtrl.AdjustStock(c)
			case "transfer":
				inventoryCtrl.TransferStock(c)
			default:
				c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Endpoint tidak ditemukan."})
			}
		})
		api.POST("/inventory/:id/approve", inventoryCtrl.ApproveAdjustment)
		api.PUT("/inventory/:id", inventoryCtrl.UpdateAdjustment)
		api.DELETE("/inventory/:id", inventoryCtrl.DeleteAdjustment)

		// --- Gudang (Warehouses) ---
		api.GET("/warehouses", warehouseCtrl.GetWarehouses)
		api.POST("/warehouses", warehouseCtrl.CreateWarehouse)
		api.PUT("/warehouses/:id", warehouseCtrl.UpdateWarehouse)
		api.DELETE("/warehouses/:id", warehouseCtrl.DeleteWarehouse)

		// --- Aset Tetap (Fixed Assets) — Disatukan agar bebas konflik ---
		api.GET("/fixed-assets", assetCtrl.GetAssets)
		api.GET("/fixed-assets/export", assetCtrl.ExportAssets)
		api.POST("/fixed-assets", assetCtrl.CreateAsset)
		api.POST("/fixed-assets/:id", func(c *gin.Context) {
			if c.Param("id") == "depreciate-all" {
				assetCtrl.DepreciateAll(c)
				return
			}
			c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Endpoint tidak ditemukan."})
		})
		api.POST("/fixed-assets/:id/depreciate", assetCtrl.DepreciateAsset)
		api.PUT("/fixed-assets/:id/depreciate", assetCtrl.DepreciateAsset)

		// --- Kas, Bank & Jurnal (Journals) ---
		api.GET("/banks", accountCtrl.GetBanks)
		api.GET("/journals/export", journalCtrl.ExportJournals)
		api.GET("/journals/ledger", journalCtrl.GetGeneralLedger)
		api.GET("/journals/reconciliation", journalCtrl.GetReconciliation)
		api.POST("/journals/reconciliation/save", journalCtrl.SaveReconciliation)
		api.POST("/journals/reconciliation/adjust", journalCtrl.ReconciliationAdjust)
		api.GET("/journals/memorial", journalCtrl.MemorialIndex)
		api.GET("/journals/mutations", journalCtrl.GetBankMutations)
		api.GET("/journals", journalCtrl.GetBankMutations)
		api.POST("/journals", journalCtrl.CreateJournal)
		api.PUT("/journals/:id", journalCtrl.UpdateJournal)
		api.DELETE("/journals/:id", journalCtrl.DeleteJournal)

		// --- Chart of Accounts (Accounts) — Disatukan agar bebas konflik ---
		api.GET("/accounts", accountCtrl.GetChartOfAccounts)
		api.GET("/accounts/:code", func(c *gin.Context) {
			if c.Param("code") == "export" {
				accountCtrl.ExportAccounts(c)
				return
			}
			c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Endpoint tidak ditemukan."})
		})
		api.GET("/accounts/:code/activities", accountCtrl.GetAccountActivities)
		api.POST("/accounts", accountCtrl.CreateAccount)
		api.PUT("/accounts/:code", accountCtrl.UpdateAccount)
		api.DELETE("/accounts/:code", accountCtrl.DeleteAccount)
		api.POST("/accounts/:code/toggle-report-exclude", accountCtrl.ToggleReportExclude)

		// --- Kontak (Contacts) ---
		api.GET("/contacts/export", contactCtrl.ExportContacts)
		api.GET("/contacts", contactCtrl.GetContacts)
		api.POST("/contacts", contactCtrl.CreateContact)
		api.PUT("/contacts/:id", contactCtrl.UpdateContact)
		api.DELETE("/contacts/:id", contactCtrl.DeleteContact)

		// --- Kategori (Categories) ---
		api.GET("/categories", categoryCtrl.GetCategories)
		api.POST("/categories", categoryCtrl.CreateCategory)
		api.PUT("/categories/:id", categoryCtrl.UpdateCategory)
		api.DELETE("/categories/:id", categoryCtrl.DeleteCategory)

		// --- Penggajian (Payroll) ---
		api.GET("/payroll", payrollCtrl.GetPayrollOverview)
		api.POST("/payroll/employees", payrollCtrl.StoreEmployee)
		api.PUT("/payroll/employees/:id", payrollCtrl.UpdateEmployee)
		api.DELETE("/payroll/employees/:id", payrollCtrl.DestroyEmployee)
		api.POST("/payroll/process", payrollCtrl.ProcessPayroll)
		api.GET("/payroll/:id/slip/:employee_id", payrollCtrl.GetPayrollSlip)

		// --- Laporan Keuangan (Reports) ---
		api.GET("/reports/export", reportCtrl.ExportReport)
		api.GET("/reports", reportCtrl.GetFinancialReport)

		// --- Activity / Audit Logs ---
		api.GET("/audit-logs", auditLogCtrl.Index)

		// --- Pengaturan & RBAC (Settings) ---
		api.GET("/settings", settingCtrl.GetSettings)
		api.PUT("/settings", settingCtrl.UpdateSettings)
		api.GET("/settings/roles", settingCtrl.GetRolePermissions)
		api.PUT("/settings/roles", settingCtrl.UpdateRolePermissions)
		api.GET("/settings/users", settingCtrl.GetUsers)
		api.PUT("/settings/users/:id", settingCtrl.UpdateUserRole)
		api.DELETE("/settings/users/:id", settingCtrl.DeleteUser)

		// --- FAQ ---
		api.GET("/faqs", faqCtrl.GetFAQs)
		api.POST("/faqs", faqCtrl.CreateFAQ)
		api.PUT("/faqs/:id", faqCtrl.UpdateFAQ)
		api.DELETE("/faqs/:id", faqCtrl.DeleteFAQ)

		// --- Profil Pengguna ---
		api.GET("/profile", profileCtrl.GetProfile)
		api.PUT("/profile", profileCtrl.UpdateProfile)
		api.PUT("/profile/update", profileCtrl.UpdateProfile)

		// --- Workspace (Kanban / Trello) ---
		api.GET("/workspace/boards", workspaceCtrl.Index)
		api.POST("/workspace/boards", workspaceCtrl.StoreBoard)
		api.PUT("/workspace/boards/:id", workspaceCtrl.UpdateBoard)
		api.DELETE("/workspace/boards/:id", workspaceCtrl.DestroyBoard)
		api.GET("/workspace/boards/:id/activities", workspaceCtrl.Activities)
		api.POST("/workspace/boards/:id/:action", func(c *gin.Context) {
			switch c.Param("action") {
			case "presence":
				workspaceCtrl.Heartbeat(c)
			case "leave":
				workspaceCtrl.LeavePresence(c)
			case "lists":
				workspaceCtrl.StoreList(c)
			default:
				c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Endpoint tidak ditemukan."})
			}
		})

		api.PUT("/workspace/lists/:id", workspaceCtrl.UpdateList)
		api.DELETE("/workspace/lists/:id", workspaceCtrl.DestroyList)
		api.POST("/workspace/lists/:id", func(c *gin.Context) {
			if c.Param("id") == "reorder" {
				workspaceCtrl.ReorderLists(c)
				return
			}
			c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Endpoint tidak ditemukan."})
		})
		api.POST("/workspace/lists/:id/:action", func(c *gin.Context) {
			switch c.Param("action") {
			case "cards":
				workspaceCtrl.StoreCard(c)
			case "copy":
				workspaceCtrl.CopyList(c)
			case "move":
				workspaceCtrl.MoveList(c)
			case "move-all-cards":
				workspaceCtrl.MoveAllCards(c)
			case "sort":
				workspaceCtrl.SortListCards(c)
			case "pin":
				workspaceCtrl.TogglePinList(c)
			case "watch":
				workspaceCtrl.ToggleWatchList(c)
			case "automation":
				workspaceCtrl.SaveListAutomation(c)
			case "archive":
				workspaceCtrl.ArchiveList(c)
			case "restore":
				workspaceCtrl.RestoreList(c)
			case "archive-all-cards":
				workspaceCtrl.ArchiveAllCards(c)
			default:
				c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Endpoint tidak ditemukan."})
			}
		})

		api.PUT("/workspace/cards/:id", workspaceCtrl.UpdateCard)
		api.DELETE("/workspace/cards/:id", workspaceCtrl.DestroyCard)
		api.POST("/workspace/cards/:id/:action", func(c *gin.Context) {
			switch c.Param("action") {
			case "move":
				workspaceCtrl.MoveCard(c)
			case "restore":
				workspaceCtrl.RestoreCard(c)
			case "attachments":
				workspaceCtrl.UploadAttachment(c)
			case "links":
				workspaceCtrl.StoreLinkAttachment(c)
			case "checklists":
				workspaceCtrl.StoreChecklist(c)
			case "comments":
				workspaceCtrl.StoreComment(c)
			default:
				c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Endpoint tidak ditemukan."})
			}
		})

		api.DELETE("/workspace/attachments/:id", workspaceCtrl.DestroyAttachment)
		api.PUT("/workspace/checklists/:id", workspaceCtrl.UpdateChecklist)
		api.DELETE("/workspace/checklists/:id", workspaceCtrl.DestroyChecklist)
		api.DELETE("/workspace/comments/:id", workspaceCtrl.DestroyComment)
	}
}

// Handler adalah Entry Point Vercel Serverless
func Handler(w http.ResponseWriter, r *http.Request) {
	initOnce.Do(func() {
		setupApp()
	})

	app.ServeHTTP(w, r)
}
