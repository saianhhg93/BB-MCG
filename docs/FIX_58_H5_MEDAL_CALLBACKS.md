# FIX_58 — Callback Huy Chương Cho H5 (`onUpMedal` / `onBreakMedal`) & Sửa Changelog `FIX_54`

- **Ngày thực hiện:** `2026-12-25`
- **Base commit:** `9f894681` (sau `FIX_57`)
- **Commit mã nguồn:** `0340fa6c`
- **Ghi chú đổi số mã:** Bản nháp `.handoff/TASK.md` ban đầu mang mã `FIX_55`. Trong lúc chờ 2 tác vụ song song hoàn tất, `FIX_55` (`776db3a5`), `FIX_56` (`e5065055`) và `FIX_57` (`9f894681`) đã được commit trên `main`. Theo yêu cầu của người dùng, tác vụ này được đổi sang số kế tiếp còn trống là **`FIX_58`**.

## 1. Nguyên nhân

### 1A. Bảng huy chương H5 không tự cập nhật
- `upMedal` trên H5 gọi dạng `notify` (bỏ qua `_result`), trên Flash gọi kèm `Responder` (cập nhật từ `_result`).
- `breakMedal` trên H5 gọi `call` (chỉ dùng `_result` để nhận `"ban"`), trên Flash gọi kèm `Responder` (cập nhật từ `_result`).
- Bảng huy chương H5 chỉ tự gọi lại `getMedalInfo` để làm mới khi nhận được callback `onUpMedal` / `onBreakMedal`.
- Trước đây server (`internal/presentation/rtmp/handlers/medal/actions.go`) chỉ trả `_result` mà chưa bao giờ gửi hai callback này, khiến dữ liệu đã lưu nhưng bảng H5 đứng yên cho tới khi mở lại.

### 1B. Câu sai ở dòng `FIX_54` trong `docs/CHANGELOG_FIXES.md`
- Dòng `FIX_54` ghi nhầm *"Dấu kết thúc trận gửi `type=1` cả cho trận thường"*. Thực tế server cũ luôn gửi `type=0` nên bảng tổng kết Phó bản Sao không mở khi thắng.

## 2. Thay đổi

1. `internal/presentation/rtmp/handlers/medal/actions.go`:
   - `UpMedal`: sau `h.pushStatRefresh`, nếu `ctx.Connection.IsWebSocket()` thì gọi `h.push(ctx, "onUpMedal", wire)` với `wire := opResultWire(res)` (`medalExp` là tổng còn lại, kèm `ba`). Giữ nguyên giá trị trả về `_result`.
   - `BreakMedal`: sau `h.pushStatRefresh`, nếu `ctx.Connection.IsWebSocket()` thì gọi `h.push(ctx, "onBreakMedal", wire)` với `wire := opResultWire(res)` (`medalExp` là tổng còn lại, kèm `ba` và `del` nếu có). Giữ nguyên nhánh `"ban"` và giá trị trả về `_result`.
   - Các nhánh lỗi và kết nối Flash (RTMP) không gửi thêm callback nào.
   - Giữ `"upMedal"` trong `wsNotifyOnlyRPCList`; **không** thêm `"breakMedal"`.
2. `internal/presentation/rtmp/handlers/medal/handler.go`:
   - Cập nhật ghi chú đầu file mô tả đúng hành vi `moveMedal` (null responder + `onMoveMedal`) và `upMedal` / `breakMedal` (inline `_result` cho Flash và `"ban"` cho H5 `breakMedal`, kèm `onUpMedal` / `onBreakMedal` trên WS).
3. `internal/presentation/rtmp/handlers/medal/h5_callbacks_fix58_test.go`:
   - Kiểm tra cả WS và RTMP cho các trường hợp: `upMedal` thành công, `breakMedal` thành công, huy chương hiếm bị bảo vệ (`"ban"`), lỗi thiếu kinh nghiệm / ô trống.
4. `docs/CHANGELOG_FIXES.md`:
   - Sửa đúng câu sai ở dòng `FIX_54` và thêm dòng `FIX_58` liền bảng.
5. `docs/memory/online-rpc-compat.md`:
   - Cập nhật ghi chú `UpMedal` / `BreakMedal` không còn là nghi vấn lỗi UI trên H5.

## 3. Kiểm chứng

Log đầy đủ: `logs/build_test_fix58_20261225.log` (`GOARCH=amd64 CGO_ENABLED=1`).

- `gofmt -l`: sạch (0 file lệch)
- `go vet ./...`: exit `0`
- `go build -o bin/gameserver.exe ./cmd/gameserver`: exit `0`
- `go test -p 4 -count=1 ./...`: exit `0`
- `go test -race -count=1 ./internal/presentation/rtmp/handlers/medal ./internal/infrastructure/rtmp`: PASS (`1.550s`, `8.170s`)

## 4. Phạm vi không chạm & Rollback

- Không làm mục 7 (số Tinh Toái trong túi — đang chờ kết quả test `FIX_54`).
- Không thay đổi DB, seed, bundle H5, SWF, hoặc `mcgame-rtmp-edge`.
- **Rollback:** `git revert` các commit `FIX_58` rồi chạy lại `docker compose -f docker/docker-compose.yml up -d --build mcgame-server`.
