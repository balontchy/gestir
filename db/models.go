package db

import "time"

// CompanySettings يمثل إعدادات الشركة الفردية
type CompanySettings struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`      // اسم الشركة
	Address   string    `json:"address"`   // العنوان
	Phone     string    `json:"phone"`     // الهاتف
	Email     string    `json:"email"`     // البريد الإلكتروني
	TaxID     string    `json:"tax_id"`    // الرقم الضريبي
	Currency  string    `json:"currency"`  // العملة (مثال: ر.س، د.أ، ج.م)
	LogoURL   string    `json:"logo_url"`  // رابط الشعار
	UpdatedAt time.Time `json:"updated_at"`
}

// Category يمثل تصنيف المنتجات
type Category struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`        // اسم التصنيف
	Description string    `json:"description"` // وصف التصنيف
	CreatedAt   time.Time `json:"created_at"`
}

// Product يمثل المنتج في المخزن
type Product struct {
	ID            int       `json:"id"`
	SKU           string    `json:"sku"`           // الرمز التعريفي للمنتج (باركود/SKU)
	Name          string    `json:"name"`          // اسم المنتج
	CategoryID    int       `json:"category_id"`   // معرف التصنيف
	CategoryName  string    `json:"category_name"` // اسم التصنيف (حقل إضافي للعرض)
	Description   string    `json:"description"`   // الوصف
	PurchasePrice float64   `json:"purchase_price"`// سعر الشراء
	SellingPrice  float64   `json:"selling_price"` // سعر البيع
	StockQuantity float64   `json:"stock_quantity"`// الكمية الحالية بالمخزن
	MinStockLevel float64   `json:"min_stock_level"`// الحد الأدنى للمخزون للتنبيه
	CreatedAt     time.Time `json:"created_at"`
}

// StockAdjustment يمثل تعديل مخزون يدوي
type StockAdjustment struct {
	ID          int       `json:"id"`
	ProductID   int       `json:"product_id"`
	ProductName string    `json:"product_name"` // اسم المنتج للعرض
	Type        string    `json:"type"`         // نوع التعديل: IN (إدخال) / OUT (إخراج) / SET (تعيين كمية محددة)
	Quantity    float64   `json:"quantity"`     // الكمية
	Reason      string    `json:"reason"`       // السبب (تالف، تسوية، الخ)
	AdjustedBy  string    `json:"adjusted_by"`  // اسم الموظف المعدل
	CreatedAt   time.Time `json:"created_at"`
}

// Contact يمثل عميل أو مورد
type Contact struct {
	ID        int       `json:"id"`
	Type      string    `json:"type"`       // CUSTOMER (عميل) أو SUPPLIER (مورد)
	Name      string    `json:"name"`       // الاسم
	Phone     string    `json:"phone"`      // الهاتف
	Email     string    `json:"email"`      // البريد الإلكتروني
	Address   string    `json:"address"`    // العنوان
	CreatedAt time.Time `json:"created_at"`
}

// Invoice يمثل فاتورة (مبيعات أو مشتريات)
type Invoice struct {
	ID            int           `json:"id"`
	InvoiceNumber string        `json:"invoice_number"` // رقم الفاتورة المميز
	Type          string        `json:"type"`           // SALES (مبيعات) أو PURCHASE (مشتريات)
	EntityID      int           `json:"entity_id"`      // معرف العميل أو المورد
	EntityName    string        `json:"entity_name"`    // اسم العميل أو المورد للعرض
	Date          time.Time     `json:"date"`           // تاريخ الفاتورة
	Subtotal      float64       `json:"subtotal"`       // المجموع قبل الضريبة والخصم
	TaxRate       float64       `json:"tax_rate"`       // نسبة الضريبة (مثال: 0.15 لـ 15%)
	TaxAmount     float64       `json:"tax_amount"`     // قيمة الضريبة
	Discount      float64       `json:"discount"`       // قيمة الخصم
	Total         float64       `json:"total"`          // المجموع الكلي النهائي
	Status        string        `json:"status"`         // PAID (مدفوعة)، PARTIAL (مدفوعة جزئياً)، UNPAID (غير مدفوعة)
	PaymentMethod string        `json:"payment_method"` // CASH (نقدي)، BANK_TRANSFER (تحويل بنكي)، CREDIT (آجل)
	Notes         string        `json:"notes"`          // ملاحظات
	Items         []InvoiceItem `json:"items"`          // بنود الفاتورة
	CreatedAt     time.Time     `json:"created_at"`
}

// InvoiceItem يمثل بند من بنود الفاتورة
type InvoiceItem struct {
	ID          int     `json:"id"`
	InvoiceID   int     `json:"invoice_id"`
	ProductID   int     `json:"product_id"`
	ProductName string  `json:"product_name"` // اسم المنتج للعرض
	ProductSKU  string  `json:"product_sku"`  // باركود المنتج
	Quantity    float64 `json:"quantity"`     // الكمية
	UnitPrice   float64 `json:"unit_price"`   // سعر الوحدة
	Total       float64 `json:"total"`        // الإجمالي للبند
}

// Account يمثل حساباً في شجرة الحسابات (Chart of Accounts)
type Account struct {
	ID        int     `json:"id"`
	Code      string  `json:"code"`      // رمز الحساب (مثال: 1010)
	Name      string  `json:"name"`      // اسم الحساب (مثال: الصندوق)
	Type      string  `json:"type"`      // نوع الحساب: ASSET, LIABILITY, EQUITY, REVENUE, EXPENSE
	Balance   float64 `json:"balance"`   // الرصيد الحالي للحساب
	CreatedAt time.Time
}

// Transaction يمثل قيد يومية محاسبي (Journal Entry)
type Transaction struct {
	ID          int               `json:"id"`
	Reference   string            `json:"reference"`   // مرجع القيد (مثال: رقم الفاتورة أو رقم سند الصرف)
	Date        time.Time         `json:"date"`        // تاريخ القيد
	Description string            `json:"description"` // وصف القيد
	Lines       []TransactionLine `json:"lines"`       // بنود القيد المدين والدائن
	CreatedAt   time.Time         `json:"created_at"`
}

// TransactionLine يمثل بند من بنود القيد المحاسبي
type TransactionLine struct {
	ID            int     `json:"id"`
	TransactionID int     `json:"transaction_id"`
	AccountID     int     `json:"account_id"`
	AccountCode   string  `json:"account_code"` // رمز الحساب
	AccountName   string  `json:"account_name"` // اسم الحساب
	Debit         float64 `json:"debit"`        // مدين
	Credit        float64 `json:"credit"`       // دائن
}

// Expense يمثل سند صرف مصروف
type Expense struct {
	ID            int       `json:"id"`
	AccountID     int       `json:"account_id"`     // حساب المصروف المدين (مثال: مصروف الإيجار)
	AccountName   string    `json:"account_name"`   // اسم الحساب
	PaymentSource string    `json:"payment_source"` // مصدر الدفع: CASH (الخزينة) أو BANK (البنك)
	Amount        float64   `json:"amount"`         // القيمة
	Description   string    `json:"description"`    // بيان الصرف / الوصف
	Date          time.Time `json:"date"`           // تاريخ المصروف
	CreatedBy     string    `json:"created_by"`     // الشخص المسجل المصروف
	CreatedAt     time.Time `json:"created_at"`
}
