package handlers

import (
	"gestir/db"
	"gestir/templates"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// ContactsHandler عرض قائمة العملاء والموردين بشكل متوازٍ
func ContactsHandler(c *gin.Context) {
	customers, err := db.GetContacts("CUSTOMER")
	if err != nil {
		c.String(http.StatusInternalServerError, "خطأ في جلب العملاء: %v", err)
		return
	}

	suppliers, err := db.GetContacts("SUPPLIER")
	if err != nil {
		c.String(http.StatusInternalServerError, "خطأ في جلب الموردين: %v", err)
		return
	}

	settings := getCompanySettings()
	HTML(c, http.StatusOK, templates.ContactsPage(customers, suppliers, settings))
}

// CreateContactHandler تسجيل جهة اتصال جديدة (عميل أو مورد)
func CreateContactHandler(c *gin.Context) {
	cType := c.PostForm("type") // CUSTOMER, SUPPLIER
	name := c.PostForm("name")
	phone := c.PostForm("phone")
	email := c.PostForm("email")
	address := c.PostForm("address")

	contact := db.Contact{
		Type:    cType,
		Name:    name,
		Phone:   phone,
		Email:   email,
		Address: address,
	}

	if err := db.CreateContact(&contact); err != nil {
		c.String(http.StatusInternalServerError, "خطأ في حفظ جهة الاتصال: %v", err)
		return
	}

	c.Redirect(http.StatusSeeOther, "/contacts")
}

// UpdateContactHandler تحديث بيانات جهة اتصال
func UpdateContactHandler(c *gin.Context) {
	id, _ := strconv.Atoi(c.PostForm("id"))
	cType := c.PostForm("type") // CUSTOMER, SUPPLIER
	name := c.PostForm("name")
	phone := c.PostForm("phone")
	email := c.PostForm("email")
	address := c.PostForm("address")

	contact := db.Contact{
		ID:      id,
		Type:    cType,
		Name:    name,
		Phone:   phone,
		Email:   email,
		Address: address,
	}

	if err := db.UpdateContact(&contact); err != nil {
		c.String(http.StatusInternalServerError, "خطأ في تعديل جهة الاتصال: %v", err)
		return
	}

	c.Redirect(http.StatusSeeOther, "/contacts")
}
