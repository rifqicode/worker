# Worker Code Review

Tanggal review: 2026-03-27
Reviewer: Principal Engineer

## Ringkasan
Dokumen ini merangkum temuan code review untuk modul worker dengan fokus pada reliability, correctness, dan graceful shutdown.

## Findings (urut severity)

### 1) Critical - Offset di-commit sebelum publish status berhasil
- Lokasi: [worker/cmd/main.go](worker/cmd/main.go#L123), [worker/cmd/main.go](worker/cmd/main.go#L124), [worker/cmd/main.go](worker/cmd/main.go#L131)
- Masalah: message di-commit dulu, lalu hasil dipublish. Jika marshal/publish gagal, message tidak akan diretry.
- Dampak: potensi message loss permanen.
- Rekomendasi: lakukan commit hanya setelah publish status berhasil.

### 2) Critical - Result diasumsikan JSON valid
- Lokasi: [worker/internal/executor/executor.go](worker/internal/executor/executor.go#L98), [worker/cmd/main.go](worker/cmd/main.go#L124)
- Masalah: response body di-cast ke json.RawMessage tanpa validasi JSON. Jika body plain text/HTML, marshal result gagal.
- Dampak: status update gagal dipublish; jika offset sudah ter-commit maka job hilang.
- Rekomendasi: simpan response non-JSON dalam envelope JSON yang valid (misal `{ "raw": "..." }`) atau ubah tipe field agar aman untuk non-JSON.

### 3) High - Timeout HTTP salah satuan
- Lokasi: [worker/internal/executor/executor.go](worker/internal/executor/executor.go#L63)
- Masalah: `time.Duration(queueMsg.Action.TimeoutMS)` memakai nanosecond, bukan millisecond.
- Dampak: timeout request tidak sesuai harapan.
- Rekomendasi: gunakan `time.Duration(queueMsg.Action.TimeoutMS) * time.Millisecond`.

### 4) High - Error handling penting diabaikan
- Lokasi: [worker/cmd/main.go](worker/cmd/main.go#L61), [worker/cmd/main.go](worker/cmd/main.go#L123), [worker/cmd/main.go](worker/cmd/main.go#L131)
- Masalah: error SubscribeTopics, CommitMessage, dan Publish tidak ditangani dengan benar.
- Dampak: false-positive success dan debugging sulit.
- Rekomendasi: cek dan log error secara eksplisit, serta tentukan retry/fail policy.

### 5) High - Graceful shutdown belum menunggu worker selesai
- Lokasi: [worker/cmd/main.go](worker/cmd/main.go#L64), [worker/cmd/main.go](worker/cmd/main.go#L78), [worker/cmd/main.go](worker/cmd/main.go#L87)
- Masalah: sinyal ditangani di dua channel; tidak ada `wg.Wait()` sebelum proses exit.
- Dampak: in-flight job dapat terputus saat shutdown.
- Rekomendasi: gunakan satu jalur sinyal, hentikan consume, close channel worker, lalu `wg.Wait()` sebelum close producer/consumer.

### 6) Medium - HTTP request tidak terikat context lifecycle worker
- Lokasi: [worker/internal/executor/executor.go](worker/internal/executor/executor.go#L71)
- Masalah: request menggunakan `context.Background()`.
- Dampak: request tidak ikut cancel saat shutdown.
- Rekomendasi: pass context dari worker ke executor lalu gunakan `http.NewRequestWithContext(ctx, ...)`.

### 7) Medium - Error saat membaca response body diabaikan
- Lokasi: [worker/internal/executor/executor.go](worker/internal/executor/executor.go#L88)
- Masalah: return error dari `io.ReadAll` diabaikan.
- Dampak: hasil bisa salah tanpa sinyal error.
- Rekomendasi: handle error dan isi result error yang jelas.

### 8) Medium - Topic status di-hardcode
- Lokasi: [worker/cmd/main.go](worker/cmd/main.go#L130), [worker/internal/config/config.go](worker/internal/config/config.go#L42)
- Masalah: topic ditulis hardcode, config tersedia tapi tidak dipakai.
- Dampak: konfigurasi lintas environment tidak fleksibel.
- Rekomendasi: gunakan `cfg.Server.JobUpdateStatusTopic`.

### 9) Low - API wrapper consumer tidak konsisten
- Lokasi: [worker/internal/pkg/consumer.go](worker/internal/pkg/consumer.go#L12), [worker/internal/pkg/consumer.go](worker/internal/pkg/consumer.go#L16), [worker/internal/pkg/consumer.go](worker/internal/pkg/consumer.go#L39)
- Masalah: ada struct wrapper `Consumer`, namun constructor mengembalikan `*ckafka.Consumer` langsung.
- Dampak: kebingungan API dan dead code.
- Rekomendasi: pilih salah satu pola (wrapper penuh atau direct client) lalu konsisten.

### 10) Low - README tidak sinkron dengan implementasi
- Lokasi: [worker/README.md](worker/README.md#L16), [worker/README.md](worker/README.md#L21), [worker/internal/config/config.go](worker/internal/config/config.go#L34)
- Masalah: command run dan nama env vars tidak sesuai kode saat ini.
- Dampak: onboarding/dev setup rawan error.
- Rekomendasi: sinkronkan README dengan konfigurasi aktual.

## Open Questions
1. Policy yang diinginkan untuk delivery adalah at-least-once atau at-most-once?
2. Apakah endpoint action boleh mengembalikan non-JSON response?
3. Saat shutdown, prioritas drain semua in-flight job atau stop secepat mungkin?

## Prioritas Perbaikan
1. Reorder publish-then-commit + tangani error publish/commit.
2. Perbaiki timeout ke millisecond.
3. Amankan serialisasi result untuk response non-JSON.
4. Rapikan graceful shutdown dengan `wg.Wait()` dan satu jalur signal handling.
5. Pakai topic status dari config dan sinkronkan README.
