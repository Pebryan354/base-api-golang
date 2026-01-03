# Base API Golang - POS Starter Kit

Boilerplate backend menggunakan **Golang** dengan framework **Gin**, **GORM** (MariaDB/MySQL), dan **JWT Authentication**. Arsitektur ini dirancang menggunakan Layered Architecture (Controller, Service, Repository) untuk skalabilitas tinggi.

## 🚀 Fitur Utama

- **Framework**: Gin Gonic
- **Database**: GORM (Auto-migration enabled)
- **Auth**: JWT (JSON Web Token)
- **Security**: Password hashing dengan Bcrypt & CORS Handling
- **Utilities**: Standar Unified JSON Response & Pagination untuk Datatable

## 📂 Struktur Folder

```text
├── cmd/api/      # Entry point aplikasi
├── config/       # Konfigurasi Database & Env
├── controllers/  # Handler HTTP & Validasi Input
├── middleware/   # JWT Auth & CORS
├── models/       # Struct GORM (Database Schema)
├── repositories/ # Query Database (Layer Data)
├── services/     # Business Logic (Layer Bisnis)
├── routes/       # Definisi Endpoint API
└── utils/        # Helper (Standard Response, Pagination)
```
