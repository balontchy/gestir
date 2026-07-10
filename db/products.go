package db

import (
	"fmt"
)

// GetProducts جلب قائمة كافة المنتجات مع اسم التصنيف الخاص بكل منتج
func GetProducts(search string, categoryID int) ([]Product, error) {
	query := `
		SELECT p.id, p.sku, p.name, p.category_id, COALESCE(c.name, '') as category_name, 
		       p.description, p.purchase_price, p.selling_price, p.stock_quantity, p.min_stock_level, p.created_at
		FROM products p
		LEFT JOIN categories c ON p.category_id = c.id
		WHERE 1=1
	`
	args := []interface{}{}
	argIdx := 1

	if search != "" {
		query += fmt.Sprintf(" AND (p.name ILIKE $%d OR p.sku ILIKE $%d)", argIdx, argIdx+1)
		args = append(args, "%"+search+"%", "%"+search+"%")
		argIdx += 2
	}

	if categoryID > 0 {
		query += fmt.Sprintf(" AND p.category_id = $%d", argIdx)
		args = append(args, categoryID)
		argIdx++
	}

	query += " ORDER BY p.id DESC"

	rows, err := DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []Product
	for rows.Next() {
		var p Product
		err := rows.Scan(
			&p.ID, &p.SKU, &p.Name, &p.CategoryID, &p.CategoryName,
			&p.Description, &p.PurchasePrice, &p.SellingPrice, &p.StockQuantity, &p.MinStockLevel, &p.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return products, nil
}

// GetProductByID جلب تفاصيل منتج معين بالمعرف
func GetProductByID(id int) (*Product, error) {
	var p Product
	query := `
		SELECT p.id, p.sku, p.name, p.category_id, COALESCE(c.name, '') as category_name, 
		       p.description, p.purchase_price, p.selling_price, p.stock_quantity, p.min_stock_level, p.created_at
		FROM products p
		LEFT JOIN categories c ON p.category_id = c.id
		WHERE p.id = $1
	`
	err := DB.QueryRow(query, id).Scan(
		&p.ID, &p.SKU, &p.Name, &p.CategoryID, &p.CategoryName,
		&p.Description, &p.PurchasePrice, &p.SellingPrice, &p.StockQuantity, &p.MinStockLevel, &p.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// CreateProduct إنشاء منتج جديد في النظام
func CreateProduct(p *Product) error {
	query := `
		INSERT INTO products (sku, name, category_id, description, purchase_price, selling_price, stock_quantity, min_stock_level)
		VALUES ($1, $2, $3, $4, $5, $6, 0.0, $7)
		RETURNING id, created_at
	`
	err := DB.QueryRow(query, p.SKU, p.Name, p.CategoryID, p.Description, p.PurchasePrice, p.SellingPrice, p.MinStockLevel).Scan(&p.ID, &p.CreatedAt)
	return err
}

// UpdateProduct تعديل معلومات منتج قائم
func UpdateProduct(p *Product) error {
	query := `
		UPDATE products
		SET sku = $1, name = $2, category_id = $3, description = $4, purchase_price = $5, selling_price = $6, min_stock_level = $7
		WHERE id = $8
	`
	_, err := DB.Exec(query, p.SKU, p.Name, p.CategoryID, p.Description, p.PurchasePrice, p.SellingPrice, p.MinStockLevel, p.ID)
	return err
}

// DeleteProduct حذف منتج
func DeleteProduct(id int) error {
	_, err := DB.Exec("DELETE FROM products WHERE id = $1", id)
	return err
}

// GetCategories جلب قائمة التصنيفات
func GetCategories() ([]Category, error) {
	rows, err := DB.Query("SELECT id, name, description, created_at FROM categories ORDER BY name ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []Category
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Description, &c.CreatedAt); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return categories, nil
}

// CreateCategory إضافة تصنيف جديد للمنتجات
func CreateCategory(name, description string) error {
	_, err := DB.Exec("INSERT INTO categories (name, description) VALUES ($1, $2) ON CONFLICT (name) DO NOTHING", name, description)
	return err
}

// AdjustStock تعديل كميات المخزون يدوياً (تسوية جردية، بضاعة تالفة، هدايا)
func AdjustStock(adj *StockAdjustment) error {
	tx, err := DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 1. جلب الكمية الحالية وسعر الشراء للمنتج
	var currentStock, purchasePrice float64
	var prodName string
	err = tx.QueryRow("SELECT stock_quantity, purchase_price, name FROM products WHERE id = $1", adj.ProductID).Scan(&currentStock, &purchasePrice, &prodName)
	if err != nil {
		return err
	}

	var newStock float64
	var diffQuantity float64

	switch adj.Type {
	case "IN":
		diffQuantity = adj.Quantity
		newStock = currentStock + diffQuantity
	case "OUT":
		diffQuantity = -adj.Quantity
		newStock = currentStock + diffQuantity // ستطرح تلقائياً لأنها سالبة
	case "SET":
		newStock = adj.Quantity
		diffQuantity = newStock - currentStock
	default:
		return fmt.Errorf("نوع تعديل غير معروف: %s", adj.Type)
	}

	// 2. تحديث كمية المنتج في جدول المنتجات
	_, err = tx.Exec("UPDATE products SET stock_quantity = $1 WHERE id = $2", newStock, adj.ProductID)
	if err != nil {
		return err
	}

	// 3. إدراج سجل التعديل
	queryAdj := `
		INSERT INTO stock_adjustments (product_id, type, quantity, reason, adjusted_by)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`
	err = tx.QueryRow(queryAdj, adj.ProductID, adj.Type, adj.Quantity, adj.Reason, adj.AdjustedBy).Scan(&adj.ID, &adj.CreatedAt)
	if err != nil {
		return err
	}

	// 4. إنشاء قيد محاسبي إذا كان هناك فرق في القيمة المالية للمخزن (التسويات الجردية تؤثر مالياً)
	// القيمة المالية للتسوية = فرق الكمية * سعر الشراء للمنتج
	valueDiff := diffQuantity * purchasePrice
	if valueDiff != 0 {
		var transID int
		ref := fmt.Sprintf("ADJ-%d", adj.ID)
		desc := fmt.Sprintf("قيد تسوية مخزون يدوية للمنتج (%s) - السبب: %s", prodName, adj.Reason)
		err = tx.QueryRow("INSERT INTO transactions (reference, date, description) VALUES ($1, $2, $3) RETURNING id",
			ref, adj.CreatedAt.Format("2006-01-02"), desc).Scan(&transID)
		if err != nil {
			return err
		}

		// تحديد الحسابات المعنية:
		// حساب المخزون (1200) وحساب الأرباح والخسائر الجردية / تسويات المخزون (6400 - مصروفات إدارية أخرى)
		var invAccID, adjAccID int
		err = tx.QueryRow("SELECT id FROM accounts WHERE code = '1200'").Scan(&invAccID)
		if err != nil {
			return err
		}
		err = tx.QueryRow("SELECT id FROM accounts WHERE code = '6400'").Scan(&adjAccID)
		if err != nil {
			return err
		}

		if valueDiff > 0 {
			// زيادة في المخزون: مدين حساب المخزون (1200)، دائن حساب تسويات المخزون (6400 - يقلل المصاريف أو يعتبر إيراد فرعي)
			_, err = tx.Exec("INSERT INTO transaction_lines (transaction_id, account_id, debit, credit) VALUES ($1, $2, $3, 0.0)", transID, invAccID, valueDiff)
			if err != nil {
				return err
			}
			_, err = tx.Exec("INSERT INTO transaction_lines (transaction_id, account_id, debit, credit) VALUES ($1, $2, 0.0, $3)", transID, adjAccID, valueDiff)
			if err != nil {
				return err
			}

			// تحديث أرصدة الحسابات المحاسبية
			_, err = tx.Exec("UPDATE accounts SET balance = balance + $1 WHERE id = $2", valueDiff, invAccID)
			if err != nil {
				return err
			}
			_, err = tx.Exec("UPDATE accounts SET balance = balance - $1 WHERE id = $2", valueDiff, adjAccID) // رصيد المصروف يقل بالدائنية
			if err != nil {
				return err
			}
		} else {
			// نقص في المخزون (تالف مثلاً): مدين حساب خسائر تسوية المخزن (6400)، دائن حساب المخزن (1200)
			absVal := -valueDiff
			_, err = tx.Exec("INSERT INTO transaction_lines (transaction_id, account_id, debit, credit) VALUES ($1, $2, $3, 0.0)", transID, adjAccID, absVal)
			if err != nil {
				return err
			}
			_, err = tx.Exec("INSERT INTO transaction_lines (transaction_id, account_id, debit, credit) VALUES ($1, $2, 0.0, $3)", transID, invAccID, absVal)
			if err != nil {
				return err
			}

			// تحديث أرصدة الحسابات المحاسبية
			_, err = tx.Exec("UPDATE accounts SET balance = balance + $1 WHERE id = $2", absVal, adjAccID)
			if err != nil {
				return err
			}
			_, err = tx.Exec("UPDATE accounts SET balance = balance - $1 WHERE id = $2", absVal, invAccID)
			if err != nil {
				return err
			}
		}
	}

	return tx.Commit()
}

// GetStockAdjustments جلب كافة تعديلات المخزون
func GetStockAdjustments() ([]StockAdjustment, error) {
	query := `
		SELECT sa.id, sa.product_id, p.name as product_name, sa.type, sa.quantity, sa.reason, COALESCE(sa.adjusted_by, '') as adjusted_by, sa.created_at
		FROM stock_adjustments sa
		JOIN products p ON sa.product_id = p.id
		ORDER BY sa.id DESC
	`
	rows, err := DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var adjustments []StockAdjustment
	for rows.Next() {
		var sa StockAdjustment
		err := rows.Scan(&sa.ID, &sa.ProductID, &sa.ProductName, &sa.Type, &sa.Quantity, &sa.Reason, &sa.AdjustedBy, &sa.CreatedAt)
		if err != nil {
			return nil, err
		}
		adjustments = append(adjustments, sa)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return adjustments, nil
}
