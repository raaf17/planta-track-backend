# 🌿 Planta Track API v1.0.0

Backend REST API untuk **Sistem Manajemen Kebun** berbasis Go + Clean Architecture.

Digunakan oleh:
- 📱 **Mobile App (Flutter)** — pekerja lapangan, offline-first + sync
- 🖥️ **Web Admin (Next.js)** — admin & manajer

---

## 🏗️ Arsitektur

```
Upstream (Mobile/Web)
    ↓
Delivery (HTTP Controller / WS / Messaging Consumer)
    ↓
Use Case (Business Logic)
    ↓
Repository (GORM + Redis)          Gateway (FCM / MinIO / WS Hub)
    ↓
Database (PostgreSQL + PostGIS) / Redis / MinIO
```

## 📦 Stack Teknologi

| Layer | Teknologi |
|---|---|
| Framework | Go Fiber v2 |
| ORM | GORM + PostgreSQL + PostGIS |
| Cache | Redis (token cache, live GPS, queue) |
| Storage | MinIO (foto, dokumen, export) |
| Push Notif | Firebase FCM |
| Realtime | WebSocket (Fiber contrib) |
| Auth | JWT + bcrypt |
| Config | Viper (config.json) |
| Logger | Logrus |
| Validation | go-playground/validator |
| Cron | robfig/cron v3 |

---

## 🚀 Quick Start

### 1. Prasyarat

```bash
# Install Go 1.22+
go version

# Install tools
go install github.com/air-verse/air@latest
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
go install github.com/swaggo/swag/cmd/swag@latest
```

### 2. Clone & Konfigurasi

```bash
git clone https://github.com/raaf17/planta-track-backend.git
cd planta-track-backend

# Salin firebase credentials (dari Firebase Console)
cp firebase-credentials.example.json firebase-credentials.json
# Edit config.json sesuai environment
```

### 3. Jalankan dengan Docker

```bash
# Start semua service (PostgreSQL, Redis, MinIO, App, Worker)
make docker-up

# Cek status
make docker-ps

# Lihat log
make docker-logs
```

### 4. Jalankan Manual (Development)

```bash
# Start infrastructure
docker compose up -d postgres redis minio

# Jalankan migrasi
make migrate

# Hot-reload development server
make run

# Worker (terminal terpisah)
make run-worker
```

---

## 📋 Database Migration

```bash
# Jalankan semua migration
make migrate

# Rollback 1 step
make migrate-down

# Reset & migrate ulang
make migrate-reset

# Buat migration baru
make migrate-create
```

---

## 🔑 Autentikasi

Semua endpoint (kecuali `/health` dan `/api/v1/auth/login`) memerlukan:

```
Authorization: Bearer <access_token>
```

**Flow:**
1. `POST /api/v1/auth/login` → dapat `access_token` (1 jam) + `refresh_token` (7 hari)
2. `POST /api/v1/auth/refresh` → perbarui `access_token`
3. `POST /api/v1/auth/logout` → cabut session aktif

---

## 📡 Endpoint Utama

| Domain | Base Path | Metode |
|---|---|---|
| Auth | `/api/v1/auth` | Login, Refresh, Logout, Me, Sessions |
| Users | `/api/v1/master/users` | CRUD |
| Kebun | `/api/v1/master/kebun` | CRUD |
| Blok | `/api/v1/master/blok` | CRUD |
| Absensi | `/api/v1/absensi` | CheckIn, CheckOut, Approve, Rekap |
| Aktivitas | `/api/v1/aktivitas` | CRUD, Approve, BulkSync |
| Work Order | `/api/v1/work-order` | CRUD, Assign, Progress |
| Penggajian | `/api/v1/payroll` | Preview, Generate, Approve, Paid |
| GPS Tracker | `/api/v1/tracker` | Location, Live, History, Geofence |
| Peta | `/api/v1/peta` | GeoJSON CRUD, PostGIS |
| Notifikasi | `/api/v1/notifications` | List, Read, Broadcast |
| Sync | `/api/v1/sync` | Push, Pull (offline-first) |
| Dashboard | `/api/v1/dashboard` | Summary, Charts |
| Export | `/api/v1/export` | Absensi, Aktivitas, Penggajian |
| Settings | `/api/v1/settings` | Get, Update |
| WebSocket | `/ws/tracker` | Live GPS stream |
| Health | `/health`, `/health/ready` | Liveness, Readiness |

