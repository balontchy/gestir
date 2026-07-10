// قاموس الترجمات (العربية هي اللغة الافتراضية للنظام)
const dictionary = {
    "en": {
        // Sidebar & general
        "البركة المحاسبي": "Al-Barakah ERP",
        "لوحة التحكم": "Dashboard",
        "المنتجات والمستودع": "Products & Inventory",
        "المنتجات والمستودع": "Products & Inventory",
        "المنتجات والمستودعات": "Products & Inventory",
        "فاتورة مبيعات": "Sales Invoice",
        "فاتورة مشتريات": "Purchase Invoice",
        "المصروفات والخزينة": "Expenses & Treasury",
        "العملاء والموردين": "Contacts",
        "الحسابات واليومية": "Accounts & Journal",
        "التقارير المالية": "Financial Reports",
        "الإعدادات": "Settings",
        
        // Dashboard
        "مرحباً بك في نظام البركة المحاسبي": "Welcome to Al-Barakah Accounting",
        "إحصائيات اليوم والنشاط العام للمنشأة.": "Today's statistics and overall business activity.",
        "إجمالي المبيعات": "Total Sales",
        "إجمالي المشتريات": "Total Purchases",
        "صافي الربح": "Net Profit",
        "عدد المنتجات بالمخزن": "Products in Stock",
        "أحدث الفواتير الصادرة والواردة": "Latest Invoices",
        "عرض الكل": "View All",
        "المنتجات الأكثر مبيعاً": "Top Selling Products",
        "اسم المنتج": "Product Name",
        "الكمية المباعة": "Qty Sold",
        "الإيرادات المحققة": "Revenue Generated",
        
        // Invoice tables & columns
        "رقم الفاتورة": "Invoice No.",
        "النوع": "Type",
        "الجهة": "Entity",
        "التاريخ": "Date",
        "الإجمالي": "Total",
        "طريقة الدفع": "Payment Method",
        "الحالة": "Status",
        
        // Types & Statuses
        "SALES": "Sales",
        "PURCHASE": "Purchase",
        "PAID": "Paid",
        "PARTIAL": "Partial",
        "UNPAID": "Unpaid",
        "CASH": "Cash",
        "BANK_TRANSFER": "Bank Transfer",
        "CREDIT": "Credit",
        "مبيعات": "Sales",
        "مشتريات": "Purchases",
        "مدفوعة": "Paid",
        "غير مدفوعة": "Unpaid",
        "جزئية": "Partial",
        "نقدي": "Cash",
        "تحويل بنكي": "Bank Transfer",
        "آجل": "On Account",
        
        // Products page
        "إدارة المنتجات والمستودع": "Product & Inventory Management",
        "إدارة المنتجات والمستودعات": "Product & Inventory Management",
        "عرض وتعديل وضبط كميات المنتجات المتوفرة في المخزن.": "View and adjust product quantities in inventory.",
        "إضافة وتعديل أصناف المنتجات وتعديل كميات المخزون يدوياً.": "Add/edit products and adjust inventory quantities manually.",
        "إضافة منتج جديد": "Add New Product",
        "تعديل كمية المخزن": "Adjust Stock Level",
        "الرمز الدولي (SKU)": "SKU Code",
        "سعر الشراء": "Purchase Price",
        "سعر البيع": "Selling Price",
        "الكمية المتوفرة": "Available Qty",
        "التصنيف": "Category",
        "تنبيه المخزن": "Alert Level",
        "الإجراءات": "Actions",
        "حذف": "Delete",
        "إضافة منتج جديد للمستودع": "Add New Product to Inventory",
        "تعبئة البيانات الأساسية للمنتج لتسجيله في المخازن.": "Fill in product details to register in inventory.",
        "اسم المنتج التجاري": "Product Name",
        "اسم المنتج التجاري *": "Product Name *",
        "الرمز الدولي (SKU) *": "SKU Code *",
        "التصنيف *": "Category *",
        "اختر التصنيف": "Select Category",
        "الوصف التفصيلي للمنتج": "Detailed product description",
        "سعر الشراء الافتراضي *": "Default Purchase Price *",
        "سعر البيع الافتراضي *": "Default Selling Price *",
        "الكمية الابتدائية بالمخزن": "Initial Stock Quantity",
        "الحد الأدنى للتنبيه بالمخزون": "Minimum Stock Alert Level",
        "إلغاء": "Cancel",
        "حفظ المنتج": "Save Product",
        "تعديل": "Edit",
        "تعديل بيانات المنتج": "Edit Product Details",
        "تعديل جهة الاتصال": "Edit Contact",
        "تعديل سند الصرف والمصروف": "Edit Expense Voucher",
        
        // Adjust stock modal
        "تعديل كمية المخزن (يدوي)": "Manual Stock Adjustment",
        "ضبط كمية منتج محدد بالزيادة أو النقصان أو التعيين المباشر.": "Adjust a product's quantity (increase, decrease, or set directly).",
        "اختر المنتج *": "Select Product *",
        "اختر المنتج": "Select Product",
        "نوع الحركة *": "Adjustment Type *",
        "إضافة رصيد (زيادة)": "Add stock (Increase)",
        "صرف رصيد (نقصان)": "Remove stock (Decrease)",
        "تعيين رصيد مباشر": "Set exact quantity",
        "الكمية *": "Quantity *",
        "السبب / البيان": "Reason / Note",
        "الموظف المسؤول": "Responsible Employee",
        "حفظ التغييرات": "Save Changes",
        
        // Invoices pages
        "إدارة فواتير المبيعات": "Sales Invoices Management",
        "عرض وإصدار فواتير المبيعات والعملاء.": "View and issue sales invoices for customers.",
        "إنشاء فاتورة جديدة": "Create New Invoice",
        "إجمالي الفواتير": "Total Invoices",
        "إجمالي الضرائب المحصلة": "Total Tax Collected",
        "الفواتير غير المدفوعة": "Unpaid Invoices",
        "إدارة فواتير المشتريات": "Purchase Invoices Management",
        "عرض وإصدار فواتير المشتريات والموردين.": "View and issue purchase invoices from suppliers.",
        "إجمالي الضرائب المدفوعة": "Total Tax Paid",
        
        // New invoice page
        "إنشاء فاتورة مبيعات جديدة": "Create New Sales Invoice",
        "إنشاء فاتورة مشتريات جديدة": "Create New Purchase Invoice",
        "تعبئة تفاصيل الفاتورة واختيار العميل والمنتجات ليتم احتساب القيود تلقائياً.": "Fill details and choose items; ledger entries will be posted automatically.",
        "تعبئة تفاصيل الفاتورة واختيار المورد والمنتجات ليتم احتساب القيود تلقائياً.": "Fill details and choose items; ledger entries will be posted automatically.",
        "رقم الفاتورة *": "Invoice Number *",
        "العميل *": "Customer *",
        "المورد *": "Supplier *",
        "اختر العميل": "Select Customer",
        "اختر المورد": "Select Supplier",
        "تاريخ الفاتورة *": "Invoice Date *",
        "حالة الدفع *": "Payment Status *",
        "طريقة السداد *": "Payment Method *",
        "بنود الفاتورة *": "Invoice Items *",
        "المنتج": "Product",
        "الكمية": "Quantity",
        "سعر الوحدة": "Unit Price",
        "المجموع": "Total",
        "حذف السطر": "Delete Row",
        "إضافة سطر جديد": "Add Row",
        "المجموع الفرعي:": "Subtotal:",
        "الخصم المباشر:": "Direct Discount:",
        "ضريبة القيمة المضافة (15%):": "VAT (15%):",
        "الإجمالي النهائي:": "Grand Total:",
        "ملاحظات الفاتورة (شروط الدفع / التسليم)": "Invoice notes (payment terms / delivery)",
        "حفظ الفاتورة والترحيل": "Save Invoice & Post",
        
        // View invoice page
        "فاتورة مبيعات مبسطة": "Simplified Sales Invoice",
        "فاتورة مشتريات مبسطة": "Simplified Purchase Invoice",
        "فاتورة مبيعات ضريبية": "Tax Sales Invoice",
        "فاتورة مشتريات ضريبية": "Tax Purchase Invoice",
        "تاريخ الإصدار:": "Issue Date:",
        "حالة الفاتورة:": "Invoice Status:",
        "طريقة الدفع:": "Payment Method:",
        "بيانات العميل": "Customer Info",
        "بيانات المورد": "Supplier Info",
        "الاسم:": "Name:",
        "الهاتف:": "Phone:",
        "البريد:": "Email:",
        "العنوان:": "Address:",
        "الرقم الضريبي:": "Tax ID:",
        "اسم المنتج / الخدمة": "Product / Service Name",
        "الرمز": "SKU",
        "سعر الوحدة": "Unit Price",
        "الصافي قبل الضريبة:": "Net Before Tax:",
        "الخصم:": "Discount:",
        "الوعاء الضريبي:": "Tax Base:",
        "ضريبة القيمة المضافة (15%):": "VAT (15%):",
        "المبلغ المستحق الدفع:": "Amount Due:",
        "ملاحظات:": "Notes:",
        "نشكركم لتعاملكم معنا": "Thank you for doing business with us",
        "طباعة الفاتورة": "Print Invoice",
        "الرجوع للفواتير": "Back to Invoices",
        
        // Expenses page
        "المصروفات وسندات الصرف": "Expenses & Disbursements",
        "تسجيل المصروفات التشغيلية والعمومية وتأثيرها على الخزينة.": "Record operating and general expenses and their impact on treasury.",
        "تسجيل مصروف جديد": "Record New Expense",
        "إجمالي المصروفات التشغيلية": "Total Operating Expenses",
        "رصيد الخزينة (الصندوق)": "Treasury Balance (Cash)",
        "رصيد الحساب البنكي": "Bank Account Balance",
        "أحدث سندات الصرف والتشغيل": "Latest Operating Disbursements",
        "المصروف": "Expense",
        "المبلغ": "Amount",
        "المستفيد / الوصف": "Beneficiary / Description",
        "بواسطة": "By",
        "تسجيل سند صرف ومصروف جديد": "Record New disbursement & Expense",
        "تعبئة بيانات الصرف ليقوم النظام بإثبات القيد تلقائياً وخصمه من الحساب المختار.": "Fill disbursement details; the system automatically records the entry.",
        "الحساب المالي للمصروف *": "Financial Expense Account *",
        "اختر الحساب": "Select Account",
        "مصدر السداد (طريقة الدفع) *": "Payment Source *",
        "المبلغ المنصرف *": "Amount Spent *",
        "تاريخ الصرف *": "Disbursement Date *",
        "الوصف / البيان *": "Description / Note *",
        "المستفيد / الموظف": "Beneficiary / Employee",
        "حفظ السند والترحيل": "Save & Post Entry",
        
        // Contacts page
        "إدارة جهات الاتصال": "Contacts Management",
        "إدارة بيانات العملاء والموردين وتاريخ التسجيل.": "Manage customer and supplier details and registration history.",
        "تسجيل وإدارة بيانات العملاء المستفيدين وموردي البضائع للشركة.": "Register and manage customer and supplier details.",
        "إضافة جهة اتصال جديدة": "Add New Contact",
        "إجمالي العملاء": "Total Customers",
        "إجمالي الموردين": "Total Suppliers",
        "العملاء": "Customers",
        "الموردين": "Suppliers",
        "الاسم": "Name",
        "البريد الإلكتروني": "Email",
        "تاريخ الإضافة": "Added Date",
        "نوع الجهة *": "Contact Type *",
        "عميل": "Customer",
        "مورد": "Supplier",
        "الاسم الكامل لجهة الاتصال *": "Full Contact Name *",
        "رقم الهاتف": "Phone Number",
        "البريد الإلكتروني": "Email Address",
        "العنوان الرسمي": "Official Address",
        "حفظ جهة الاتصال": "Save Contact",
        
        // Reports pages
        "التقارير المالية والتحليلات": "Financial Reports & Analytics",
        "عرض دليل الحسابات، قيود اليومية العامة، قائمة الدخل، وتقارير كشوفات الحسابات.": "View chart of accounts, general journal entries, income statements, and ledger reports.",
        "دليل الحسابات (شجرة الحسابات)": "Chart of Accounts",
        "دفتر اليومية العامة (القيود)": "General Journal",
        "قائمة الدخل (الأرباح والخسائر)": "Income Statement",
        "دفتر الأستاذ (كشف حساب)": "General Ledger",
        "شجرة الحسابات المحاسبية للشركة": "Company Chart of Accounts",
        "رمز الحساب": "Account Code",
        "اسم الحساب": "Account Name",
        "نوع الحساب": "Account Type",
        "الرصيد الحالي": "Current Balance",
        "أصول (Asset)": "Assets (Asset)",
        "خصوم (Liability)": "Liabilities (Liability)",
        "حقوق ملكية (Equity)": "Equity (Equity)",
        "إيرادات (Revenue)": "Revenue (Revenue)",
        "مصروفات (Expense)": "Expenses (Expense)",
        
        "سجل قيود اليومية العامة المزدوجة المتولدة آلياً ويدوياً.": "Double-entry general journal items, generated automatically and manually.",
        "لا توجد قيود مسجلة في اليومية العامة بعد.": "No journal entries recorded yet.",
        "الرقم المرجعي:": "Reference:",
        "التاريخ:": "Date:",
        "البيان:": "Description:",
        "المدين (Debit)": "Debit",
        "الدائن (Credit)": "Credit",
        "اسم الحساب المالي": "Financial Account Name",
        
        "توليد قائمة الدخل لحساب صافي الأرباح والخسائر خلال فترة محددة.": "Generate income statement to compute net profit and loss for a specific period.",
        "طباعة التقرير": "Print Report",
        "من تاريخ": "From Date",
        "إلى تاريخ": "To Date",
        "توليد التقرير": "Generate Report",
        "تقرير قائمة الدخل (قائمة الأرباح والخسائر)": "Income Statement (Profit & Loss)",
        "عن الفترة من": "For the period from",
        "إلى": "to",
        "إيرادات المبيعات (الصافية):": "Sales Revenue (Net):",
        "تنزيل: تكلفة البضاعة المباعة (COGS):": "Less: Cost of Goods Sold (COGS):",
        "مجمل الربح (Gross Profit):": "Gross Profit:",
        "المصروفات التشغيلية والعمومية:": "Operating & General Expenses:",
        "لا توجد مصاريف مرحلة في هذه الفترة": "No expenses posted in this period",
        "إجمالي المصروفات:": "Total Expenses:",
        "صافي الأرباح (الخسائر) الصافية:": "Net Profit (Loss):",
        
        "توليد تفصيلي لحركات كشف حساب مالي محدد خلال فترة معينة.": "Generate a detailed transaction ledger for a specific account and period.",
        "طباعة كشف الحساب": "Print Statement",
        "الحساب المالي *": "Financial Account *",
        "توليد الكشف": "Generate Ledger",
        "تقرير كشف حساب الأستاذ العام": "General Ledger Report",
        "الفترة من": "Period from",
        "الوصف والبيان": "Description & Details",
        "الرصيد المتراكم": "Running Balance",
        "اختر حساباً مالياً من الأعلى وحدد الفترة لتوليد كشف الحساب.": "Choose a financial account from above and specify the period to generate the statement.",
        
        // Settings page
        "إعدادات المنشأة والملف الضريبي": "Company Settings & Tax File",
        "تحديث الاسم التجاري للشركة، بيانات الاتصال، الرمز المالي والعملة الافتراضية للفواتير والقيود.": "Update company name, contact details, currency, and default settings.",
        "بيانات الشركة القانونية والتجارية": "Legal & Commercial Company Info",
        "تنعكس هذه البيانات تلقائياً على مطبوعات الفواتير والتقارير المحاسبية الصادرة.": "These details automatically reflect on printed invoices and financial reports.",
        "الاسم التجاري للمنشأة *": "Company Name *",
        "العنوان الرسمي للمركز الرئيسي": "Official Headquarters Address",
        "هاتف التواصل": "Contact Phone",
        "البريد الإلكتروني التجاري": "Commercial Email",
        "الرقم الضريبي (VAT/Tax ID) *": "Tax ID (VAT/Tax ID) *",
        "رمز العملة الافتراضية *": "Default Currency Symbol *",
        "حفظ التعديلات والتحديث": "Save Changes & Update",
        "الرقم الضريبي:": "Tax ID:",
        
        // Delete Product Modal
        "حذف المنتج": "Delete Product",
        "هل أنت متأكد من رغبتك في حذف هذا المنتج؟": "Are you sure you want to delete this product?",
        "تأكيد الحذف": "Confirm Delete",
        
        // Accounts list
        "الخزينة الرئيسية (الصندوق)": "Main Treasury (Cash)",
        "الحساب البنكي": "Bank Account",
        "مخزون البضائع": "Merchandise Inventory",
        "ذمم العملاء (حسابات القبض)": "Customer Receivables",
        "ذمم الموردين (حسابات الدفع)": "Supplier Payables",
        "ضريبة القيمة المضافة المستحقة": "Accrued Value Added Tax",
        "رأس المال": "Capital",
        "إيرادات المبيعات": "Sales Revenue",
        "تكلفة البضاعة المباعة (COGS)": "Cost of Goods Sold (COGS)",
        "مصروف الإيجار": "Rent Expense",
        "مصروف الرواتب والأجور": "Salaries & Wages Expense",
        "مصروفات كهرباء ومياه وهاتف": "Utilities Expense (Elec/Water/Tel)",
        "مصروفات عمومية وإدارية أخرى": "Other General & Admin Expenses",

        // Newly identified terms to translate:
        "د.م.": "MAD",
        "عميل": "customer",
        "مورد": "supplier",
        "منتجات": "products",
        "تنبيهات نقص المخزون": "Low Stock Alerts",
        "السيولة في الخزينة (نقداً)": "Treasury Liquidity (Cash)",
        "الرصيد في الحساب البنكي": "Bank Account Balance",
        "أجهزة إلكترونية": "Electronics",
        "أدوات قرطاسية": "Stationery",
        "أدوات كهربائية": "Electrical Tools",
        "شاشة ديل 24 بوصة FHD": "Dell 24\" FHD Monitor",
        "ماوس لاسلكي مريح": "Comfortable Wireless Mouse",
        "ورق تصوير A4 عبوة 500 ورقة": "A4 Copy Paper (500 sheets)",
        "شركة الأمل للمقاولات": "Al-Amal Contracting",
        "العميل النقدي / العام": "Cash Client / Walk-in",
        "مؤسسة الرياض لقطع الغيار والأجهزة": "Riyadh Spare Parts Co.",
        "الشركة العالمية للأجهزة المكتبية": "Global Office Equipment",
        "قائمة العملاء (Customers)": "Customer List",
        "قائمة الموردين (Suppliers)": "Supplier List",
        "لا يوجد عملاء مسجلين حالياً.": "No customers currently registered.",
        "لا يوجد موردين مسجلين حالياً.": "No suppliers currently registered.",
        "تسوية مخزون يدوية": "Manual Stock Adjustment",
        "ابحث في المنتجات": "Search Products",
        "تصنيف المنتجات": "Product Category",
        "كل التصنيفات": "All Categories",
        "SKU (باركود)": "SKU (Barcode)",
        "الحد الأدنى": "Min Level",
        "تسوية المخزون يدوياً (جرد / تلف)": "Manual Stock Adjustment (Inventory/Loss)",
        "نوع التسوية *": "Adjustment Type *",
        "إدخل مخزن (+) (زيادة)": "Add stock (+) (Increase)",
        "إخراج مخزن (-) (تلف / شطب)": "Remove stock (-) (Loss/Write-off)",
        "تعيين كمية محددة (=) (تسوية جردية)": "Set exact quantity (=) (Inventory)",
        "السبب / البيان *": "Reason / Note *",
        "تنفيذ التسوية": "Execute Adjustment",
        "لا توجد منتجات مطابقة لعملية البحث.": "No products match the search query.",
        "نفاد مخزون": "Out of Stock",
        "منخفض": "Low",
        "متوفر": "Available",
        "هل أنت متأكد من حذف هذا المنتج؟ قد يؤدي هذا لحذف حركات المخزون المرتبطة به.": "Are you sure you want to delete this product? This may delete related stock adjustments.",
        "سجل الفواتير الصادرة والواردة": "Invoices Log",
        "العميل": "Customer",
        "المورد": "Supplier",
        "المجموع الصافي": "Net Subtotal",
        "الضريبة": "Tax",
        "الإجمالي الكلي": "Grand Total",
        "لا توجد فواتير مسجلة بعد.": "No invoices registered yet.",
        "نقدي (الخزينة)": "Cash (Treasury)",
        "حوالة بنكية": "Bank Transfer",
        "آجل (على الحساب)": "On Account",
        "مدفوعة بالكامل": "Fully Paid",
        "مدفوعة جزئياً": "Partially Paid",
        "عرض الفاتورة / طباعة": "View Invoice / Print",
        "تسجيل فاتورة مشتريات جديدة": "Register New Purchase Invoice",
        "أدخل تفاصيل الفاتورة، واختر بنود البضائع لحساب الإجماليات وخصم/إضافة الكميات تلقائياً.": "Enter invoice details and items; totals and stock levels will compute automatically.",
        "إلغاء والعودة": "Cancel & Return",
        "مرحباً بك! إليك نظرة عامة على نشاط الشركة ومؤشراتها المالية اليوم.": "Welcome! Here is an overview of your activity and financial indicators.",
        "لوحة التحكم والملخص المالي": "Dashboard & Financial Summary",
        "فاتورة مبيعات جديدة": "New Sales Invoice",
        "بطاقات الملخص المالي": "Financial Summary Cards",
        "المبيعات": "Sales",
        "المصروفات العامة": "General Expenses",
        "القيمة الإجمالية للمبيعات الصادرة": "Total Value of Issued Sales",
        "صافي الأرباح (الخسائر)": "Net Profits (Losses)",
        "مجموع سندات الصرف والمصاريف التشغيلية": "Total operating disbursements and expenses",
        "المبيعات - تكلفة البضاعة المباعة - المصاريف": "Sales - COGS - Expenses",
        "قيمة بضاعة المخزن": "Inventory Asset Value",
        "القيمة الإجمالية للمنتجات (الكمية × التكلفة)": "Total products value (Qty × Cost)",
        "تفاصيل السيولة وتنبيهات المخزون": "Liquidity details and stock alerts",
        "نشكت": "Active",
        "نشط": "Active",
        "هام": "High",
        "ممتاز": "Excellent",
        "منتجات": "products",
        "عرض المنتجات النافدة": "View low stock products",
        "جميع المنتجات متوفرة بكفاية": "All products are fully in stock",
        "المبيعات الشهرية للأشهار الـ 6 الأخيرة": "Monthly Sales (Last 6 Months)",
        "المبيعات الشهرية للأشهار الـ 6 الأخيرة": "Monthly Sales (Last 6 Months)",
        "المبيعات الشهرية للأشهر الـ 6 الأخيرة": "Monthly Sales (Last 6 Months)",
        "آخر العمليات والفواتير": "Latest Operations & Invoices",
        "لا توجد عمليات مسجلة بعد": "No operations recorded yet",
        "أدخل تفاصيل ومواصفات المنتج هنا...": "Enter product details and specs here...",
        "مثال: لابتوب ديل كور i7": "E.g., Dell Laptop Core i7",
        "مثال: ELE-LAP-05": "E.g., ELE-LAP-05",
        "رمز SKU أو باركود المنتج *": "Product SKU or Barcode *",
        "اسم المنتج *": "Product Name *",
        "تصنيف المنتج *": "Product Category *",
        "حد الطلب / الحد الأدنى": "Min alert level",
        "سعر الشراء (التكلفة) *": "Purchase Price (Cost) *",
        "سعر البيع الافتراضي *": "Default Selling Price *",
        "وصف المنتج": "Product Description",
        "السبب / البيان *": "Reason / Note *",
        "مثال: تسوية جردية سنوية، شطب بضاعة تالفة": "E.g., annual audit, write-off damaged goods",
        "إدخال القيمة بالدنانير أو الدارهم": "Enter value",
        "الرقم الضريبي:": "Tax ID:",
        
        // Expenses Page & modals
        "المصروفات وحسابات الخزينة": "Expenses & Treasury Accounts",
        "تسجيل وإدارة المصروفات التشغيلية والمصاريف العمومية للشركة وتأثيرها على الصندوق والبنك.": "Record and manage company operating and general expenses and their impact on cash and bank.",
        "إجمالي المصروفات": "Total Expenses",
        "مجموع سندات الصرف المصدّرة": "Total issued disbursement vouchers",
        "رصيد حساب الصندوق الرئيسي (1010)": "Balance of main cash account (1010)",
        "السيولة البنكية": "Bank Liquidity",
        "رصيد الحساب الجاري بالبنك (1020)": "Balance of current bank account (1020)",
        "سجل المصروفات التشغيلية": "Operating Expenses Log",
        "البيان / الوصف": "Description / Note",
        "بند المصروف (الحساب المدين)": "Expense Item (Debit Account)",
        "مصدر الدفع (الحساب الدائن)": "Payment Source (Credit Account)",
        "القيمة المخرجة": "Amount Spent",
        "الخزينة (نقداً)": "Treasury (Cash)",
        "نوع / بند المصروف *": "Expense Type / Item *",
        "طريقة الدفع (المصدر) *": "Payment Method (Source) *",
        "نقداً من الخزينة الرئيسية": "Cash from Main Treasury",
        "خصم من الحساب البنكي": "Debit from Bank Account",
        "القيمة المالية (المبلغ) *": "Financial Value (Amount) *",
        "البيان / تفاصيل الصرف *": "Description / Disbursement Details *",
        "مثال: سداد فاتورة الكهرباء لشهر يونيو، دفع إيجار المعرض": "E.g., June electricity bill payment, showroom rent payment",
        "حفظ المصروف وترحيله": "Save Expense & Post",
        
        // Invoices pages & creation
        "فواتير المبيعات": "Sales Invoices",
        "فواتير المشتريات": "Purchase Invoices",
        "إدارة ومتابعة فواتير مبيعات العملاء وتوليد قيود اليومية المحاسبية الخاصة بها تلقائياً.": "Manage and track customer sales invoices and automatically generate journal entries.",
        "إدارة ومتابعة فواتير شراء البضائع وتوريدها للمخازن وتحديث حسابات الموردين.": "Manage and track product purchase invoices, warehousing, and supplier accounts.",
        "إنشاء فاتورة مبيعات": "Create Sales Invoice",
        "تسجيل فاتورة مشتريات": "Register Purchase Invoice",
        "تسجيل فاتورة مشتريات جديدة": "Register New Purchase Invoice",
        "خصم ممنوح:": "Discount Granted:",
        "العميل المستفيد:": "Beneficiary Customer:",
        "المورد المصدر:": "Source Supplier:",
        "جميع جهات الاتصال والبيانات مسجلة ومؤكدة محاسبياً في النظام.": "All contacts and details are registered and accounting-verified in the system.",
        "اسم الصنف والمنتج": "Product / Item Name",
        "المجموع قبل الضريبة:": "Subtotal Before Tax:",
        "الضريبة المضافة": "VAT",
        "الإجمالي المستحق:": "Total Due:",
        "عرض الفاتورة وتفاصيلها المحاسبية": "View Invoice & Accounting Details",
        "استعراض الفاتورة المرجعية، طباعتها للعميل، وتتبع القيود المزدوجة المتولدة منها في النظام.": "Preview reference invoice, print for customer, and track generated double entries in the system.",
        "العودة للقائمة": "Back to List",
        "طباعة الفاتورة": "Print Invoice",
        "معلومات الفاتورة:": "Invoice Info:",
        "حالة السداد:": "Payment Status:",
        "العميل *": "Customer *",
        "المورد *": "Supplier *",
        "اختر العميل": "Select Customer",
        "اختر المورد": "Select Supplier",
        "طريقة الدفع *": "Payment Method *",
        "بنود الفاتورة": "Invoice Items",
        "+ إضافة بند": "+ Add Item",
        "حذف": "Delete",
        "ملاحظات وشروط الفاتورة": "Invoice Notes & Terms",
        "اكتب شروط الدفع، تفاصيل التسليم، أو أي شروط أخرى هنا...": "Write payment terms, delivery details, or other conditions here...",
        "خصم إضافي قيمة:": "Additional Discount Amount:",
        "نسبة ضريبة القيمة المضافة:": "VAT Rate:",
        "15% (الضريبة القياسية)": "15% (Standard Tax)",
        "5% (ضريبة مخفضة)": "5% (Reduced Tax)",
        "0% (معفى من الضريبة)": "0% (Tax Exempt)",
        "قيمة الضريبة المضافة:": "VAT Amount:",
        "حفظ الفاتورة وترحيلها": "Save Invoice & Post",
        "إلغاء والعودة": "Cancel & Return",
        
        // Category creation
        "إضافة تصنيف جديد": "Add New Category",
        "اسم التصنيف *": "Category Name *",
        "الوصف": "Description",
        "وصف اختياري للتصنيف...": "Optional description for category...",
        "مثال: أجهزة ذكية، خدمات": "E.g., Smart devices, services",
        "حفظ التصنيف": "Save Category",
        
        // Contacts form translations
        "نوع جهة الاتصال *": "Contact Type *",
        "عميل (Customer)": "Customer",
        "مورد (Supplier)": "Supplier",
        "الاسم الكامل *": "Full Name *",
        "الهاتف / المحمول": "Phone / Mobile",
        "العنوان الجغرافي": "Geographical Address",
        "مثال: شركة اليمامة للتوزيع": "E.g., Al-Yamamah Distribution Co.",
        "مثال: 0500000000": "E.g., 0500000000",
        "مثال: الرياض - طريق الملك فهد": "E.g., Riyadh - King Fahd Road",
        "حفظ": "Save"
    },
    "fr": {
        // Sidebar & general
        "البركة المحاسبي": "Al-Barakah Comptabilité",
        "لوحة التحكم": "Tableau de bord",
        "المنتجات والمستودع": "Produits & Stock",
        "المنتجات والمستودع": "Produits & Stock",
        "المنتجات والمستودعات": "Produits & Stock",
        "فاتورة مبيعات": "Facture de Vente",
        "فاتورة مشتريات": "Facture d'Achat",
        "المصروفات والخزينة": "Dépenses & Trésorerie",
        "العملاء والموردين": "Contacts",
        "الحسابات واليومية": "Comptes & Journal",
        "التقارير المالية": "Rapports Financiers",
        "الإعدادات": "Paramètres",
        
        // Dashboard
        "مرحباً بك في نظام البركة المحاسبي": "Bienvenue dans Al-Barakah",
        "إحصائيات اليوم والنشاط العام للمنشأة.": "Statistiques du jour et activité globale.",
        "إجمالي المبيعات": "Ventes Totales",
        "إجمالي المشتريات": "Achats Totaux",
        "صافي الربح": "Bénéfice Net",
        "عدد المنتجات بالمخزن": "Produits en Stock",
        "أحدث الفواتير الصادرة والواردة": "Dernières Factures",
        "عرض الكل": "Voir Tout",
        "المنتجات الأكثر مبيعاً": "Produits les Plus Vendus",
        "اسم المنتج": "Nom du Produit",
        "الكمية المباعة": "Quantité Vendue",
        "إيرادات المبيعات": "Chiffre d'Affaires",
        "الإيرادات المحققة": "Revenus Générés",
        
        // Invoice tables & columns
        "رقم الفاتورة": "N° Facture",
        "النوع": "Type",
        "الجهة": "Entité",
        "التاريخ": "Date",
        "الإجمالي": "Total",
        "طريقة الدفع": "Mode de Paiement",
        "الحالة": "Statut",
        
        // Types & Statuses
        "SALES": "Vente",
        "PURCHASE": "Achat",
        "PAID": "Payé",
        "PARTIAL": "Partiel",
        "UNPAID": "Non Payé",
        "CASH": "Espèces",
        "BANK_TRANSFER": "Virement Bancaire",
        "CREDIT": "Crédit",
        "مبيعات": "Ventes",
        "مشتريات": "Achats",
        "مدفوعة": "Payée",
        "غير مدفوعة": "Non Payée",
        "جزئية": "Partielle",
        "نقدي": "Espèces",
        "تحويل بنكي": "Virement",
        "آجل": "À crédit",
        
        // Products page
        "إدارة المنتجات والمستودع": "Gestion des Produits & Stock",
        "إدارة المنتجات والمستودعات": "Gestion des Produits & Stock",
        "عرض وتعديل وضبط كميات المنتجات المتوفرة في المخزن.": "Consulter et ajuster les quantités en stock.",
        "إضافة وتعديل أصناف المنتجات وتعديل كميات المخزون يدوياً.": "Ajouter/modifier les produits et le stock manuellement.",
        "إضافة منتج جديد": "Ajouter un Produit",
        "تعديل كمية المخزن": "Ajuster le Stock",
        "الرمز الدولي (SKU)": "Code SKU",
        "سعر الشراء": "Prix d'Achat",
        "سعر البيع": "Prix de Vente",
        "الكمية المتوفرة": "Quantité Disponible",
        "التصنيف": "Catégorie",
        "تنبيه المخزن": "Niveau d'Alerte",
        "الإجراءات": "Actions",
        "حذف": "Supprimer",
        "إضافة منتج جديد للمستودع": "Ajouter un Nouveau Produit",
        "تعبئة البيانات الأساسية للمنتج لتسجيله في المخازن.": "Renseigner les informations du produit pour l'enregistrer.",
        "اسم المنتج التجاري": "Nom du Produit",
        "اسم المنتج التجاري *": "Nom du Produit *",
        "الرمز الدولي (SKU) *": "Code SKU *",
        "التصنيف *": "Catégorie *",
        "اختر التصنيف": "Sélectionner une Catégorie",
        "الوصف التفصيلي للمنتج": "Description détaillée",
        "سعر الشراء الافتراضي *": "Prix d'Achat par Défaut *",
        "سعر البيع الافتراضي *": "Prix de Vente par Défaut *",
        "الكمية الابتدائية بالمخزن": "Quantité Initiale en Stock",
        "الحد الأدنى للتنبيه بالمخزون": "Seuil d'Alerte de Stock",
        "إلغاء": "Annuler",
        "حفظ المنتج": "Enregistrer le Produit",
        "تعديل": "Modifier",
        "تعديل بيانات المنتج": "Modifier les Détails du Produit",
        "تعديل جهة الاتصال": "Modifier le Contact",
        "تعديل سند الصرف والمصروف": "Modifier le Bon de Dépense",
        
        // Adjust stock modal
        "تعديل كمية المخزن (يدوي)": "Ajustement Manuel de Stock",
        "ضبط كمية منتج محدد بالزيادة أو النقصان أو التعيين المباشر.": "Ajuster la quantité (augmentation, diminution ou valeur exacte).",
        "اختر المنتج *": "Sélectionner le Produit *",
        "اختر المنتج": "Sélectionner le Produit",
        "نوع الحركة *": "Type de Mouvement *",
        "إضافة رصيد (زيادة)": "Ajouter du stock (Augmenter)",
        "صرف رصيد (نقصان)": "Retirer du stock (Diminuer)",
        "تعيين رصيد مباشر": "Définir la quantité exacte",
        "الكمية *": "Quantité *",
        "السبب / البيان": "Raison / Note",
        "الموظف المسؤول": "Employé Responsable",
        "حفظ التغييرات": "Enregistrer les Modifications",
        
        // Invoices pages
        "إدارة فواتير المبيعات": "Gestion des Factures de Vente",
        "عرض وإصدار فواتير المبيعات والعملاء.": "Consulter et émettre des factures de vente pour les clients.",
        "إنشاء فاتورة جديدة": "Créer une Facture",
        "إجمالي الفواتير": "Total Factures",
        "إجمالي الضرائب المحصلة": "Total TVA Collectée",
        "الفواتير غير المدفوعة": "Factures Non Payées",
        "إدارة فواتير المشتريات": "Gestion des Factures d'Achat",
        "عرض وإصدار فواتير المشتريات والموردين.": "Consulter et émettre des factures d'achat pour les fournisseurs.",
        "إجمالي الضرائب المدفوعة": "Total TVA Payée",
        
        // New invoice page
        "إنشاء فاتورة مبيعات جديدة": "Créer une Facture de Vente",
        "إنشاء فاتورة مشتريات جديدة": "Créer une Facture d'Achat",
        "تعبئة تفاصيل الفاتورة واختيار العميل والمنتجات ليتم احتساب القيود تلقائياً.": "Saisir les détails de la facture et sélectionner le client et les produits.",
        "تعبئة تفاصيل الفاتورة واختيار المورد والمنتجات ليتم احتساب القيود تلقائياً.": "Saisir les détails de la facture et sélectionner le fournisseur et les produits.",
        "رقم الفاتورة *": "Numéro de Facture *",
        "العميل *": "Client *",
        "المورد *": "Fournisseur *",
        "اختر العميل": "Sélectionner le Client",
        "اختر المورد": "Sélectionner le Fournisseur",
        "تاريخ الفاتورة *": "Date de Facture *",
        "حالة الدفع *": "Statut de Paiement *",
        "طريقة السداد *": "Mode de Paiement *",
        "بنود الفاتورة *": "Articles de Facture *",
        "المنتج": "Produit",
        "الكمية": "Quantité",
        "سعر الوحدة": "Prix Unitaire",
        "المجموع": "Total",
        "حذف السطر": "Supprimer la Ligne",
        "إضافة سطر جديد": "Ajouter une Ligne",
        "المجموع الفرعي:": "Sous-total:",
        "الخصم المباشر:": "Remise Directe:",
        "ضريبة القيمة المضافة (15%):": "TVA (15%):",
        "الإجمالي النهائي:": "Total Général:",
        "ملاحظات الفاتورة (شروط الدفع / التسليم)": "Notes de facture (conditions de paiement / livraison)",
        "حفظ الفاتورة والترحيل": "Enregistrer et Valider",
        
        // View invoice page
        "فاتورة مبيعات مبسطة": "Facture de Vente Simplifiée",
        "فاتورة مشتريات مبسطة": "Facture d'Achat Simplifiée",
        "فاتورة مبيعات ضريبية": "Facture de Vente Fiscale",
        "فاتورة مشتريات ضريبية": "Facture d'Achat Fiscale",
        "تاريخ الإصدار:": "Date d'Émission:",
        "حالة الفاتورة:": "Statut de la Facture:",
        "طريقة الدفع:": "Mode de Paiement:",
        "بيانات العميل": "Infos Client",
        "بيانات المورد": "Infos Fournisseur",
        "الاسم:": "Nom:",
        "الهاتف:": "Tél:",
        "البريد:": "E-mail:",
        "العنوان:": "Adresse:",
        "الرقم الضريبي:": "Identifiant Fiscal:",
        "اسم المنتج / الخدمة": "Nom du Produit / Service",
        "الرمز": "SKU",
        "سعر الوحدة": "Prix Unitaire",
        "الصافي قبل الضريبة:": "Net Hors Taxe:",
        "الخصم:": "Remise:",
        "الوعاء الضريبي:": "Base Imposable:",
        "ضريبة القيمة المضافة (15%):": "TVA (15%):",
        "المبلغ المستحق الدفع:": "Montant à Payer:",
        "ملاحظات:": "Notes:",
        "نشكركم لتعاملكم معنا": "Merci pour votre confiance",
        "طباعة الفاتورة": "Imprimer la Facture",
        "الرجوع للفواتير": "Retour aux Factures",
        
        // Expenses page
        "المصروفات وسندات الصرف": "Dépenses & Décaissements",
        "تسجيل المصروفات التشغيلية والعمومية وتأثيرها على الخزينة.": "Enregistrer les dépenses d'exploitation et leur impact sur la trésorerie.",
        "تسجيل مصروف جديد": "Enregistrer une Dépense",
        "إجمالي المصروفات التشغيلية": "Total Dépenses d'Exploitation",
        "رصيد الخزينة (الصندوق)": "Solde de Trésorerie (Espèces)",
        "رصيد الحساب البنكي": "Solde Bancaire",
        "أحدث سندات الصرف والتشغيل": "Derniers Décaissements",
        "المصروف": "Dépense",
        "المبلغ": "Montant",
        "المستفيد / الوصف": "Bénéficiaire / Description",
        "بواسطة": "Par",
        "تسجيل سند صرف ومصروف جديد": "Enregistrer un Décaissement & Dépense",
        "تعبئة بيانات الصرف ليقوم النظام بإثبات القيد تلقائياً وخصمه من الحساب المختار.": "Saisir les données de décaissement pour validation comptable automatique.",
        "الحساب المالي للمصروف *": "Compte de Charge *",
        "اختر الحساب": "Sélectionner un Compte",
        "مصدر السداد (طريقة الدفع) *": "Source de Paiement *",
        "المبلغ المنصرف *": "Montant Dépensé *",
        "تاريخ الصرف *": "Date de Paiement *",
        "الوصف / البيان *": "Description / Note *",
        "المستفيد / الموظف": "Bénéficiaire / Employé",
        "حفظ السند والترحيل": "Enregistrer et Valider le Bon",
        
        // Contacts page
        "إدارة جهات الاتصال": "Gestion des Contacts",
        "إدارة بيانات العملاء والموردين وتاريخ التسجيل.": "Gérer les clients, fournisseurs et l'historique.",
        "تسجيل وإدارة بيانات العملاء المستفيدين وموردي البضائع للشركة.": "Gérer les clients et fournisseurs de l'entreprise.",
        "إضافة جهة اتصال جديدة": "Ajouter un Contact",
        "إجمالي العملاء": "Total Clients",
        "إجمالي الموردين": "Total Fournisseurs",
        "العملاء": "Clients",
        "الموردين": "Fournisseurs",
        "الاسم": "Nom",
        "البريد الإلكتروني": "E-mail",
        "تاريخ الإضافة": "Date d'Ajout",
        "نوع الجهة *": "Type de Contact *",
        "عميل": "Client",
        "مورد": "Fournisseur",
        "الاسم الكامل لجهة الاتصال *": "Nom Complet du Contact *",
        "رقم الهاتف": "Numéro de Téléphone",
        "البريد الإلكتروني": "Adresse E-mail",
        "العنوان الرسمي": "Adresse Officielle",
        "حفظ جهة الاتصال": "Enregistrer le Contact",
        
        // Reports pages
        "التقارير المالية والتحليلات": "Rapports Financiers & Analyses",
        "عرض دليل الحسابات، قيود اليومية العامة، قائمة الدخل، وتقارير كشوفات الحسابات.": "Plan comptable, journal général, compte de résultat et le grand livre.",
        "دليل الحسابات (شجرة الحسابات)": "Plan Comptable",
        "دفتر اليومية العامة (القيود)": "Journal Général",
        "قائمة الدخل (الأرباح والخسائر)": "Compte de Résultat",
        "دفتر الأستاذ (كشف حساب)": "Grand Livre",
        "شجرة الحسابات المحاسبية للشركة": "Plan Comptable de l'Entreprise",
        "رمز الحساب": "Code Compte",
        "اسم الحساب": "Nom du Compte",
        "نوع الحساب": "Type de Compte",
        "الرصيد الحالي": "Solde Actuel",
        "أصول (Asset)": "Actif (Asset)",
        "خصوم (Liability)": "Passif (Liability)",
        "حقوق ملكية (Equity)": "Capitaux Propres (Equity)",
        "إيرادات (Revenue)": "Produits (Revenue)",
        "مصروفات (Expense)": "Charges (Expense)",
        
        "سجل قيود اليومية العامة المزدوجة المتولدة آلياً ويدوياً.": "Registre des écritures de journal général double, générées automatiquement.",
        "لا توجد قيود مسجلة في اليومية العامة بعد.": "Aucune écriture enregistrée pour le moment.",
        "الرقم المرجعي:": "Référence:",
        "التاريخ:": "Date:",
        "البيان:": "Description:",
        "المدين (Debit)": "Débit",
        "الدائن (Credit)": "Crédit",
        "اسم الحساب المالي": "Nom du Compte Financier",
        
        "توليد قائمة الدخل لحساب صافي الأرباح والخسائر خلال فترة محددة.": "Générer le compte de résultat pour calculer le bénéfice ou la perte nette.",
        "طباعة التقرير": "Imprimer le Rapport",
        "من تاريخ": "De la date",
        "إلى تاريخ": "À la date",
        "توليد التقرير": "Générer le Rapport",
        "تقرير قائمة الدخل (قائمة الأرباح والخسائر)": "Compte de Résultat (P&L)",
        "عن الفترة من": "Pour la période du",
        "إلى": "au",
        "إيرادات المبيعات (الصافية):": "Chiffre d'Affaires (Net):",
        "تنزيل: تكلفة البضاعة المباعة (COGS):": "Moins: Coût des Marchandises (COGS):",
        "مجمل الربح (Gross Profit):": "Marge Brute:",
        "المصروفات التشغيلية والعمومية:": "Charges d'Exploitation & Générales:",
        "لا توجد مصاريف مرحلة في هذه الفترة": "Aucune charge enregistrée sur cette période",
        "إجمالي المصروفات:": "Total des Charges:",
        "صافي الأرباح (الخسائر) الصافية:": "Bénéfice Net (Perte):",
        
        "توليد تفصيلي لحركات كشف حساب مالي محدد خلال فترة معينة.": "Générer un relevé détaillé pour un compte financier et une période.",
        "طباعة كشف الحساب": "Imprimer le Relevé",
        "الحساب المالي *": "Compte Financier *",
        "توليد الكشف": "Générer le Relevé",
        "تقرير كشف حساب الأستاذ العام": "Rapport du Grand Livre",
        "الفترة من": "Période du",
        "الوصف والبيان": "Description & Détails",
        "الرصيد المتراكم": "Solde Progressif",
        "اختر حساباً مالياً من الأعلى وحدد الفترة لتوليد كشف الحساب.": "Sélectionnez un compte et spécifiez la période.",
        
        // Settings page
        "إعدادات المنشأة والملف الضريبي": "Paramètres de l'Entreprise",
        "تحديث الاسم التجاري للشركة، بيانات الاتصال، الرمز المالي والعملة الافتراضية للفواتير والقيود.": "Mettre à jour le nom, les coordonnées, la devise et les paramètres.",
        "بيانات الشركة القانونية والتجارية": "Informations Légales & Commerciales",
        "تنعكس هذه البيانات تلقائياً على مطبوعات الفواتير والتقارير المحاسبية الصادرة.": "Ces détails s'affichent sur les factures imprimées et rapports.",
        "الاسم التجاري للمنشأة *": "Nom de l'Entreprise *",
        "العنوان الرسمي للمركز الرئيسي": "Adresse Officielle du Siège",
        "هاتف التواصل": "Téléphone de Contact",
        "البريد الإلكتروني التجاري": "E-mail Commercial",
        "الرقم الضريبي (VAT/Tax ID) *": "Identifiant Fiscal (N° TVA) *",
        "رمز العملة الافتراضية *": "Symbole de la Devise par Défaut *",
        "حفظ التعديلات والتحديث": "Enregistrer les Modifications",
        "الرقم الضريبي:": "Identifiant Fiscal:",
        
        // Delete Product Modal
        "حذف المنتج": "Supprimer le Produit",
        "هل أنت متأكد من رغبتك في حذف هذا المنتج؟": "Êtes-vous sûr de vouloir supprimer ce produit ?",
        "تأكيد الحذف": "Confirmer",
        
        // Accounts list
        "الخزينة الرئيسية (الصندوق)": "Trésorerie Principale (Caisse)",
        "الحساب البنكي": "Compte Bancaire",
        "مخزون البضائع": "Stock de Marchandises",
        "ذمم العملاء (حسابات القبض)": "Créances Clients",
        "ذمم الموردين (حسابات الدفع)": "Dettes Fournisseurs",
        "ضريبة القيمة المضافة المستحقة": "TVA Due",
        "رأس المال": "Capital",
        "إيرادات المبيعات": "Chiffre d'Affaires Ventes",
        "تكلفة البضاعة المباعة (COGS)": "Coût des Marchandises Vendues",
        "مصروف الإيجار": "Charge de Loyer",
        "مصروف الرواتب والأجور": "Charges de Personnel",
        "مصروفات كهرباء ومياه وهاتف": "Charges de Services Publics",
        "مصروفات عمومية وإدارية أخرى": "Autres Charges Administratives",

        // Newly identified terms to translate:
        "د.م.": "MAD",
        "عميل": "client",
        "مورد": "fournisseur",
        "منتجات": "produits",
        "تنبيهات نقص المخزون": "Alertes Stock Bas",
        "السيولة في الخزينة (نقداً)": "Liquidités Caisse (Espèces)",
        "الرصيد في الحساب البنكي": "Solde du Compte Bancaire",
        "أجهزة إلكترونية": "Électronique",
        "أدوات قرطاسية": "Papeterie",
        "أدوات كهربائية": "Appareils Électriques",
        "شاشة ديل 24 بوصة FHD": "Écran Dell 24\" FHD",
        "ماوس لاسلكي مريح": "Souris Sans Fil Ergonomique",
        "ورق تصوير A4 عبوة 500 ورقة": "Papier A4 (Rame de 500 feuilles)",
        "شركة الأمل للمقاولات": "Al-Amal Entreprise",
        "العميل النقدي / العام": "Client Comptant / Général",
        "مؤسسة الرياض لقطع الغيار والأجهزة": "Riyadh Pièces de Rechange",
        "الشركة العالمية للأجهزة المكتبية": "Global Équipements de Bureau",
        "قائمة العملاء (Customers)": "Liste des Clients",
        "قائمة الموردين (Suppliers)": "Liste des Fournisseurs",
        "لا يوجد عملاء مسجلين حالياً.": "Aucun client enregistré actuellement.",
        "لا يوجد موردين مسجلين حالياً.": "Aucun fournisseur enregistré actuellement.",
        "تسوية مخزون يدوية": "Ajustement Manuel de Stock",
        "ابحث في المنتجات": "Rechercher des Produits",
        "تصنيف المنتجات": "Catégorie de Produits",
        "كل التصنيفات": "Toutes les Catégories",
        "SKU (باركود)": "SKU (Code-barres)",
        "الحد الأدنى": "Seuil Min",
        "تسوية المخزون يدوياً (جرد / تلف)": "Ajustement de Stock (Inventaire/Perte)",
        "نوع التسوية *": "Type d'Ajustement *",
        "إدخل مخزن (+) (زيادة)": "Entrée stock (+) (Augmenter)",
        "إخراج مخزن (-) (تلف / شطب)": "Sortie stock (-) (Perte/Éliminer)",
        "تعيين كمية محددة (=) (تسوية جردية)": "Définir quantité (=) (Inventaire)",
        "السبب / البيان *": "Raison / Note *",
        "تنفيذ التسوية": "Exécuter l'Ajustement",
        "لا توجد منتجات مطابقة لعملية البحث.": "Aucun produit ne correspond à la recherche.",
        "نفاد مخزون": "Rupture de Stock",
        "منخفض": "Faible",
        "متوفر": "Disponible",
        "هل أنت متأكد من حذف هذا المنتج؟ قد يؤدي هذا لحذف حركات المخزون المرتبطة به.": "Êtes-vous sûr de vouloir supprimer ce produit ? Cela peut supprimer les ajustements associés.",
        "سجل الفواتير الصادرة والواردة": "Registre des Factures",
        "العميل": "Client",
        "المورد": "Fournisseur",
        "المجموع الصافي": "Sous-total Net",
        "الضريبة": "TVA",
        "الإجمالي الكلي": "Total Général",
        "لا توجد فواتير مسجلة بعد.": "Aucune facture enregistrée pour le moment.",
        "نقدي (الخزينة)": "Espèces (Caisse)",
        "حوالة بنكية": "Virement Bancaire",
        "آجل (على الحساب)": "À crédit",
        "مدفوعة بالكامل": "Entièrement Payée",
        "مدفوعة جزئياً": "Partiellement Payée",
        "عرض الفاتورة / طباعة": "Afficher / Imprimer",
        "تسجيل فاتورة مشتريات جديدة": "Enregistrer une Facture d'Achat",
        "أدخل تفاصيل الفاتورة، واختر بنود البضائع لحساب الإجماليات وخصم/إضافة الكميات تلقائياً.": "Saisir les détails de la facture; les totaux et stocks s'ajusteront automatiquement.",
        "إلغاء والعودة": "Annuler & Retourner",
        "مرحباً بك! إليك نظرة عامة على نشاط الشركة ومؤشراتها المالية اليوم.": "Bienvenue! Voici un aperçu de l'activité et des indicateurs financiers.",
        "لوحة التحكم والملخص المالي": "Tableau de Bord & Résumé Financier",
        "فاتورة مبيعات جديدة": "Nouvelle Facture de Vente",
        "بطاقات الملخص المالي": "Résumé Financier",
        "المبيعات": "Ventes",
        "المصروفات العامة": "Dépenses Générales",
        "القيمة الإجمالية للمبيعات الصادرة": "Valeur Totale des Ventes Émises",
        "صافي الأرباح (الخسائر)": "Bénéfices (Pertes) Nets",
        "مجموع سندات الصرف والمصاريف التشغيلية": "Total des décaissements et charges d'exploitation",
        "المبيعات - تكلفة البضاعة المباعة - المصاريف": "Ventes - COGS - Charges",
        "قيمة بضاعة المخزن": "Valeur des Stocks",
        "القيمة الإجمالية للمنتجات (الكمية × التكلفة)": "Valeur totale des produits (Qté × Coût)",
        "تفاصيل السيولة وتنبيهات المخزون": "Détails des liquidités et alertes stock",
        "نشط": "Actif",
        "هام": "Important",
        "ممتاز": "Excellent",
        "منتجات": "produits",
        "عرض المنتجات النافدة": "Voir les produits en rupture",
        "جميع المنتجات متوفرة بكفاية": "Tous les produits sont en stock suffisant",
        "المبيعات الشهرية للأشهار الـ 6 الأخيرة": "Ventes Mensuelles (6 Derniers Mois)",
        "المبيعات الشهرية للأشهر الـ 6 الأخيرة": "Ventes Mensuelles (6 Derniers Mois)",
        "آخر العمليات والفواتير": "Dernières Opérations & Factures",
        "لا توجد عمليات مسجلة بعد": "Aucune opération enregistrée",
        "أدخل تفاصيل ومواصفات المنتج هنا...": "Saisir les détails et spécifications du produit...",
        "مثال: لابتوب ديل كور i7": "Ex: Laptop Dell Core i7",
        "مثال: ELE-LAP-05": "Ex: ELE-LAP-05",
        "رمز SKU أو باركود المنتج *": "Code SKU ou Code-barres *",
        "اسم المنتج *": "Nom du Produit *",
        "تصنيف المنتج *": "Catégorie du Produit *",
        "حد الطلب / الحد الأدنى": "Seuil d'alerte de stock",
        "سعر الشراء (التكلفة) *": "Prix d'Achat (Coût) *",
        "سعر البيع الافتراضي *": "Prix de Vente par Défaut *",
        "وصف المنتج": "Description du Produit",
        "السبب / البيان *": "Raison / Note *",
        "إدخال القيمة بالدنانير أو الدارهم": "Saisir la valeur",
        "الرقم الضريبي:": "Identifiant Fiscal:",
        
        // Expenses Page & modals
        "المصروفات وحسابات الخزينة": "Dépenses & Comptes de Trésorerie",
        "تسجيل وإدارة المصروفات التشغيلية والمصاريف العمومية للشركة وتأثيرها على الصندوق والبنك.": "Enregistrer et gérer les dépenses d'exploitation et générales et leur impact.",
        "إجمالي المصروفات": "Total des Dépenses",
        "مجموع سندات الصرف المصدّرة": "Total des bons de décaissement émis",
        "رصيد حساب الصندوق الرئيسي (1010)": "Solde du compte de caisse principal (1010)",
        "السيولة البنكية": "Liquidité Bancaire",
        "رصيد الحساب الجاري بالبنك (1020)": "Solde du compte courant bancaire (1020)",
        "سجل المصروفات التشغيلية": "Registre des Dépenses d'Exploitation",
        "البيان / الوصف": "Description / Note",
        "بند المصروف (الحساب المدين)": "Poste de Dépense (Compte Débiteur)",
        "مصدر الدفع (الحساب الدائن)": "Source de Paiement (Compte Créditeur)",
        "القيمة المخرجة": "Montant Dépensé",
        "الخزينة (نقداً)": "Trésorerie (Espèces)",
        "نوع / بند المصروف *": "Type de Dépense / Compte *",
        "طريقة الدفع (المصدر) *": "Mode de Paiement (Source) *",
        "نقداً من الخزينة الرئيسية": "Espèces de la Caisse Principale",
        "خصم من الحساب البنكي": "Débit du Compte Bancaire",
        "القيمة المالية (المبلغ) *": "Valeur Financière (Montant) *",
        "البيان / تفاصيل الصرف *": "Description / Détails du Paiement *",
        "مثال: سداد فاتورة الكهرباء لشهر يونيو، دفع إيجار المعرض": "Ex: Paiement facture d'électricité, loyer du showroom",
        "حفظ المصروف وترحيله": "Enregistrer la Dépense et Valider",
        
        // Invoices pages & creation
        "فواتير المبيعات": "Factures de Vente",
        "فواتير المشتريات": "Factures d'Achat",
        "إدارة ومتابعة فواتير مبيعات العملاء وتوليد قيود اليومية المحاسبية الخاصة بها تلقائياً.": "Gérer et suivre les factures de vente clients et générer les écritures automatiquement.",
        "إدارة ومتابعة فواتير شراء البضائع وتوريدها للمخازن وتحديث حسابات الموردين.": "Gérer et suivre les factures d'achat de marchandises et mettre à jour les comptes.",
        "إنشاء فاتورة مبيعات": "Créer une Facture de Vente",
        "تسجيل فاتورة مشتريات": "Enregistrer une Facture d'Achat",
        "تسجيل فاتورة مشتريات جديدة": "Enregistrer une Nouvelle Facture d'Achat",
        "خصم ممنوح:": "Remise Accordée:",
        "العميل المستفيد:": "Client Bénéficiaire:",
        "المورد المصدر:": "Fournisseur Source:",
        "جميع جهات الاتصال والبيانات مسجلة ومؤكدة محاسبياً في النظام.": "Tous les contacts et détails sont enregistrés et validés comptablement.",
        "اسم الصنف والمنتج": "Nom du Produit / Article",
        "المجموع قبل الضريبة:": "Sous-total Hors Taxe:",
        "الضريبة المضافة": "TVA",
        "الإجمالي المستحق:": "Total Dû:",
        "عرض الفاتورة وتفاصيلها المحاسبية": "Consulter la Facture & Détails Comptables",
        "استعراض الفاتورة المرجعية، طباعتها للعميل، وتتبع القيود المزدوجة المتولدة منها في النظام.": "Aperçu de la facture de référence, impression pour le client et suivi des écritures.",
        "العودة للقائمة": "Retour à la Liste",
        "طباعة الفاتورة": "Imprimer la Facture",
        "معلومات الفاتورة:": "Infos Facture:",
        "حالة السداد:": "Statut de Paiement:",
        "العميل *": "Client *",
        "المورد *": "Fournisseur *",
        "اختر العميل": "Sélectionner le Client",
        "اختر المورد": "Sélectionner le Fournisseur",
        "طريقة الدفع *": "Mode de Paiement *",
        "بنود الفاتورة": "Articles de Facture",
        "+ إضافة بند": "+ Ajouter un Article",
        "حذف": "Supprimer",
        "ملاحظات وشروط الفاتورة": "Notes & Conditions de Facture",
        "اكتب شروط الدفع، تفاصيل التسليم، أو أي شروط أخرى هنا...": "Écrire les conditions de paiement, détails de livraison, etc.",
        "خصم إضافي قيمة:": "Remise Supplémentaire Valeur:",
        "نسبة ضريبة القيمة المضافة:": "Taux de TVA:",
        "15% (الضريبة القياسية)": "15% (Taxe Standard)",
        "5% (ضريبة مخفضة)": "5% (Taxe Réduite)",
        "0% (معفى من الضريبة)": "0% (Exonéré de Taxe)",
        "قيمة الضريبة المضافة:": "Montant de la TVA:",
        "حفظ الفاتورة وترحيلها": "Enregistrer et Valider la Facture",
        "إلغاء والعودة": "Annuler et Retourner",
        
        // Category creation
        "إضافة تصنيف جديد": "Ajouter une Catégorie",
        "اسم التصنيف *": "Nom de la Catégorie *",
        "الوصف": "Description",
        "وصف اختياري للتصنيف...": "Description facultative de la catégorie...",
        "مثال: أجهزة ذكية، خدمات": "Ex: Appareils intelligents, services",
        "حفظ التصنيف": "Enregistrer la Catégorie",
        
        // Contacts form translations
        "نوع جهة الاتصال *": "Type de Contact *",
        "عميل (Customer)": "Client",
        "مورد (Supplier)": "Fournisseur",
        "الاسم الكامل *": "Nom Complet *",
        "الهاتف / المحمول": "Téléphone / Mobile",
        "العنوان الجغرافي": "Adresse Géographique",
        "مثال: شركة اليمامة للتوزيع": "Ex: Société de Distribution Al-Yamamah",
        "مثال: 0500000000": "Ex: 0500000000",
        "مثال: الرياض - طريق الملك فهد": "Ex: Riyad - Route de King Fahd",
        "حفظ": "Enregistrer"
    }
};

