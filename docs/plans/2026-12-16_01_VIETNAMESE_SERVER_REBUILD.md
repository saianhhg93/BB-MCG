# Kế hoạch Tái xây dựng Magic Campus Server Tiếng Việt (`D:\MCG`)

> Tài liệu đồng bộ với [`docs/00_MASTER_PLAN.md`](../00_MASTER_PLAN.md) theo quy chuẩn `docs/plans/` trong `CLAUDE.md`.

## Nguyên tắc cốt lõi (bổ sung)

- **Chống ghi đè Handler (`last-wins`):** Khi port hoặc thêm RPC handler mới, bắt buộc kiểm tra và gỡ bỏ stub trùng tên trong `internal/presentation/rtmp/handlers/stub/handler.go` và `internal/presentation/rtmp/handlers/activity/backlog_panels.go`; giữ RPC log bật (không thêm vào `quietMethods`) đến khi test xong.
- **Bảo mật & Hiệu năng:** Kiểm tra loại bỏ fallback `DefaultSecondaryPasswordMD5`, xác minh lockout chống brute-force và `CachedCharacterRepository.Update()` dùng write-behind cache.
- **Ưu tiên Tiếng Việt:** Rà soát `runtime_config.sql` và toàn bộ bảng localization để dữ liệu Tiếng Việt không bị tiếng Anh/`pt-BR` ghi đè.

## Tóm tắt kiến trúc & Lộ trình 5 Phases

- **Mã nguồn gốc:** `https://github.com/luthebao/mcgame` (`main@da07d97`, 88 Supabase migrations, PostgreSQL `UTF8`, Go 1.26, Next.js Dashboard).
- **Nguồn đối chiếu:** `D:\MCG\_old` (chỉ đọc) và `https://mcgame.beyonderluu.com` (`data/index.xml` 86 bảng, `profile/help.xml`, assets `s/`).
- **5 Phases thực thi:**
  1. **Phase 1:** Tối ưu Docker log rotation (15 services), Nginx (`rtmp.conf`), `crossdomain.xml`, `.gitignore`/`.dockerignore`, khởi chạy Base Server, tạo bộ script Windows (`scripts/start_server.ps1`, `scripts/stop_server.ps1`, `scripts/backup_db.ps1`) và kiểm tra baseline Security/Performance (`FIX_01_DOCKER_AND_NGINX.md`).
  2. **Phase 2 (Deep Sync):** Quét & đối chiếu SHA-256 toàn bộ `frontend/s/` với `mcgame.beyonderluu.com`, cập nhật SWF/assets/map/icon & `help.xml`; nâng cấp `scripts/import_vi_xml.go` để **UPSERT đầy đủ bản ghi** từ 86 bảng XML (`2026-12-14`) + Việt hóa `data_tbl_activity` vào `supabase/seeds/`; rà soát ưu tiên Tiếng Việt (`FIX_02_VIETNAMESE_DATA_SYNC.md`).
  3. **Phase 3 (Security, Patches & RPC Diff):** Gỡ `DefaultSecondaryPasswordMD5`, kiểm tra brute-force lockout, port 4 bản vá Go RTMP/Flash (`db_line_provider`, `characters`, `login_callbacks`, `icon_panels`) + `cmd/launcher`, đối chiếu RPC giữa bộ SWF online với Go server (`da07d97`) (`FIX_03_RTMP_BUGFIXES_AND_LAUNCHER.md`).
  4. **Phase 4:** Port Portal Đăng ký / Đổi mật khẩu (`index.html`, `register.html`, `/api/register`, `/api/change-password`, `/api/accounts`, `verify_account_password` via `supabase db diff`) + Dashboard Tiếng Việt (`FIX_04_PORTAL_AND_VI_DASHBOARD.md`).
  5. **Phase 5:** Rà soát và sửa link chết trong `docs/PROJECT_KNOWLEDGE_BASE.md`, kiểm thử End-to-End & nghiệm thu in-game (`FIX_05_E2E_VERIFICATION.md`).
