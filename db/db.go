package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/lib/pq"
)

var DB *sql.DB

// InitDB يهيئ الاتصال بقاعدة بيانات Postgres وينشئ الجداول والبيانات الأساسية
func InitDB() error {
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		// قيمة افتراضية للتطوير المحلي
		connStr = "postgres://postgres:postgres@localhost:5432/gestir?sslmode=disable"
	}

	var err error
	for i := 0; i < 15; i++ {
		DB, err = sql.Open("postgres", connStr)
		if err == nil {
			err = DB.Ping()
			if err == nil {
				break
			}
		}
		log.Printf("انتظار قاعدة البيانات للبدء... المحاولة %d/15. الخطأ: %v", i+1, err)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		return fmt.Errorf("لا يمكن الاتصال بقاعدة البيانات (Ping) بعد 15 محاولة: %v", err)
	}

	log.Println("تم الاتصال بقاعدة البيانات بنجاح")

	// إنشاء الجداول
	if err := createTables(); err != nil {
		return fmt.Errorf("خطأ في إنشاء الجداول: %v", err)
	}

	// تغذية البيانات الافتراضية
	if err := seedInitialData(); err != nil {
		return fmt.Errorf("خطأ في تغذية البيانات الافتراضية: %v", err)
	}

	// تحديث العملة الافتراضية في قاعدة البيانات إذا كانت ر.س
	_, _ = DB.Exec("UPDATE company_settings SET currency = 'د.م.' WHERE currency = 'ر.س'")

	return nil
}

func createTables() error {
	queries := []string{
		// 1. إعدادات الشركة
		`CREATE TABLE IF NOT EXISTS company_settings (
			id SERIAL PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			address TEXT,
			phone VARCHAR(50),
			email VARCHAR(100),
			tax_id VARCHAR(100),
			currency VARCHAR(50) DEFAULT 'د.م.',
			logo_url TEXT,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);`,

		// 2. تصنيفات المنتجات
		`CREATE TABLE IF NOT EXISTS categories (
			id SERIAL PRIMARY KEY,
			name VARCHAR(255) NOT NULL UNIQUE,
			description TEXT,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);`,

		// 3. المنتجات
		`CREATE TABLE IF NOT EXISTS products (
			id SERIAL PRIMARY KEY,
			sku VARCHAR(100) NOT NULL UNIQUE,
			name VARCHAR(255) NOT NULL,
			category_id INT REFERENCES categories(id) ON DELETE SET NULL,
			description TEXT,
			purchase_price DOUBLE PRECISION DEFAULT 0.0,
			selling_price DOUBLE PRECISION DEFAULT 0.0,
			stock_quantity DOUBLE PRECISION DEFAULT 0.0,
			min_stock_level DOUBLE PRECISION DEFAULT 0.0,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);`,

		// 4. تعديلات المخزون اليدوية
		`CREATE TABLE IF NOT EXISTS stock_adjustments (
			id SERIAL PRIMARY KEY,
			product_id INT NOT NULL REFERENCES products(id) ON DELETE CASCADE,
			type VARCHAR(10) NOT NULL, -- IN, OUT, SET
			quantity DOUBLE PRECISION NOT NULL,
			reason TEXT,
			adjusted_by VARCHAR(100),
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);`,

		// 5. جهات الاتصال (عملاء وموردين)
		`CREATE TABLE IF NOT EXISTS contacts (
			id SERIAL PRIMARY KEY,
			type VARCHAR(20) NOT NULL, -- CUSTOMER, SUPPLIER
			name VARCHAR(255) NOT NULL,
			phone VARCHAR(50),
			email VARCHAR(100),
			address TEXT,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);`,

		// 6. الفواتير
		`CREATE TABLE IF NOT EXISTS invoices (
			id SERIAL PRIMARY KEY,
			invoice_number VARCHAR(100) NOT NULL UNIQUE,
			type VARCHAR(20) NOT NULL, -- SALES, PURCHASE
			entity_id INT NOT NULL REFERENCES contacts(id),
			date DATE NOT NULL,
			subtotal DOUBLE PRECISION DEFAULT 0.0,
			tax_rate DOUBLE PRECISION DEFAULT 0.0,
			tax_amount DOUBLE PRECISION DEFAULT 0.0,
			discount DOUBLE PRECISION DEFAULT 0.0,
			total DOUBLE PRECISION DEFAULT 0.0,
			status VARCHAR(20) NOT NULL, -- PAID, PARTIAL, UNPAID
			payment_method VARCHAR(20) NOT NULL, -- CASH, BANK_TRANSFER, CREDIT
			notes TEXT,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);`,

		// 7. بنود الفواتير
		`CREATE TABLE IF NOT EXISTS invoice_items (
			id SERIAL PRIMARY KEY,
			invoice_id INT NOT NULL REFERENCES invoices(id) ON DELETE CASCADE,
			product_id INT NOT NULL REFERENCES products(id),
			quantity DOUBLE PRECISION NOT NULL,
			unit_price DOUBLE PRECISION NOT NULL,
			total DOUBLE PRECISION NOT NULL
		);`,

		// 8. شجرة الحسابات المحاسبية
		`CREATE TABLE IF NOT EXISTS accounts (
			id SERIAL PRIMARY KEY,
			code VARCHAR(50) NOT NULL UNIQUE,
			name VARCHAR(255) NOT NULL,
			type VARCHAR(50) NOT NULL, -- ASSET, LIABILITY, EQUITY, REVENUE, EXPENSE
			balance DOUBLE PRECISION DEFAULT 0.0,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);`,

		// 9. قيود اليومية المحاسبية
		`CREATE TABLE IF NOT EXISTS transactions (
			id SERIAL PRIMARY KEY,
			reference VARCHAR(100) NOT NULL,
			date DATE NOT NULL,
			description TEXT,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);`,

		// 10. تفاصيل القيود المحاسبية (المدين والدائن)
		`CREATE TABLE IF NOT EXISTS transaction_lines (
			id SERIAL PRIMARY KEY,
			transaction_id INT NOT NULL REFERENCES transactions(id) ON DELETE CASCADE,
			account_id INT NOT NULL REFERENCES accounts(id),
			debit DOUBLE PRECISION DEFAULT 0.0,
			credit DOUBLE PRECISION DEFAULT 0.0
		);`,

		// 11. المصروفات العامة
		`CREATE TABLE IF NOT EXISTS expenses (
			id SERIAL PRIMARY KEY,
			account_id INT NOT NULL REFERENCES accounts(id),
			payment_source VARCHAR(20) NOT NULL, -- CASH, BANK
			amount DOUBLE PRECISION NOT NULL,
			description TEXT,
			date DATE NOT NULL,
			created_by VARCHAR(100),
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);`,
	}

	for _, q := range queries {
		if _, err := DB.Exec(q); err != nil {
			return fmt.Errorf("خطأ في تشغيل الاستعلام: %s \nالخطأ: %v", q, err)
		}
	}
	return nil
}