let currentLang = localStorage.getItem('lang') || 'ar';

function translateText(text) {
    if (currentLang === 'ar') return text;
    const langDict = dictionary[currentLang];
    if (!langDict) return text;
    
    const trimmed = text.trim();
    // إزالة النقطتين للتوافق مع التسميات
    const hasColon = trimmed.endsWith(':');
    const lookupKey = hasColon ? trimmed.slice(0, -1).trim() : trimmed;
    
    if (langDict[lookupKey]) {
        const leadingSpace = text.match(/^\s*/)[0];
        const trailingSpace = text.match(/\s*$/)[0];
        const translated = langDict[lookupKey];
        return leadingSpace + translated + (hasColon ? ':' : '') + trailingSpace;
    }

    // تقسيم النصوص التي تحتوي على أرقام أو كلمات مركبة وترجمتها جزئياً
    const words = text.split(/(\s+)/);
    let changed = false;
    const translatedWords = words.map(part => {
        if (!part.trim()) return part; // الحفاظ على المسافات
        
        let wordTrimmed = part.trim();
        let wordHasColon = wordTrimmed.endsWith(':');
        let wordKey = wordHasColon ? wordTrimmed.slice(0, -1).trim() : wordTrimmed;
        
        if (langDict[wordKey]) {
            changed = true;
            return langDict[wordKey] + (wordHasColon ? ':' : '');
        }
        return part;
    });
    
    if (changed) {
        return translatedWords.join('');
    }
    
    return text;
}

