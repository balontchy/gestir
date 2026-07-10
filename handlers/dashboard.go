package handlers

import (
	"gestir/db"
	"gestir/templates"
	"net/http"

	"github.com/gin-gonic/gin"
)

// DashboardHandler معالجة طلب صفحة لوحة التحكم الرئيسية
func DashboardHandler(c *gin.Context) {
	stats, err := db.GetDashboardStats()
	if err != nil {
		c.String(http.StatusInternalServerError, "خطأ في جلب إحصائيات لوحة التحكم: %v", err)
		return
	}
	settings := getCompanySettings()
	HTML(c, http.StatusOK, templates.Dashboard(stats, settings))
}
