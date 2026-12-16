# 00_MASTER_PLAN — Tái xây dựng Magic Campus Private Server (`D:\MCG`)

> **Ngày lập:** 2026-12-16  
> **Workspace sạch:** `D:\MCG` (clone từ `https://github.com/luthebao/mcgame` tại commit `da07d97`)  
> **Thư mục tham chiếu (chỉ đọc):** `D:\MCG\_old` (nhánh `MagicSirius` + local patches, tuyệt đối không copy đè)  
> **Server đối chiếu online:** `https://mcgame.beyonderluu.com`  
> **Bản kế hoạch theo chuẩn repo:** [`2026-12-16_01_VIETNAMESE_SERVER_REBUILD.md`](plans/2026-12-16_01_VIETNAMESE_SERVER_REBUILD.md)

---

## 1. Quyết định & Nguyên tắc triển khai

1. **Docker Images cũ (4.36 GB):** Giữ lại 9 base images (`supabase/postgres:17.6.1.136`, `supabase/studio`, `supabase/postgres-meta`, `supabase/gotrue`, `postgrest/postgrest`, `envoyproxy/envoy`, `redis:7-alpine`, `nginx:1.27-alpine`, `debian:latest`) vì không chứa dữ liệu game và được `luthebao/mcgame` tái sử dụng trực tiếp.
2. **Phần mở rộng từ `D:\MCG\_old`:** Port các tính năng hữu ích chưa có trong `luthebao/mcgame` dưới dạng patch sạch (bản vá Go RTMP/Flash, `cmd/launcher`, Cổng Đăng ký / Đổi mật khẩu + Dashboard Tiếng Việt, script đồng bộ XML Tiếng Việt).
3. **Tên hiển thị Server:** Giữ nguyên cấu hình gốc (`Vibe` trong `frontend/s/sv/profile/config.xml` và `runtime_config.sql`).
4. **Tuân thủ `CLAUDE.md`:**
   - Ngôn ngữ: Go cho backend/tools/scripts; TypeScript + pnpm cho frontend.
   - Build binary: `go build -o bin/<name> ./<pkg>` (`bin/` là thư mục output duy nhất).
   - File `.go`: Không comment inline, chỉ note ở đầu file.
   - Database & Migrations: Thực hiện qua `supabase db diff` / `supabase db query` / `docker exec -i supabase-db psql -U postgres -d postgres`; không viết tay migration hoặc chèn `INSERT/UPDATE` vào migration (dữ liệu tĩnh đặt trong `supabase/seeds/`).
   - Quy trình báo cáo: Sau mỗi hạng mục/lỗi đều cập nhật `docs/CHANGELOG_FIXES.md`, tạo `docs/FIX_xx_*.md` với đủ 4 phần (Hiện tượng, Nguyên nhân gốc rễ, Giải pháp, Cách kiểm tra), cập nhật `docs/memory/<feature>.md` + `docs/PROJECT_KNOWLEDGE_BASE.md`, và `git commit` cục bộ.

---

## 2. Kết quả Diff `D:\MCG\_old` vs `D:\MCG` (`luthebao/mcgame`)

### A. Thành phần kế thừa (Clean Patch)
| Thành phần | Đường dẫn | Mục đích |
|---|---|---|
| Go RTMP Line ID fix | `internal/infrastructure/rtmp/db_line_provider.go` | Chuẩn hóa `wireID` tương thích Flash client khi không có `line.ID == 0`. |
| Go RTMP Auth callbacks | `internal/presentation/rtmp/handlers/auth/characters.go`, `login_callbacks.go` | Bỏ gửi sớm `sendCharacterListCallback` trong `GetLineInfo` và `updateWSPPanel` trong `sendLoginStateCallbacks` tránh crash `#1009` / `#2095`. |
| Go RTMP Activity guard | `internal/presentation/rtmp/handlers/activity/icon_panels.go` | Chặn `sendActivityCallback` khi `method == ""` tránh `ReferenceError #1069`. |
| Windows Launcher | `cmd/launcher/` | Launcher GUI gọn nhẹ mở Flash Projector với URL server. |
| Docker & Nginx | `docker/docker-compose.yml`, `docker/nginx/rtmp.conf` | CORS `*`, no-cache cho `/s/sv/profile/` & `GameLoaders.swf`, proxy `/api/(register\|change-password)`, timezone `Asia/Ho_Chi_Minh` + **bổ sung log rotation** (`max-size: 10m`, `max-file: 3`). |
| Crossdomain Flash | `frontend/crossdomain.xml` | Bổ sung `<site-control>` và `to-ports="*" secure="false"`. |
| Auth & Portal VI | `frontend/index.html`, `frontend/register.html`, `dashboard/src/app/api/{register,change-password,accounts}/`, `public.verify_account_password` | Cổng đăng ký/đổi mật khẩu cho người chơi + Dashboard quản trị Tiếng Việt. |
| Pipeline Việt hóa XML | `scripts/fetch_vi_xml.go`, `scripts/import_vi_xml.go` (refactor sạch) | Đồng bộ XML từ `mcgame.beyonderluu.com`, loại bỏ hardcode `D:\Gdrive\MCG`. |

### B. Thành phần không kế thừa (Thuộc nhánh fork `MagicSirius`)
- `event_misc_guides.go`, `event_promo_shop.go`, `newbie_return_handlers.go`, `gm_support.go` và 13 module handler (`auction`, `autotask`, `bloodybattle`, `crosspk`, `dota`, `findback`, `mail`, `maze`, `mczd`, `minigame`, `quiz`, `trials`, `worldboss`) không tồn tại trong kiến trúc `luthebao/mcgame`.