function updateLayoutDirection(lang) {
    const isRTL = lang === 'ar';
    document.documentElement.dir = isRTL ? "rtl" : "ltr";
    document.documentElement.lang = lang;

    const sidebar = document.querySelector('aside.sidebar');
    const main = document.querySelector('main');
    
    if (sidebar && main) {
        if (isRTL) {
            sidebar.classList.remove('left-0', 'border-r', 'border-slate-800');
            sidebar.classList.add('right-0', 'border-l', 'border-slate-800');
            main.classList.remove('ml-72', 'w-[calc(100%-18rem)]');
            main.classList.add('mr-72', 'w-[calc(100%-18rem)]');
        } else {
            sidebar.classList.remove('right-0', 'border-l', 'border-slate-800');
            sidebar.classList.add('left-0', 'border-r', 'border-slate-800');
            main.classList.remove('mr-72', 'w-[calc(100%-18rem)]');
            main.classList.add('ml-72', 'w-[calc(100%-18rem)]');
        }
    }

    // تعديل اتجاه الجداول
    const tables = document.querySelectorAll('table');
    tables.forEach(table => {
        if (isRTL) {
            table.classList.remove('text-left');
            table.classList.add('text-right');
        } else {
            table.classList.remove('text-right');
            table.classList.add('text-left');
        }
    });

    // تعديل اتجاه مؤشر القائمة النشطة
    const activeMenus = document.querySelectorAll('.border-r-4, .border-l-4');
    activeMenus.forEach(item => {
        if (isRTL) {
            item.classList.remove('border-l-4');
            item.classList.add('border-r-4');
        } else {
            item.classList.remove('border-r-4');
            item.classList.add('border-l-4');
        }
    });
}

