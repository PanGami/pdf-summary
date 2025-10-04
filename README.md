# PDF Summary: Sistem Pemrosesan Dokumen Cerdas

Ini adalah sistem backend berbasis microservices dengan Go untuk mengunggah, memproses, dan membuat ringkasan cerdas dari dokumen PDF menggunakan AI.

## Arsitektur

- **api-gateway**: Pintu masuk HTTP (Echo)
- **document-service**: Mengelola metadata dokumen (gRPC, PostgreSQL)
- **processor-service**: Worker pemrosesan (RabbitMQ, Gemini AI)

## Prasyarat

- Docker & Docker Compose
- Go 1.21+
- `protoc` compiler

## Menjalankan Secara Lokal

1.  **Buat file `.env`**:
    Buat file bernama `.env` di root direktori proyek dan tambahkan API Key Gemini Anda.
    ```
    GEMINI_API_KEY=AIzaSy...
    ```

2.  **Generate Kode gRPC**:
    Jika Anda mengubah file `.proto`, jalankan perintah ini:
    ```bash
    protoc --go_out=. --go-grpc_out=. pkg/grpc/document.proto
    ```

3.  **Jalankan dengan Docker Compose**:
    ```bash
    docker-compose up --build -d
    ```
    Sistem akan berjalan di `http://localhost:8080`.

## Cara Menggunakan

1.  **Upload Dokumen**:
    Kirim request `POST` ke `http://localhost:8080/upload`.
    -   Tipe: `form-data`
    -   Key: `document`
    -   Value: Pilih file PDF Anda

    Anda akan menerima response seperti:
    ```json
    {
        "id": "e6a5c2d3-1b3c-4a2b-8d1e-9f0a1b2c3d4e",
        "status": "QUEUED"
    }
    ```

2.  **Cek Status & Hasil**:
    Kirim request `GET` ke `http://localhost:8080/documents/{id}` menggunakan ID yang Anda dapatkan.
    ```json
    {
        "id": "e6a5c2d3-1b3c-4a2b-8d1e-9f0a1b2c3d4e",
        "status": "COMPLETED",
        "summary": "Ini adalah hasil ringkasan cerdas dari dokumen Anda...",
        "filename": "nama_file_asli.pdf",
        "createdAt": "2025-10-04T10:30:00Z"
    }
    ```

## jika baru menjalankan project

go mod tidy
