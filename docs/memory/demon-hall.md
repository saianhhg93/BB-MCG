# Chu Ma Điện (`FIX_92`)

Mỗi ngày 13:00–14:00 (ICT), kênh BB MCG 1 (mã 0; bản gốc là kênh 7, đổi theo yêu cầu vì sandbox chỉ có 3 kênh), map `2005`. NPC `1776` (Tử Tức Đảo, map 61) đưa nhóm vào, NPC `1778` trong điện đưa ra. Đây là một sảnh chung cho cả 5 nhóm, không phải phó bản tách riêng: script gốc của Chu Ma Vương tạo 25 rương cho cả map và tắt mọi quái trên map.

## Mã nguồn

- `internal/domain/demonhall/hall.go`: lịch, mã map/NPC, giới hạn.
- `internal/application/demonhall/`: `service.go` (quái và rương đang đứng, ai đang đánh con nào, kết quả trận), `entry.go` (đăng ký), `reward.go` (thưởng trận, rương), `balance_m45.go` (toàn bộ số tự đặt).
- `internal/presentation/rtmp/handlers/demonhall/`: menu, vào/ra, trận đánh, nhịp 5 giây (`Run`).
- Nối vào `npc/demon_hall.go`, `scene/event_spawns.go` (danh sách quái sự kiện dùng chung với Thi Câu Cá) và `cmd/gameserver/main.go`.
- DB: `player.demon_hall_entries`, `player.demon_hall_days`, các hàm `player.demon_hall_*`.

## Luật có nguồn

- Đăng ký 13:00–13:05, nhóm từ 3 người cấp 120 trở lên, tối đa 5 nhóm mỗi ngày, mỗi người 1 lần mỗi ngày, rời đi thì không vào lại được.
- 13:07 quái `1771`–`1773` xuất hiện, có thể chủ động tập kích. 13:15 Thống Lĩnh `1774` đợt một. Quái bị hạ trở lại sau 5 phút.
- 13:35 Thống Lĩnh đợt một biến mất, trận chưa xong không có thưởng; Chu Ma Vương `1775` và Thống Lĩnh đợt hai xuất hiện, phải hạ Ma Vương trước 14:00.
- Ma Vương gục thì mọi quái biến mất, 25 rương `1777` tồn tại 5 phút, mỗi người mở 1 rương rồi được đưa ra.
- Thưởng theo script gốc, tính theo `BasicGetExp`/`BasicGetMoney` của cấp từng người: quái thường 1,2×/0,4×; Thống Lĩnh 4×/1,5×; Ma Vương 12×/4×. Trên cấp 144: Thống Lĩnh 35%, Ma Vương 100% ra ấn chương `56`. Hạ Ma Vương được thành tựu `6158`.

## Số tự đặt (không tìm thấy nguồn)

| Mục | Giá trị |
|---|---|
| Sức mạnh (% của mẫu 2192 ở cấp cao nhất trong nhóm: máu/công/thủ) | Quái thường 4/7/8; Thống Lĩnh 6/8/8; Ma Vương 10/10/9 |
| Đội hình | Quái thường 1 chính + 2 phụ; Thống Lĩnh 1 + 4; Ma Vương 1 + 4 (`1246`–`1249`). Con phụ 30% máu, 50% công |
| Số lượng | `1771`, `1772`, `1773` mỗi loại 3 con; Thống Lĩnh 3 con mỗi đợt; 1 Ma Vương |
| Tập kích | 13:07–13:15, mỗi 30 giây, mỗi nhóm đang rảnh có 25% bị đánh |
| Gói 883 (Thống Lĩnh), mỗi người 1 món | Linh Hồn Thạch Cao Cấp 50%, Túi Lông Vũ Cấp 2 30%, Mảnh Ghép Cánh 20% |
| Gói 884 (Ma Vương), mỗi người 1 món | Linh Hồn Thạch Cao Cấp ×2 40%, Túi Lông Vũ Cấp 3 30%, Mảnh Ghép Cánh ×2 20%, Linh Hồn Thạch Đặc Cấp 10% |
| Rương | 3× EXP, 1× bạc khóa và 1 món: Linh Hồn Thạch Đặc Cấp 25%, Công Thức Dung Hợp Lông Vũ ngẫu nhiên 24%, Mảnh Ghép Cánh ×3 20%, Lông Vũ Phượng Hoàng 15%, Túi Lông Vũ Cấp 4 10%, Túi Cánh Ánh Sáng Trắng 5%, Lục 1% |
| Khóa đồ | Mọi vật phẩm nhận được đều khóa |
| Một quái một nhóm | Quái đang bị nhóm này đánh thì nhóm khác phải chờ |
| Ma Vương gục giữa trận khác | Trận đang đánh với quái khác không có thưởng |
| Sai kênh sau khi rớt mạng | Có 90 giây để chuyển về kênh BB MCG 1 |

## Điều cần nhớ

- Lượt vào, lượt mở rương và giờ Ma Vương gục nằm trong DB nên khởi động lại server không mất. Giờ hồi của quái ở bộ nhớ: khởi động lại thì quái đứng đủ.
- Túi đầy: đồ của trận gửi qua thư; rương thì từ chối và giữ nguyên lượt mở.
- Người trong điện mà không có tên, đã rời, hoặc sai giờ sẽ bị đưa về map 61 (trừ khi đang trong trận). Chặn `ToMovable`, Theo Dấu và Hồi Nhóm vào map 2005.
- Mã quái trên map: `910000000` + vị trí; rương: `910000100` + vị trí. Không trùng Thi Câu Cá (`900000000`) và phó bản (từ `1000000000`).
- RPC liên quan vẫn ghi log (chưa thêm vào `quietMethods`).
