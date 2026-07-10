package db

import (
	"fmt"
	"time"
)

// DashboardStats يمثل إحصائيات لوحة التحكم
type DashboardStats struct {
	TotalSales      float64   `json:"total_sales"`      // إجمالي المبيعات
	TotalPurchases  float64   `json:"total_purchases"`  // إجمالي المشتريات
	TotalExpenses   float64   `json:"total_expenses"`   // إجمالي المصروفات
	InventoryValue  float64   `json:"inventory_value"`  // قيمة المخزون الحالية
	CashBalance     float64   `json:"cash_balance"`     // رصيد الخزينة
	BankBalance     float64   `json:"bank_balance"`     // رصيد البنك
	NetProfit       float64   `json:"net_profit"`       // صافي الربح
	LowStockCount   int       `json:"low_stock_count"`  // عدد المنتجات قاربت على النفاد
	RecentInvoices  []Invoice `json:"recent_invoices"`  // آخر الفواتير
	MonthlySales    []float64 `json:"monthly_sales"`    // مبيعات الأشهر الـ 6 الأخيرة
	MonthlyMonths   []string  `json:"monthly_months"`   // أسماء الأشهر الـ 6 الأخيرة
}

// IncomeStatement يمثل قائمة الدخل لفترة محددة
type IncomeStatement struct {
	StartDate     time.Time
	EndDate       time.Time
	Revenue       float64                  // إيراد المبيعات
	COGS          float64                  // تكلفة البضاعة المباعة
	GrossProfit   float64                  // مجمل الربح
	Expenses      []IncomeStatementExpense // بنود المصاريف
	TotalExpenses float64                  // إجمالي المصاريف
	NetProfit     float64                  // صافي الربح
}

// IncomeStatementExpense يمثل بند مصروف في قائمة الدخل
type IncomeStatementExpense struct {
	AccountCode string
	AccountName string
	Amount      float64
}

// LedgerEntry يمثل حركة في كشف الحساب
type LedgerEntry struct {
	Date        time.Time
	Reference   string
	Description string
	Debit       float64
	Credit      float64
	Balance     float64
}

