# Kế hoạch Tái xây dựng Magic Campus Server Tiếng Việt (`D:\MCG`)

> Tài liệu đồng bộ với [`docs/00_MASTER_PLAN.md`](../00_MASTER_PLAN.md) theo quy chuẩn `docs/plans/` trong `CLAUDE.md`.

## Tóm tắt kiến trúc & Lộ trình

- **Mã nguồn gốc:** `https://github.com/luthebao/mcgame` (`main@da07d97`, 88 Supabase migrations, PostgreSQL `UTF8`, Go 1.26 / Go 1.23+, Next.js Dashboard).
- **Nguồn đối chiếu:** `D:\MCG\_old` (chỉ đọc) và `https://mcgame.beyonderluu.com` (`data/index.xml` 86 bảng, `profile/help.xml`).
- **5 Phases thực thi:**
  1. **Phase 1:** Tối ưu Docker log rotation (15 services), Nginx (`rtmp.conf`), `crossdomain.xml`, `.gitignore`/`.dockerignore` và khởi chạy Base Server (`FIX_01_DOCKER_AND_NGINX.md`).
  2. **Phase 2:** Đồng bộ 86 bảng XML Tiếng Việt & `help.xml` từ `mcgame.beyonderluu.com` + Việt hóa `data_tbl_activity` vào `supabase/seeds/` (`FIX_02_VIETNAMESE_DATA_SYNC.md`).
  3. **Phase 3:** Port 4 bản vá Go RTMP/Flash (`db_line_provider.go`, `characters.go`, `login_callbacks.go`, `icon_panels.go`) + `cmd/launcher` (`FIX_03_RTMP_BUGFIXES_AND_LAUNCHER.md`).
  4. **Phase 4:** Port Portal Đăng ký / Đổi mật khẩu (`index.html`, `register.html`, `/api/register`, `/api/change-password`, `/api/accounts`, `verify_account_password` via `supabase db diff`) + Dashboard Tiếng Việt (`FIX_04_PORTAL_AND_VI_DASHBOARD.md`).
  5. **Phase 5:** Kiểm thử End-to-End & Nghiệm thu in-game (`FIX_05_E2E_VERIFICATION.md`).
