# 🚀 **Linxo Transaction Reader**

> **Turn Linxo into a JSON API - simple, automated, script-friendly**

**Linxo Transaction Reader** is a lightweight Go service that automates transaction extraction from [Linxo](https://www.linxo.com/) using a headless browser and exposes the result as a clean **HTTP JSON API**.

Designed for automation, observability, and personal finance tooling.

---

## ✨ **Key Concept - Web UI as an API**

Linxo does not provide a public API - this service turns the **web interface into one**.

> If a human can export it → this service can automate it.

Instead of reverse engineering APIs, it reproduces the real user workflow through a browser.

### ⚙️ **End-to-End Flow**

```mermaid
flowchart LR
    A[API Request] --> B[Start Headless Browser]
    B --> C[Login to Linxo]
    C --> D[Trigger CSV Export]
    D --> E[Download CSV]
    E --> F[Parse Transactions]
    F --> G[Return JSON Response]
```

### 🔁 **Execution Pipeline**

1. 🌐 Launch Chromium via Rod
2. 🔐 Authenticate to Linxo
3. 📥 Export transactions as CSV
4. 🔄 Parse into structured Go models
5. 📡 Return JSON via HTTP API

### ✅ **Why this approach**

* 🔌 **API without API** - no dependency on unofficial endpoints
* 🤖 **Fully automated** - no manual export
* 📦 **Lightweight** - single Go binary / Docker container
* 🧩 **Composable** - easy to plug into pipelines
* 🔍 **Transparent** - behavior matches real user actions

---

## 🔍 **Features Overview**

### 🌐 **HTTP API**

| Feature         | Description                           |
| --------------- | ------------------------------------- |
| 📡 `/showbanks` | Fetch and return transactions as JSON |
| 🔐 API key auth | Protect access via header/token       |
| 📄 JSON output  | Structured transaction format         |

### 🤖 **Browser Automation Engine**

| Component           | Description                 |
| ------------------- | --------------------------- |
| Chromium (headless) | Executes the Linxo workflow |
| Rod                 | Controls browser lifecycle  |
| Auth flow           | Handles login session       |
| Export flow         | Automates CSV download      |

### 📦 **Project Architecture**

```text
cmd/linxo-reader/      Entry point
internal/
  api/                 HTTP server, routes, middleware
  browser/             Chromium lifecycle via Rod
  config/              Environment & flag configuration
  linxo/               Linxo domain logic (auth, CSV, orchestration)
models/
  transaction.go       Domain types (Transaction, CSVRecord)
```

---

## ⚙️ **Configuration**

All configuration is driven by **environment variables** and **CLI flags**.

### 🔑 **Required**

| Variable         | Description                   |
| ---------------- | ----------------------------- |
| `API_KEY`        | API key for securing requests |
| `LINXO_EMAIL`    | Linxo account email           |
| `LINXO_PASSWORD` | Linxo account password        |

### ⚙️ **Optional**

| Variable / Flag   | Default | Description                  |
| ----------------- | ------- | ---------------------------- |
| `CHROME_BIN`      | auto    | Path to Chromium binary      |
| `BROWSER_TIMEOUT` | `3m`    | Max browser session duration |
| `-debug`          | false   | Run browser in visible mode  |
| `-port`           | 8080    | HTTP listening port          |
| `LISTEN_HOST` / `-host` | `127.0.0.1` | Listen address (`0.0.0.0` in the Docker image) |

---

## 📥 **Installation & Usage**

### 🧪 **Run from source**

```bash
export API_KEY="your-secret-key"
export LINXO_EMAIL="you@example.com"
export LINXO_PASSWORD="your-password"

go run ./cmd/linxo-reader
```

### 🐳 **Run with Docker**

```bash
docker build -t linxo-reader .

docker run -p 127.0.0.1:8080:8080 --env-file .env linxo-reader
```

The `.env` file holds `API_KEY`, `LINXO_EMAIL` and `LINXO_PASSWORD`, one `NAME=value` per line, without quotes.

---

## 📡 **API Usage**

### 🔍 Fetch transactions

```bash
curl -H "X-Api-Key: your-secret-key" \
  http://localhost:8080/showbanks
```

### 📄 Example response

```json
[
  {
    "id": "9f2c4b1e7a0d4c6f8b3a5e1d2c7f9a04",
    "from": "CARTE MONOPRIX",
    "category": "Courses",
    "amount": "-42,50",
    "date": "28/03/2026",
    "account": "Compte courant",
    "connection": "Ma banque"
  }
]
```

Linxo exports no transaction ID, so `id` is derived from the connection, account, date, label and amount. Identical operations are numbered. It changes if the label, date or amount changes in Linxo.

Amounts and dates are text, as Linxo exports them. `category`, `note`, `account`, `connection`, `cheque_number` and `labels` are omitted when empty.

---

## 🔐 **Authentication**

Every request must include a valid API key:

| Method | Example                       |
| ------ | ----------------------------- |
| Header | `X-Api-Key: <key>`            |
| Bearer | `Authorization: Bearer <key>` |

After 10 failed attempts in a minute, a client IP gets `429` until the window ends.

The service speaks plain HTTP. To reach it from another machine, put it behind a TLS reverse proxy, and use a long random key (`openssl rand -hex 32`).

## ⚠️ **Errors**

A failed fetch returns `500` with a generic message; the cause is in the server logs. An export without operations returns `[]`. Linxo is then left alone for 1 minute, or 15 minutes if the login was rejected: requests get `503` with `Retry-After`. Restarting the service clears the delay.

---

## 🛠️ **Runtime Behavior**

### 🌐 Browser lifecycle

```mermaid
sequenceDiagram
    participant Client
    participant API
    participant Browser
    participant Linxo

    Client->>API: GET /showbanks
    API->>Browser: Launch Chromium
    Browser->>Linxo: Login
    Browser->>Linxo: Download CSV
    Linxo-->>Browser: CSV File
    Browser->>API: Parsed data
    API-->>Client: JSON response
```

### 🧪 Debug mode

```bash
go run ./cmd/linxo-reader -debug
```

### ⏱️ Timeout tuning

```bash
export BROWSER_TIMEOUT=5m
```

### 🌍 Custom browser path

```bash
export CHROME_BIN=/usr/bin/chromium
```

---

## 🎯 **Use Cases**

* 📊 Personal finance dashboards
* 🔄 Automated reporting pipelines
* 📦 Data ingestion into other systems
* 🧾 JSON export instead of CSV
* 🏠 Self-hosted financial tooling

---

## ⚠️ **Limitations**

* Depends on Linxo web UI stability
* UI changes may break automation
* Requires a working browser environment
* Not an official Linxo API

---

## 🤝 **Contributing**

Contributions are welcome:

* 🐛 Bug reports
* 💡 Feature suggestions
* 🔧 Pull requests

```bash
git checkout -b feature/your-feature
```

---

## 📄 **License**

This project is licensed under the [MIT License](https://opensource.org/licenses/MIT).
