package db

import (
	"fmt"
	"math"
	"time"
)

// GetAccounts جلب دليل الحسابات بالكامل
func GetAccounts() ([]Account, error) {
	rows, err := DB.Query("SELECT id, code, name, type, balance, created_at FROM accounts ORDER BY code ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []Account
	for rows.Next() {
		var a Account
		err := rows.Scan(&a.ID, &a.Code, &a.Name, &a.Type, &a.Balance, &a.CreatedAt)
		if err != nil {
			return nil, err
		}
		accounts = append(accounts, a)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return accounts, nil
}

// GetAccountByCode جلب تفاصيل حساب معين بالرمز
func GetAccountByCode(code string) (*Account, error) {
	var a Account
	err := DB.QueryRow("SELECT id, code, name, type, balance, created_at FROM accounts WHERE code = $1", code).
		Scan(&a.ID, &a.Code, &a.Name, &a.Type, &a.Balance, &a.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// CreateManualTransaction إنشاء قيد محاسبي يدوي في دفتر اليومية مع التحقق من توازن القيد
func CreateManualTransaction(ref string, date time.Time, desc string, lines []TransactionLine) error {
	if len(lines) == 0 {
		return fmt.Errorf("يجب إدخال بند واحد على الأقل في القيد المحاسبي")
	}

	// التحقق من توازن القيد (المدين = الدائن)
	var totalDebit, totalCredit float64
	for _, l := range lines {
		totalDebit += l.Debit
		totalCredit += l.Credit
	}

	// استخدام سماحية بسيطة للفروقات العشرية
	if math.Abs(totalDebit-totalCredit) > 0.001 {
		return fmt.Errorf("القيد غير متوازن: إجمالي المدين (%f) يجب أن يساوي إجمالي الدائن (%f)", totalDebit, totalCredit)
	}

	tx, err := DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 1. إدخال رأس القيد
	var transID int
	queryTrans := "INSERT INTO transactions (reference, date, description) VALUES ($1, $2, $3) RETURNING id"
	err = tx.QueryRow(queryTrans, ref, date.Format("2006-01-02"), desc).Scan(&transID)
	if err != nil {
		return err
	}

	// 2. إدخال تفاصيل القيد وتحديث أرصدة الحسابات
	for _, l := range lines {
		// إدراج البند
		_, err = tx.Exec("INSERT INTO transaction_lines (transaction_id, account_id, debit, credit) VALUES ($1, $2, $3, $4)",
			transID, l.AccountID, l.Debit, l.Credit)
		if err != nil {
			return err
		}

		// تحديث رصيد الحساب المالي
		// في الحسابات:
		// الأصول والمصاريف: تزيد بالمدين وتقل بالدائن (الأثر = مدين - دائن)
		// الخصوم، حقوق الملكية، الإيرادات: تزيد بالدائن وتقل بالمدين (الأثر = دائن - مدين)
		var accType string
		err = tx.QueryRow("SELECT type FROM accounts WHERE id = $1", l.AccountID).Scan(&accType)
		if err != nil {
			return err
		}

		var effect float64
		if accType == "ASSET" || accType == "EXPENSE" {
			effect = l.Debit - l.Credit
		} else {
			effect = l.Credit - l.Debit
		}

		_, err = tx.Exec("UPDATE accounts SET balance = balance + $1 WHERE id = $2", effect, l.AccountID)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// GetTransactions جلب كافة قيود اليومية العامة مرتبة بالأحدث
func GetTransactions() ([]Transaction, error) {
	query := `
		SELECT t.id, t.reference, t.date, t.description, t.created_at
		FROM transactions t
		ORDER BY t.date DESC, t.id DESC
	`
	rows, err := DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []Transaction
	for rows.Next() {
		var t Transaction
		err := rows.Scan(&t.ID, &t.Reference, &t.Date, &t.Description, &t.CreatedAt)
		if err != nil {
			return nil, err
		}
		transactions = append(transactions, t)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}

	// جلب خطوط كل قيد
	for i := range transactions {
		lines, err := GetTransactionLines(transactions[i].ID)
		if err != nil {
			return nil, err
		}
		transactions[i].Lines = lines
	}

	return transactions, nil
}

// GetTransactionLines جلب بنود قيد محاسبي معين
func GetTransactionLines(transID int) ([]TransactionLine, error) {
	query := `
		SELECT tl.id, tl.transaction_id, tl.account_id, a.code as account_code, a.name as account_name, tl.debit, tl.credit
		FROM transaction_lines tl
		JOIN accounts a ON tl.account_id = a.id
		WHERE tl.transaction_id = $1
		ORDER BY tl.debit DESC, tl.id ASC
	`
	rows, err := DB.Query(query, transID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lines []TransactionLine
	for rows.Next() {
		var l TransactionLine
		err := rows.Scan(&l.ID, &l.TransactionID, &l.AccountID, &l.AccountCode, &l.AccountName, &l.Debit, &l.Credit)
		if err != nil {
			return nil, err
		}
		lines = append(lines, l)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return lines, nil
}
