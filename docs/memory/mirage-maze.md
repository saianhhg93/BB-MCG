# Ảo Cảnh Tầm Bảo (`FIX_98`)

Chủ nhật cách tuần, 15:00–17:00. Người chơi leo 20 tầng (map 538–557) từ ba phòng chờ (map 535–537), tìm rương và đua lên tầng 20.

## Mã nguồn

- `internal/domain/mirage/maze.go`: lịch, map, NPC, chìa nào mở rương nào, túi thưởng theo hạng.
- `internal/application/mirage/`: `balance_m51.go` (số tự đặt), `service.go` (vào, lên xuống, về đích, thành tựu), `field.go` (sứ giả, quái, rương trên từng tầng), `reward.go` (thưởng trận, mở rương, thưởng hạng).
- `internal/presentation/rtmp/handlers/mirage/`: `handler.go` (menu NPC, bảng hạng), `travel.go` (di chuyển theo nhóm), `lifecycle.go` (nhịp 5 giây), `fight.go`, `chest.go`, `charm.go` (bùa và chìa trong túi đồ).
- `internal/infrastructure/persistence/postgres/mirage_repository.go` và migration `20261230004657_fix98_mirage.sql`: bảng `player.mirage_entries`, 8 hàm `player.mirage_*`. Mọi dòng gắn với ngày chủ nhật.
- `internal/domain/eventfield/`: danh sách chung các map sự kiện kín (54, 101, 535–557). Các chốt chặn PK ngẫu nhiên, hồi sinh trả phí, dịch chuyển, theo dấu, hồi nhóm đều hỏi ở đây.
- `internal/application/item/plan_bags.go`: túi `4612`–`4616` trả đủ mọi dòng của bảng `plan` mã `3-1450`…`3-1454`.
- `rankGet("treasureHunt")` trả bảng hạng, `time` là mốc thời gian tính bằng mili giây. `canEnterTreasureHunt` (biểu tượng hoạt động 38) mở menu NPC `2071`.

## Luật có nguồn

Nguồn: bài 5353 của VPT, kịch bản gốc của NPC `2072`–`2074`, bảng `plan`, mô tả vật phẩm và thành tựu.

- Lần đầu là 28/06/2015, sau đó cứ 14 ngày một lần. Vào phòng chờ 15:00–15:30 qua NPC `2071` ở Đông Huyền Thành, từ cấp 50. Vào tầng 1 từ 15:30, rương có từ 15:35, đóng cửa 17:00.
- Phải thắng quái ở tầng đang đứng mới được lên. Sứ giả có thể đưa nhầm xuống một tầng.
- Kinh nghiệm bằng 1, 2, 3 lần và bạc khóa bằng 0,5, 1, 1,5 lần mức cơ bản theo cấp, cho Tiểu Yêu, Thủ Vệ, Tinh Anh.
- Nhóm trưởng luôn nhận một chìa khóa (`3-1447`…`3-1449`) và 50% nhận thêm một bùa (`3-1446`). Túi đầy thì mất.
- Chìa Đồng mở Rương Đồng, chìa Bạc mở Bạc và Đồng, chìa Vàng mở mọi rương. Cả nhóm nhận món giống nhau (`2-1455`…`2-1458`). Chỉ nhóm trưởng dùng được chìa và bùa.
- Bùa: `4620` gấp đôi kinh nghiệm, `4622` tăng 15% tấn công, `4623` tăng 30% HP, `4624` đưa cả nhóm tới một tầng ngẫu nhiên từ 1 đến 12, `4621` thả quái vào nhóm khác cùng tầng.
- Hạng tính theo thứ tự lên tới tầng 20: hạng 1, 2, 3, 4–10 và còn lại nhận túi `4612`…`4616` sau 17:00.
- Đổi kênh thì bị đưa ra ngoài.
- Thành tựu: `6195` hạng nhất, `6196` lên tầng 20, `6197`/`6198` bùa nhảy trúng tầng 1/12, `6199`/`6200` mở rương Vàng/Thần Bí, `6201` lên tới đỉnh mà không bị đưa nhầm lần nào.

## Số và cách làm tự đặt

| Mục | Giá trị |
|---|---|
| Quái theo tầng | 1–6 Tiểu Yêu (4 con), 7–13 Thủ Vệ (5 con), 14–20 Tinh Anh (5 con) |
| Sức quái | Cấp bằng người cao cấp nhất nhóm. Hệ số HP/Công/Thủ: 3/6/7, 4/7/8, 5/8/8 |
| Quái mỗi tầng | Tối đa 10, trở lại sau 60 giây |
| Rương mỗi tầng | Tối đa 5, thay mới mỗi 10 phút |
| Tỉ lệ rương Đồng/Bạc/Vàng/Thần Bí | Tầng 1–6: 60/30/9/1. Tầng 7–13: 35/40/20/5. Tầng 14–20: 15/35/35/15 |
| Sứ giả đưa nhầm | 10%, không áp dụng ở tầng 1 |
| Bùa tăng sức | 15 phút, gỡ khi rời Ảo Cảnh |
| Dẫn Ma Phù | Nhóm bị nhắm được yên 60 giây. Quái này trả kinh nghiệm và bạc, không rơi chìa hay bùa |

- Quái, rương và sứ giả đứng ở các điểm `pl_battle` của map. Sứ giả lên ở điểm xa nhất, sứ giả xuống ở điểm gần nhất so với chỗ đến.
- Kênh dùng là kênh thứ 6 như bài VPT. Ít kênh hơn thì dùng kênh cuối. Sandbox là BB MCG 3.
- Thua trận được hồi phục miễn phí và ở lại tầng.
- Sau 15:30 rời đi thì không vào lại được. Rớt mạng thì đăng nhập lại đúng kênh để đi tiếp tới 17:00.
- Thưởng hạng nhận được tới lần Ảo Cảnh kế tiếp.
- Thành viên bấm "tạm rời nhóm" được tính là đi một mình.
- Bộ nhớ giữ quái, rương và ai đã thắng ở tầng nào. Khởi động lại server giữa giờ thì phải thắng thêm một trận và rương đã mở sẽ hiện lại.
