# 🚀 **Linxo Transaction Reader**

> **Turn Linxo into a JSON API - simple, automated, script-friendly**

**Linxo Transaction Reader** is a lightweight Go service that automates transaction extraction from [Linxo](https://www.linxo.com/) over plain HTTP and exposes the result as a clean **HTTP JSON API**.

Designed for automation, observability, and personal finance tooling.

---

## ✨ **Key Concept - Web UI as an API**

Linxo does not provide a public API. This service logs in the way Linxo's web application does, then downloads the CSV export. No browser is involved.

```mermaid
flowchart LR
    A[API Request] --> B[Login to Linxo]
    B --> C[Download CSV]
    C --> D[Parse Transactions]
    D --> E[Return JSON]
```

---

## 🔍 **Features Overview**

### 🌐 **HTTP API**

| Feature         | Description                           |
| --------------- | ------------------------------------- |
| 📡 `/showbanks` | Fetch and return transactions as JSON |
| 🔐 API key auth | Protect access via header/token       |
| 📄 JSON output  | Structured transaction format         |

### 📦 **Project Architecture**

```text
cmd/linxo-reader/      Entry point
internal/
  api/                 HTTP server, routes, middleware
  config/              Environment & flag configuration
  linxo/               Linxo login, export and CSV parsing
models/
  transaction.go       Domain types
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
| `FETCH_TIMEOUT`   | `1m`    | Max duration of a fetch      |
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

A successful export is cached for 10 minutes. After that, if Linxo fails, the last successful export is still returned with `200`, for as long as the failures last. Every `200` carries an `X-Data-Fetched-At` header, the time the export was fetched (UTC): more than 10 minutes old means Linxo is failing. The cache is in memory, so a restart empties it.

With no export to fall back on, a failed fetch returns `500` with a generic message; the cause is in the server logs. An export without operations returns `[]`. After any failure, Linxo is left alone for 1 minute, or 15 minutes if the login was rejected: meanwhile, requests with no cached export get `503` with `Retry-After`. Restarting the service clears the delay.

---

## 🎯 **Use Cases**

* 📊 Personal finance dashboards
* 🔄 Automated reporting pipelines
* 📦 Data ingestion into other systems
* 🧾 JSON export instead of CSV
* 🏠 Self-hosted financial tooling

---

## ⚠️ **Limitations**

* Relies on the internal protocol of Linxo's web application, which may change
* No second factor or captcha support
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
