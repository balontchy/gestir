// دوال فتح وإغلاق النوافذ المنبثقة (Modals)
function openModal(id) {
    const modal = document.getElementById(id);
    if (modal) {
        modal.classList.add('active');
        document.body.style.overflow = 'hidden'; // منع التمرير في الخلفية
    }
}

function closeModal(id) {
    const modal = document.getElementById(id);
    if (modal) {
        modal.classList.remove('active');
        document.body.style.overflow = 'auto'; // إعادة تفعيل التمرير
    }
}

// إغلاق المودال عند النقر خارج المحتوى
document.addEventListener('click', function(e) {
    if (e.target.classList.contains('modal-overlay')) {
        closeModal(e.target.id);
    }
});

// محاسب الفاتورة التفاعلي (Invoice Creator Helper)
function initInvoiceCreator() {
    const tableBody = document.getElementById('invoice-items-body');
    const btnAdd = document.getElementById('btn-add-item');
    const selectProductTemplate = document.getElementById('product-select-template');
    
    if (!tableBody || !btnAdd || !selectProductTemplate) return;

    const invoiceType = document.getElementById('invoice-type').value; // SALES or PURCHASE

    // دالة لحساب قيم الفاتورة بالكامل
    function calculateTotals() {
        let subtotal = 0;
        const rows = tableBody.querySelectorAll('.invoice-item-row');
        
        rows.forEach(row => {
            const qty = parseFloat(row.querySelector('.item-qty').value) || 0;
            const price = parseFloat(row.querySelector('.item-price').value) || 0;
            const rowTotal = qty * price;
            
            row.querySelector('.item-total-span').innerText = rowTotal.toFixed(2);
            subtotal += rowTotal;
        });

        document.getElementById('subtotal-display').innerText = subtotal.toFixed(2);
        document.getElementById('input-subtotal').value = subtotal.toFixed(2);

        const discount = parseFloat(document.getElementById('input-discount').value) || 0;
        const netSubtotal = Math.max(0, subtotal - discount);

        const taxRate = parseFloat(document.getElementById('input-tax-rate').value) || 0;
        const taxAmount = netSubtotal * taxRate;
        
        document.getElementById('tax-display').innerText = taxAmount.toFixed(2);
        document.getElementById('input-tax-amount').value = taxAmount.toFixed(2);

        const grandTotal = netSubtotal + taxAmount;
        document.getElementById('total-display').innerText = grandTotal.toFixed(2);
        document.getElementById('input-total').value = grandTotal.toFixed(2);
    }

    // دالة لإضافة سطر جديد للجدول
    function addNewRow() {
        const row = document.createElement('tr');
        row.className = 'invoice-item-row';

        // إنشاء قائمة المنتجات من القالب
        const selectHTML = selectProductTemplate.innerHTML;

        row.innerHTML = `
            <td>
                <select name="product_id[]" class="form-control item-product-select" required>
                    ${selectHTML}
                </select>
            </td>
            <td>
                <input type="number" name="quantity[]" class="form-control item-qty" value="1" min="0.01" step="any" required>
            </td>
            <td>
                <input type="number" name="unit_price[]" class="form-control item-price" value="0.00" min="0" step="any" required>
            </td>
            <td style="vertical-align: middle; text-align: center;">
                <span class="item-total-span">0.00</span>
            </td>
            <td style="vertical-align: middle; text-align: center;">
                <button type="button" class="btn btn-danger btn-remove-row" style="padding: 6px 12px;">✕</button>
            </td>
        `;

        tableBody.appendChild(row);

        // ربط أحداث التغيير للسطر الجديد
        const select = row.querySelector('.item-product-select');
        const qtyInput = row.querySelector('.item-qty');
        const priceInput = row.querySelector('.item-price');
        const btnRemove = row.querySelector('.btn-remove-row');

        // تحديث السعر عند اختيار منتج
        select.addEventListener('change', function() {
            const selectedOpt = select.options[select.selectedIndex];
            if (selectedOpt) {
                // مبيعات -> سعر البيع، مشتريات -> سعر الشراء
                const price = invoiceType === 'SALES' ? 
                    selectedOpt.getAttribute('data-sell-price') : 
                    selectedOpt.getAttribute('data-buy-price');
                priceInput.value = parseFloat(price || 0).toFixed(2);
                calculateTotals();
            }
        });

        // تهيئة السعر الافتراضي فور الإضافة
        if (select.options.length > 1) {
            select.selectedIndex = 1; // اختيار أول منتج (العنصر 0 هو الخيار الافتراضي فارغ)
            select.dispatchEvent(new Event('change'));
        }

        qtyInput.addEventListener('input', calculateTotals);
        priceInput.addEventListener('input', calculateTotals);
        
        btnRemove.addEventListener('click', function() {
            row.remove();
            calculateTotals();
        });

        calculateTotals();
    }

    // ربط زر الإضافة
    btnAdd.addEventListener('click', addNewRow);

    // ربط الخصم ونسبة الضريبة
    document.getElementById('input-discount').addEventListener('input', calculateTotals);
    document.getElementById('input-tax-rate').addEventListener('change', calculateTotals);

    // إضافة السطر الأول تلقائياً عند البدء
    addNewRow();
}

// دالة لطباعة الفاتورة
function printInvoice() {
    window.print();
}

// دالة تبديل المظهر (Light / Dark Theme)
function toggleTheme() {
    if (document.documentElement.classList.contains('dark')) {
        document.documentElement.classList.remove('dark');
        localStorage.setItem('theme', 'light');
    } else {
        document.documentElement.classList.add('dark');
        localStorage.setItem('theme', 'dark');
    }
}

