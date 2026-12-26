# Tiket Acara API

REST API sederhana untuk pemesanan tiket acara menggunakan **Go** (`net/http`) dan **PostgreSQL** (`pgx/v5`), dengan arsitektur berlapis: **handler**, **service**, dan **repository**.

## Aturan Bisnis & Penanganan Konkurensi

- Setiap pemesanan yang berhasil otomatis **mengurangi `remaining_quota`** pada tabel `events`.
- Pemesanan yang **melebihi sisa kuota** ditolak dengan status **`409 Conflict`**.
- Pemesanan ke acara yang tidak ada ditolak dengan status **`404 Not Found`**.

Untuk menjaga aturan tersebut tetap aman saat dua permintaan datang bersamaan (*race condition*):
1. **Transaksi database** (`Begin` / `defer Rollback` / `Commit`) memastikan pengurangan kuota dan penyimpanan booking berjalan secara atomik (berhasil keduanya atau batal keduanya).
2. **Row locking (`SELECT remaining_quota FROM events WHERE id = $1 FOR UPDATE`)** mengunci baris acara selama transaksi berlangsung, sehingga permintaan lain untuk acara yang sama harus menunggu hingga transaksi sebelumnya selesai.
3. **Constraint database (`CHECK (remaining_quota >= 0)`)** menjadi lapis pengaman terakhir di level PostgreSQL.

## Struktur Folder

```text
tiket-acara/
├── cmd/api/main.go                      # Entry point, koneksi DB, dan routing
├── db/
│   ├── 01_schema.sql                    # Skema tabel events & bookings
│   └── 02_seed.sql                      # Data awal (3 acara contoh)
├── internal/
│   ├── model/model.go                   # Struct Event, Booking, CreateBookingRequest
│   ├── repository/repository.go         # Akses database / query SQL (DBTX)
│   ├── service/booking_service.go       # Aturan bisnis & transaksi
│   └── handler/handler.go               # HTTP handler & mapping status code
├── .env.example
├── .gitignore
├── docker-compose.yml
├── go.mod
└── go.sum
```

## Prasyarat

- **Go** 1.22 atau lebih baru
- **Docker Desktop**

## Cara Menjalankan

1. **Jalankan PostgreSQL** (skema dan data awal otomatis dijalankan saat database pertama kali dibuat):
   ```powershell
   docker compose up -d
   ```

2. **Pastikan dependensi terunduh:**
   ```powershell
   go mod tidy
   ```

3. **Set environment variable dan jalankan API:**

   **Windows (PowerShell):**
   ```powershell
   $env:DATABASE_URL="postgres://tiket:tiket123@localhost:5433/tiket_acara?sslmode=disable"
   go run ./cmd/api
   ```

   **Linux / macOS:**
   ```bash
   export DATABASE_URL="postgres://tiket:tiket123@localhost:5433/tiket_acara?sslmode=disable"
   go run ./cmd/api
   ```

   Secara default server berjalan di `http://localhost:8080`.

   > **Catatan:** Jika port `8080` sedang terpakai, atur environment variable `PORT` sebelum menjalankan `go run`:
   > - PowerShell: `$env:PORT="3000"`
   > - Linux/macOS: `export PORT="3000"`

## Endpoint & Contoh Pengujian

| Method | Path | Keterangan |
|---|---|---|
| `GET` | `/events` | Menampilkan semua acara beserta sisa kuota |
| `POST` | `/bookings` | Membuat pemesanan tiket baru |
| `GET` | `/bookings/{id}` | Menampilkan detail satu pemesanan |

> Ganti `8080` dengan port pilihanmu (misalnya `3000`) jika menggunakan `PORT` kustom.

### 1. Daftar acara (`GET /events`)
```bash
curl -i http://localhost:8080/events
```
Data awal berisi 3 acara. Acara ke-3 (*Workshop Kecil*, `id: 3`) memiliki kuota **3** untuk memudahkan pengujian batas kuota.

### 2. Pemesanan berhasil (`201 Created`)
```bash
curl -i -X POST http://localhost:8080/bookings \
  -H "Content-Type: application/json" \
  -d '{"event_id": 3, "customer_name": "Arya", "quantity": 2}'
```

### 3. Data acara tidak ditemukan (`404 Not Found`)
```bash
curl -i -X POST http://localhost:8080/bookings \
  -H "Content-Type: application/json" \
  -d '{"event_id": 999, "customer_name": "Arya", "quantity": 1}'
```

### 4. Pelanggaran aturan kuota (`409 Conflict`)
Setelah pesanan 2 tiket berhasil, sisa kuota *Workshop Kecil* tinggal 1. Memesan 5 tiket akan ditolak:
```bash
curl -i -X POST http://localhost:8080/bookings \
  -H "Content-Type: application/json" \
  -d '{"event_id": 3, "customer_name": "Budi", "quantity": 5}'
```

### 5. Detail pemesanan (`GET /bookings/{id}`)
```bash
# 200 OK (ditemukan)
curl -i http://localhost:8080/bookings/1

# 404 Not Found (tidak ditemukan)
curl -i http://localhost:8080/bookings/999
```

*(Pada Windows PowerShell, gunakan `curl.exe` atau Postman.)*

### Kode Status HTTP

| Status | Kondisi |
|---|---|
| `200 OK` | Request `GET` berhasil |
| `201 Created` | Pemesanan berhasil dibuat |
| `400 Bad Request` | JSON tidak valid, field kosong/≤ 0, atau `id` bukan angka positif |
| `404 Not Found` | Acara atau booking tidak ditemukan |
| `409 Conflict` | Jumlah tiket melebihi sisa kuota |
| `500 Internal Server Error` | Kesalahan internal server |

## Melihat Isi Database

```powershell
docker exec -it tiket-acara-db psql -U tiket -d tiket_acara -c "SELECT * FROM events;" -c "SELECT * FROM bookings;"
```

## Reset Database ke Data Awal

```powershell
docker compose down -v
docker compose up -d
```
