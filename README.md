# Sociomile Backend

[![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![Gin](https://img.shields.io/badge/Gin-0081CB?style=for-the-badge&logo=go&logoColor=white)](https://gin-gonic.com/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-4169E1?style=for-the-badge&logo=postgresql&logoColor=white)](https://www.postgresql.org/)
[![Redis](https://img.shields.io/badge/Redis-DC382D?style=for-the-badge&logo=redis&logoColor=white)](https://redis.io/)
[![Docker](https://img.shields.io/badge/Docker-2496ED?style=for-the-badge&logo=docker&logoColor=white)](https://www.docker.com/)

**Sociomile Backend** adalah core service untuk sistem *Omnichannel Customer Support*. Dibangun menggunakan bahasa Go dengan performa tinggi, sistem ini memungkinkan pengelolaan percakapan, pesan, dan tiket dari berbagai channel secara terpusat dalam satu ekosistem yang efisien.

---

## Features

* **Advanced Authentication** – Secure login menggunakan JSON Web Token (JWT) dengan *Role-based Access Control* (Admin/Agent).
* **Conversation Management** – API untuk daftar percakapan, detail, dan dukungan pagination yang efisien.
* **Messaging System** – Riwayat pesan lengkap dengan fitur *automatic agent message signature*.
* **Ticket Lifecycle** – Konversi percakapan menjadi tiket dan pelacakan status tiket secara real-time.
* **High Performance Caching** – Integrasi Redis untuk caching daftar percakapan dan pemrosesan pesan asinkron.
* **Layered Architecture** – Pemisahan tanggung jawab yang bersih antara logic, data, dan transport layer.

---

## Tech Stack

- **Language:** Go (Golang)
- **Web Framework:** Gin Gonic
- **ORM:** GORM
- **Database:** PostgreSQL
- **Caching & Queuing:** Redis
- **Security:** JWT (JSON Web Token)
- **Deployment:** Docker & Docker Compose

---

## Architecture & Project Structure

Proyek ini mengimplementasikan **Layered Architecture** untuk memastikan kode mudah diuji (*testable*) dan dipelihara (*maintainable*).

### Workflow
`HTTP Request` ➡️ `Handler (Gin)` ➡️ `Service (Business Logic)` ➡️ `Repository (Data Access)` ➡️ `DB/Redis`

### Structure
```text
backend
├── cmd
│   └── server
│       └── main.go             # Entry point aplikasi
├── internal
│   ├── domain/                 # Model & Entitas data
│   ├── handler/                # HTTP Handlers (Delivery Layer)
│   ├── service/                # Business Logic Layer
│   ├── repository/             # Data Access Layer (GORM)
│   └── middleware/             # JWT & Auth Middlewares
├── pkg
│   ├── database/               # Koneksi PostgreSQL
│   └── redis/                  # Koneksi Redis
├── Dockerfile                  # Build configuration
└── go.mod                      # Go dependencies

````

## Getting Started
Run with Docker

```Bash
docker compose up --build
```

Akses aplikasi di: http://localhost:8080

## Author
Galang Satria Wibowo