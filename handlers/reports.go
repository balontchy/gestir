package handlers

import (
	"gestir/db"
	"gestir/templates"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// ChartOfAccountsHandler عرض دليل الحسابات
func ChartOfAccountsHandler(c *gin.Context) {
	accounts, err := db.GetAccounts()
	if err != nil {
		c.String(http.StatusInternalServerError, "خطأ في جلب دليل الحسابات: %v", err)
		return
	}

	settings := getCompanySettings()
	HTML(c, http.StatusOK, templates.ChartOfAccountsPage(accounts, settings))
}

// JournalHandler عرض دفتر اليومية العامة والقيود المحاسبية
func JournalHandler(c *gin.Context) {
	transactions, err := db.GetTransactions()
	if err != nil {
		c.String(http.StatusInternalServerError, "خطأ في جلب قيود اليومية العامة: %v", err)
		return
	}

	settings := getCompanySettings()
	HTML(c, http.StatusOK, templates.JournalPage(transactions, settings))
}

// IncomeStatementHandler عرض وتوليد قائمة الدخل لفترة محددة
func IncomeStatementHandler(c *gin.Context) {
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	now := time.Now()
	// تعيين تاريخ افتراضي (بداية السنة الحالية) إذا لم يتم تحديده
	if startDateStr == "" {
		startDateStr = time.Date(now.Year(), 1, 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02")
	}
	if endDateStr == "" {
		endDateStr = now.Format("2006-01-02")
	}

	startDate, err1 := time.Parse("2006-01-02", startDateStr)
	endDate, err2 := time.Parse("2006-01-02", endDateStr)

	if err1 != nil || err2 != nil {
		c.String(http.StatusBadRequest, "صيغة التاريخ غير صحيحة، يجب أن تكون YYYY-MM-DD")
		return
	}

	// ضبط نهاية اليوم عند الساعة 23:59:59 لتضمين الحركات الحاصلة بآخر يوم بالكامل
	endDate = endDate.Add(24*time.Hour - time.Second)

	statement, err := db.GetIncomeStatement(startDate, endDate)
	if err != nil {
		c.String(http.StatusInternalServerError, "خطأ في توليد قائمة الدخل: %v", err)
		return
	}

	settings := getCompanySettings()
	HTML(c, http.StatusOK, templates.IncomeStatementPage(statement, startDateStr, endDateStr, settings))
}

// LedgerHandler كشف حساب تفصيلي لدفتر الأستاذ العام
func LedgerHandler(c *gin.Context) {
	accountCode := c.Query("account_code")
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	now := time.Now()
	if startDateStr == "" {
		startDateStr = time.Date(now.Year(), 1, 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02")
	}
	if endDateStr == "" {
		endDateStr = now.Format("2006-01-02")
	}

	accounts, err := db.GetAccounts()
	if err != nil {
		c.String(http.StatusInternalServerError, "خطأ في جلب دليل الحسابات: %v", err)
		return
	}

	var entries []db.LedgerEntry
	if accountCode != "" {
		startDate, _ := time.Parse("2006-01-02", startDateStr)
		endDate, _ := time.Parse("2006-01-02", endDateStr)
		endDate = endDate.Add(24*time.Hour - time.Second)

		var errLedger error
		entries, errLedger = db.GetLedgerReport(accountCode, startDate, endDate)
		if errLedger != nil {
			c.String(http.StatusInternalServerError, "خطأ في جلب حركات كشف الحساب: %v", errLedger)
			return
		}
	}

	settings := getCompanySettings()
	HTML(c, http.StatusOK, templates.LedgerPage(accounts, entries, accountCode, startDateStr, endDateStr, settings))
}
