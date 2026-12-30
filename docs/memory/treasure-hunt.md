# Đoạt Bảo Kỳ Binh (`FIX_97`)

Thứ bảy 19:00–20:10 ở map 101 "Đấu Trường Đoạt Bảo". Mỗi nhóm cấp chia hai đội Đỏ và Xanh, tranh điểm, đội thắng đào kho báu.

## Mã nguồn

- `internal/domain/treasurehunt/hunt.go`: lịch, map, NPC, nhóm cấp, phí, điểm.
- `internal/application/treasurehunt/`: `balance_m50.go` (số tự đặt và tọa độ), `service.go` (phân thắng bại), `fee.go` (phí, hoàn phí), `field.go` (Thủ Hộ Thú, kho báu), `dig.go` (đào).
- `internal/presentation/rtmp/handlers/treasurehunt/`: `handler.go` (menu NPC), `field.go` (vào, rời, dọn người lạ, rớt mạng), `lifecycle.go` (nhịp 5 giây), `fight.go` (Thủ Hộ Thú, ghép cặp, điểm, Mệt Mỏi), `dig.go`.
- `internal/infrastructure/persistence/postgres/treasure_hunt_repository.go` và migration `20261230002206_fix97_treasure_hunt.sql`: bảng `player.treasure_hunt_{brackets,entries}`, 11 hàm `player.treasure_hunt_*`. Mọi dòng gắn với ngày thứ bảy.
- Móc nối: `npc.SetTreasureHunt`, `everyPVPEnd` trong `cmd/gameserver/treasure_hunt.go` (nhiều nơi cùng nghe kết quả PvP), `Ledger.GiveEquipment`. Map 101 dùng chung các chốt chặn của map 54: PK ngẫu nhiên, PK tay, hồi sinh trả phí, dịch chuyển, theo dấu, hồi nhóm.

## Luật có nguồn

Nguồn: mục 1403 của `help.xml` trong client gốc, bảng hoạt động của client, bài 198 của VPT (phí, nhóm cấp), NPC `37`/`38`/`47`/`138`, bảng `plan` mã `5-2`, buff `1179`.

- 19:00–19:15 vào qua NPC `47` ở Đông Huyền Thành, từ cấp 40.
- Phí theo nhóm cấp: 40–59 là 100.000 Bạc, 60–79 là 200.000, 80–99 là 300.000, 100–119 là 500.000, từ 120 là 900.000. Hệ thống tự chia đội. Trước 19:15 ra vào lại không mất thêm phí.
- 19:15–19:30 hạ Thủ Hộ Thú của đội đối phương, 1 điểm mỗi con.
- 19:30–20:00 hệ thống ghép cặp, 3 điểm cho mỗi người bị đánh bại. Người thua ở lại.
- Sau mỗi trận Mệt Mỏi 50 giây, nhóm tính theo nhóm trưởng.
- 20:00 đội nhiều điểm hơn thắng, bằng điểm thì đổ xúc xắc. Đội thua về thành.
- Đội thắng đào 45 kho báu mỗi đợt, đợt 20:00 và 20:05. Vật phẩm và tỉ lệ theo bảng `5-2`. 20:10 đóng cửa.
- Rớt mạng quá 3 phút thì mất tư cách.

Bài của VPT ghi giờ khác (19:20, 19:35, 20:05, 21:00) và 1 điểm mỗi lần đánh bại. Ở đây theo client và hướng dẫn trong game.

## Số và cách làm tự đặt

| Mục | Giá trị |
|---|---|
| Thủ Hộ Thú | 15 con mỗi đội mỗi nhóm cấp, một quái `66`, cấp bằng người cao cấp nhất nhóm, hệ số HP 5 / Công 7 / Thủ 8 |
| Số lần đào | 10 lần mỗi người thắng |
| Căn cứ, chỗ NPC trị thương | Xem `balance_m50.go` |
| Loan báo toàn server | Pet, trang bị, và món có tỉ lệ từ 0,002 trở xuống |

- Nhóm cấp chỉ có một đội thì hủy lúc 19:15, hoàn phí qua thư. Server tắt suốt tới sau 20:10 cũng hủy và hoàn phí.
- 20:00 đội không còn ai ở lại thì thua, dù nhiều điểm hơn.
- Ghép cặp ưu tiên số người bằng nhau, rồi tới cấp gần nhau.
- Từ 7 kênh trở lên thì nhóm cấp dùng kênh 3–7 như client ghi. Ít hơn thì các nhóm cấp dùng chung kênh. Sandbox có 3 kênh: nhóm 100–119 chung kênh với 40–59, nhóm từ 120 chung kênh với 60–79, kho báu tính theo kênh.
- Trận kết thúc từ 20:00 trở đi, hoặc hết lượt mà cả hai bên còn người sống, không tính điểm.
- Người gục ngã được hồi miễn phí. NPC `47` trong sân trị thương miễn phí và cho rời sân.
- Phải có một ô túi đồ và một ô túi pet trống mới được đào, để túi đầy không cho quay lại lần nữa.
- Thành tựu `4016`–`4018` bị tắt trong client nên không trao.

## Điều cần nhớ

- Điểm, đội, số lần đào và hoàn phí nằm trong DB. Thủ Hộ Thú đã hạ, kho báu đã đào, Mệt Mỏi và thời gian rớt mạng nằm trong bộ nhớ, khởi động lại thì tính lại từ đầu.
- `BeastBattleEnded` được gọi cả khi thua. Phải xem `ev.Won` trước khi tính điểm.