// GetDashboardStats حساب إحصائيات لوحة التحكم
func GetDashboardStats() (*DashboardStats, error) {
	stats := &DashboardStats{
		MonthlySales:  make([]float64, 6),
		MonthlyMonths: make([]string, 6),
	}

	// 1. حساب إجمالي المبيعات (من الفواتير)
	err := DB.QueryRow("SELECT COALESCE(SUM(total), 0) FROM invoices WHERE type = 'SALES'").Scan(&stats.TotalSales)
	if err != nil { return nil, err }

	// 2. حساب إجمالي المشتريات (من الفواتير)
	err = DB.QueryRow("SELECT COALESCE(SUM(total), 0) FROM invoices WHERE type = 'PURCHASE'").Scan(&stats.TotalPurchases)
	if err != nil { return nil, err }

	// 3. حساب إجمالي المصاريف (من الفواتير/الخزينة)
	err = DB.QueryRow("SELECT COALESCE(SUM(amount), 0) FROM expenses").Scan(&stats.TotalExpenses)
	if err != nil { return nil, err }

	// 4. قيمة المخزون الحالية = مجموع (الكمية الحالية * سعر الشراء الأحدث)
	err = DB.QueryRow("SELECT COALESCE(SUM(stock_quantity * purchase_price), 0) FROM products WHERE stock_quantity > 0").Scan(&stats.InventoryValue)
	if err != nil { return nil, err }

	// 5. أرصدة الخزينة والبنك
	err = DB.QueryRow("SELECT COALESCE(balance, 0) FROM accounts WHERE code = '1010'").Scan(&stats.CashBalance)
	if err != nil { return nil, err }
	err = DB.QueryRow("SELECT COALESCE(balance, 0) FROM accounts WHERE code = '1020'").Scan(&stats.BankBalance)
	if err != nil { return nil, err }

	// 6. صافي الربح المحاسبي = إيراد المبيعات (4100) - تكلفة البضاعة المباعة (5100) - المصروفات (6100 إلى 6400)
	var revenue, cogs, totalExpenses float64
	err = DB.QueryRow("SELECT COALESCE(balance, 0) FROM accounts WHERE code = '4100'").Scan(&revenue)
	if err != nil { return nil, err }
	err = DB.QueryRow("SELECT COALESCE(balance, 0) FROM accounts WHERE code = '5100'").Scan(&cogs)
	if err != nil { return nil, err }
	err = DB.QueryRow("SELECT COALESCE(SUM(balance), 0) FROM accounts WHERE code LIKE '6%'").Scan(&totalExpenses)
	if err != nil { return nil, err }

	stats.NetProfit = revenue - cogs - totalExpenses

	// 7. المنتجات منخفضة المخزون
	err = DB.QueryRow("SELECT COUNT(*) FROM products WHERE stock_quantity <= min_stock_level").Scan(&stats.LowStockCount)
	if err != nil { return nil, err }

	// 8. آخر 5 فواتير
	invRows, err := DB.Query(`
		SELECT i.id, i.invoice_number, i.type, i.entity_id, c.name as entity_name, 
		       i.date, i.subtotal, i.tax_rate, i.tax_amount, i.discount, i.total, i.status, i.payment_method, i.notes, i.created_at
		FROM invoices i
		JOIN contacts c ON i.entity_id = c.id
		ORDER BY i.id DESC LIMIT 5
	`)
	if err == nil {
		defer invRows.Close()
		for invRows.Next() {
			var inv Invoice
			errScan := invRows.Scan(
				&inv.ID, &inv.InvoiceNumber, &inv.Type, &inv.EntityID, &inv.EntityName,
				&inv.Date, &inv.Subtotal, &inv.TaxRate, &inv.TaxAmount, &inv.Discount, &inv.Total,
				&inv.Status, &inv.PaymentMethod, &inv.Notes, &inv.CreatedAt,
			)
			if errScan == nil {
				stats.RecentInvoices = append(stats.RecentInvoices, inv)
			}
		}
		if err = invRows.Err(); err != nil {
			return nil, err
		}
	}

	// 9. بيانات المبيعات الشهرية لـ 6 أشهر مضت (للرسم البياني)
	now := time.Now()
	for i := 5; i >= 0; i-- {
		monthDate := now.AddDate(0, -i, 0)
		yearStr := monthDate.Format("2006")
		monthNameAr := getArabicMonthName(monthDate.Month())

		var monthlySum float64
		// استعلام متوافق مع Postgres لاستخراج الشهر والسنة
		queryMonthly := `
			SELECT COALESCE(SUM(total), 0) 
			FROM invoices 
			WHERE type = 'SALES' 
			  AND EXTRACT(MONTH FROM date) = $1 
			  AND EXTRACT(YEAR FROM date) = $2
		`
		_ = DB.QueryRow(queryMonthly, monthDate.Month(), monthDate.Year()).Scan(&monthlySum)

		stats.MonthlySales[5-i] = monthlySum
		stats.MonthlyMonths[5-i] = fmt.Sprintf("%s %s", monthNameAr, yearStr)
	}

	return stats, nil
}

func getArabicMonthName(m time.Month) string {
	months := map[time.Month]string{
		time.January:   "يناير",
		time.February:  "فبراير",
		time.March:     "مارس",
		time.April:     "أبريل",
		time.May:       "مايو",
		time.June:      "يونيو",
		time.July:      "يوليو",
		time.August:    "أغسطس",
		time.September: "سبتمبر",
		time.October:   "أكتوبر",
		time.November:  "نوفمبر",
		time.December:  "ديسمبر",
	}
	return months[m]
}

