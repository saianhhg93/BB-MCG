# FEAT_12 — Thương hiệu `BB MCG`, Nhãn `ID/Email`, Endpoint Động, Đóng gói `_output/` & Bàn giao (`AI_HANDOFF.md`)

**Ngày hoàn thành:** 2026-12-17  
**Log kiểm chứng:** [`logs/build_test_feat12_20261217.log`](../logs/build_test_feat12_20261217.log)

---

## 1. Đồng bộ Thương hiệu `BB MCG` & `BB MCG Admin`

- **Database Seed ([`zz_branding_bb_mcg.sql`](../supabase/seeds/zz_branding_bb_mcg.sql)):**
  - Cập nhật `public.gateway_config` thành `BB MCG - Kênh 1/2/3`.
  - Cập nhật `announcement_banner`, `headline` (`"BB MCG — Vua Pháp Thuật"`) và `repeat_sys_msgs` (`"Chào mừng bạn đến với BB MCG!"`).
- **Flash Launcher ([`cmd/launcher/main.go`](../cmd/launcher/main.go)):** Cập nhật `appTitle = "BB MCG"`, hỗ trợ ghi/đọc `launcher.json` (`title`, `url`) và biến môi trường `MCGAME_LAUNCHER_URL`.
- **Web Portal & H5:** Cập nhật tiêu đề/heading/footer sang **`BB MCG`** tại [`frontend/index.html`](../frontend/index.html), [`frontend/register.html`](../frontend/register.html) và [`frontend/h5/index.html`](../frontend/h5/index.html).
- **Admin Panel:** Cập nhật metadata/brand/login sang **`BB MCG Admin`** tại [`layout.tsx`](../dashboard/src/app/layout.tsx), [`sidebar.tsx`](../dashboard/src/components/sidebar.tsx), [`login/page.tsx`](../dashboard/src/app/login/page.tsx) và [`admin-login-form.tsx`](../dashboard/src/components/admin-login-form.tsx).

---

## 2. Chuyển Nhãn `Email` → `ID/Email` & Đăng nhập / Đăng ký Đa định dạng

- **Client H5:**
  - Sửa i18n cả 3 ngôn ngữ (`vi`/`en`/`zh`) trong `frontend/h5/assets/resources/import/0f/0f97dcd3c.5769d.json` (+ nén lại `.json.gz`): `"login.auth.email": "ID/Email"`, cập nhật gợi ý & thông báo lỗi cho cả ID và Email.
  - Sửa kiểm tra đăng ký cục bộ trong `frontend/h5/assets/main/index.0323e.js` (+ `.js.gz`) cho phép cả ID (`^[a-zA-Z0-9_]{4,20}$`) lẫn Email (`<= 50` ký tự).
- **Web Portal & API:** Cập nhật [`frontend/register.html`](../frontend/register.html), [`register/route.ts`](../dashboard/src/app/api/register/route.ts) và [`change-password/route.ts`](../dashboard/src/app/api/change-password/route.ts) hỗ trợ cả tên tài khoản thường (không có `@`) và email.
- **Database Migration ([`20261217044404_feat_12_login_by_id_or_email.sql`](../supabase/migrations/20261217044404_feat_12_login_by_id_or_email.sql)):** Mở rộng `public.get_account_by_username` và `public.verify_account_password` (`SET search_path TO ''`) tìm khớp theo `lower(username)` hoặc `lower(email)`.

---

## 3. Cấu hình IP & Port Động qua `.env`

- Chuẩn hóa [`docker/.env.example`](../docker/.env.example), `docker/.env` và [`docker/docker-compose.yml`](../docker/docker-compose.yml) với bộ biến trung tâm: `SERVER_NAME`, `SERVER_PUBLIC_HOST`, `WEB_HTTP_PORT`, `RTMP_PORT`, `DASHBOARD_PORT`, `GITHUB_REPO_URL`, `ASSETS_GDRIVE_URL`, `ASSETS_MEDIAFIRE_URL`, `ASSETS_GITHUB_RELEASE_URL`.
- Tạo [`scripts/set_endpoint.ps1`](../scripts/set_endpoint.ps1) (`-PublicHost`, `-HttpPort`, `-RtmpPort`, `-DashboardPort`, `-DryRun`) tự động đồng bộ `.env`, `public.gateway_config`, `bin/launcher.json` và khởi động lại `rtmp-edge`, `dashboard`, `mcgame-server`.

---

## 4. Tách Repo / Release vào `_output/` & Bộ Công Cụ Đa Nền Tảng