func seedInitialData() error {
	// 1. التحقق من وجود إعدادات الشركة
	var count int
	err := DB.QueryRow("SELECT COUNT(*) FROM company_settings").Scan(&count)
	if err != nil {
		return err
	}
	if count == 0 {
		_, err = DB.Exec(`INSERT INTO company_settings (name, address, phone, email, tax_id, currency) 
			VALUES ($1, $2, $3, $4, $5, $6)`,
			"شركة البركة للتجارة والتوزيع",
			"المغرب، الدار البيضاء",
			"+212 522 000 000",
			"info@albarakah.ma",
			"12345678",
			"د.م.",
		)
		if err != nil {
			return fmt.Errorf("فشل إدخال الإعدادات الافتراضية: %v", err)
		}
	}

	// 2. التحقق من وجود شجرة الحسابات وتغذيتها
	err = DB.QueryRow("SELECT COUNT(*) FROM accounts").Scan(&count)
	if err != nil {
		return err
	}
	if count == 0 {
		initialAccounts := []struct {
			Code string
			Name string
			Type string
		}{
			{"1010", "الخزينة الرئيسية (الصندوق)", "ASSET"},
			{"1020", "الحساب البنكي", "ASSET"},
			{"1200", "مخزون البضائع", "ASSET"},
			{"1300", "ذمم العملاء (حسابات القبض)", "ASSET"},
			{"2100", "ذمم الموردين (حسابات الدفع)", "LIABILITY"},
			{"2200", "ضريبة القيمة المضافة المستحقة", "LIABILITY"},
			{"3010", "رأس المال", "EQUITY"},
			{"4100", "إيرادات المبيعات", "REVENUE"},
			{"5100", "تكلفة البضاعة المباعة (COGS)", "EXPENSE"},
			{"6100", "مصروف الإيجار", "EXPENSE"},
			{"6200", "مصروف الرواتب والأجور", "EXPENSE"},
			{"6300", "مصروفات كهرباء ومياه وهاتف", "EXPENSE"},
			{"6400", "مصروفات عمومية وإدارية أخرى", "EXPENSE"},
		}

		for _, acc := range initialAccounts {
			_, err = DB.Exec("INSERT INTO accounts (code, name, type, balance) VALUES ($1, $2, $3, 0.0)", acc.Code, acc.Name, acc.Type)
			if err != nil {
				return fmt.Errorf("فشل إدخال الحساب %s: %v", acc.Code, err)
			}
		}

		// إيداع رأس مال أولي في الخزينة لتبدأ الشركة العمليات المالية
		// 100,000 ريال مدين في الصندوق، 100,000 ريال دائن في رأس المال
		tx, err := DB.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback()

		var transID int
		err = tx.QueryRow(`INSERT INTO transactions (reference, date, description) 
			VALUES ($1, $2, $3) RETURNING id`, "INIT-CAPITAL", time.Now().Format("2006-01-02"), "إيداع رأس المال التأسيسي نقداً في الخزينة").Scan(&transID)
		if err != nil {
			return err
		}

		// الحصول على معرفات الحسابات
		var cashAccID, capAccID int
		err = tx.QueryRow("SELECT id FROM accounts WHERE code = '1010'").Scan(&cashAccID)
		if err != nil {
			return err
		}
		err = tx.QueryRow("SELECT id FROM accounts WHERE code = '3010'").Scan(&capAccID)
		if err != nil {
			return err
		}

		// إضافة تفاصيل القيد المحاسبي
		_, err = tx.Exec("INSERT INTO transaction_lines (transaction_id, account_id, debit, credit) VALUES ($1, $2, 100000.0, 0.0)", transID, cashAccID)
		if err != nil {
			return err
		}
		_, err = tx.Exec("INSERT INTO transaction_lines (transaction_id, account_id, debit, credit) VALUES ($1, $2, 0.0, 100000.0)", transID, capAccID)
		if err != nil {
			return err
		}

		// تحديث أرصدة الحسابات
		_, err = tx.Exec("UPDATE accounts SET balance = balance + 100000.0 WHERE id = $1", cashAccID)
		if err != nil {
			return err
		}
		_, err = tx.Exec("UPDATE accounts SET balance = balance + 100000.0 WHERE id = $1", capAccID)
		if err != nil {
			return err
		}

		if err := tx.Commit(); err != nil {
			return err
		}
	}

	// 3. التحقق من وجود تصنيفات المنتجات وتغذيتها
	err = DB.QueryRow("SELECT COUNT(*) FROM categories").Scan(&count)
	if err != nil {
		return err
	}
	if count == 0 {
		categories := []struct {
			Name string
			Desc string
		}{
			{"أجهزة إلكترونية", "شاشات، هواتف، أجهزة حاسوب وملحقاتها"},
			{"أدوات قرطاسية", "أقلام، دفاتر، ورق طباعة، ولوازم مكتبية"},
			{"أدوات كهربائية", "توصيلات كهربائية، إضاءة، أدوات تكييف ومراوح"},
		}
		for _, cat := range categories {
			_, err = DB.Exec("INSERT INTO categories (name, description) VALUES ($1, $2)", cat.Name, cat.Desc)
			if err != nil {
				return err
			}
		}
	}

	// 4. التحقق من وجود جهات الاتصال وتغذيتها
	err = DB.QueryRow("SELECT COUNT(*) FROM contacts").Scan(&count)
	if err != nil {
		return err
	}
	if count == 0 {
		contacts := []struct {
			Type    string
			Name    string
			Phone   string
			Email   string
			Address string
		}{
			{"CUSTOMER", "شركة الأمل للمقاولات", "+966 512345678", "info@alamal.com", "الرياض - حي العليا"},
			{"CUSTOMER", "العميل النقدي / العام", "", "", ""},
			{"SUPPLIER", "مؤسسة الرياض لقطع الغيار والأجهزة", "+966 11 9876543", "sales@riyadhcorp.com", "الرياض - الصناعية القديمة"},
			{"SUPPLIER", "الشركة العالمية للأجهزة المكتبية", "+966 12 7776665", "office@global.com", "جدة - حي الروضة"},
		}
		for _, c := range contacts {
			_, err = DB.Exec("INSERT INTO contacts (type, name, phone, email, address) VALUES ($1, $2, $3, $4, $5)", c.Type, c.Name, c.Phone, c.Email, c.Address)
			if err != nil {
				return err
			}
		}
	}

	// 5. التحقق من وجود المنتجات وتغذيتها بمنتجات أساسية
	err = DB.QueryRow("SELECT COUNT(*) FROM products").Scan(&count)
	if err != nil {
		return err
	}
	if count == 0 {
		var catID int
		err = DB.QueryRow("SELECT id FROM categories LIMIT 1").Scan(&catID)
		if err != nil {
			return err
		}

		products := []struct {
			SKU           string
			Name          string
			PurchasePrice float64
			SellingPrice  float64
			MinStock      float64
		}{
			{"ELE-MON-24", "شاشة ديل 24 بوصة FHD", 450.00, 650.00, 5},
			{"ELE-MOU-01", "ماوس لاسلكي مريح", 45.00, 80.00, 10},
			{"OFF-PAP-A4", "ورق تصوير A4 عبوة 500 ورقة", 18.00, 28.00, 20},
		}

		for _, p := range products {
			_, err = DB.Exec(`INSERT INTO products (sku, name, category_id, description, purchase_price, selling_price, stock_quantity, min_stock_level) 
				VALUES ($1, $2, $3, $4, $5, $6, 0.0, $7)`,
				p.SKU, p.Name, catID, "منتج تجريبي للتوضيح والبدء السريع", p.PurchasePrice, p.SellingPrice, p.MinStock,
			)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
