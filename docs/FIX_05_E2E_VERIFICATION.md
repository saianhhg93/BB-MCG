# FIX_05 — Rà soát Tài liệu, Upstream Tests & Nghiệm thu End-to-End

> **Ngày thực hiện:** 2026-12-16  
> **Phase:** Phase 5 (`00_MASTER_PLAN.md`)  
> **Trạng thái:** Đã hoàn thành & Nghiệm thu toàn hệ thống

---

## 1. Hiện tượng / Vấn đề
- Cần rà soát toàn bộ liên kết trong [`PROJECT_KNOWLEDGE_BASE.md`](PROJECT_KNOWLEDGE_BASE.md) để đảm bảo không còn link chết từ repo gốc `luthebao/mcgame`.
- Cần xác minh nguyên nhân của 2 package test bị fail có sẵn ở `da07d97` (`internal/application/pet` và `internal/presentation/rtmp/handlers/chat`).
- `bin\MCGameLauncher.exe` cần tự động tìm thấy `docs/flashplayer/flashplayer_32_sa_debug.exe` khi chạy từ `D:\MCG\bin\` mà không cần copy nhân bản file 16.8 MB.
- Cần nghiệm thu toàn bộ cổng dịch vụ (`8888`, `1935`, `3000`, `54322`, `54323`), trạng thái 10/10 containers, cơ chế log rotation và dung lượng đĩa thực tế.

---

## 2. Nguyên nhân gốc rễ
1. **Link chết trong `PROJECT_KNOWLEDGE_BASE.md`:** File gốc tham chiếu tới `research/2026-05-29_01_LIVELOG_PROTOCOL_OVERVIEW_RESEARCH.md` (chưa được commit lên repo gốc) và một ví dụ đường dẫn `[Pet System](pet-system.md)` thiếu tiền tố `memory/`.
2. **2 Upstream Tests (`pet` & `chat` ở `da07d97`):**
   - `internal/application/pet` (`book_skill_test.go:170`, `equipment_test.go:209,357`, `skill_delete_test.go:134`) và `internal/presentation/rtmp/handlers/chat` (`handler_test.go:388,528`) là lỗi lệch hằng số HP/stat mong đợi cũ trong test fixture của `luthebao/mcgame@da07d97` sau khi upstream thay đổi công thức tính stat. Cả 2 package này không hề bị sửa bởi các bản vá Phase 1–4 nên giữ nguyên logic cốt lõi, không sửa lan.
3. **Đường dẫn Flash Projector cho `cmd/launcher`:** Bản gốc chỉ tìm trong `<baseDir>/flashplayer/`, chưa fallback lên `<baseDir>/../docs/flashplayer/`.

---

## 3. Giải pháp đã áp dụng
- **[`docs/PROJECT_KNOWLEDGE_BASE.md`](PROJECT_KNOWLEDGE_BASE.md):** Gỡ bỏ link chết `LIVELOG_PROTOCOL_OVERVIEW_RESEARCH.md` và sửa `[Pet System](pet-system.md)` thành `[Pet System](memory/pet-system.md)`.
- **[`cmd/launcher/main.go`](../cmd/launcher/main.go) & [`cmd/launcher/main_test.go`](../cmd/launcher/main_test.go):** Bổ sung fallback `../docs/flashplayer/{flashplayer_32_sa.exe,flashplayer_32_sa_debug.exe}` vào `findFlashPlayer`, thêm unit test `TestFindFlashPlayerRepoDocsFallback`, rebuild `bin\MCGameLauncher.exe` (`GOARCH=amd64`) và khởi tạo `bin\launcher.json` trỏ tới `http://localhost:8888/s/sv/GameLoaders.swf?isExpand=true`.

---

## 4. Cách kiểm tra (Verification)
1. **Kiểm tra liên kết `PROJECT_KNOWLEDGE_BASE.md`:** `119` liên kết tương đối, **`0` link chết**.
2. **Launcher:** `go test -count=1 ./cmd/launcher` → `ok (0.282s)`; `bin\MCGameLauncher.exe` & `docs\flashplayer\flashplayer_32_sa_debug.exe` đều tồn tại.
3. **Bảng kiểm thử toàn bộ cổng & dịch vụ:**

| Cổng / Endpoint | Kết quả | Ghi chú |
|---|---|---|
| `http://localhost:8888/` | `200 OK` (`5,635 B`) | Cổng thông tin Tiếng Việt (`Magic Campus (Vibe)`) |
| `http://localhost:8888/register` | `200 OK` (`10,004 B`) | Trang Đăng ký / Đổi mật khẩu |
| `http://localhost:8888/crossdomain.xml` | `200 OK` (`271 B`) | `CORS=*`, `<site-control>` |
| `http://localhost:8888/s/sv/profile/config.xml` | `200 OK` (`412 B`) | `Cache-Control: no-store` |
| `http://localhost:8888/s/sv/profile/help.xml` | `200 OK` (`216,428 B`) | Đã đồng bộ bản mới `4DA431A9B1C0` |
| `http://localhost:8888/s/sv/GameLoaders.swf?isExpand=true` | `200 OK` (`599,284 B`) | `application/x-shockwave-flash` |
| `127.0.0.1:1935` (RTMP Game Core) | `TcpTestSucceeded=True` | Nạp `92` bảng / `119,269` bản ghi |
| `http://localhost:3000/dashboard` & `/dashboard/accounts` | `200 OK` | Dashboard Tiếng Việt & Quản lý tài khoản |
| `http://localhost:3000/api/accounts` | `200 OK` (`ok: true`) | API quản trị hoạt động |
| `127.0.0.1:54322` (PostgreSQL) & `127.0.0.1:54323` (Studio) | `TcpTestSucceeded=True` | `server_encoding=UTF8`, `89` migrations |

4. **Trạng thái Docker & Dung lượng đĩa:**
   - `10/10` container `running` / `healthy` (`Containers: 294.9 kB`, `Local Volumes: 17.99 kB`).
   - Toàn bộ service chính xác nhận `json-file map[max-file:3 max-size:10m]`.
   - Tổng dung lượng `D:\MCG` (không tính `_old`) là **`2.29 GB`** (giảm ~83% so với `~13.7 GB` ở `D:\MCG\_old`).
