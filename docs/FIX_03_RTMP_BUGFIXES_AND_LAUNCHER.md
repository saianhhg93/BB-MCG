# FIX_03 — Bảo mật F4, 4 Bản vá Go RTMP/Flash & Launcher

> **Ngày thực hiện:** 2026-12-16  
> **Phase:** Phase 3 (`00_MASTER_PLAN.md`)  
> **Trạng thái:** Đã hoàn thành & Kiểm tra đạt chuẩn

---

## 1. Hiện tượng / Vấn đề
1. **Lỗ hổng bảo mật F4 (`DefaultSecondaryPasswordMD5`):** Trong `internal/domain/auth/account.go`, mọi tài khoản chưa đặt mật khẩu cấp 2 đều mặc định chấp nhận MD5 của `"123456"` (`e10adc3949ba59abbe56e057f20f883e`), và `CheckSecondaryPassword` chưa hỗ trợ hash bcrypt.
2. **4 lỗi giao thức RTMP / Flash Client-Server:**
   - `DBLineProvider.GetLineList`: trả `id: line.ID` trực tiếp thay vì chuẩn hóa `wireID` 0-based khi DB không có dòng `ID == 0`.
   - `auth.Handler.GetLineInfo`: gọi sớm `sendCharacterListCallback` (`onIcl`) ngay trên kết nối global `tcn/` trước khi vào `scene/`.
   - `auth.Handler.sendLoginStateCallbacks`: đẩy sớm `updateWSPPanel` trong lúc chọn nhân vật khiến Flash client chưa dựng xong UI WSP bị `TypeError #1009` / `#2095`.
   - `activity.Handler.sendActivityCallback`: chưa bỏ qua `method == ""` gây `ReferenceError #1069`.
3. **Thiếu Windows GUI Launcher & Xung đột package `scripts/`:** `D:\MCG` chưa có `cmd/launcher`, và 2 file `scripts/fetch_vi_xml.go` + `scripts/import_vi_xml.go` nằm chung thư mục `scripts/` khiến `go vet ./...` báo lỗi `main redeclared`.
4. **Test hết hạn thời gian thực:** `TestChooseCharacter_GrantsDailyPMLoginExpOncePerDay` trong `internal/presentation/rtmp/handlers/auth/handler_test.go` hardcode `2026-04-19` với hạn VIP 30 ngày nên bị fail khi đồng hồ hệ thống là `2026-12-16`.

---

## 2. Nguyên nhân gốc rễ
- `DefaultSecondaryPasswordMD5` được gán làm fallback trong `NewAccount`, `SetSecondaryPassword("")`, và `SecondaryPasswordHash()`.
- Các bản vá RTMP từ `D:\MCG\_old` chưa được port sang `luthebao/mcgame@da07d97`.
- Kiểm tra quy tắc chống ghi đè `last-wins`: không có stub trùng tên trong `internal/presentation/rtmp/handlers/stub/handler.go` và `internal/presentation/rtmp/handlers/activity/backlog_panels.go`; toàn bộ RPC log được giữ nguyên (không thêm vào `quietMethods`).
- Go trên máy host Windows mặc định `windows/386` (32-bit `int`), làm tràn hằng số 64-bit trong `turn_builder.go` và `pkg/rtmp/conn_state.go` nếu không build/test với `GOARCH=amd64`.

---

## 3. Giải pháp đã áp dụng
- **Bảo mật F4 ([`internal/domain/auth/account.go`](../internal/domain/auth/account.go), [`account_test.go`](../internal/domain/auth/account_test.go), [`item/handler_test.go`](../internal/presentation/rtmp/handlers/item/handler_test.go), [`mysteryexchange/exchange.go`](../internal/presentation/rtmp/handlers/mysteryexchange/exchange.go)):**
  - Gỡ bỏ `DefaultSecondaryPasswordMD5`; `NewAccount` khởi tạo `SecondaryPassword: ""`.
  - Bổ sung `HasSecondaryPassword()`, cập nhật `CheckSecondaryPassword` từ chối tài khoản chưa đặt mật khẩu cấp 2 và hỗ trợ `IsBcryptHash` + `subtle.ConstantTimeCompare`.
