package handlers

import (
	"gestir/db"
	"gestir/templates"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// InvoicesHandler عرض الفواتير المحددة (مبيعات أو مشتريات)
func InvoicesHandler(c *gin.Context) {
	invType := c.Param("type") // sales أو purchase
	dbType := "SALES"
	if invType == "purchase" {
		dbType = "PURCHASE"
	}

	invoices, err := db.GetInvoices(dbType)
	if err != nil {
		c.String(http.StatusInternalServerError, "خطأ في جلب الفواتير: %v", err)
		return
	}

	settings := getCompanySettings()
	HTML(c, http.StatusOK, templates.InvoicesPage(invoices, dbType, settings))
}

// NewInvoiceHandler عرض صفحة إنشاء فاتورة جديدة
func NewInvoiceHandler(c *gin.Context) {
	invType := c.Param("type") // sales أو purchase
	dbType := "SALES"
	contactType := "CUSTOMER"
	if invType == "purchase" {
		dbType = "PURCHASE"
		contactType = "SUPPLIER"
	}

	contacts, err := db.GetContacts(contactType)
	if err != nil {
		c.String(http.StatusInternalServerError, "خطأ في جلب العملاء/الموردين: %v", err)
		return
	}

	products, err := db.GetProducts("", 0)
	if err != nil {
		c.String(http.StatusInternalServerError, "خطأ في جلب المنتجات: %v", err)
		return
	}

	settings := getCompanySettings()
	HTML(c, http.StatusOK, templates.InvoiceCreatePage(contacts, products, dbType, settings))
}

// CreateInvoiceHandler معالجة تسليم واستقبال فورم إنشاء الفاتورة وحفظها محاسبياً ومستودعياً
func CreateInvoiceHandler(c *gin.Context) {
	invType := c.PostForm("type") // SALES أو PURCHASE
	entityID, _ := strconv.Atoi(c.PostForm("entity_id"))
	dateStr := c.PostForm("date")
	paymentMethod := c.PostForm("payment_method")
	notes := c.PostForm("notes")
	subtotal, _ := strconv.ParseFloat(c.PostForm("subtotal"), 64)
	discount, _ := strconv.ParseFloat(c.PostForm("discount"), 64)
	taxRate, _ := strconv.ParseFloat(c.PostForm("tax_rate"), 64)
	taxAmount, _ := strconv.ParseFloat(c.PostForm("tax_amount"), 64)
	total, _ := strconv.ParseFloat(c.PostForm("total"), 64)

	// تحليل التاريخ
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		date = time.Now()
	}

	// جلب المصفوفات الديناميكية للمنتجات المضافة بالـ Javascript
	productIDs := c.PostFormArray("product_id[]")
	quantities := c.PostFormArray("quantity[]")
	unitPrices := c.PostFormArray("unit_price[]")

	var items []db.InvoiceItem
	for i := 0; i < len(productIDs); i++ {
		pID, _ := strconv.Atoi(productIDs[i])
		qty, _ := strconv.ParseFloat(quantities[i], 64)
		price, _ := strconv.ParseFloat(unitPrices[i], 64)

		if pID > 0 && qty > 0 {
			items = append(items, db.InvoiceItem{
				ProductID: pID,
				Quantity:  qty,
				UnitPrice: price,
				Total:     qty * price,
			})
		}
	}

	if len(items) == 0 {
		c.String(http.StatusBadRequest, "يجب إضافة بند بضاعة واحد على الأقل لحفظ الفاتورة")
		return
	}

	// تعيين حالة الدفع
	status := "PAID"
	if paymentMethod == "CREDIT" {
		status = "UNPAID"
	}

	inv := db.Invoice{
		Type:          invType,
		EntityID:      entityID,
		Date:          date,
		Subtotal:      subtotal,
		TaxRate:       taxRate,
		TaxAmount:     taxAmount,
		Discount:      discount,
		Total:         total,
		Status:        status,
		PaymentMethod: paymentMethod,
		Notes:         notes,
		Items:         items,
	}

	if err := db.CreateInvoice(&inv); err != nil {
		c.String(http.StatusInternalServerError, "خطأ في حفظ وترحيل الفاتورة محاسبياً: %v", err)
		return
	}

	// إعادة التوجيه لصفحة الفواتير
	redirectType := "sales"
	if invType == "PURCHASE" {
		redirectType = "purchase"
	}
	c.Redirect(http.StatusSeeOther, "/invoices/"+redirectType)
}

// ViewInvoiceHandler عرض تفاصيل فاتورة معينة
func ViewInvoiceHandler(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	inv, err := db.GetInvoiceByID(id)
	if err != nil {
		c.String(http.StatusNotFound, "لم يتم العثور على الفاتورة المطلوبة: %v", err)
		return
	}

	settings := getCompanySettings()
	HTML(c, http.StatusOK, templates.InvoiceViewPage(inv, settings))
}
