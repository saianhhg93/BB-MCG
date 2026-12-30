# Review `FIX_79_R2`

**Kết luận: `PASS`.** S1 và S2 đã sửa đúng. Cộng với hai lượt review trước, toàn bộ `FIX_79` đạt tiêu chí của `TASK_FIX79.md` ở mức code và test. Phần còn lại là chơi thử trong game.

- **Phạm vi:** `4e4968a2..0424776b`, 1 commit, 11 file. Không có `.as`, H5, seed, migration, `.handoff/` hay `dispatcher.go`.
- **Test mình tự chạy (`GOARCH=amd64`):** `go test ./...`, `go vet ./...` và `gofmt` sạch. `-race` xanh ở 6 gói bị ảnh hưởng: `stagerun`, `instance`, `rtmp/utils`, handler `auth`, `npc`, `instance`.
- **Server đang chạy:** bản build sau commit `0424776b`, log không có dòng lỗi.
- **Chưa kiểm:** chưa ai thử trong game. Mình không chạy lại các test đỏ trên nền cũ.

## 1. Kết quả

| Mục | Kết quả | Ghi chú |
|---|---|---|
| S1. Quà trả lúc đăng nhập | **Đạt** | Trả quà trước `onChooseCharactor`, nên trường `i` đã có quà. Lỗi trả quà chỉ ghi log, không chặn đăng nhập. Phần Thí Luyện vẫn chạy sau như cũ |
| S2. Nhiều gói cùng loại | **Đạt** | Gộp theo từng món. Hai gói 3627 ×10 chỉ gửi một lệnh thêm ô với số lượng 20. Có sẵn 5 cái thì gửi một lệnh đổi số thành 25 |
| Khoá khi hoàn lượt Thí Luyện | **Đạt** | `Save` đã nằm trong `WithLock` |
| Tài liệu | **Đạt** | `stage-runs.md` và `CHANGELOG_FIXES.md` khớp code |

Test S1 đi qua `ChooseCharacter` thật và đọc đúng dữ liệu gửi về client.

## 2. Ghi chú, không cần sửa

Đăng nhập khi túi vẫn đầy thì không có thông báo "Túi đồ đã đầy". H5 vốn bỏ qua thông báo gửi trong lúc vào game. Quà vẫn được giữ, và người chơi thấy thông báo khi mở bảng hoặc bấm NPC của hệ đó.

## 3. Test in-game

1. **Hành Lang:** thắng tầng 1, túi 4926 hiện ngay, mở ra đủ món. Nhận quà ngày, thử nhận lần hai.
2. **Kiếp Nạn:** thắng một tầng, Linh Vũ hiện và cộng dồn đúng. Nhận thưởng ngày, thử nhận lần hai.
3. **Thí Luyện:** đồng hồ chạy, thua trừ mạng, thắng có sao. Nhật ký "Kiếp Nạn Vô Ưu" không bị đánh dấu.
4. **Điểm:** mở 4934 và 4591, điểm đổi ngay.
5. **Rớt mạng (S1):** thắng một tầng mới, tắt game trước khi xem xong trận, vào lại. Quà có sẵn trong túi.
6. **Túi đầy (S2):** để túi đầy và không có Linh Vũ, thắng 2 tầng Kiếp Nạn, dọn túi, mở bảng. Số Linh Vũ hiện ra bằng tổng hai tầng, và không đổi sau khi đăng nhập lại.
7. **Nhóm:** một trận Hành Lang 2 người, cả hai đều được lưu tầng và nhận quà.