---

## 🧪 Testing

```bash
# Jalankan semua test
make test

# Test dengan coverage
make test-cover

# Buka coverage report
open coverage.html
```

---

## 📖 Swagger Docs

```bash
# Generate docs
make swag

# Akses di browser
open http://localhost:8080/swagger/index.html
```

---

## 🐳 Docker Services

| Service | Port | Keterangan |
|---|---|---|
| App (HTTP) | `8080` | REST API + WebSocket |
| PostgreSQL | `5432` | Database utama + PostGIS |
| Redis | `6379` | Cache + Queue |
| MinIO | `9000` | Object storage |
| MinIO Console | `9001` | Web UI MinIO |

---

## 📁 Struktur Folder

```
planta-track-backend/
├── cmd/
│   ├── web/main.go          # Entry point HTTP server
│   └── worker/main.go       # Entry point background worker
├── db/migrations/           # 34 migration files (up + down)
├── internal/
│   ├── config/              # DI: NewApp(), NewWorker()
│   ├── entity/              # Pure Go struct (GORM model)
│   ├── model/               # DTO request/response + converter/
│   ├── repository/          # Interface + GORM impl (1 file per domain)
│   ├── usecase/             # Interface + business logic (1 file per domain)
│   ├── gateway/
│   │   ├── messaging/       # FCM producer
│   │   ├── storage/         # MinIO + image processor
│   │   └── realtime/        # WebSocket hub
│   └── delivery/
│       ├── http/            # Controller, Middleware, Route, WebSocket
│       └── messaging/       # Redis queue consumer
├── test/                    # Integration tests
├── config.json              # Konfigurasi aplikasi
├── docker-compose.yml
├── Dockerfile
├── Dockerfile.worker
├── Makefile
└── .air.toml                # Hot-reload config
```

---

## ⚙️ Konfigurasi Penting

Edit `config.json`:

```json
{
  "jwt": { "secret": "GANTI_INI_DI_PRODUCTION" },
  "database": { "password": "your_db_password" },
  "minio": { "access_key": "...", "secret_key": "..." },
  "firebase": { "credentials_file": "./firebase-credentials.json" }
}
```

---

## 🔄 Background Worker

Worker menjalankan:
- **Notification consumer** — proses antrian FCM dari Redis
- **Export consumer** — generate file Excel/PDF secara async
- **Sync consumer** — proses bulk sync dari mobile offline
- **Cron jobs:**
  - `0 7 * * *` — reminder deadline Work Order
  - `0 1 * * *` — agregasi data GPS harian
  - `0 2 * * *` — cleanup file export kedaluwarsa

---

## 🛡️ Keamanan

- Password di-hash dengan **bcrypt** (cost 10)
- Access token **JWT HS256** + cached di Redis
- **Rate limiting**: 100 req/menit per IP; login max 5 attempt/15 menit
- **Audit log** otomatis untuk semua mutating request
- File upload: validasi MIME, resize, strip EXIF sebelum disimpan
- CORS dikonfigurasi eksplisit

---

## 🤝 Kontribusi

1. Fork repository
2. Buat branch: `git checkout -b feature/nama-fitur`
3. Commit: `git commit -m 'feat: tambah fitur X'`
4. Push: `git push origin feature/nama-fitur`
5. Buat Pull Request

---

## 📄 Lisensi

MIT License — lihat [LICENSE](LICENSE) untuk detail.