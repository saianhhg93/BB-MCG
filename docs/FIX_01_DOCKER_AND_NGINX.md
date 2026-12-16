# FIX_01 — Tối ưu Hạ tầng Docker, Nginx & Khởi chạy Base Server

> **Ngày thực hiện:** 2026-12-16  
> **Phase:** Phase 1 (`00_MASTER_PLAN.md`)  
> **Trạng thái:** Đã hoàn thành & Kiểm tra đạt 100%

---

## 1. Hiện tượng / Vấn đề
- Ở server cũ (`D:\MCG\_old`), thư mục dự án phình lên hơn `13.7 GB` do thiếu cơ chế giới hạn log Docker, ghi log file cục bộ `/app/temp/mcgame-server.log` không xoay vòng, và thiếu rule loại trừ thư mục tạm/build trong `.gitignore` / `.dockerignore`.
- Bản gốc `luthebao/mcgame` cũng chưa cấu hình `logging` rotation trong `docker/docker-compose.yml`, Nginx chưa có header `Access-Control-Allow-Origin: *` ở `/s/`, chưa chặn cache cho `/s/sv/profile/` & `GameLoaders.swf`, và `supabase/config.toml` dùng section `[inbucket]` đã bị Supabase CLI v3.6.0 loại bỏ (`DbConfigLoadError`).

---

## 2. Nguyên nhân gốc rễ
1. **Docker & Log phình dung lượng:** Cả 15 services trong `docker/docker-compose.yml` dùng cấu hình log mặc định của Docker (không giới hạn kích thước), đồng thời `mcgame-server` ghi thêm file log ra volume `../temp:/app/temp` và `rtmp-edge` (Nginx) ghi log ra `/var/log/nginx/*.log` bên trong container.
2. **Cache & Cross-domain Flash:** Thiếu header `Cache-Control: no-store` cho thư mục `/s/sv/profile/` (`config.xml`, `help.xml`) và `no-cache` cho `GameLoaders.swf` khiến trình duyệt/Flash dễ giữ bản cấu hình cũ; `crossdomain.xml` thiếu `<site-control>` và `to-ports="*" secure="false"`.
3. **Supabase CLI v3.6.0:** `supabase/config.toml` khai báo `[inbucket]`, trong khi CLI v3.6.0 yêu cầu `[local_smtp]`.

---

## 3. Giải pháp đã áp dụng
- **[`docker/docker-compose.yml`](../docker/docker-compose.yml):**
  - Thêm anchor `x-logging: &default-logging` (`driver: "json-file"`, `max-size: "10m"`, `max-file: "3"`) và gắn `logging: *default-logging` cho toàn bộ **15 services**.
  - Chuyển `mcgame-server` sang `MCGAME_LOGGING_LEVEL=${GAME_LOG_LEVEL:-info}` và `MCGAME_LOGGING_OUTPUT_PATH=${GAME_LOG_OUTPUT_PATH:-stdout}` để Docker xoay vòng log tự động, không tạo file `/app/temp/mcgame-server.log`.
  - Bind `redis` (`127.0.0.1:6379:6379`) và `mcgame-server` metrics (`127.0.0.1:2112:2112`) về localhost.
- **[`docker/nginx/rtmp.conf`](../docker/nginx/rtmp.conf):**
  - Đẩy `access_log` / `error_log` của cả `stream {}` và `http {}` ra `/dev/stdout` và `/dev/stderr`.
  - Bổ sung `Access-Control-Allow-Origin "*" always` cho `/s/res/`, `/s/sv/res/`, `/s/`.
  - Thêm block `no-store` cho `/s/sv/profile/` và `no-cache` cho `/s/sv/GameLoaders.swf`, `/s/sv/6a41a5ba5c0006ab4e0c1321a2b05027`.
- **[`frontend/crossdomain.xml`](../frontend/crossdomain.xml):** Bổ sung `<site-control permitted-cross-domain-policies="all" />` và `to-ports="*" secure="false"`.
- **[`supabase/config.toml`](../supabase/config.toml):** Đổi `[inbucket]` thành `[local_smtp]` (tương thích Supabase CLI v3.6.0).
- **[`.gitignore`](../.gitignore) & [`.dockerignore`](../.dockerignore):** Loại trừ `_old/`, `output/`, `tmp_vi_xml/`, `temp/`, `*.log`, `docker/volumes/db/data/`, `docker/volumes/storage/`, `dashboard/node_modules/`, `dashboard/.next/`.
- **Bộ script vận hành nhanh trên Windows:**
  - [`scripts/start_server.ps1`](../scripts/start_server.ps1): Tự build `bin\game.exe` nếu thiếu, chạy `setup` nếu chưa có `docker/.env` và khởi động toàn bộ stack qua `bin\game.exe -y up`.
  - [`scripts/stop_server.ps1`](../scripts/stop_server.ps1): Dừng toàn bộ stack gọn gàng qua `bin\game.exe -y down`.
  - [`scripts/backup_db.ps1`](../scripts/backup_db.ps1): Dump PostgreSQL chuẩn `UTF8` qua `pg_dump` vào `docker/backups/mcgame_<timestamp>.sql` (đã gitignore) và tự xoay vòng giữ 7 bản mới nhất.
