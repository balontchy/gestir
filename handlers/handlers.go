package handlers

import (
	"gestir/db"
	"github.com/a-h/templ"
	"github.com/gin-gonic/gin"
)

// HTML هي دالة مساعدة لتصيير قوالب Templ داخل مسارات Gin
func HTML(c *gin.Context, status int, comp templ.Component) {
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.Status(status)
	err := comp.Render(c.Request.Context(), c.Writer)
	if err != nil {
		_ = c.Error(err)
	}
}

// getCompanySettings جلب إعدادات الشركة الافتراضية لعرضها في القالب العام
func getCompanySettings() db.CompanySettings {
	var settings db.CompanySettings
	err := db.DB.QueryRow("SELECT id, name, address, phone, email, tax_id, currency, logo_url FROM company_settings LIMIT 1").
		Scan(&settings.ID, &settings.Name, &settings.Address, &settings.Phone, &settings.Email, &settings.TaxID, &settings.Currency, &settings.LogoURL)
	if err != nil {
		return db.CompanySettings{
			Name:     "شركة البركة للتجارة والتوزيع",
			Currency: "د.م.",
			TaxID:    "12345678",
		}
	}
	return settings
}
