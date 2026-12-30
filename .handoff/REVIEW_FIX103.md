# REVIEW FIX_103: Thiên Sứ Hạ Phàm

Kết luận: **CODE DUYỆT** (`59b7d5c7`, `a71773be`, `2e678f06`, `86e7be65`). Không tìm thấy lỗi trong code. **Còn R1 chỉ bổ sung test**, không chặn chơi thử.

Đã tự chạy: vet, test toàn bộ, build đạt; `-race` đạt ở `angel`, `quest`, `handlers/angel`, `handlers/quest`, và các test FIX103 của `npc`, `combat`. DB sandbox: 92 nhiệm vụ loại 12, mỗi mốc 11/6/6, `max_level` 160; vật phẩm 16 và 4673 tồn tại.

Đã lên sandbox với `ANGEL_TEST_RATE=100` trong `docker/.env`. Trước khi mở thật phải bỏ dòng này.

## Khác TASK, chấp nhận
- Repository thật không có hàm đọc lượt ngày. Server nhớ tạm trong bộ nhớ; sau khi khởi động lại, người đã đủ 3 lượt có thể thấy menu một lần rồi bị báo hết lượt khi bấm nhận. TASK cho phép.

## R1: luật chưa có test giữ
Gỡ từng luật mà bộ test vẫn xanh:

1. **Quan trọng nhất.** `ConsumeDailyUse` trả `false` phải từ chối (`if !allowed`), và ghi nhớ `used: DailyLimit`. Bộ đếm giả trong test có `GetDailyUse`, repository thật thì không, nên đường chạy thật chưa được thử. Dùng bộ đếm giả **không** có `GetDailyUse`: đủ 3 lượt trong kho, service mới tạo (như vừa khởi động lại), có lời mời, bấm nhận bị từ chối "đủ 3", nhiệm vụ không được lưu, trận thắng sau không có lời mời.
2. Đang có lời mời còn hạn thì trận thắng sau giữ **đúng** mã cũ, dù xúc xắc ra mã khác.
3. Đang có một nhiệm vụ loại 12 thì nhận mã loại 12 khác bị từ chối, không trừ lượt.
4. `ConsumeDailyUse` lỗi DB: lời mời còn, bấm lại nhận được.
5. Đang trong trận, bấm script nhận bị từ chối và lời mời còn.
6. Có nhiệm vụ loại 12 giữa lúc thắng trận và lúc hiện menu: menu không hiện.
7. Tỉ lệ mặc định: xúc xắc 1 thì gặp, 2 thì không. Lời mời còn ở 9 phút 59 giây, hết ở đúng 10 phút.
8. Nhiệm vụ loại khác mang `sub_type` 12-1 không lọt vào danh sách.
