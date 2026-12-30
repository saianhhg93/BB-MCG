# TASK FIX_55: Bảng huy chương H5 không tự cập nhật, sửa một câu trong changelog

**Người thực thi:** Gemini. **Trạng thái:** ĐÃ DUYỆT ngày 25/12/2026, gồm Bước 0 đến Bước 2, dựng lại server và commit cục bộ. **Chưa** được `git push`. Mục 7 không nằm trong phần duyệt.
**Lưu ý:** người dùng chưa báo kết quả test 11 mục của `FIX_54`. Dựng lại server sẽ ngắt kết nối người đang chơi, nên hỏi người dùng đã thoát game chưa trước khi chạy `make game up`.
**Nền:** `main` tại `8e65ef1c` (`FIX_54`, có thể chưa push). Chỉ tạo commit mới. Không `git push`, không viết lại lịch sử.

## 1. Nguyên nhân

### 1A. Huy chương trên H5

| | Flash | H5 |
|---|---|---|
| `upMedal` | Gọi kèm `Responder`, cập nhật bảng từ `_result` | Gọi `notify`, bỏ qua `_result` |
| `breakMedal` | Gọi kèm `Responder`, cập nhật bảng từ `_result` | Gọi `call`, chỉ dùng `_result` để nhận `"ban"` |
| Khi nào bảng H5 làm mới | | Khi nhận callback `onUpMedal` / `onBreakMedal`; H5 tự gọi lại `getMedalInfo` |

Server chỉ trả `_result` (`internal/presentation/rtmp/handlers/medal/actions.go`) và chưa bao giờ gửi hai callback này. Vì vậy trên H5 dữ liệu đã lưu nhưng bảng vẫn hiện như cũ cho tới khi mở lại. Lỗi có từ trước `FIX_54`.

### 1B. Changelog

Dòng `FIX_54` trong `docs/CHANGELOG_FIXES.md` ghi "Dấu kết thúc trận gửi `type=1` cả cho trận thường". Thực tế server cũ luôn gửi `type: 0` cho mọi trận, nên bảng tổng kết Phó bản Sao không mở khi thắng.

## 2. Quy tắc

- Tuân theo `CLAUDE.md`. Không comment trong thân hàm.
- Chỉ sửa đúng hai lỗi trên. Không đổi công thức, giá, DB, seed, bundle H5 hay SWF.
- Giữ `upMedal` trong `wsNotifyOnlyRPCList`. **Không** thêm `breakMedal` vào danh sách này, vì H5 chờ trả lời.
- Không `git add` các file `docs/memory/dress-system.md` và `docs/memory/battle-combat.md` nếu chúng chỉ khác kiểu xuống dòng. Không đụng `.handoff/` (trừ `RESULT.md`) và hai tài liệu `UPGRADE_TO_OFFICIAL_PARITY_PLAN.md`, `OFFICIAL_CLIENTS_ANALYSIS.md`.
- Mã khác với mô tả ở đây thì dừng phần đó và ghi vào `RESULT.md`.

## 3. Các bước

### Bước 0: Chuẩn bị

Ghi `git rev-parse HEAD` và `git status --short`. `HEAD` phải là `8e65ef1c`; khác thì dừng và hỏi người dùng.

### Bước 1: Gửi callback cho H5

File `handlers/medal/actions.go`, chỉ khi thao tác thành công và kết nối là WebSocket (`ctx.Connection.IsWebSocket()`):

1. `UpMedal`: gửi `onUpMedal` với `opResultWire(res)`.
2. `BreakMedal`: gửi `onBreakMedal` với `opResultWire(res)`.

Dùng hàm `h.push` có sẵn. Dữ liệu phải có `medalExp` là **tổng còn lại**, vì H5 tự tính phần tăng giảm từ số này.

Giữ nguyên:

- `_result` của cả hai lệnh, để Flash và lời gọi `breakMedal` của H5 vẫn nhận được trả lời.
- Nhánh `"ban"` và các nhánh lỗi: không gửi callback.
- Flash (RTMP): không gửi thêm callback nào.

Sửa ghi chú đầu file `handlers/medal/handler.go`: ghi chú này đang nói `upMedal`/`breakMedal` không dùng `Responder`, trái với Flash.

### Bước 2: Sửa changelog

Trong dòng `FIX_54`, chỉ thay câu sai bằng: "Dấu kết thúc trận luôn gửi `type=0` nên bảng tổng kết Phó bản Sao không mở khi thắng". Giữ nguyên phần còn lại của dòng.

## 4. Test bắt buộc

| Trường hợp | WebSocket | RTMP |
|---|---|---|
| Nâng huy chương thành công | Đúng 1 `onUpMedal` có `medalExp`, `ba` | Không có callback, `_result` như cũ |
| Phân giải thành công | Đúng 1 `onBreakMedal` và vẫn có `_result` | Không có callback, `_result` như cũ |
| Huy chương hiếm được bảo vệ | `_result` là `"ban"`, không có callback | Như WebSocket |
| Lỗi khác (thiếu kinh nghiệm, sai ô) | Không có callback | Không có callback |

Chạy với `GOARCH=amd64 CGO_ENABLED=1` và ghi kết quả thật vào `RESULT.md`:

```text
gofmt -l (các file đã sửa)
go vet ./...
make build
go test ./...
go test -race ./internal/presentation/rtmp/handlers/medal ./internal/infrastructure/rtmp
```

## 5. Triển khai và tài liệu

1. `make game up` để dựng lại server. Không cần khởi động lại edge.
2. Tạo `docs/FIX_55_H5_MEDAL_CALLBACKS.md`. Thêm dòng `FIX_55` vào `docs/CHANGELOG_FIXES.md`, liền bảng. Cập nhật ghi chú `UpMedal` trong `docs/memory/online-rpc-compat.md`: không còn là nghi vấn.
3. Commit cục bộ, tách server và tài liệu. Chỉ `git add` đúng file của task.
4. Viết `.handoff/RESULT.md` rồi dừng, chờ nghiệm thu.

**Rollback:** `git revert` các commit `FIX_55`, rồi `make game up`. Không có thay đổi DB.

## 6. Người dùng test lại

| # | Client | Thao tác | Kết quả mong đợi |
|---:|---|---|---|
| 1 | H5 | Nâng một huy chương | Bảng, số huy chương và kinh nghiệm đổi ngay; có thông báo kinh nghiệm đã dùng |
| 2 | H5 | Phân giải một huy chương, rồi phân giải nhiều cái | Bảng đổi ngay, kinh nghiệm tăng đúng |
| 3 | H5 | Phân giải huy chương hiếm được bảo vệ | Hiện thông báo không cho phép, không mất huy chương |
| 4 | Flash | Nâng và phân giải huy chương | Chạy như trước, thông báo không bị lặp |

## 7. Chờ kết quả test, chưa nằm trong task

**Số Tinh Toái trong túi.** Sau khi trừ viên, server không gửi cập nhật túi đồ. Người dùng đang kiểm tra ở mục 8 của `FIX_54`. Nếu số trong túi không giảm ngay, Architect sẽ tìm nguyên nhân và viết thành task riêng. Gemini không tự sửa.
