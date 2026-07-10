package main

import (
	"log"

	"gestir/db"
	"gestir/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	log.Println("جاري بدء تشغيل برنامج البركة المحاسبي وإدارة المخازن...")

	// 1. تهيئة قاعدة البيانات والاتصال بـ PostgreSQL
	if err := db.InitDB(); err != nil {
		log.Fatalf("فشل تهيئة قاعدة البيانات: %v", err)
	}
	defer db.DB.Close()

	// 2. إعداد مشغل Gin
	r := gin.Default()

	// 3. تقديم الملفات الساكنة (CSS, JS, إلخ)
	r.Static("/static", "./static")

	// 4. إعداد مسارات لوحة التحكم الرئيسية
	r.GET("/", handlers.DashboardHandler)

	// 5. مسارات المنتجات والمستودعات
	r.GET("/products", handlers.ProductsHandler)
	r.POST("/products/create", handlers.CreateProductHandler)
	r.POST("/products/update", handlers.UpdateProductHandler)
	r.POST("/products/adjust-stock", handlers.AdjustStockHandler)
	r.GET("/products/delete/:id", handlers.DeleteProductHandler)
	r.POST("/categories/create", handlers.CreateCategoryHandler)

	// 6. مسارات الفواتير (مبيعات ومشتريات)
	r.GET("/invoices/:type", handlers.InvoicesHandler)
	r.GET("/invoices/:type/new", handlers.NewInvoiceHandler)
	r.POST("/invoices/create", handlers.CreateInvoiceHandler)
	r.GET("/invoices/view/:id", handlers.ViewInvoiceHandler)

	// 7. مسارات المصروفات وسندات الصرف
	r.GET("/expenses", handlers.ExpensesHandler)
	r.POST("/expenses/create", handlers.CreateExpenseHandler)
	r.POST("/expenses/update", handlers.UpdateExpenseHandler)

	// 8. مسارات جهات الاتصال (العملاء والموردين)
	r.GET("/contacts", handlers.ContactsHandler)
	r.POST("/contacts/create", handlers.CreateContactHandler)
	r.POST("/contacts/update", handlers.UpdateContactHandler)

	// 9. مسارات التقارير المالية والحسابات
	r.GET("/accounts", handlers.ChartOfAccountsHandler)
	r.GET("/accounts/journal", handlers.JournalHandler)
	r.GET("/reports", handlers.IncomeStatementHandler)
	r.GET("/reports/income-statement", handlers.IncomeStatementHandler)
	r.GET("/reports/ledger", handlers.LedgerHandler)

	// 10. مسارات إعدادات الشركة
	r.GET("/settings", handlers.SettingsHandler)
	r.POST("/settings/update", handlers.UpdateSettingsHandler)

	// 11. تشغيل التطبيق على المنفذ 8080
	log.Println("البرنامج جاهز ويعمل على العنوان: http://localhost:8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("فشل تشغيل خادم الويب: %v", err)
	}
}
