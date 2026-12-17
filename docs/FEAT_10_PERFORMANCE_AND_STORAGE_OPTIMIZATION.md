# FEAT_10 — Tối Ưu Hiệu Năng, Bộ Nhớ & Dung Lượng Server (Giai Đoạn 7)

- **Ngày hoàn thành:** 2026-12-17
- **Phạm vi:** Giai đoạn 7 — tối ưu runtime Go, PostgreSQL index & TTL dọn dữ liệu, Nginx `rtmp-edge`, và nén/dọn dung lượng lưu trữ
- **Migration DB mới:** [`supabase/migrations/20261216174308_feat_10_indexes_and_ttl_cleanup.sql`](../supabase/migrations/20261216174308_feat_10_indexes_and_ttl_cleanup.sql)
- **Script dọn dẹp:** [`scripts/optimize_cleanup.ps1`](../scripts/optimize_cleanup.ps1)
- **Log kiểm chứng & benchmark:** [`logs/build_test_feat10_20261216.log`](../logs/build_test_feat10_20261216.log)

---

## 1. Các Hạng Mục Tối Ưu Đã Triển Khai

1. **Go Runtime & RTMP/AMF0 Buffer Pooling:**
   - Thêm `amfBodyPool` (`sync.Pool` pre-allocated `*bytes.Buffer` dung lượng ban đầu `256B`, giới hạn trả pool `<= 64KiB`) trong [`internal/infrastructure/rtmp/transport.go`](../internal/infrastructure/rtmp/transport.go) cho `encodeAMFBody` và `encodeAMFResponseBody`, kèm [`internal/infrastructure/rtmp/transport_bench_test.go`](../internal/infrastructure/rtmp/transport_bench_test.go).
   - Bổ sung giới hạn bộ nhớ Go **`GOMEMLIMIT=${GAME_GOMEMLIMIT:-768MiB}`** và **`GOGC=${GAME_GOGC:-100}`** cho service `mcgame-server` trong [`docker/docker-compose.yml`](../docker/docker-compose.yml).
2. **PostgreSQL Indexes & TTL Dọn Dẹp Tự Động (`SET search_path TO ''`):**
   - Bổ sung 3 index phục vụ truy vấn TTL và dọn dẹp tại `player.*`:
     - `idx_voice_messages_created` (`player.voice_messages (created_at)`)
     - `idx_gm_reports_created` (`player.gm_reports (created_at)`)
     - `idx_auctions_cleanup` (`player.auctions (status, expires_at) WHERE status <> 0`)
   - Tạo Postgres function `player.cleanup_expired_runtime_data(p_voice_days integer DEFAULT 7, p_gm_days integer DEFAULT 90, p_auction_days integer DEFAULT 14)` và nối ticker nền chạy mỗi **6 giờ** trong [`cmd/gameserver/main.go`](../cmd/gameserver/main.go).
3. **Nginx Edge (`docker/nginx/rtmp.conf`):**
   - Bật `gzip_static on;`, bổ sung `text/javascript` vào `gzip_types` cùng `.js`/`.json`/`.xml`/`.css`/`.svg`, và đặt `Cache-Control "public, max-age=2592000"` cho `/s/` (giữ `/s/res/` ở `1y immutable`).
4. **Nén Backup & Script Vận Hành (`scripts/optimize_cleanup.ps1`):**
   - Nén toàn bộ file `.sql` trong `backups/` sang `.sql.gz` qua `GZipStream` tối đa và xóa bản `.sql` thô tương ứng.
   - Hỗ trợ `-CompressBackups`, `-PruneDocker`, `-ProductionMinimal` (tùy chọn tắt `supabase-studio` + `supabase-meta` khi chạy production tinh gọn để tiết kiệm `~398.6 MiB` RAM), và `-DryRun`.

---

## 2. Kết Quả Đo Đạc Trước / Sau

| Hạng mục đo đạc | Trước tối ưu | Sau tối ưu | Kết quả / Kiểm chứng |
|---|---|---|---|
| **RAM `mcgame-server`** (`docker stats`) | `161.1 MiB` (không giới hạn soft limit) | **`77.6 MiB`** (`GOMEMLIMIT=768MiB`, `GOGC=100`) | Giảm **`-51.8%`** RSS ngay sau khởi động |
| **Backup SQL trong `backups/`** | `20,903,472` bytes (`~19.94 MiB`, 5 file `.sql`) | **`3,056,599` bytes** (`~2.91 MiB`, 5 file `.sql.gz`) | Giảm **`-85.4%`** (`-17.02 MiB`) |
| **`BenchmarkEncodeAMFBody-16`** | Unpooled `new(bytes.Buffer)` | **`636.3 ns/op` · `425 B/op` · `34 allocs/op`** | `go test -bench=BenchmarkEncodeAMFBody` PASS |
| **`EXPLAIN ANALYZE` `voice_messages` TTL** | `Seq Scan` (`13.85`) | **`Bitmap Index Scan`** (`idx_voice_messages_created`, `0.050 ms`) | Index scan xác thực |
| **`EXPLAIN ANALYZE` `gm_reports` TTL** | `Seq Scan` (`18.58`) | **`Bitmap Index Scan`** (`idx_gm_reports_created`, `0.015 ms`) | Index scan xác thực |
| **`EXPLAIN ANALYZE` `auctions` Cleanup** | — | **`Bitmap Index Scan`** (`idx_auctions_cleanup`, `0.023 ms`) | Index scan xác thực |
| **`player.mails` / `auctions` / `magic_king` / `sunken`** | `Index Scan` | `Index Scan` (`0.011–0.064 ms`) | Giữ nguyên hiệu năng tối ưu |
| **Nginx Gzip & Config** | Chưa có `gzip_static` | `nginx -t` **`0` lỗi**, `GET /` **`Content-Encoding: gzip`** (`200`) | Hoạt động ổn định |
| **Tùy chọn Production RAM (`-ProductionMinimal`)** | Studio `275.7 MiB` + Meta `122.9 MiB` | Sẵn sàng tắt qua flag `-ProductionMinimal` | Tiết kiệm thêm `~398.6 MiB` RAM khi bật production |
| **Docker Build Cache / Images** (`docker system df`) | `9.708 GB` images (`5.003 GB` reclaimable) + `20.16 GB` cache | Có lệnh `-PruneDocker` an toàn trong script | Kiểm soát dung lượng lâu dài |

---

## 3. Kiểm Chứng Sau Cùng

- `OPT_SYNTAX_ERRS=0`, `VET_EXIT=0`, `BUILD_EXIT=0`, `TEST_EXIT=0`, `DOCKER_EXIT=0`, `NGINX_EXIT=0`.
- `mcgame-server`: Up, nạp sạch `92` bảng / `179,810` bản ghi, `boss loot loaded {"entry_count": 30, "boss_count": 10}`, RTMP `0.0.0.0:1935`, Admin HTTP `0.0.0.0:8080`.