### C. Thành phần rác loại bỏ hoàn toàn (~13.7 GB ở `_old`)
- `.gocache/` (8.66 GB), `output/` (1.32 GB), `.git/` cũ (1.26 GB), `dashboard/node_modules/` + `.next/`, `bin/`, `docker/volumes/db/data/`, `tmp_vi_xml/`, `.kilo/`.

---

## 3. Tài nguyên đồng bộ từ `https://mcgame.beyonderluu.com`

| Tài nguyên | Trạng thái kiểm tra | Ghi chú |
|---|---|---|
| `/data/index.xml` | `200 OK` (`version="52110307f6d4"`, `built="2026-12-14T23:22:28Z"`) | Gồm **86 bảng** dữ liệu game, toàn bộ đều có bảng `data.data_tbl_*` tương ứng trong `D:\MCG\supabase\`. |
| `/data/*.xml` | `200 OK` (Tiếng Việt UTF-8 đầy đủ) | Đồng bộ làm nguồn Việt hóa chuẩn cho DB `data.data_tbl_*` (cùng bảng `data_tbl_activity`). |
| `/s/sv/profile/help.xml` | `200 OK` (`216,428 B`, SHA-256 `4DA431A9B1C0`) | Mới hơn bản gốc trong `D:\MCG` (`216,518 B`, `FFBA625642EA`). |
| `GameLoaders.swf` & `6a41a5ba5c0006ab4e0c1321a2b05027` | Không host public trên domain tham chiếu (`404`) | Bản trong `D:\MCG` đã trùng SHA-256 **100%** với bản Việt hóa trong `_old` (`E0092D207D30` và `07DA21616D5A`). |

---

## 4. Kiến trúc Docker & Nginx tối ưu

- **15 services trong `docker/docker-compose.yml`:** `studio`, `api-gw`, `auth`, `rest`, `realtime`, `storage`, `imgproxy`, `meta`, `functions`, `db`, `supavisor`, `dashboard`, `redis`, `mcgame-server`, `rtmp-edge`.
- **Chống phình dung lượng:**
  - Tất cả 15 services dùng `logging: driver: json-file` với `max-size: "10m"`, `max-file: "3"`.
  - `mcgame-server` ghi log ra `stdout` (`MCGAME_LOGGING_LEVEL=info`, `MCGAME_LOGGING_OUTPUT_PATH=stdout`) thay vì ghi file `/app/temp/mcgame-server.log` không xoay vòng.
  - `rtmp-edge` (Nginx) đẩy `access_log` ra `/dev/stdout` và `error_log` ra `/dev/stderr`.
  - `redis` (`127.0.0.1:6379`) và `mcgame-server` metrics (`127.0.0.1:2112`) bind localhost.
- **Nginx (`docker/nginx/rtmp.conf`):**
  - `stream {}`: passthrough TCP `1935` với `proxy_protocol on` tới `mcgame-server:1935`.
  - `http {}`: `http2 on`, `gzip on` (XML/JSON/HTML/CSS/JS/SVG), MIME chuẩn cho `.swf`/`.xml`, CORS `*`, cache `1y immutable` cho `/s/res/` và `/s/sv/res/`, `no-store`/`no-cache` cho `/s/sv/profile/`, `GameLoaders.swf` và `6a41a5ba5c0006ab4e0c1321a2b05027`.

---

## 5. Lộ trình thực thi từng Phase

1. **Phase 1 — Hạ tầng Docker, Nginx & Base Server (`FIX_01_DOCKER_AND_NGINX.md`):** Tối ưu `.gitignore`, `.dockerignore`, `docker-compose.yml`, `rtmp.conf`, `crossdomain.xml`; build `bin\game.exe`, chạy `setup` + `up` (88 migrations + seeds), kiểm tra sức khỏe container, log rotation, encoding `UTF8`, cổng `8888`/`1935`/`3000`.
2. **Phase 2 — Đồng bộ Tiếng Việt từ `mcgame.beyonderluu.com` (`FIX_02_VIETNAMESE_DATA_SYNC.md`):** Đồng bộ `help.xml`, viết script Go sạch tải 86 bảng XML Tiếng Việt, sinh file seed vào `supabase/seeds/` (bao gồm tên Tiếng Việt `data_tbl_activity`), nạp vào PostgreSQL `UTF8` và kiểm tra không lỗi font.
3. **Phase 3 — Bản vá Go RTMP/Flash & Launcher (`FIX_03_RTMP_BUGFIXES_AND_LAUNCHER.md`):** Port 4 bản vá Go (`db_line_provider`, `characters`, `login_callbacks`, `icon_panels`) + unit tests + `cmd/launcher`, chạy `go test ./...` và rebuild `mcgame-server`.
4. **Phase 4 — Cổng Đăng ký / Đổi mật khẩu & Dashboard Tiếng Việt (`FIX_04_PORTAL_AND_VI_DASHBOARD.md`):** Thêm hàm `public.verify_account_password` (capture bằng `supabase db diff`), port `/api/register`, `/api/change-password`, `/api/accounts`, `index.html`, `register.html`, cấu hình proxy Nginx + Dashboard Tiếng Việt.
5. **Phase 5 — Kiểm thử End-to-End & Nghiệm thu (`FIX_05_E2E_VERIFICATION.md`):** Kiểm tra toàn bộ luồng từ đăng ký -> đăng nhập Flash client -> chọn kênh -> vào game -> Dashboard GM Tiếng Việt.
