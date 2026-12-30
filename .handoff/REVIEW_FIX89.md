# REVIEW `FIX_89`: Mật Đạo Phản Kích Chiến

**Kết quả:** **PASS, ĐÃ ĐÓNG** ở `8f4be4ae` (29/12/2026). Hai test bổ sung đã xong (mục 3). Người dùng chốt **bỏ M7** (mục 4).
**Người review:** Claude. **Phạm vi:** `976c2e2f` đến `2754f059`, nền `5ee7d973`.

## 1. Đối chiếu TASK

| Phần | Kết quả |
|---|---|
| **A** Cửa NPC 61 | Đạt. Kiểm giờ trước tiên; trừ lượt rồi trừ vàng từng người, mỗi lúc chỉ giữ một khoá nhân vật; lỗi thì hoàn cho mọi người. NPC 1119 và 300 đúng |
| **B** Sách 128, 2137 | Đạt. Dùng chung đường tạo phiên với cửa NPC; trừ đúng ô; từ chối khi trong nhóm mà không tách nhóm; hoàn khi lỗi. Đường cũ báo lỗi, không trừ sách |
| **C** Cấp quái và trùm | Đạt. Lấy cấp cao nhất của người vào trận, bỏ qua AFK. Chỉ áp cho Mật Đạo |
| **D** EXP theo map | Đạt. Nhân một lần, pet tăng theo, bạc giữ nguyên, map 576 không đổi |
| **E** Tài liệu | Đạt |
| **M7** Phát Sách ở nhiệm vụ 4638 | **Dừng đúng quy định.** Hủy rồi nhận lại sẽ được sách vô hạn |

Gemini sửa thêm một lỗi có sẵn: trưởng nhóm ra bằng NPC kiểu dịch chuyển thì thành viên bị bỏ lại trong phụ bản. Cách sửa hợp lý, có test.

## 2. Đã tự kiểm

- `go vet` và `gofmt` sạch. Toàn bộ test qua. `-race` qua ở 7 gói.
- Test DB thật `TestFix89A` chạy và qua trên cổng 55432. Bộ đếm khoá âm không để lại dòng rác, chưa có phiên `mat_dao` nào trong DB.
- Gỡ thử 11 dòng quan trọng: test bắt được 9, lọt 2 (mục 3).

Bốn test DB của `FIX_85` và `FIX_86` ở trạng thái bỏ qua khi chạy theo cách này. Chúng không thuộc `FIX_89`.

**Chưa kiểm:** bấm thật trên Flash và H5, hình nền ba map, độ khó thực tế.

## 3. Hai test bổ sung: đã xong (`8f4be4ae`)

**Đã kiểm:** cả hai đột biến từng lọt nay đều bị test bắt. `go vet` và `gofmt` sạch, file test còn 385 và 85 dòng. **`FIX_89` đóng ở `8f4be4ae`.** Yêu cầu ban đầu giữ lại bên dưới.

Code hiện đúng, nhưng nếu sau này ai làm hỏng thì test không phát hiện:

1. **Sách 4 Giờ thật sự cho 240 phút.** Test ở `h/item` dùng bộ giả, còn test ở `h/npc` chỉ thử 60 phút, trùng giá trị mặc định. Thêm: gọi `EnterMatDaoByScroll` với 240 phút, kiểm `EndAt - StartedAt` của phiên là 240 phút.
2. **Hoàn vàng khoá.** Test `CreateRun` lỗi chỉ dùng vàng thường. Thêm một ca có thành viên chọn vàng khoá, kiểm `GoldBind` về như cũ và `Gold` không đổi.

`mat_dao_fix89_test.go` dài 414 dòng, quá mức 400. Khi thêm test thì tách phần Sách và nhiệm vụ 4638 sang file mới.

## 4. M7: đã chốt bỏ (29/12/2026)

Không có M7 thì nhiệm vụ 4638 **vẫn làm được**: vào qua NPC 61 trong 21–22h, hoặc mua Sách 128 ở shop giá 50 vàng. Người dùng đồng ý **bỏ M7**. Sau này nếu muốn phát sách đúng lời thoại thì cần giới hạn một lần cho mỗi nhân vật, và đưa sách vào túi thường, vì hiện hệ thống phát vào túi nhiệm vụ, nơi không dùng được sách.

## 5. Ghi nhận, không chặn

- Hai người dùng Sách riêng rồi lập nhóm khi đang ở trong thì vẫn vào trận cùng nhau dù khác phiên và không thấy nhau trên map. `eligibleBattleRoster` chỉ so mã map. Giới hạn này có từ trước và cũng có ở Không Gian Đa Chiều.
- Trùm có HP gấp khoảng 13 lần quái thường cùng cấp (cấp 100: 228.290 so với 17.871). Cần để ý khi chơi thử một mình.
- **Container `mcgame-server` dựng lúc 19:30, trước khi có `FIX_89`.** Phải chạy `make game up` trước khi chơi thử.

## 6. Chơi thử

Theo mục 5 của `TASK_FIX89.md`, gộp vào đợt 16–25/01/2027.