function translateElement(element) {
    if (!element) return;
    
    // ترجمة النصوص الفرعية
    const walker = document.createTreeWalker(
        element,
        NodeFilter.SHOW_TEXT,
        {
            acceptNode: function(node) {
                const parentTag = node.parentNode.tagName.toLowerCase();
                if (['script', 'style', 'code', 'pre', 'svg'].includes(parentTag)) {
                    return NodeFilter.FILTER_REJECT;
                }
                return NodeFilter.FILTER_ACCEPT;
            }
        }
    );
    
    let node;
    while (node = walker.nextNode()) {
        const originalText = node.nodeValue;
        if (!originalText || !originalText.trim()) continue;
        
        const translated = translateText(originalText);
        if (translated !== originalText) {
            node.nodeValue = translated;
        }
    }
    
    // ترجمة حقول الإدخال والplaceholder
    const inputs = element.querySelectorAll('input[placeholder], textarea[placeholder]');
    inputs.forEach(input => {
        const originalPlaceholder = input.getAttribute('placeholder');
        if (originalPlaceholder) {
            const translated = translateText(originalPlaceholder);
            if (translated !== originalPlaceholder) {
                input.setAttribute('placeholder', translated);
            }
        }
    });

    // ترجمة الخيارات في عناصر select
    const options = element.querySelectorAll('option');
    options.forEach(opt => {
        const originalText = opt.textContent;
        const translated = translateText(originalText);
        if (translated !== originalText) {
            opt.textContent = translated;
        }
    });
}

function changeLanguage(lang) {
    localStorage.setItem('lang', lang);
    // لإعادة تحميل الصفحة وتطبيق التغييرات لضمان اتساق تام وسرعة
    window.location.reload();
}

// البدء عند تحميل الصفحة
document.addEventListener('DOMContentLoaded', () => {
    // تحديد القيمة المحددة في القائمة المنسدلة للغة
    const select = document.getElementById('lang-select');
    if (select) {
        select.value = currentLang;
    }
    
    if (currentLang !== 'ar') {
        translateElement(document.body);
    }
    updateLayoutDirection(currentLang);
});

// استخدام document العام لاستقبال أحداث التحميل من HTMX بنجاح
document.addEventListener('htmx:load', function(evt) {
    if (currentLang !== 'ar') {
        translateElement(evt.detail.elt);
    }
});
