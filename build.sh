#!/bin/bash

# إيقاف البرنامج عند حدوث أي خطأ
set -e

echo "=== بدء إعداد وتجميع برنامج البركة المحاسبي ==="

# 1. تحديد مسار مترجم Templ المحمل في Go
GOPATH_BIN=$(go env GOPATH)/bin
TEMPL_BIN="$GOPATH_BIN/templ"

# التحقق من وجود مترجم templ، وتثبيته إن لم يكن موجوداً
if ! command -v templ &> /dev/null && [ ! -f "$TEMPL_BIN" ]; then
    echo "[+] لم يتم العثور على مترجم templ، جاري تثبيته الآن..."
    go install github.com/a-h/templ/cmd/templ@latest
    echo "[✓] تم تثبيت templ بنجاح."
fi

# تعيين المترجم إلى المسار الافتراضي إذا تم العثور عليه
if command -v templ &> /dev/null; then
    TEMPL_BIN="templ"
fi

# 2. تجميع ملفات العرض (.templ) إلى أكواد Go القياسية
echo "[+] جاري تجميع قوالب Templ لواجهات العرض..."
"$TEMPL_BIN" generate
echo "[✓] تم تجميع القوالب بنجاح."

# 3. التحقق من تكوين متغيرات بيئة PostgreSQL
if [ -z "$DATABASE_URL" ]; then
    echo "[!] تنبيه: لم يتم تعيين المتغير DATABASE_URL."
    echo "    سيتم استخدام الاتصال الافتراضي للتطوير المحلي:"
    echo "    postgres://postgres:postgres@localhost:5432/gestir?sslmode=disable"
    echo "    لتغييره، قم بتشغيل الأمر التالي قبل تشغيل السكربت:"
    echo "    export DATABASE_URL=\"postgres://username:password@host:port/dbname?sslmode=disable\""
fi

# 4. تجميع وتشغيل مشروع Go
echo "[+] جاري تشغيل خادم الويب والمشروع..."
go run main.go
