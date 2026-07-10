package handlers

import (
	"gestir/db"
	"gestir/templates"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// ExpensesHandler عرض المصروفات التشغيلية وحسابات الخزينة
func ExpensesHandler(c *gin.Context) {
	expenses, err := db.GetExpenses()
	if err != nil {
		c.String(http.StatusInternalServerError, "خطأ في جلب قائمة المصروفات: %v", err)
		return
	}

	// جلب دليل الحسابات وتصفية حسابات المصاريف فقط (تبدأ بالرمز 6) لتقديمها في فورم الصرف
	allAccounts, err := db.GetAccounts()
	if err != nil {
		c.String(http.StatusInternalServerError, "خطأ في جلب دليل الحسابات: %v", err)
		return
	}

	var expenseAccounts []db.Account
	for _, acc := range allAccounts {
		if len(acc.Code) > 0 && acc.Code[0] == '6' {
			expenseAccounts = append(expenseAccounts, acc)
		}
	}

	stats, err := db.GetDashboardStats()
	if err != nil {
		c.String(http.StatusInternalServerError, "خطأ في جلب إحصائيات الخزينة: %v", err)
		return
	}

	settings := getCompanySettings()
	HTML(c, http.StatusOK, templates.ExpensesPage(expenses, expenseAccounts, stats, settings))
}

// CreateExpenseHandler تسجيل قيد مصروف جديد يدوياً في الخزينة
func CreateExpenseHandler(c *gin.Context) {
	accountID, _ := strconv.Atoi(c.PostForm("account_id"))
	paymentSource := c.PostForm("payment_source") // CASH, BANK
	amount, _ := strconv.ParseFloat(c.PostForm("amount"), 64)
	description := c.PostForm("description")
	dateStr := c.PostForm("date")

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		date = time.Now()
	}

	exp := db.Expense{
		AccountID:     accountID,
		PaymentSource: paymentSource,
		Amount:        amount,
		Description:   description,
		Date:          date,
		CreatedBy:     "مدير النظام", // المستخدم الافتراضي
	}

	if err := db.CreateExpense(&exp); err != nil {
		c.String(http.StatusInternalServerError, "خطأ في حفظ وترحيل سند الصرف: %v", err)
		return
	}

	c.Redirect(http.StatusSeeOther, "/expenses")
}

// UpdateExpenseHandler تحديث بيانات مصروف
func UpdateExpenseHandler(c *gin.Context) {
	id, _ := strconv.Atoi(c.PostForm("id"))
	accountID, _ := strconv.Atoi(c.PostForm("account_id"))
	paymentSource := c.PostForm("payment_source") // CASH, BANK
	amount, _ := strconv.ParseFloat(c.PostForm("amount"), 64)
	description := c.PostForm("description")
	dateStr := c.PostForm("date")

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		date = time.Now()
	}

	exp := db.Expense{
		ID:            id,
		AccountID:     accountID,
		PaymentSource: paymentSource,
		Amount:        amount,
		Description:   description,
		Date:          date,
		CreatedBy:     "مدير النظام",
	}

	if err := db.UpdateExpense(&exp); err != nil {
		c.String(http.StatusInternalServerError, "خطأ في تعديل وترحيل سند الصرف: %v", err)
		return
	}

	c.Redirect(http.StatusSeeOther, "/expenses")
}
