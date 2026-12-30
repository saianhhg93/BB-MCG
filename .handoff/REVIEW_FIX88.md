# REVIEW `FIX_88`: quà trả nhầm pet, Sổ Tay Ma Thú, Thức Tỉnh

**Người review:** Claude (Architect). **Ngày:** 29/12/2026.
**Phạm vi:** `1b0bd019..5ee7d973`, 6 commit, 25 file, trên `sandbox/fix85`.
**Kết luận:** **PASS.** Không có lỗi phải sửa. `FIX_88` đóng ở sandbox; **chưa chơi thử** trên Flash và H5.

## 1. Đối chiếu TASK

| Phần | Kết quả |
|---|---|
| **A** Dữ liệu | Đạt. DB sandbox đúng cả 15 món: 1169 ra pet 367, 1444 ra pet 32, Trứng Bạch Kim đủ 7 dòng, 12 món còn lại không còn dòng thưởng. Ô 2000745 đã tắt, quái 2074 tên `Ma Nhãn` |
| **B** Lời nhắc | Đạt. Mở một, mở nhiều đều hiện lời nhắc và giữ nguyên món. Gemini tìm thêm đường `ItemToTarget` từng trừ món và đã chặn |
| **C** Sổ Tay | Đạt. Còn một hằng số, bằng 10; lượt 11 bị chặn ở cả đánh thật và thẻ |
| **D** Thức Tỉnh | Đạt. Cộng 5%, bậc 30% thua tối đa 14 lần |
| **E** Tài liệu | Đạt |
| Quy định | Không migration, không đụng client, `quietMethods` hay seed cũ |

Commit thứ sáu chỉ sửa định dạng, chấp nhận.

## 2. Mình đã tự chạy

| Kiểm | Kết quả |
|---|---|
| `go vet ./...` | Sạch |
| `go test ./...` (`amd64`) | 161 gói đạt, không gói nào lỗi |
| `-race` cho 7 gói | Đạt |
| Test DB thật từ `FIX_80` đến `FIX_88`, qua cổng 55432 | 8 test đạt, không bỏ qua |
| Phá thử 6 chỗ trong code | Test bắt được 5, xem mục 3 |
| `gofmt` trên nội dung đã commit | File mới sạch. `boss_daily_service.go` và test của nó lệch từ trước `FIX_88`, không do đợt này |

Không tự nạp lại seed; dựa vào kết quả hai lần nạp trong báo cáo và trạng thái DB hiện tại.

## 3. Ghi nhận, không cần sửa

1. **Chốt chặn ở `package_cost.go` chưa có test.** Bỏ đi thì test vẫn xanh. 12 món này không có phí mở hay bảng chọn quà nên hiện không ảnh hưởng người chơi.
2. **`ItemToTarget` trả lỗi chung, không hiện lời nhắc.** Món vẫn còn nguyên.
3. **Khi mở lại món 1540:** phải sửa cả `usageHints` và seed này. Nếu chỉ bật ô shop, lần nạp seed sau sẽ tắt lại.

## 4. Trứng Bạch Kim: đã chốt giữ nguyên

**Trứng Bạch Kim đang bán 1 vàng** (shop 67, ô 2004439). Trước đây trứng trả nhầm pet, giờ trả đủ 7 loại, trong đó có 26 Tinh Hồn Linh Giáp và 16 Bảo Rương Tụ Linh Thạch. Ai cũng có thể mua số lượng lớn với giá gần như cho không. Claude từng đề xuất tắt ô 2004439.

**Người dùng chốt 29/12/2026:** tạm thời giữ nguyên vì server đang trong giai đoạn test. Xem lại giá khi mở server thật.

## 5. Chơi thử

Theo mục 5 của `TASK_FIX88.md`, gộp vào đợt 16–25/01/2027.
