# Al-Barakah ERP (برنامج البركة المحاسبي وإدارة المخازن)

Al-Barakah ERP is a lightweight, high-performance, open-source dynamic accounting and inventory management system designed for businesses. Built with a modern Go backend and a reactive frontend using HTMX and Tailwind CSS, it offers a seamless and desktop-like experience entirely in the browser.

This project is open-source and ready for community contributions!

---

## 🚀 Key Features

- **Product & Inventory Management**: Add, update, and manage products, track stock counts, set minimum alert levels, and execute manual stock adjustments (reconciliations, loss write-offs).
- **Dynamic Categories**: Dynamically create and manage product categories inline.
- **Invoicing System**: Generate professional Sales and Purchase Invoices with automatic calculation of unit totals, discounts, and VAT (15%, 5%, or exempt).
- **Disbursements & Expenses**: Log general and operating disbursements and directly impact bank and treasury balances.
- **General Ledger & Journal Entries**: Automatically generates dual-entry journal bookings for invoices, expenses, and inventory adjustments.
- **Financial Reports**: Generate real-time reports including:
  - Chart of Accounts
  - General Journal Log
  - General Ledger Account Statements
  - Income Statement (Profit & Loss)
- **Multi-language Support**: Seamless dynamic translation between Arabic, English, and French.
- **Theme Switcher**: Fully functional light/dark modes.

---

## 🛠️ Technology Stack

- **Backend**: [Go (Golang)](https://go.dev/) & [Gin Web Framework](https://gin-gonic.com/)
- **Database**: [PostgreSQL](https://www.postgresql.org/) (with robust double-entry accounting transactions)
- **Templating**: [Templ](https://templ.guide/) (Type-safe HTML templates in Go)
- **Frontend Interactivity**: [HTMX](https://htmx.org/) (no complex JS frameworks required, updates are server-driven and reactive)
- **Styling**: [Tailwind CSS v4](https://tailwindcss.com/)
- **Translation System**: Lightweight, custom dynamic translation engine on DOM-load.

---

## 📁 Directory Structure

```text
├── db/                  # Database models, connections, and accounting transaction queries
├── handlers/            # HTTP handlers and Gin route endpoints
├── static/              # Static assets (custom JavaScript translations, global CSS/styles)
│   ├── js/
│   │   ├── app.js       # Modal toggles and interactive invoice logic
│   │   └── translations.js # Dictionary and translation loader (AR, EN, FR)
│   └── css/
├── templates/           # Component layouts and pages written in Templ (.templ)
├── main.go              # Application entry point and router registration
├── build.sh             # Build & run orchestration script
├── Dockerfile           # Docker configuration
└── docker-compose.yml   # PostgreSQL setup docker compose
```

---

## 🏁 Getting Started

### Prerequisites

Make sure you have the following installed on your machine:
- **Go 1.20+**
- **PostgreSQL** (running locally or via Docker)
- **Templ** command-line tool (automatically installed via `build.sh` if missing)

### Database Configuration

By default, the application looks for a PostgreSQL database. You can configure the connection by exporting the `DATABASE_URL` environment variable:

```bash
export DATABASE_URL="postgres://username:password@localhost:5432/dbname?sslmode=disable"
```

If not provided, it defaults to:
`postgres://postgres:postgres@localhost:5432/gestir?sslmode=disable`

You can quickly spin up PostgreSQL using Docker:
```bash
docker-compose up -d
```

### Build & Run

Run the orchestration script to generate templates, compile, and start the application:

```bash
chmod +x build.sh
./build.sh
```

Alternatively, to do it manually:

1. **Install Templ CLI**:
   ```bash
   go install github.com/a-h/templ/cmd/templ@latest
   ```

2. **Generate Templates**:
   ```bash
   templ generate
   ```

3. **Run the Go Application**:
   ```bash
   go run main.go
   ```

Open your browser and navigate to `http://localhost:8080`.

---

## 🤝 Contributing

We welcome contributions from the open-source community! Feel free to:
1. Fork the repository.
2. Create your feature branch (`git checkout -b feature/AmazingFeature`).
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`).
4. Push to the branch (`git push origin feature/AmazingFeature`).
5. Open a Pull Request.

Please make sure to run `templ generate` and verify the build passes before submitting.

---

## 📄 License

This project is licensed under the MIT License - see the LICENSE file for details.