- **Kiểm tra Baseline Bảo mật & Hiệu năng (Phase 1):**
  - `CachedCharacterRepository.Update()` ([`cached_character_repo.go`](../internal/infrastructure/cache/cached_character_repo.go)): Đã xác nhận dùng **write-behind cache** (`data.SetCharacter(char)`), không ghi thẳng DB mỗi lần đánh quái/lên cấp.
  - Lockout chống brute-force (`public.gm_settings`): Đã bật sẵn `login_lockout_attempts = 5`, `login_lockout_minutes = 15`.
  - Ghi nhận [`account.go`](../internal/domain/auth/account.go) ở `da07d97` vẫn còn `DefaultSecondaryPasswordMD5` — đã đưa vào danh sách gỡ bỏ triệt để ở **Phase 3**.

---

## 4. Cách kiểm tra (Verification)
1. **Build CLI & Khởi tạo stack sạch:**
   - `go build -o bin\game.exe ./cmd/game` → thành công.
   - `.\bin\game.exe -y setup` → sinh `docker/.env` với secret mới.
   - `.\bin\game.exe -y up` → chạy 88 migrations + seeds, build `mcgame-server` & `mcgame-dashboard`, khởi động toàn bộ stack (`exit code 0`).
2. **Trạng thái container & Log rotation:**
   - `docker compose --env-file docker/.env -f docker/docker-compose.yml ps`: 10/10 container đang `running` (`supabase-db`, `supabase-auth`, `supabase-rest`, `supabase-meta`, `supabase-studio`, `supabase-envoy`, `mcgame-redis` đều `healthy`).
   - `docker inspect --format '{{.Name}}: {{.HostConfig.LogConfig.Type}} {{.HostConfig.LogConfig.Config}}' mcgame-server mcgame-rtmp-edge supabase-db mcgame-dashboard`: xác nhận `json-file map[max-file:3 max-size:10m]`.
   - `Test-Path D:\MCG\temp\mcgame-server.log` → `False` (log đi qua `stdout` có timezone `+0700`).
3. **Database UTF8 & Dữ liệu gốc:**
   - `docker exec -i supabase-db psql -U postgres -d postgres -t -A -c "SHOW server_encoding; SELECT count(*) FROM supabase_migrations.schema_migrations; SELECT count(*) FROM data.data_tbl_class; SELECT count(*) FROM data.data_tbl_item_template; SELECT count(*) FROM public.accounts;"`
   - Kết quả: `UTF8`, `88` migrations, `6` classes, `6468` items, `2` accounts; `mcgame-server` nạp `92` bảng / `117,787` bản ghi.
4. **Nginx, CORS, MIME, Cache & Ports:**
   - `docker exec mcgame-rtmp-edge nginx -t` → `syntax is ok / test is successful`.
   - `HEAD http://localhost:8888/crossdomain.xml` → `200`, `Content-Type: text/xml`, `Access-Control-Allow-Origin: *`.
   - `HEAD http://localhost:8888/s/sv/profile/config.xml` → `200`, `Cache-Control: no-store, no-cache, must-revalidate, max-age=0`, `CORS: *`.
   - `HEAD http://localhost:8888/s/sv/GameLoaders.swf` → `200`, `Content-Type: application/x-shockwave-flash`, `Cache-Control: no-cache, must-revalidate`, `CORS: *`.
   - `Test-NetConnection 127.0.0.1 -Port 1935` → `TcpTestSucceeded=True`.
   - `GET http://localhost:3000` → `307` (Dashboard Next.js hoạt động bình thường).
5. **Windows Ops Scripts & Baseline Security/Performance:**
   - AST Parse Check trên `start_server.ps1`, `stop_server.ps1`, `backup_db.ps1`: `ParseErrors=0` cho cả 3 script.
   - Chạy thử `scripts\backup_db.ps1`: tạo thành công `docker/backups/mcgame_20261216_092028.sql` (`14,113,684 bytes`), không bị track bởi `git status`.
   - `docker exec -i supabase-db psql -U postgres -d postgres -t -A -c "SELECT key, value FROM public.gm_settings ORDER BY key;"` → `login_lockout_attempts|5`, `login_lockout_minutes|15`.