// دوال إدارة مودال المنتجات (إضافة وتعديل)
function openAddProductModal() {
    const modal = document.getElementById('add-product-modal');
    if (!modal) return;
    
    const form = modal.querySelector('form');
    if (form) {
        form.reset();
        form.action = '/products/create';
        const idInput = form.querySelector('input[name="id"]');
        if (idInput) idInput.value = '';
    }
    
    const title = modal.querySelector('.modal-title');
    if (title) {
        title.innerText = typeof translateText === 'function' ? translateText('إضافة منتج جديد للمستودع') : 'إضافة منتج جديد للمستودع';
    }
    
    openModal('add-product-modal');
}

function openEditProductModal(btn) {
    const modal = document.getElementById('add-product-modal');
    if (!modal) return;
    
    const form = modal.querySelector('form');
    if (!form) return;
    
    form.action = '/products/update';
    
    // تعبئة بيانات الحقول
    const idInput = form.querySelector('input[name="id"]');
    if (idInput) idInput.value = btn.getAttribute('data-id') || '';
    
    form.querySelector('input[name="sku"]').value = btn.getAttribute('data-sku') || '';
    form.querySelector('input[name="name"]').value = btn.getAttribute('data-name') || '';
    form.querySelector('select[name="category_id"]').value = btn.getAttribute('data-category-id') || '';
    form.querySelector('input[name="min_stock_level"]').value = parseFloat(btn.getAttribute('data-min-stock-level') || 0);
    form.querySelector('input[name="purchase_price"]').value = parseFloat(btn.getAttribute('data-purchase-price') || 0).toFixed(2);
    form.querySelector('input[name="selling_price"]').value = parseFloat(btn.getAttribute('data-selling-price') || 0).toFixed(2);
    form.querySelector('textarea[name="description"]').value = btn.getAttribute('data-description') || '';
    
    const title = modal.querySelector('.modal-title');
    if (title) {
        title.innerText = typeof translateText === 'function' ? translateText('تعديل بيانات المنتج') : 'تعديل بيانات المنتج';
    }
    
    openModal('add-product-modal');
}

// دوال إدارة مودال جهات الاتصال (إضافة وتعديل)
function openAddContactModal() {
    const modal = document.getElementById('add-contact-modal');
    if (!modal) return;
    
    const form = modal.querySelector('form');
    if (form) {
        form.reset();
        form.action = '/contacts/create';
        const idInput = form.querySelector('input[name="id"]');
        if (idInput) idInput.value = '';
    }
    
    const title = modal.querySelector('.modal-title');
    if (title) {
        title.innerText = typeof translateText === 'function' ? translateText('إضافة جهة اتصال جديدة') : 'إضافة جهة اتصال جديدة';
    }
    
    openModal('add-contact-modal');
}

function openEditContactModal(btn) {
    const modal = document.getElementById('add-contact-modal');
    if (!modal) return;
    
    const form = modal.querySelector('form');
    if (!form) return;
    
    form.action = '/contacts/update';
    
    // تعبئة البيانات
    form.querySelector('input[name="id"]').value = btn.getAttribute('data-id') || '';
    form.querySelector('select[name="type"]').value = btn.getAttribute('data-type') || 'CUSTOMER';
    form.querySelector('input[name="name"]').value = btn.getAttribute('data-name') || '';
    form.querySelector('input[name="phone"]').value = btn.getAttribute('data-phone') || '';
    form.querySelector('input[name="email"]').value = btn.getAttribute('data-email') || '';
    form.querySelector('input[name="address"]').value = btn.getAttribute('data-address') || '';
    
    const title = modal.querySelector('.modal-title');
    if (title) {
        title.innerText = typeof translateText === 'function' ? translateText('تعديل جهة الاتصال') : 'تعديل جهة الاتصال';
    }
    
    openModal('add-contact-modal');
}

// دوال إدارة مودال المصروفات (إضافة وتعديل)
function openAddExpenseModal() {
    const modal = document.getElementById('add-expense-modal');
    if (!modal) return;
    
    const form = modal.querySelector('form');
    if (form) {
        form.reset();
        form.action = '/expenses/create';
        const idInput = form.querySelector('input[name="id"]');
        if (idInput) idInput.value = '';
        // تاريخ اليوم افتراضي
        const today = new Date().toISOString().split('T')[0];
        form.querySelector('input[name="date"]').value = today;
    }
    
    const title = modal.querySelector('.modal-title');
    if (title) {
        title.innerText = typeof translateText === 'function' ? translateText('تسجيل سند صرف مصروف جديد') : 'تسجيل سند صرف مصروف جديد';
    }
    
    openModal('add-expense-modal');
}

function openEditExpenseModal(btn) {
    const modal = document.getElementById('add-expense-modal');
    if (!modal) return;
    
    const form = modal.querySelector('form');
    if (!form) return;
    
    form.action = '/expenses/update';
    
    // تعبئة البيانات
    form.querySelector('input[name="id"]').value = btn.getAttribute('data-id') || '';
    form.querySelector('select[name="account_id"]').value = btn.getAttribute('data-account-id') || '';
    form.querySelector('select[name="payment_source"]').value = btn.getAttribute('data-payment-source') || 'CASH';
    form.querySelector('input[name="amount"]').value = parseFloat(btn.getAttribute('data-amount') || 0).toFixed(2);
    form.querySelector('input[name="description"]').value = btn.getAttribute('data-description') || '';
    form.querySelector('input[name="date"]').value = btn.getAttribute('data-date') || '';
    
    const title = modal.querySelector('.modal-title');
    if (title) {
        title.innerText = typeof translateText === 'function' ? translateText('تعديل سند الصرف والمصروف') : 'تعديل سند الصرف والمصروف';
    }
    
    openModal('add-expense-modal');
}


