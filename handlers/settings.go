package handlers

import (
	"gestir/db"
	"gestir/templates"
	"net/http"

	"github.com/gin-gonic/gin"
)

// SettingsHandler عرض صفحة الإعدادات وتخصيص بيانات المنشأة
func SettingsHandler(c *gin.Context) {
	settings := getCompanySettings()
	HTML(c, http.StatusOK, templates.SettingsPage(settings))
}

// UpdateSettingsHandler تحديث بيانات الشركة والملف الضريبي بقاعدة البيانات
func UpdateSettingsHandler(c *gin.Context) {
	name := c.PostForm("name")
	address := c.PostForm("address")
	phone := c.PostForm("phone")
	email := c.PostForm("email")
	taxID := c.PostForm("tax_id")
	currency := c.PostForm("currency")

	query := `
		UPDATE company_settings 
		SET name = $1, address = $2, phone = $3, email = $4, tax_id = $5, currency = $6, updated_at = CURRENT_TIMESTAMP
		WHERE id = 1
	`
	_, err := db.DB.Exec(query, name, address, phone, email, taxID, currency)
	if err != nil {
		c.String(http.StatusInternalServerError, "فشل تحديث الإعدادات بقاعدة البيانات: %v", err)
		return
	}

	c.Redirect(http.StatusSeeOther, "/settings")
}
