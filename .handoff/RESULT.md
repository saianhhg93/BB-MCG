# FIX_58 — Báo Cáo Bàn Giao Nghiệm Thu

- **Trạng thái:** ĐÃ HOÀN TẤT (chỉ commit cục bộ, **KHÔNG `git push`**) — chờ người dùng và Claude nghiệm thu.
- **Ghi chú đổi số mã:** Bản nháp `.handoff/TASK.md` ban đầu mang mã `FIX_55`. Trong lúc chờ 2 tác vụ song song hoàn tất, `FIX_55` (`776db3a5`), `FIX_56` (`e5065055`) và `FIX_57` (`9f894681`) đã được commit trên `main`. Theo yêu cầu của người dùng, tác vụ này được thực hiện dưới số kế tiếp còn trống là **`FIX_58`**.
- **Base commit:** `9f894681` (sau `FIX_57`)
- **Ngày hoàn tất:** `2026-12-25`

## 1. Các commit cục bộ (`git log --oneline 9f894681..HEAD`)

```text
ba31277a docs(fix58): document H5 medal callbacks and fix FIX_54 changelog line
0340fa6c fix(medal): FIX_58 push onUpMedal/onBreakMedal on H5 WebSocket sessions
```

## 2. Tóm tắt thay đổi

1. **`0340fa6c` — Bước 1 (Callback huy chương cho H5):**
   - `internal/presentation/rtmp/handlers/medal/actions.go`:
     - `UpMedal`: sau `h.pushStatRefresh`, nếu `ctx.Connection.IsWebSocket()` thì đẩy `onUpMedal` với `wire := opResultWire(res)` (`medalExp` là tổng còn lại, kèm `ba`). Giữ nguyên giá trị trả về `_result`.
     - `BreakMedal`: sau `h.pushStatRefresh`, nếu `ctx.Connection.IsWebSocket()` thì đẩy `onBreakMedal` với `wire := opResultWire(res)` (`medalExp` là tổng còn lại, kèm `ba` và `del` nếu có). Giữ nguyên nhánh `"ban"` và giá trị trả về `_result`.
     - Không gửi callback khi có lỗi hoặc khi kết nối là RTMP (Flash).
     - Giữ `"upMedal"` trong `wsNotifyOnlyRPCList`; **không** thêm `"breakMedal"`.
   - `internal/presentation/rtmp/handlers/medal/handler.go`: cập nhật ghi chú đầu file mô tả đúng hành vi `moveMedal`, `upMedal`, `breakMedal`.
   - `internal/presentation/rtmp/handlers/medal/h5_callbacks_fix58_test.go` (mới): kiểm thử cả WS và RTMP cho 4 kịch bản (`upMedal` thành công, `breakMedal` thành công, huy chương hiếm `"ban"`, lỗi thiếu exp/ô trống).
2. **`ba31277a` — Bước 2 & Tài liệu:**
   - Tạo `docs/FIX_58_H5_MEDAL_CALLBACKS.md`.
   - `docs/CHANGELOG_FIXES.md`: sửa đúng câu sai ở dòng `FIX_54` thành *"Dấu kết thúc trận luôn gửi `type=0` nên bảng tổng kết Phó bản Sao không mở khi thắng"*, giữ nguyên phần còn lại; thêm dòng `FIX_58` liền sau `FIX_57`.
   - `docs/memory/online-rpc-compat.md`: cập nhật ghi chú `UpMedal`/`BreakMedal` không còn là nghi vấn lỗi UI trên H5.

## 3. Kết quả kiểm chứng

Log đầy đủ: `logs/build_test_fix58_20261225.log` (`GOARCH=amd64 CGO_ENABLED=1`).

- `gofmt -l` (3 file `.go` đã sửa/tạo): sạch (0 file lệch)
- `go vet ./...`: PASS (exit `0`)
- `go build -o bin/gameserver.exe ./cmd/gameserver`: PASS (exit `0`)
- `go test -p 4 -count=1 ./...`: PASS (exit `0`)
- `go test -race -count=1 ./internal/presentation/rtmp/handlers/medal ./internal/infrastructure/rtmp`: PASS (`1.550s`, `8.170s`)

## 4. Triển khai server (`mcgame-server`)

- Người dùng đã xác nhận thoát game trước khi dựng lại.
- Lệnh: `docker compose -f docker/docker-compose.yml up -d --build mcgame-server` (exit `0`). **Không** khởi động lại `mcgame-rtmp-edge`.
- `docker logs --tail 30 mcgame-server`:
  - `Game data loaded {"tables": 92, "total_records": 177925}`
  - `Monolith server started {"rtmp_address": "0.0.0.0:1935", "public_http_address": "0.0.0.0:8080", "admin_http_address": "0.0.0.0:8081"}`
  - 0 lỗi mới (chỉ có `WARN` mặc định về `ADMIN_DASHBOARD_SECRET`).

## 5. Xác nhận ranh giới phạm vi

- **Không** thực hiện mục 7 (số Tinh Toái trong túi — đang chờ kết quả test `FIX_54`).
- **Không** thay đổi DB, seed, bundle H5, SWF, `.as`.
- **Không** `git push`, không viết lại lịch sử, không `git add` file ngoài phạm vi.

## 6. Checklist kiểm thử in-game (§6 `TASK.md`)

| # | Client | Thao tác | Kết quả mong đợi | Trạng thái |
|---:|---|---|---|---|
| 1 | H5 | Nâng một huy chương | Bảng, số huy chương và kinh nghiệm đổi ngay; có thông báo kinh nghiệm đã dùng | CHƯA KIỂM |
| 2 | H5 | Phân giải một huy chương, rồi phân giải nhiều cái | Bảng đổi ngay, kinh nghiệm tăng đúng | CHƯA KIỂM |
| 3 | H5 | Phân giải huy chương hiếm được bảo vệ | Hiện thông báo không cho phép, không mất huy chương | CHƯA KIỂM |
| 4 | Flash | Nâng và phân giải huy chương | Chạy như trước, thông báo không bị lặp | CHƯA KIỂM |

## 7. `git status --short`

```text
?? .handoff/
?? docs/plans/UPGRADE_TO_OFFICIAL_PARITY_PLAN.md
?? docs/research/OFFICIAL_CLIENTS_ANALYSIS.md
```
