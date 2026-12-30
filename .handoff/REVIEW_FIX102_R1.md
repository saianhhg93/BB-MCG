# REVIEW FIX_102 R1

Kết luận: **CHƯA DUYỆT, cần R2 rất nhỏ** (1 lỗi, 1 test, 1 định dạng). B1, B2, B3, N1, N2, N3 đã sửa đúng.

Đã tự chạy: `go vet ./...`, `go test ./...`, build, `-race` (`zombielair`, `dungeonrun`, `instance`, test Fix102 của `npc`) đều đạt. Chạy lại 23 đột biến trước đây lọt lưới: 19 bị bắt. Trong 4 chỗ còn lại, 3 chỗ là lớp kiểm tra trùng nhau (chấp nhận), 1 chỗ là T1 dưới đây.

## R2-1. Server sập khi phiên đóng đúng lúc tick kiểm tầng (lỗi mới do R1)
- `internal/application/zombielair/play.go`, hàm `mutate`: khi gặp `errNoChange`, code dùng ngay `&run.Progress` mà chưa xem `err`. `MutateProgress` trả `(nil, ErrRunNotFound)` nếu phiên bị đóng giữa chừng. `markLeft` và `EndRun` không giữ `lockRun` nên việc này xảy ra được khi người chơi rời phiên cùng lúc với tick 2 giây.
- Goroutine tick không có `recover`, nên panic làm dừng cả server.
- Test chứng minh: `.handoff/REVIEW_FIX102_R1_proof_test.go.txt` (hiện panic tại `play.go:43`).
- Sửa: trong nhánh `errNoChange`, nếu `err != nil` thì trả `nil, err` trước khi dùng `run`.
- Kèm theo: trong `Tick`, `ErrRunNotFound` từ `ExpireFloor`/`WarnFloor` là chuyện bình thường, bỏ qua, không ghi log Error.

## T1. Test cấp 49 không vào được chưa giữ luật
- `TestFix102R1_M7...`: bỏ kiểm cấp trong `Service.Enter` mà test vẫn xanh, tức là lần vào bị từ chối vì lý do khác. Nhiều khả năng vé tạo bằng `ft.give` không có hạn riêng nên bị coi là hết hạn ở năm 2027.
- Sửa: cấp vé còn hạn như `ft.enter` đang làm, kiểm đúng câu "Cần đạt cấp 50", và kiểm vé còn nguyên.

## T2. Định dạng
- `gofmt` báo `fix102_r1_missing_a_test.go` chưa chuẩn.

## Điều kiện duyệt R2
- Test chứng minh đỏ trước, xanh sau. Bỏ kiểm cấp trong `Enter` thì test M7 đỏ.
- `gofmt -l` sạch trên các file FIX_102; vet, test, race đạt.
