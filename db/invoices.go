package db

import (
	"fmt"
	"time"
)

// GetInvoices جلب قائمة الفواتير حسب النوع (SALES أو PURCHASE)
func GetInvoices(invType string) ([]Invoice, error) {
	query := `
		SELECT i.id, i.invoice_number, i.type, i.entity_id, c.name as entity_name, 
		       i.date, i.subtotal, i.tax_rate, i.tax_amount, i.discount, i.total, i.status, i.payment_method, i.notes, i.created_at
		FROM invoices i
		JOIN contacts c ON i.entity_id = c.id
		WHERE i.type = $1
		ORDER BY i.date DESC, i.id DESC
	`
	rows, err := DB.Query(query, invType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var invoices []Invoice
	for rows.Next() {
		var inv Invoice
		err := rows.Scan(
			&inv.ID, &inv.InvoiceNumber, &inv.Type, &inv.EntityID, &inv.EntityName,
			&inv.Date, &inv.Subtotal, &inv.TaxRate, &inv.TaxAmount, &inv.Discount, &inv.Total,
			&inv.Status, &inv.PaymentMethod, &inv.Notes, &inv.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		invoices = append(invoices, inv)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return invoices, nil
}

// GetInvoiceByID جلب تفاصيل الفاتورة مع بنودها بالمعرف
func GetInvoiceByID(id int) (*Invoice, error) {
	var inv Invoice
	query := `
		SELECT i.id, i.invoice_number, i.type, i.entity_id, c.name as entity_name, 
		       i.date, i.subtotal, i.tax_rate, i.tax_amount, i.discount, i.total, i.status, i.payment_method, i.notes, i.created_at
		FROM invoices i
		JOIN contacts c ON i.entity_id = c.id
		WHERE i.id = $1
	`
	err := DB.QueryRow(query, id).Scan(
		&inv.ID, &inv.InvoiceNumber, &inv.Type, &inv.EntityID, &inv.EntityName,
		&inv.Date, &inv.Subtotal, &inv.TaxRate, &inv.TaxAmount, &inv.Discount, &inv.Total,
		&inv.Status, &inv.PaymentMethod, &inv.Notes, &inv.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	// جلب البنود الخاصة بالفاتورة
	itemQuery := `
		SELECT ii.id, ii.invoice_id, ii.product_id, p.name as product_name, p.sku as product_sku, 
		       ii.quantity, ii.unit_price, ii.total
		FROM invoice_items ii
		JOIN products p ON ii.product_id = p.id
		WHERE ii.invoice_id = $1
		ORDER BY ii.id ASC
	`
	rows, err := DB.Query(itemQuery, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var item InvoiceItem
		err := rows.Scan(&item.ID, &item.InvoiceID, &item.ProductID, &item.ProductName, &item.ProductSKU, &item.Quantity, &item.UnitPrice, &item.Total)
		if err != nil {
			return nil, err
		}
		inv.Items = append(inv.Items, item)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return &inv, nil
}

// CreateInvoice إنشاء فاتورة جديدة وتحديث الكميات وتوليد القيد المحاسبي المرتبط
func CreateInvoice(inv *Invoice) error {
	tx, err := DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 1. توليد رقم فاتورة تلقائي إذا لم يكن موجوداً
	if inv.InvoiceNumber == "" {
		prefix := "INV"
		if inv.Type == "PURCHASE" {
			prefix = "PUR"
		}
		var nextID int
		err = tx.QueryRow("SELECT COALESCE(MAX(id), 0) + 1 FROM invoices").Scan(&nextID)
		if err != nil {
			return err
		}
		inv.InvoiceNumber = fmt.Sprintf("%s-%s-%04d", prefix, time.Now().Format("20060102"), nextID)
	}

	// 2. إدخال رأس الفاتورة
	queryInv := `
		INSERT INTO invoices (invoice_number, type, entity_id, date, subtotal, tax_rate, tax_amount, discount, total, status, payment_method, notes)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING id, created_at
	`
	err = tx.QueryRow(queryInv, inv.InvoiceNumber, inv.Type, inv.EntityID, inv.Date.Format("2006-01-02"),
		inv.Subtotal, inv.TaxRate, inv.TaxAmount, inv.Discount, inv.Total, inv.Status, inv.PaymentMethod, inv.Notes).
		Scan(&inv.ID, &inv.CreatedAt)
	if err != nil {
		return fmt.Errorf("خطأ في إدخال رأس الفاتورة: %v", err)
	}

	var totalCOGS float64 // إجمالي تكلفة البضاعة المباعة (فقط لفاتورة المبيعات)

	// 3. إدخال البنود وتحديث المخزن وتكلفة المنتجات
	for idx, item := range inv.Items {
		// جلب معلومات المنتج الحالية
		var prodName string
		var currentStock, purchasePrice float64
		err = tx.QueryRow("SELECT name, stock_quantity, purchase_price FROM products WHERE id = $1", item.ProductID).
			Scan(&prodName, &currentStock, &purchasePrice)
		if err != nil {
			return fmt.Errorf("خطأ في جلب بيانات المنتج %d: %v", item.ProductID, err)
		}

		// حساب إجمالي البند
		itemTotal := item.Quantity * item.UnitPrice
		inv.Items[idx].InvoiceID = inv.ID
		inv.Items[idx].Total = itemTotal

		// إدخال البند
		queryItem := `
			INSERT INTO invoice_items (invoice_id, product_id, quantity, unit_price, total)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING id
		`
		err = tx.QueryRow(queryItem, inv.ID, item.ProductID, item.Quantity, item.UnitPrice, itemTotal).Scan(&inv.Items[idx].ID)
		if err != nil {
			return fmt.Errorf("خطأ في إدخال بند الفاتورة %d: %v", item.ProductID, err)
		}

		if inv.Type == "SALES" {
			// مبيعات: تخفيض كمية المخزون
			newStock := currentStock - item.Quantity
			_, err = tx.Exec("UPDATE products SET stock_quantity = $1 WHERE id = $2", newStock, item.ProductID)
			if err != nil {
				return fmt.Errorf("خطأ في تحديث مخزون المنتج %s: %v", prodName, err)
			}
			// حساب تكلفة البضاعة المباعة = الكمية * آخر سعر شراء
			totalCOGS += item.Quantity * purchasePrice
		} else {
			// مشتريات: زيادة كمية المخزون وتحديث سعر الشراء ليكون السعر الأخير
			newStock := currentStock + item.Quantity
			_, err = tx.Exec("UPDATE products SET stock_quantity = $1, purchase_price = $2 WHERE id = $3", newStock, item.UnitPrice, item.ProductID)
			if err != nil {
				return fmt.Errorf("خطأ في تحديث مخزون وسعر المنتج %s: %v", prodName, err)
			}
		}
	}

	// 4. توليد القيد المحاسبي المزدوج في اليومية العامة
	var transID int
	desc := fmt.Sprintf("قيد تلقائي لفاتورة %s رقم %s",
		map[bool]string{true: "مبيعات", false: "مشتريات"}[inv.Type == "SALES"], inv.InvoiceNumber)

	err = tx.QueryRow("INSERT INTO transactions (reference, date, description) VALUES ($1, $2, $3) RETURNING id",
		inv.InvoiceNumber, inv.Date.Format("2006-01-02"), desc).Scan(&transID)
	if err != nil {
		return fmt.Errorf("خطأ في إنشاء رأس القيد: %v", err)
	}

	// جلب معرفات الحسابات الشائعة
	var cashAccID, bankAccID, invAccID, arAccID, apAccID, vatAccID, salesAccID, cogsAccID int
	err = tx.QueryRow("SELECT id FROM accounts WHERE code = '1010'").Scan(&cashAccID)
	if err != nil { return err }
	err = tx.QueryRow("SELECT id FROM accounts WHERE code = '1020'").Scan(&bankAccID)
	if err != nil { return err }
	err = tx.QueryRow("SELECT id FROM accounts WHERE code = '1200'").Scan(&invAccID)
	if err != nil { return err }
	err = tx.QueryRow("SELECT id FROM accounts WHERE code = '1300'").Scan(&arAccID)
	if err != nil { return err }
	err = tx.QueryRow("SELECT id FROM accounts WHERE code = '2100'").Scan(&apAccID)
	if err != nil { return err }
	err = tx.QueryRow("SELECT id FROM accounts WHERE code = '2200'").Scan(&vatAccID)
	if err != nil { return err }
	err = tx.QueryRow("SELECT id FROM accounts WHERE code = '4100'").Scan(&salesAccID)
	if err != nil { return err }
	err = tx.QueryRow("SELECT id FROM accounts WHERE code = '5100'").Scan(&cogsAccID)
	if err != nil { return err }

	if inv.Type == "SALES" {
		// --- قيد فاتورة المبيعات ---
		// الجانب المدين: حساب المقبوضات (صندوق/بنك/عملاء)
		debitAccID := arAccID // افتراضي آجل
		switch inv.PaymentMethod {
		case "CASH":
			debitAccID = cashAccID
		case "BANK_TRANSFER":
			debitAccID = bankAccID
		}

		// 1. إثبات المبيعات وضريبة المبيعات
		// مدين: حساب الصندوق/البنك/العميل بكامل قيمة الفاتورة
		_, err = tx.Exec("INSERT INTO transaction_lines (transaction_id, account_id, debit, credit) VALUES ($1, $2, $3, 0.0)", transID, debitAccID, inv.Total)
		if err != nil { return err }
		_, err = tx.Exec("UPDATE accounts SET balance = balance + $1 WHERE id = $2", inv.Total, debitAccID)
		if err != nil { return err }

		// دائن: حساب المبيعات (بالمجموع الصافي قبل الضريبة)
		netSales := inv.Subtotal - inv.Discount
		_, err = tx.Exec("INSERT INTO transaction_lines (transaction_id, account_id, debit, credit) VALUES ($1, $2, 0.0, $3)", transID, salesAccID, netSales)
		if err != nil { return err }
		_, err = tx.Exec("UPDATE accounts SET balance = balance + $1 WHERE id = $2", netSales, salesAccID)
		if err != nil { return err }

		// دائن: ضريبة القيمة المضافة المحصلة (إذا كانت الضريبة > 0)
		if inv.TaxAmount > 0 {
			_, err = tx.Exec("INSERT INTO transaction_lines (transaction_id, account_id, debit, credit) VALUES ($1, $2, 0.0, $3)", transID, vatAccID, inv.TaxAmount)
			if err != nil { return err }
			_, err = tx.Exec("UPDATE accounts SET balance = balance + $1 WHERE id = $2", inv.TaxAmount, vatAccID)
			if err != nil { return err }
		}

		// 2. إثبات تكلفة البضاعة المباعة وخصمها من المخزن
		if totalCOGS > 0 {
			// مدين: تكلفة البضاعة المباعة (COGS)
			_, err = tx.Exec("INSERT INTO transaction_lines (transaction_id, account_id, debit, credit) VALUES ($1, $2, $3, 0.0)", transID, cogsAccID, totalCOGS)
			if err != nil { return err }
			_, err = tx.Exec("UPDATE accounts SET balance = balance + $1 WHERE id = $2", totalCOGS, cogsAccID)
			if err != nil { return err }

			// دائن: المخزون
			_, err = tx.Exec("INSERT INTO transaction_lines (transaction_id, account_id, debit, credit) VALUES ($1, $2, 0.0, $3)", transID, invAccID, totalCOGS)
			if err != nil { return err }
			_, err = tx.Exec("UPDATE accounts SET balance = balance - $1 WHERE id = $2", totalCOGS, invAccID)
			if err != nil { return err }
		}
	} else {
		// --- قيد فاتورة المشتريات ---
		// الجانب الدائن: حساب المدفوعات (صندوق/بنك/موردين)
		creditAccID := apAccID // افتراضي آجل
		switch inv.PaymentMethod {
		case "CASH":
			creditAccID = cashAccID
		case "BANK_TRANSFER":
			creditAccID = bankAccID
		}

		// مدين: حساب المخزون بقيمة المشتريات الصافية
		netPurchase := inv.Subtotal - inv.Discount
		_, err = tx.Exec("INSERT INTO transaction_lines (transaction_id, account_id, debit, credit) VALUES ($1, $2, $3, 0.0)", transID, invAccID, netPurchase)
		if err != nil { return err }
		_, err = tx.Exec("UPDATE accounts SET balance = balance + $1 WHERE id = $2", netPurchase, invAccID)
		if err != nil { return err }

		// مدين: ضريبة القيمة المضافة المدفوعة (المدخلات) - تخفض الضريبة المستحقة للدفع
		if inv.TaxAmount > 0 {
			_, err = tx.Exec("INSERT INTO transaction_lines (transaction_id, account_id, debit, credit) VALUES ($1, $2, $3, 0.0)", transID, vatAccID, inv.TaxAmount)
			if err != nil { return err }
			// في الحسابات: المطلوبات تقل بالمدين، لذلك نطرح من رصيد الضريبة
			_, err = tx.Exec("UPDATE accounts SET balance = balance - $1 WHERE id = $2", inv.TaxAmount, vatAccID)
			if err != nil { return err }
		}

		// دائن: حساب الصندوق/البنك/المورد بكامل القيمة
		_, err = tx.Exec("INSERT INTO transaction_lines (transaction_id, account_id, debit, credit) VALUES ($1, $2, 0.0, $3)", transID, creditAccID, inv.Total)
		if err != nil { return err }
		_, err = tx.Exec("UPDATE accounts SET balance = balance + $1 WHERE id = $2", inv.Total, creditAccID)
		if err != nil { return err }
	}

	return tx.Commit()
}

// GetContacts جلب العملاء أو الموردين
func GetContacts(contactType string) ([]Contact, error) {
	rows, err := DB.Query("SELECT id, type, name, phone, email, address, created_at FROM contacts WHERE type = $1 ORDER BY id DESC", contactType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var contacts []Contact
	for rows.Next() {
		var c Contact
		err := rows.Scan(&c.ID, &c.Type, &c.Name, &c.Phone, &c.Email, &c.Address, &c.CreatedAt)
		if err != nil {
			return nil, err
		}
		contacts = append(contacts, c)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return contacts, nil
}

// CreateContact إضافة جهة اتصال جديدة
func CreateContact(c *Contact) error {
	query := "INSERT INTO contacts (type, name, phone, email, address) VALUES ($1, $2, $3, $4, $5) RETURNING id, created_at"
	err := DB.QueryRow(query, c.Type, c.Name, c.Phone, c.Email, c.Address).Scan(&c.ID, &c.CreatedAt)
	return err
}

// UpdateContact تعديل جهة اتصال قائمة
func UpdateContact(c *Contact) error {
	query := "UPDATE contacts SET type = $1, name = $2, phone = $3, email = $4, address = $5 WHERE id = $6"
	_, err := DB.Exec(query, c.Type, c.Name, c.Phone, c.Email, c.Address, c.ID)
	return err
}
