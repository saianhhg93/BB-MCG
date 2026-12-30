# REVIEW `FIX_86_R1`: event Tết 2027

**Kết luận: PASS.** Còn chờ người dùng chơi thử trên Flash và H5 trước khi đóng `FIX_86`.

- Phạm vi: `ab2d9d95..33448bb7` (1 commit, 13 file), đối chiếu `REVIEW_FIX86.md`. Ngày 29/12/2026.
- Không còn việc phải sửa.

## 1. Kết quả từng mục

| Mã | Kết quả | Đã kiểm |
|---|---|---|
| R1 | Đạt | Đếm đồ, `Room`, trừ lượt, rồi mới trao và trừ đồ. Hết lượt, túi đầy, DB lỗi: ID và số lượng giữ nguyên. `Undo` lỗi thì có log `Error` đủ mã nhân vật, loại quà, vật phẩm |
| R2 | Đạt | Lỗi sau khi đã trao: client nhận lệnh xoá ID cũ và thêm ID mới, không nhận món đã thu hồi. Repo giả nay luôn cấp ID mới như repo thật |
| R3 | Đạt | Mọi file `.go` trong commit đã sạch `gofmt`. Changelog đã đính chính |
| R4 | Đạt | Hai test đi qua `CheckBattleOnMove` và `HitNpc`. Xoá dòng gán cờ thì test đỏ |
| Dọn | Đạt | `rules.go` bỏ nhánh thừa. `tet-event.md` ghi thứ tự mới |

## 2. Kiểm chạy độc lập

| Lệnh | Kết quả |
|---|---|
| `go vet ./...`, `go test ./...` | Đạt |
| `-race`: `festival`, `combat`, `quest`, `h/npc`, `h/quest`, `h/combat` | Đạt |
| Test DB thật, hai lượt | Đạt. Sau đó: 2 nhân vật, 0 dòng khoá âm, 0 tài khoản `fix86*` |
| Bỏ dòng gán cờ ở `encounters.go` | Test R4 đỏ, đúng như mong đợi |
| Test gặp quái ngẫu nhiên, 600 lần | Không lần nào đỏ |
| `mcgame-server` | Image dựng sau commit, đang chạy, 0 lần khởi động lại |

Chưa kiểm: bấm thử trên Flash và H5.

## 3. Chơi thử

Sửa tạm trong `internal/application/festival/config.go`, **không commit**:

| Hằng số | Giá trị tạm | Lý do |
|---|---|---|
| `DefaultTetStartAt` | Hôm qua | Mở event |
| `DefaultTetLuckyMoneyBatchDay` | Một ngày bất kỳ đã qua | Không dùng mất lượt lì xì thật `2027-01-30` |
| `DefaultTetLetterCommonRate`, `DefaultTetLetterRareRate` | `5000` | Có chữ nhanh |
| `DefaultTetCandySubmitCost` | `5` | Khỏi đánh khoảng 200 quái |

Chạy `make game up` để dựng lại, rồi làm theo danh sách ở mục 5 của `TASK_FIX86.md`. Nhân vật cần ở map 9, cấp 25 trở lên; cấp 50 trở lên mới thấy "Nhiệm vụ liên quan".

Thử xong: `git checkout -- internal/application/festival/config.go`, chạy `go test ./internal/application/festival`, rồi `make game up` lại. Quà, chữ và kẹo nhận lúc thử vẫn nằm trong DB sandbox.
