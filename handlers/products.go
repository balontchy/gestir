package handlers

import (
	"gestir/db"
	"gestir/templates"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// ProductsHandler معالجة عرض قائمة المنتجات مع تفعيل البحث السلس عبر HTMX
func ProductsHandler(c *gin.Context) {
	search := c.Query("search")
	categoryID, _ := strconv.Atoi(c.Query("category_id"))

	products, err := db.GetProducts(search, categoryID)
	if err != nil {
		c.String(http.StatusInternalServerError, "خطأ في جلب قائمة المنتجات: %v", err)
		return
	}

	settings := getCompanySettings()

	// إذا كان الطلب قادماً عبر HTMX، نقوم بتصيير صفوف الجدول فقط لتحديث ديناميكي سريع
	if c.GetHeader("HX-Request") == "true" {
		HTML(c, http.StatusOK, templates.ProductRows(products, settings))
		return
	}

	categories, err := db.GetCategories()
	if err != nil {
		c.String(http.StatusInternalServerError, "خطأ في جلب التصنيفات: %v", err)
		return
	}

	HTML(c, http.StatusOK, templates.ProductsPage(products, categories, settings))
}

// CreateProductHandler إنشاء منتج جديد
func CreateProductHandler(c *gin.Context) {
	sku := c.PostForm("sku")
	name := c.PostForm("name")
	categoryID, _ := strconv.Atoi(c.PostForm("category_id"))
	minStockLevel, _ := strconv.ParseFloat(c.PostForm("min_stock_level"), 64)
	purchasePrice, _ := strconv.ParseFloat(c.PostForm("purchase_price"), 64)
	sellingPrice, _ := strconv.ParseFloat(c.PostForm("selling_price"), 64)
	description := c.PostForm("description")

	p := db.Product{
		SKU:           sku,
		Name:          name,
		CategoryID:    categoryID,
		MinStockLevel: minStockLevel,
		PurchasePrice: purchasePrice,
		SellingPrice:  sellingPrice,
		Description:   description,
	}

	if err := db.CreateProduct(&p); err != nil {
		c.String(http.StatusInternalServerError, "فشل إنشاء المنتج: %v", err)
		return
	}

	c.Redirect(http.StatusSeeOther, "/products")
}

// AdjustStockHandler تعديل مخزون منتج يدوياً
func AdjustStockHandler(c *gin.Context) {
	productID, _ := strconv.Atoi(c.PostForm("product_id"))
	adjType := c.PostForm("type") // IN, OUT, SET
	quantity, _ := strconv.ParseFloat(c.PostForm("quantity"), 64)
	reason := c.PostForm("reason")

	adj := db.StockAdjustment{
		ProductID:  productID,
		Type:       adjType,
		Quantity:   quantity,
		Reason:     reason,
		AdjustedBy: "مدير النظام", // مستخدم افتراضي لنظام الشركة الواحدة
	}

	if err := db.AdjustStock(&adj); err != nil {
		c.String(http.StatusInternalServerError, "فشل تعديل وتسوية المخزون: %v", err)
		return
	}

	c.Redirect(http.StatusSeeOther, "/products")
}

// DeleteProductHandler حذف منتج
func DeleteProductHandler(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := db.DeleteProduct(id); err != nil {
		c.String(http.StatusInternalServerError, "فشل حذف المنتج: %v", err)
		return
	}
	c.Redirect(http.StatusSeeOther, "/products")
}

// UpdateProductHandler تحديث بيانات منتج
func UpdateProductHandler(c *gin.Context) {
	id, _ := strconv.Atoi(c.PostForm("id"))
	sku := c.PostForm("sku")
	name := c.PostForm("name")
	categoryID, _ := strconv.Atoi(c.PostForm("category_id"))
	minStockLevel, _ := strconv.ParseFloat(c.PostForm("min_stock_level"), 64)
	purchasePrice, _ := strconv.ParseFloat(c.PostForm("purchase_price"), 64)
	sellingPrice, _ := strconv.ParseFloat(c.PostForm("selling_price"), 64)
	description := c.PostForm("description")

	p := db.Product{
		ID:            id,
		SKU:           sku,
		Name:          name,
		CategoryID:    categoryID,
		MinStockLevel: minStockLevel,
		PurchasePrice: purchasePrice,
		SellingPrice:  sellingPrice,
		Description:   description,
	}

	if err := db.UpdateProduct(&p); err != nil {
		c.String(http.StatusInternalServerError, "فشل تحديث بيانات المنتج: %v", err)
		return
	}

	c.Redirect(http.StatusSeeOther, "/products")
}

// CreateCategoryHandler إنشاء تصنيف جديد للمنتجات
func CreateCategoryHandler(c *gin.Context) {
	name := c.PostForm("name")
	description := c.PostForm("description")

	if name == "" {
		c.String(http.StatusBadRequest, "اسم التصنيف مطلوب")
		return
	}

	if err := db.CreateCategory(name, description); err != nil {
		c.String(http.StatusInternalServerError, "فشل إنشاء التصنيف: %v", err)
		return
	}

	c.Redirect(http.StatusSeeOther, "/products")
}