- **`.gitignore`:** Loại trừ `docker/.env`, `frontend/s/{res,sv,6a41a5ba5c0006ab4e0c1321a2b05027}`, `frontend/h5/{assets,data,cocos-js}`, `_output/`, `backups/`, `logs/`, `temp/`, `dist/`, `bin/`.
- **Thư viện dùng chung [`internal/deploytool/`](../internal/deploytool/):**
  - [`downloader.go`](../internal/deploytool/downloader.go): Chuỗi tải fallback **Google Drive → MediaFire → GitHub Releases** (`Accept: application/octet-stream`, hỗ trợ PAT, parse confirm token Google Drive & link trực tiếp MediaFire), kiểm tra chữ ký `PK\x03\x04` chống HTML lỗi, giải nén an toàn chống Zip Slip.
  - [`publish.go`](../internal/deploytool/publish.go): Quét tệp sạch (`<= 50 MB`, chặn tuyệt đối `docker/.env`), đồng bộ `_output/repo/`, nén `bb-mcg-assets.zip` + `.sha256`.
  - [`envfile.go`](../internal/deploytool/envfile.go) & [`deploytool_test.go`](../internal/deploytool/deploytool_test.go).
- **Công cụ Windows (`GOOS=windows GOARCH=amd64`) & Linux (LF):**
  - [`cmd/bbinstall`](../cmd/bbinstall/main.go) → `_output/tools/bb-install.exe` + [`scripts/install_server.sh`](../scripts/install_server.sh).
  - [`cmd/bbupdate`](../cmd/bbupdate/main.go) → `_output/tools/bb-update.exe` + [`scripts/update_server.sh`](../scripts/update_server.sh).
  - [`cmd/bbpublish`](../cmd/bbpublish/main.go) → `_output/tools/bb-publish.exe` + [`scripts/publish_update.ps1`](../scripts/publish_update.ps1).
- **Sản phẩm tạo thực tế trong `_output/`:**
  - `_output/repo/`: **3,300** tệp sạch (`185.80 MB`), không chứa `docker/.env`.
  - `_output/release/bb-mcg-assets.zip`: **10,344** tệp (`1,055.28 MB`, SHA-256 `aa60a560a83fb9ed21c065239be0ad8d829edc8fecc7522eed6febc32fe0b409`), `bb-mcg-assets.zip.sha256`, `DEPLOY_GUIDE.md`.
  - `_output/tools/`: `bb-install.exe`, `bb-update.exe`, `bb-publish.exe`, `install_server.sh`, `update_server.sh`.

---

## 5. Tài liệu Bàn giao

- [`AI_HANDOFF.md`](../AI_HANDOFF.md): Tóm tắt kiến trúc, sơ đồ container/port, bản đồ thư mục, trạng thái `415/415` RPC (`0` compat/`0` stub), quy tắc `CLAUDE.md` và cheat sheet vận hành cho AI Agent tiếp nhận.
- [`DEPLOY_GUIDE.md`](../DEPLOY_GUIDE.md) (kèm bản sao tại `_output/release/DEPLOY_GUIDE.md`): Hướng dẫn phát hành, upload 3 nguồn fallback và cài đặt/cập nhật trên Windows & Linux.

---

## 6. Kết quả Kiểm thử

- Script check: `install_server.sh` & `update_server.sh` có `cr_count=0` (chuẩn LF); `set_endpoint.ps1` & `publish_update.ps1` đạt `ParseErrors=0`.
- Go checks: `go vet ./...`, build 5 `.exe` (`gameserver`, `MCGameLauncher`, `bb-install`, `bb-update`, `bb-publish`) và toàn bộ `go test -p 4 -count=1 ./...` **100% PASS**.
- Dashboard checks: `corepack pnpm typecheck` & `lint` `0` lỗi.
- Đóng gói & DryRun: `bb-publish.exe -IncludeAssets` và `_output/tools/bb-publish.exe -DryRun` thành công (`DRY_RUN_OK`).
- Docker & Live HTTP: `mcgame-server`, `mcgame-dashboard`, `mcgame-rtmp-edge` (`nginx -t` OK); `http://localhost:8888/`, `/register`, `/h5/`, H5 i18n JSON, `http://localhost:3000/`, `/login` đều trả `200 OK` với thương hiệu **`BB MCG`** / **`BB MCG Admin`** và nhãn **`ID/Email`**; `set_endpoint.ps1 -DryRun` `OK`; `public.get_account_by_username` tra cứu thành công trong DB (`LIVE_E2E_FEAT12_PASSED`).