- **4 Bản vá Go RTMP/Flash (không inline comment theo `CLAUDE.md`):**
  - [`internal/infrastructure/rtmp/db_line_provider.go`](../internal/infrastructure/rtmp/db_line_provider.go) + [`db_line_provider_test.go`](../internal/infrastructure/rtmp/db_line_provider_test.go): thêm `buildLineListDTOs` chuẩn hóa `wireID` và unit test.
  - [`internal/presentation/rtmp/handlers/auth/characters.go`](../internal/presentation/rtmp/handlers/auth/characters.go) + [`characters_line_info_test.go`](../internal/presentation/rtmp/handlers/auth/characters_line_info_test.go): bỏ `sendCharacterListCallback` khỏi `GetLineInfo` và thêm test `TestGetLineInfoDoesNotSendOnIcl`.
  - [`internal/presentation/rtmp/handlers/auth/login_callbacks.go`](../internal/presentation/rtmp/handlers/auth/login_callbacks.go): bỏ gửi sớm `updateWSPPanel` trong `sendLoginStateCallbacks`.
  - [`internal/presentation/rtmp/handlers/activity/icon_panels.go`](../internal/presentation/rtmp/handlers/activity/icon_panels.go): chặn `method == ""` trong `sendActivityCallback`.
- **Launcher, Scripts & Test:**
  - Port [`cmd/launcher/main.go`](../cmd/launcher/main.go) và [`cmd/launcher/main_test.go`](../cmd/launcher/main_test.go).
  - Tách [`scripts/fetch_vi_xml/main.go`](../scripts/fetch_vi_xml/main.go) và [`scripts/import_vi_xml/main.go`](../scripts/import_vi_xml/main.go) thành 2 package riêng.
  - Sửa `now := time.Now().UTC()` trong [`internal/presentation/rtmp/handlers/auth/handler_test.go`](../internal/presentation/rtmp/handlers/auth/handler_test.go) line 657.

---

## 4. Cách kiểm tra (Verification)
1. **Go Build, Vet & Tests (`GOARCH=amd64`):**
   - `go build -o bin\gameserver.exe ./cmd/gameserver`, `go build -o bin\MCGameLauncher.exe ./cmd/launcher`, `go build` 2 scripts → `exit code 0`.
   - `go vet ./...` → `exit code 0`.
   - `go test -count=1 ./cmd/launcher ./internal/domain/auth ./internal/infrastructure/rtmp ./internal/presentation/rtmp/handlers/auth ./internal/presentation/rtmp/handlers/activity ./internal/presentation/rtmp/handlers/item ./internal/presentation/rtmp/handlers/mysteryexchange` → **7/7 packages PASS** (`exit code 0`).
   - *Ghi chú minh bạch:* Khi chạy toàn bộ `go test -count=1 ./...`, 2 package gốc chưa đụng tới của `luthebao/mcgame@da07d97` (`internal/application/pet` và `internal/presentation/rtmp/handlers/chat`) có lỗi test có sẵn từ upstream (không thuộc phạm vi sửa của Phase 3).
2. **Rebuild & Kiểm tra Container `mcgame-server`:**
   - `docker compose --env-file docker\.env -f docker\docker-compose.yml up -d --build mcgame-server` → build & start thành công (`exit code 0`).
   - `docker logs --tail 20 mcgame-server`: nạp `92` bảng / `119,269` bản ghi, `Configured DB-backed line provider {"line_count": 3}`, `RTMP server started` trên `0.0.0.0:1935`.
   - `Test-NetConnection 127.0.0.1 -Port 1935` → `TcpTestSucceeded=True`; 10/10 containers đang `running` / `healthy`.
