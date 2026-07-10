package db

import (
	"fmt"
)

// GetExpenses جلب كافة المصاريف المسجلة
func GetExpenses() ([]Expense, error) {
	query := `
		SELECT e.id, e.account_id, a.name as account_name, e.payment_source, e.amount, e.description, e.date, COALESCE(e.created_by, '') as created_by, e.created_at
		FROM expenses e
		JOIN accounts a ON e.account_id = a.id
		ORDER BY e.date DESC, e.id DESC
	`
	rows, err := DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var expenses []Expense
	for rows.Next() {
		var e Expense
		err := rows.Scan(&e.ID, &e.AccountID, &e.AccountName, &e.PaymentSource, &e.Amount, &e.Description, &e.Date, &e.CreatedBy, &e.CreatedAt)
		if err != nil {
			return nil, err
		}
		expenses = append(expenses, e)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return expenses, nil
}

// CreateExpense تسجيل مصروف جديد وتوليد قيد اليومية المناسب له
func CreateExpense(e *Expense) error {
	tx, err := DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 1. إدخال سجل المصروف
	queryExp := `
		INSERT INTO expenses (account_id, payment_source, amount, description, date, created_by)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at
	`
	err = tx.QueryRow(queryExp, e.AccountID, e.PaymentSource, e.Amount, e.Description, e.Date.Format("2006-01-02"), e.CreatedBy).Scan(&e.ID, &e.CreatedAt)
	if err != nil {
		return fmt.Errorf("خطأ في إدخال المصروف: %v", err)
	}

	// 2. إنشاء القيد المحاسبي
	var transID int
	ref := fmt.Sprintf("EXP-%d", e.ID)
	desc := fmt.Sprintf("قيد مصروف تلقائي: %s", e.Description)
	err = tx.QueryRow("INSERT INTO transactions (reference, date, description) VALUES ($1, $2, $3) RETURNING id",
		ref, e.Date.Format("2006-01-02"), desc).Scan(&transID)
	if err != nil {
		return fmt.Errorf("خطأ في إنشاء رأس القيد: %v", err)
	}

	// جلب معرف حساب الخزينة أو البنك
	var paymentAccCode string
	if e.PaymentSource == "CASH" {
		paymentAccCode = "1010" // الصندوق
	} else {
		paymentAccCode = "1020" // البنك
	}

	var paymentAccID int
	err = tx.QueryRow("SELECT id FROM accounts WHERE code = $1", paymentAccCode).Scan(&paymentAccID)
	if err != nil {
		return fmt.Errorf("خطأ في جلب معرف حساب مصدر الدفع: %v", err)
	}

	// مدين: حساب المصروف (مثل مصروف الإيجار أو الرواتب)
	_, err = tx.Exec("INSERT INTO transaction_lines (transaction_id, account_id, debit, credit) VALUES ($1, $2, $3, 0.0)", transID, e.AccountID, e.Amount)
	if err != nil {
		return fmt.Errorf("خطأ في إدخال بند مدين المصروف: %v", err)
	}

	// دائن: حساب الخزينة أو البنك
	_, err = tx.Exec("INSERT INTO transaction_lines (transaction_id, account_id, debit, credit) VALUES ($1, $2, 0.0, $3)", transID, paymentAccID, e.Amount)
	if err != nil {
		return fmt.Errorf("خطأ في إدخال بند دائن الصندوق/البنك: %v", err)
	}

	// 3. تحديث أرصدة الحسابات
	// حساب المصروف (مدين يزيد)
	_, err = tx.Exec("UPDATE accounts SET balance = balance + $1 WHERE id = $2", e.Amount, e.AccountID)
	if err != nil {
		return fmt.Errorf("خطأ في تحديث رصيد حساب المصروف: %v", err)
	}

	// حساب الصندوق/البنك (أصل يقل بالدائن)
	_, err = tx.Exec("UPDATE accounts SET balance = balance - $1 WHERE id = $2", e.Amount, paymentAccID)
	if err != nil {
		return fmt.Errorf("خطأ في تحديث رصيد حساب الخزينة/البنك: %v", err)
	}

	return tx.Commit()
}

// UpdateExpense تحديث مصروف قائم وتعديل تأثيره المحاسبي
func UpdateExpense(e *Expense) error {
	tx, err := DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 1. جلب بيانات المصروف القديمة لعكس تأثيرها المحاسبي
	var oldAccountID int
	var oldPaymentSource string
	var oldAmount float64
	err = tx.QueryRow("SELECT account_id, payment_source, amount FROM expenses WHERE id = $1", e.ID).
		Scan(&oldAccountID, &oldPaymentSource, &oldAmount)
	if err != nil {
		return fmt.Errorf("خطأ في جلب بيانات المصروف القديمة: %v", err)
	}

	// عكس أرصدة الحسابات القديمة
	var oldPaymentAccCode string
	if oldPaymentSource == "CASH" {
		oldPaymentAccCode = "1010"
	} else {
		oldPaymentAccCode = "1020"
	}
	var oldPaymentAccID int
	err = tx.QueryRow("SELECT id FROM accounts WHERE code = $1", oldPaymentAccCode).Scan(&oldPaymentAccID)
	if err != nil {
		return fmt.Errorf("خطأ في جلب حساب الدفع القديم: %v", err)
	}

	// إلغاء تأثير الحساب القديم (تقليل حساب المصروف، زيادة حساب الصندوق/البنك)
	_, err = tx.Exec("UPDATE accounts SET balance = balance - $1 WHERE id = $2", oldAmount, oldAccountID)
	if err != nil {
		return fmt.Errorf("خطأ في عكس رصيد حساب المصروف القديم: %v", err)
	}
	_, err = tx.Exec("UPDATE accounts SET balance = balance + $1 WHERE id = $2", oldAmount, oldPaymentAccID)
	if err != nil {
		return fmt.Errorf("خطأ في عكس رصيد حساب الدفع القديم: %v", err)
	}

	// 2. تحديث سجل المصروف في قاعدة البيانات
	queryUpdate := `
		UPDATE expenses
		SET account_id = $1, payment_source = $2, amount = $3, description = $4, date = $5
		WHERE id = $6
	`
	_, err = tx.Exec(queryUpdate, e.AccountID, e.PaymentSource, e.Amount, e.Description, e.Date.Format("2006-01-02"), e.ID)
	if err != nil {
		return fmt.Errorf("خطأ في تحديث سجل المصروف: %v", err)
	}

	// 3. جلب معرف القيد المحاسبي المرتبط لتعديل تفاصيله
	var transID int
	ref := fmt.Sprintf("EXP-%d", e.ID)
	err = tx.QueryRow("SELECT id FROM transactions WHERE reference = $1", ref).Scan(&transID)
	if err != nil {
		return fmt.Errorf("خطأ في جلب القيد المحاسبي للمصروف: %v", err)
	}

	// تحديث وصف القيد المحاسبي وتاريخه
	desc := fmt.Sprintf("قيد مصروف تلقائي: %s", e.Description)
	_, err = tx.Exec("UPDATE transactions SET date = $1, description = $2 WHERE id = $3", e.Date.Format("2006-01-02"), desc, transID)
	if err != nil {
		return fmt.Errorf("خطأ في تحديث رأس القيد: %v", err)
	}

	// حذف خطوط القيد المحاسبي القديمة
	_, err = tx.Exec("DELETE FROM transaction_lines WHERE transaction_id = $1", transID)
	if err != nil {
		return fmt.Errorf("خطأ في حذف بنود القيد القديمة: %v", err)
	}

	// 4. إنشاء خطوط القيد المحاسبي الجديدة
	var paymentAccCode string
	if e.PaymentSource == "CASH" {
		paymentAccCode = "1010"
	} else {
		paymentAccCode = "1020"
	}
	var paymentAccID int
	err = tx.QueryRow("SELECT id FROM accounts WHERE code = $1", paymentAccCode).Scan(&paymentAccID)
	if err != nil {
		return fmt.Errorf("خطأ في جلب حساب الدفع الجديد: %v", err)
	}

	// مدين: حساب المصروف الجديد
	_, err = tx.Exec("INSERT INTO transaction_lines (transaction_id, account_id, debit, credit) VALUES ($1, $2, $3, 0.0)", transID, e.AccountID, e.Amount)
	if err != nil {
		return fmt.Errorf("خطأ في إضافة البند المدين: %v", err)
	}
	// دائن: حساب الصندوق/البنك الجديد
	_, err = tx.Exec("INSERT INTO transaction_lines (transaction_id, account_id, debit, credit) VALUES ($1, $2, 0.0, $3)", transID, paymentAccID, e.Amount)
	if err != nil {
		return fmt.Errorf("خطأ في إضافة البند الدائن: %v", err)
	}

	// 5. تحديث أرصدة الحسابات الجديدة
	_, err = tx.Exec("UPDATE accounts SET balance = balance + $1 WHERE id = $2", e.Amount, e.AccountID)
	if err != nil {
		return fmt.Errorf("خطأ في تحديث رصيد حساب المصروف الجديد: %v", err)
	}
	_, err = tx.Exec("UPDATE accounts SET balance = balance - $1 WHERE id = $2", e.Amount, paymentAccID)
	if err != nil {
		return fmt.Errorf("خطأ في تحديث رصيد حساب الدفع الجديد: %v", err)
	}

	return tx.Commit()
}
