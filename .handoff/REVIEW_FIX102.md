# REVIEW FIX_102: Sào Huyệt Cương Thi

Kết luận: **CHƯA DUYỆT, cần R1 nhỏ.** Luật chơi, bảng thưởng, khoá quest, chặn cửa hàng, vé, đổi Cổ Đồng và móc rời phiên của Mê Trận đều đúng TASK. Có 3 lỗi cần sửa và một số luật chưa có test giữ.

Đã tự chạy: `go vet ./...`, `go test ./...`, build đều đạt; `-race` đạt trên các gói `zombielair`, `dungeonrun`, `shop`, `quest`, `instance` và các test Fix102 của `npc`, `quest`. DB sandbox: 3901 có `t` = 202708182359.

Test chứng minh lỗi: `.handoff/REVIEW_FIX102_proof_test.go.txt`. Chép vào `internal/presentation/rtmp/handlers/npc/` với đuôi `_test.go` để chạy. Lúc review: 3 test đỏ (B1, B2, B3), 1 test xanh (hết 60 phút giữa trận khi túi đầy).

## Lỗi phải sửa

### B1. Mất thưởng còn nợ khi đăng nhập lại mà phiên bị đóng
- Đường đi: thắng trận nhưng túi đầy, thưởng nằm trong `Ext.Pending`. Người chơi thoát, rồi đăng nhập **kênh khác**, hoặc đăng nhập khi phiên đã quá giờ mà tick chưa kịp đóng (ví dụ server vừa khởi động lại). `OnPreLogin` trả không được vì túi đầy. Sau đó `HandlePreLogin` (`handlers/instance/dungeon_lifecycle.go`) gọi `MarkLeft` thẳng, không qua `tellLeave`, nên `handOffUnpaid` không chạy. EXP, bạc, Cổ Đồng, túi 291/6741 mất hẳn.
- Test: `TestReviewOtherChannelLoginKeepsDebt` (đỏ, 0 khoản chờ; test đi qua trường hợp quá giờ, cùng nhánh code với kênh khác).
- Cách sửa: thêm một móc riêng vào `DungeonLifecycle`, gọi ngay trước `MarkLeft` trong `HandlePreLogin`; Sào Huyệt đăng ký móc này và **chỉ** chuyển nợ sang `SetPendingReward`. Không gọi `tellLeave` ở đây: nó trả thưởng và ghi nhân vật trong lúc `char` của đăng nhập đang giữ bản cũ, lại kích hoạt cả `mazeHandler.OnLeave`.
- Cùng chỗ: `handOffUnpaid` bỏ qua giá trị `ok` của `SetPendingReward`. Khi `ok=false` (chưa lưu được) không được xoá `Pending`; ghi log lỗi.

### B2. Mỗi 2 giây ghi DB một lần cho mỗi phiên đang săn
- `ExpireFloor`, `WarnFloor`, `CancelFight` trả `nil` khi không đổi gì, `mutate` hiểu là "có đổi" nên vẫn gọi `UpdateProgress`. Một tầng 10 phút ghi khoảng 300 lần vô ích cho mỗi người.
- Test: `TestReviewTickWrites` (30 tick yên tĩnh, 30 lần ghi).
- Cách sửa: thêm lỗi nội bộ kiểu `errNoChange` để `mutate` trả `false` cho `MutateProgress`; nơi gọi coi đó là thành công, không đổi. Giữ nguyên chữ ký hàm. Đánh dấu cảnh báo 5/1 phút vẫn ghi đúng một lần mỗi mốc.

### B3. Mã quái lộ con đúng (vi phạm K2)
- `StartFloor` đặt con đúng ở slot 0..n-1, con sai ở sau. `ZombieSpawnID` = gốc + slot + 1, và mã này gửi xuống client. 5 mã nhỏ nhất luôn là 5 con đúng (50/50 lần thử).
- Mức độ: nhẹ, vì tên con đúng vốn đã hiện cho người chơi; nhưng công cụ tự động không cần đọc tên nữa.
- Test: `TestReviewIDsLeak`.
- Cách sửa: dựng đủ danh sách rồi xáo và gán `Slot` theo thứ tự đã xáo. Vị trí vẫn không trùng.

## Sửa nhỏ
- N1. `outcomeMessage`: con đúng thứ 5 ở tầng 3 có tặng túi 291 nhưng câu báo không nhắc. Thêm tên túi.
- N2. `leaveLair`: túi đầy thì người chơi nhận câu "hãy dọn túi", rồi ngay sau đó là "Không thể xử lý yêu cầu". Bỏ câu thứ hai khi nguyên nhân là túi đầy.
- N3. Bỏ `scriptPrefix` và `Service.SetPets` nếu không nơi nào dùng.

## Test còn thiếu
Chạy đột biến 61 chỗ: 20 bị bắt, 8 không biên dịch được, 33 không test nào phát hiện. Một phần là lớp kiểm tra trùng nhau nên không cần test riêng. Những luật dưới đây **phải** có test, vì gỡ ra mà bộ test vẫn xanh:

1. Rời phiên khi còn nợ: túi còn chỗ thì trả ngay; túi đầy thì chuyển thành thưởng chờ (`OnLeave`, `handOffUnpaid`).
2. Đăng nhập khi còn nợ: `OnPreLogin` trả đúng một lần và `char` nhận EXP/bạc mới.
3. Hết 60 phút giữa trận **có gọi `life.Tick`**: phiên không đóng khi đang đánh, đánh xong mới trả và đưa ra. Test hiện tại không gọi `life.Tick`.
4. Con đúng thứ 5 thắng sau khi hết 10 phút: tầng vẫn hoàn thành, không phải chơi lại.
5. Bắt đầu trận lỗi: `ActiveFight` được gỡ. Triệu Vua lưu lỗi: hoàn đủ 12 Cổ Đồng. Chuyển map lỗi khi vào: hoàn vé, phiên đóng.
6. Trong trận thì mọi script và mọi lần bấm bên trong bị từ chối; hết máu không vào được trận.
7. Cấp 49 không nhận vé, không vào được. Phát vé lỗi thì hoàn lượt trong ngày. Vé phát ra là vé khoá.
8. Tầng 3 còn thiếu 1 con mà túi chỉ đủ chỗ cho Cổ Đồng: bị chặn trước trận, cùng câu cho con đúng và con sai.
9. Vua: chưa triệu thì không đánh được; triệu lần hai bị từ chối và không mất Cổ Đồng; đã hạ thì không còn hiện.
10. Kết quả trận sai slot hoặc sai loại (quái thường/Vua) không được tính.
11. Báo còn 5 phút và 1 phút: mỗi mốc đúng một lần. NPC 1633 chỉ hiện ở map 9.

## Điều kiện duyệt R1
- 4 test trong file chứng minh đều xanh và được đưa vào bộ test chính thức (đổi tên theo FIX_102 R1).
- 11 mục test ở trên có đủ; gỡ từng luật thì test tương ứng phải đỏ.
- `go vet ./...`, `go test ./...`, `-race` các gói đã chạm đều đạt.