// GetIncomeStatement إنشاء قائمة الدخل لفترة محددة
func GetIncomeStatement(startDate, endDate time.Time) (*IncomeStatement, error) {
	statement := &IncomeStatement{
		StartDate: startDate,
		EndDate:   endDate,
	}

	// ملاحظة: الحسابات مستخرجة من القيود المحاسبية التي تقع في الفترة المحددة
	// 1. المبيعات الإجمالية (دائن في القيود للحساب 4100)
	err := DB.QueryRow(`
		SELECT COALESCE(SUM(tl.credit - tl.debit), 0)
		FROM transaction_lines tl
		JOIN transactions t ON tl.transaction_id = t.id
		JOIN accounts a ON tl.account_id = a.id
		WHERE a.code = '4100' AND t.date BETWEEN $1 AND $2
	`, startDate, endDate).Scan(&statement.Revenue)
	if err != nil { return nil, err }

	// 2. تكلفة المبيعات (مدين في القيود للحساب 5100)
	err = DB.QueryRow(`
		SELECT COALESCE(SUM(tl.debit - tl.credit), 0)
		FROM transaction_lines tl
		JOIN transactions t ON tl.transaction_id = t.id
		JOIN accounts a ON tl.account_id = a.id
		WHERE a.code = '5100' AND t.date BETWEEN $1 AND $2
	`, startDate, endDate).Scan(&statement.COGS)
	if err != nil { return nil, err }

	statement.GrossProfit = statement.Revenue - statement.COGS

	// 3. تفاصيل بنود المصاريف (حسابات تبدأ بالرمز 6)
	rows, err := DB.Query(`
		SELECT a.code, a.name, COALESCE(SUM(tl.debit - tl.credit), 0) as amount
		FROM transaction_lines tl
		JOIN transactions t ON tl.transaction_id = t.id
		JOIN accounts a ON tl.account_id = a.id
		WHERE a.code LIKE '6%' AND t.date BETWEEN $1 AND $2
		GROUP BY a.code, a.name
		ORDER BY a.code ASC
	`, startDate, endDate)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var exp IncomeStatementExpense
			if errScan := rows.Scan(&exp.AccountCode, &exp.AccountName, &exp.Amount); errScan == nil {
				if exp.Amount > 0 {
					statement.Expenses = append(statement.Expenses, exp)
					statement.TotalExpenses += exp.Amount
				}
			}
		}
		if err = rows.Err(); err != nil {
			return nil, err
		}
	}

	statement.NetProfit = statement.GrossProfit - statement.TotalExpenses
	return statement, nil
}

// GetLedgerReport توليد كشف حركة حساب مالي محدد
func GetLedgerReport(accountCode string, startDate, endDate time.Time) ([]LedgerEntry, error) {
	// جلب نوع الحساب لتحديد كيفية حساب الرصيد المتراكم
	var accType string
	err := DB.QueryRow("SELECT type FROM accounts WHERE code = $1", accountCode).Scan(&accType)
	if err != nil {
		return nil, err
	}

	// 1. حساب الرصيد الافتتاحي قبل startDate
	var openingDebit, openingCredit float64
	err = DB.QueryRow(`
		SELECT COALESCE(SUM(tl.debit), 0), COALESCE(SUM(tl.credit), 0)
		FROM transaction_lines tl
		JOIN transactions t ON tl.transaction_id = t.id
		JOIN accounts a ON tl.account_id = a.id
		WHERE a.code = $1 AND t.date < $2
	`, accountCode, startDate).Scan(&openingDebit, &openingCredit)
	if err != nil {
		return nil, err
	}

	var runningBalance float64
	if accType == "ASSET" || accType == "EXPENSE" {
		runningBalance = openingDebit - openingCredit
	} else {
		runningBalance = openingCredit - openingDebit
	}

	// إضافة قيد الرصيد الافتتاحي كأول عنصر
	entries := []LedgerEntry{
		{
			Date:        startDate.AddDate(0, 0, -1),
			Reference:   "-",
			Description: "رصيد افتتاحي منقول",
			Debit:       0,
			Credit:      0,
			Balance:     runningBalance,
		},
	}

	// 2. جلب الحركات المحاسبية خلال الفترة
	rows, err := DB.Query(`
		SELECT t.date, t.reference, t.description, tl.debit, tl.credit
		FROM transaction_lines tl
		JOIN transactions t ON tl.transaction_id = t.id
		JOIN accounts a ON tl.account_id = a.id
		WHERE a.code = $1 AND t.date BETWEEN $2 AND $3
		ORDER BY t.date ASC, t.id ASC
	`, accountCode, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var entry LedgerEntry
		err = rows.Scan(&entry.Date, &entry.Reference, &entry.Description, &entry.Debit, &entry.Credit)
		if err != nil {
			return nil, err
		}

		if accType == "ASSET" || accType == "EXPENSE" {
			runningBalance += (entry.Debit - entry.Credit)
		} else {
			runningBalance += (entry.Credit - entry.Debit)
		}
		entry.Balance = runningBalance
		entries = append(entries, entry)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return entries, nil
}
