# Sagala API

Backend REST API untuk aplikasi mobile self-service yang menjual pulsa, token listrik PLN, dan top-up game. Pengguna memilih produk, melakukan pembayaran melalui payment gateway, lalu backend meneruskan pesanan ke provider produk.

Repository ini sedang dibangun sebagai portofolio backend Go. Fokusnya adalah pemisahan aturan bisnis, integrasi API yang aman, dan pencatatan transaksi yang dapat ditelusuri.

## Stack yang direncanakan

- Go
- Gin untuk HTTP API
- GORM sebagai ORM
- PostgreSQL sebagai database utama
- JWT untuk autentikasi
- Docker Compose untuk lingkungan lokal

Integrasi payment gateway dan provider produk akan dibuat melalui adapter. Kode bisnis tidak akan bergantung langsung pada satu vendor tertentu.

## Alur transaksi

```text
Pengguna memilih produk
        |
        v
Backend membuat transaksi WAITING_PAYMENT
        |
        v
Payment gateway membuat instruksi pembayaran
        |
        v
Gateway mengirim webhook pembayaran
        |
        v
Backend memverifikasi webhook dan menandai pembayaran PAID
        |
        v
Worker mengirim pesanan ke provider produk
        |
        v
Provider mengembalikan status SUCCESS atau FAILED
```

Pembayaran dan pemenuhan produk dipisahkan karena uang dapat sudah diterima ketika provider masih memproses pesanan.

## Status transaksi

| Pembayaran | Pemenuhan produk | Arti |
| --- | --- | --- |
| `WAITING` | `NOT_STARTED` | Menunggu pengguna membayar. |
| `PAID` | `PROCESSING` | Pembayaran valid, pesanan sedang dikirim ke provider. |
| `PAID` | `SUCCESS` | Produk berhasil dikirim. |
| `PAID` | `FAILED` | Produk gagal dipenuhi dan perlu ditangani untuk refund. |
| `EXPIRED` | `NOT_STARTED` | Instruksi pembayaran kedaluwarsa. |
| `REFUNDED` | `FAILED` | Dana sudah dikembalikan. |

## Rencana struktur project

```text
.
├── cmd/
│   └── api/                 # Titik masuk aplikasi
├── internal/
│   ├── domain/              # Entity dan interface inti
│   ├── usecase/             # Aturan bisnis aplikasi
│   ├── delivery/http/        # Handler, middleware, dan routing
│   ├── repository/postgres/ # Implementasi repository dengan GORM
│   ├── provider/            # Adapter payment gateway dan provider produk
│   └── platform/            # Konfigurasi, database, logger
├── migrations/              # Perubahan skema database
├── tests/                   # Test use case dan integrasi
├── docker-compose.yml
├── .env.example
└── README.md
```

`domain` dan `usecase` tidak boleh bergantung pada Gin, GORM, PostgreSQL, atau SDK vendor. GORM hanya digunakan pada implementasi repository di `repository/postgres`.

## Model utama

### User

Menyimpan akun pelanggan dan admin.

```text
id, name, phone, email, password_hash, role, created_at, updated_at
```

### Product

Menyimpan katalog pulsa, paket data, token PLN, dan top-up game.

```text
id, sku, name, category, nominal, selling_price, admin_fee, is_active
```

### Transaction

Menyimpan satu pembelian pengguna. Harga produk disalin saat transaksi dibuat agar laporan lama tidak berubah ketika harga katalog diperbarui.

```text
id, invoice_number, user_id, product_id, target_data,
selling_price, admin_fee, total_amount,
payment_status, fulfillment_status,
payment_reference, provider_reference, serial_number,
created_at, updated_at
```

### Payment

Menyimpan detail invoice dari payment gateway.

```text
id, transaction_id, gateway_name, payment_method, amount,
status, gateway_reference, expired_at, paid_at
```

### Provider order

Menyimpan setiap percobaan pengiriman produk ke provider.

```text
id, transaction_id, provider_id, internal_reference,
provider_reference, attempt_number, status,
request_payload, response_payload, created_at, updated_at
```

## Clean Architecture

Contoh alur endpoint `POST /v1/transactions`:

```text
HTTP handler
    -> Transaction use case
        -> Product repository interface
        -> Transaction repository interface
        -> Payment gateway interface
            -> PostgreSQL/GORM atau implementasi vendor
```

Handler hanya mengubah HTTP request menjadi input use case dan mengirim HTTP response. Validasi aturan bisnis, penghitungan harga, pembuatan invoice, dan perubahan status berada di use case.

Contoh contract yang akan dipakai:

```go
type TransactionRepository interface {
	Create(ctx context.Context, transaction *Transaction) error
	GetByID(ctx context.Context, id string) (*Transaction, error)
	Update(ctx context.Context, transaction *Transaction) error
}

type PaymentGateway interface {
	CreatePayment(ctx context.Context, request CreatePaymentRequest) (*PaymentResult, error)
	GetPaymentStatus(ctx context.Context, reference string) (*PaymentStatus, error)
	VerifyWebhook(headers map[string]string, body []byte) error
}
```

## Aturan integrasi API

- Aplikasi mobile hanya memanggil backend ini. API key vendor tidak boleh ada di aplikasi mobile.
- Webhook payment gateway harus diverifikasi sebelum status pembayaran diubah.
- Setiap transaksi memakai reference internal unik untuk mencegah pembelian ganda.
- Jika request ke provider timeout, backend harus mengecek status dengan reference yang sama sebelum mencoba kembali.
- Callback yang sama harus aman diproses lebih dari satu kali.
- Semua request dan response vendor dicatat untuk audit, tanpa menyimpan secret ke log.

## Roadmap pengembangan

1. Menyiapkan konfigurasi, PostgreSQL, GORM, Docker Compose, dan migration.
2. Membuat autentikasi register, login, dan JWT.
3. Membuat katalog produk untuk admin dan pengguna.
4. Membuat transaksi dengan status `WAITING_PAYMENT`.
5. Menambahkan satu payment gateway dan webhook pembayaran.
6. Menambahkan satu provider pulsa, PLN, dan game.
7. Menambahkan worker untuk transaksi `PROCESSING`.
8. Menambahkan riwayat transaksi, notifikasi, dan refund.
9. Menambahkan provider kedua dengan mapping produk dan fallback yang aman.

## Menjalankan project

Project saat ini baru memiliki Go module. Perintah di bawah akan dipakai setelah file aplikasi dan Docker Compose ditambahkan pada tahap pertama.

```powershell
go mod tidy
docker compose up --build
```

## Status repository

Fondasi kode, migration, endpoint, dan integrasi vendor belum dibuat. README ini menjadi acuan pengembangan tahap berikutnya.
