# Code Review Worker Controller

Tanggal review awal: 2026-03-27
Tanggal update: 2026-03-27
Reviewer: Principal Engineer (AI)
Scope: worker-controller

## Update Status

### Sudah diperbaiki sejak review awal
1. Bug loop datasource yang sebelumnya tidak mengeksekusi request pertama sudah diperbaiki.
   - Referensi: internal/job/service.go:356
2. Potensi panic dari dereference topic pointer sudah diperbaiki lewat helper TopicValue().
   - Referensi: internal/job/model.go:111

### Masih terbuka (prioritas urut severity)

#### 1) Critical - Query harian job memakai operator SQL yang berisiko tidak kompatibel
- Lokasi: internal/job/repository.go:49
- Masalah:
  - Query menggunakan DATE(created_at) == CURRENT_DATE.
  - Operator == bukan bentuk standar SQL umum untuk equality.
- Dampak:
  - Risiko query gagal runtime pada environment/database tertentu.
- Rekomendasi:
  - Ganti ke operator =.
  - Pertimbangkan range timestamp (created_at >= today_start AND created_at < tomorrow_start) untuk index-friendlier query.

#### 2) High - Variable shadowing masih membuat action queue datasource berpotensi kosong
- Lokasi: internal/job/service.go:250
- Masalah:
  - Variabel job di dalam loop menimpa variabel job luar.
  - Objek baru hanya memuat ID dan Runner; Action tidak ikut terbawa.
- Dampak:
  - Queue bisa tersimpan dengan action kosong/invalid.
  - Runner gagal eksekusi job sesuai konfigurasi.
- Rekomendasi:
  - Hilangkan shadowing; gunakan objek job asli saat createQueueForJob.

#### 3) High - Password user masih berpotensi tersimpan plaintext
- Lokasi:
  - internal/user/handler.go:62
  - internal/user/handler.go:178
  - internal/user/service.go
- Masalah:
  - Password request tetap diteruskan apa adanya ke persistence.
  - Tidak ada hashing di service path users.
- Dampak:
  - Risiko keamanan tinggi (plaintext credential di DB).
  - Potensi login mismatch karena auth flow mengasumsikan bcrypt hash.
- Rekomendasi:
  - Hash password di user service pada create/update jika field password terisi.
  - Tambahkan test untuk memastikan hash tersimpan dan login kompatibel.

#### 4) High - Raw body request sensitif masih tercetak ke log
- Lokasi: pkg/utils/response.go:52
- Masalah:
  - Debug log RAW BODY masih aktif untuk semua request JSON.
- Dampak:
  - Kebocoran password/token/PII ke log.
- Rekomendasi:
  - Hapus raw body logging.
  - Jika butuh observability, log metadata non-sensitif.

#### 5) Medium - Timeout middleware tetap menjalankan c.Next di goroutine
- Lokasi:
  - internal/middleware/middleware.go:103
  - internal/middleware/middleware.go:112
- Masalah:
  - Handler chain dieksekusi di goroutine terpisah terhadap gin context.
- Dampak:
  - Risiko race condition/double write saat timeout.
- Rekomendasi:
  - Hindari wrapping c.Next dengan goroutine; kelola timeout di layer lain atau pola context cancellation yang aman.

#### 6) Medium - Konfigurasi CORS masih kontradiktif
- Lokasi:
  - internal/middleware/middleware.go:17
  - internal/middleware/middleware.go:21
- Masalah:
  - AllowOrigins = ["*"] bersamaan dengan AllowCredentials = true.
- Dampak:
  - Potensi preflight gagal di browser.
- Rekomendasi:
  - Gunakan allowlist origin eksplisit bila credentials diaktifkan.

#### 7) Medium - Health check dapat panic dan mengganggu stabilitas endpoint
- Lokasi:
  - internal/routes/routes.go:77
  - internal/routes/routes.go:82
- Masalah:
  - health endpoint melakukan panic saat gagal baca memory/disk stats.
- Dampak:
  - Endpoint observability menjadi tidak reliabel.
  - Menambah noise error/recovery untuk kasus non-fatal.
- Rekomendasi:
  - Ubah panic menjadi response error terstruktur tanpa crash path.

#### 8) Medium - Semantik HTTP error pada job handler belum tepat
- Lokasi: internal/job/handler.go:125
- Masalah:
  - RetryJob mengembalikan 400 untuk semua error, termasuk kemungkinan not found.
- Dampak:
  - API contract kurang akurat untuk client handling.
- Rekomendasi:
  - Map error ke status yang tepat (404 not found, 409 conflict, 422 validation/domain error).

## Konsistensi API yang perlu dibereskan
1. Komentar Swagger pada queue endpoint masih menyebut filter topic/runner, tetapi handler tidak lagi mengirim filter tersebut ke service.
   - Referensi: internal/job/handler.go:148
2. Definisi Swagger generated docs masih memiliki endpoint internal jobs result, sementara route saat ini tidak mendaftarkan endpoint itu.
   - Referensi: docs/docs.go:312
   - Referensi: internal/routes/routes.go

## Prioritas Perbaikan (revisi)
1. Perbaiki query SQL equality, shadowing action queue, dan hashing password.
2. Hapus logging raw body sensitif.
3. Rapikan timeout middleware, CORS, dan panic behavior di health endpoint.
4. Sinkronkan Swagger/docs dengan route dan handler terkini.

## Gap Testing Saat Ini
1. Belum ada unit/integration test kuat untuk create datasource job + publish queue payload validity.
2. Belum ada test untuk retry flow yang memverifikasi mapping status code handler.
3. Belum ada test password hashing di users create/update path.
4. Belum ada test middleware timeout/cors behavior di skenario concurrent request.

## Catatan
Dokumen ini adalah hasil review statis terhadap source code terbaru pada saat update. Verifikasi lanjutan melalui integration test end-to-end tetap direkomendasikan sebelum release.
