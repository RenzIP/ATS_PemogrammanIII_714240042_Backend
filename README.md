# ATS Freelance Backend

Backend REST API untuk aplikasi manajemen freelance: Freelancer, Klien, Proyek, dan Pembayaran.

## Stack

- Go + Fiber
- GORM
- PostgreSQL Supabase

## Struktur MVC Praktikum

```text
main.go            # entrypoint aplikasi
config/            # koneksi database, CORS, port
model/             # model GORM dan bentuk response JSON
repository/        # query database dan seed data
handler/           # controller HTTP, parsing request, validasi, response
router/            # registrasi route Fiber
migrations/        # SQL schema dan seed opsional
```

## Setup

1. Salin `.env.example` menjadi `.env`.
2. Isi `SUPABASE_URL` dari connection string PostgreSQL Supabase.
3. Jalankan:

```bash
go mod tidy
go run .
```

Server default berjalan di `http://localhost:8080`.

## Environment

| Key | Keterangan |
|---|---|
| `PORT` | Port API, default `8080` |
| `SUPABASE_URL` | Connection string PostgreSQL/Supabase, mengikuti pola praktikum |
| `DATABASE_URL` | Alternatif jika tidak memakai `SUPABASE_URL` |
| `CORS_ALLOWED_ORIGINS` | Origin frontend untuk CORS, pisahkan dengan koma |

## Endpoint

| Method | Path |
|---|---|
| GET | `/` |
| GET | `/api/freelancers` |
| GET | `/api/freelancers/:id` |
| POST | `/api/freelancers` |
| PUT | `/api/freelancers/:id` |
| DELETE | `/api/freelancers/:id` |
| GET | `/api/klien` |
| GET | `/api/klien/:id` |
| POST | `/api/klien` |
| PUT | `/api/klien/:id` |
| DELETE | `/api/klien/:id` |
| GET | `/api/proyek` |
| GET | `/api/proyek/:id` |
| POST | `/api/proyek` |
| PUT | `/api/proyek/:id` |
| DELETE | `/api/proyek/:id` |
| GET | `/api/pembayaran` |
| GET | `/api/pembayaran/:id` |
| POST | `/api/pembayaran` |
| PUT | `/api/pembayaran/:id` |
| DELETE | `/api/pembayaran/:id` |

## Query GET All

Semua endpoint list mendukung:

- `page`, default `1`
- `limit`, default `10`, max `100`
- `sort`, contoh `created_at` atau `-created_at`

Filter tambahan:

- `/api/freelancers`: `search`
- `/api/klien`: `search`
- `/api/proyek`: `search`, `status`, `klien_id`, `freelancer_id`
- `/api/pembayaran`: `status`, `proyek_id`, `freelancer_id`

## Format Response

Success:

```json
{
  "message": "data proyek berhasil diambil",
  "data": [],
  "meta": {
    "page": 1,
    "limit": 10,
    "total": 10
  }
}
```

Error:

```json
{
  "message": "validasi input gagal",
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "validasi input gagal",
    "fields": {
      "email": "format email tidak valid"
    }
  }
}
```

## Contoh Request

```bash
curl http://localhost:8080/api/proyek?page=1&limit=10
```

```bash
curl -X POST http://localhost:8080/api/freelancers \
  -H "Content-Type: application/json" \
  -d "{\"nama\":\"Budi Santoso\",\"email\":\"budi@example.com\",\"telepon\":\"+62812345678\",\"skill\":\"Frontend\",\"rate_per_hour\":200000}"
```
