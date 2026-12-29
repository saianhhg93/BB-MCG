# Thế Giới Số (`FIX_93`)

Phụ bản theo nhóm, map `578` (Rừng Rậm Số) → `579` (Cánh Cổng Chân Lý) → `580` (Ác Ma Đảo). Dùng khung [Dungeon runs](dungeon-runs.md), không có bảng hay migration mới.

## Mã nguồn

- `internal/application/dungeonrun/digital_world.go`: khai báo phụ bản. `balance_m46.go`: toàn bộ số và đường đi tự đặt.
- Phần mở rộng khung (phụ bản khác dùng lại được):
  - `fixed_leader.go`: `FixedLeader` (trưởng nhóm phiên không đổi), `DailyTask`, thưởng mỗi trận `Share`, làm yếu boss `Weaken`.
  - `renewal.go`: `SpawnRule.Standing`, NPC bị lấy thì hiện lại ở chỗ khác tới khi đủ mục tiêu.
  - `talk.go`: `ActionTalk`, NPC trả lời ngẫu nhiên. `GateRule.Landing`: cổng dịch chuyển trong cùng map. `BattleRule.AnyMember`: ai cũng được mở trận.
- `handlers/npc/dungeon_party.go` (ai đi, ai đánh cùng nhau, nói chuyện với Tiểu Q), `handlers/instance/dungeon_share.go`, `handlers/quest/dungeon_quest.go`.

## Luật có nguồn (bài Lezi 112529, script gốc, dữ liệu game)

- Cấp 151, từ 2 người, 180 phút, mỗi ngày 1 lần, chọn 1 trong 3 độ khó. Nhiệm vụ `50332` ở NPC `200` tốn 500.000 bạc, cho 5 Thời Không Đăng `5973` khóa, hạn 24 giờ. Vào ở NPC `2411` (map 88), mỗi người mất 1 vé.
- Trưởng nhóm lúc mở phiên là trưởng phiên đến cuối, chỉ người này nhận và trả nhiệm vụ `50333`–`50336`. Rời nhóm, giải tán hay lập lại nhóm bên trong không bị đưa ra. Đổi kênh thì bị đưa ra. Rớt mạng thì vào lại được nếu cùng kênh.
- 578: 30 Mảnh Vỡ Thần Lực từ Tiểu Q `2417` → Su Su Sắt `2414` và Bạo Long Thú `2415` → cổng `2420`.
- 579: tìm đúng cổng sang 580. 580: 30 Bánh Răng `2442` → Ác Ma Thú Sơ Cấp `2418` → Siêu Cấp `2419` → rương `2443`, Sứ Giả `2444`.
- Mỗi trận thắng (`2414`, `2415`, `2416`, `2418`, `2419`): 100% `BasicGetExp` và 50% `BasicGetMoney` (bạc khóa) theo cấp từng người. Thắng Tiểu Q: 1% cả hai.
- Hạ boss cuối ghi việc hằng ngày `41`.

## Số tự đặt (không tìm thấy nguồn)

| Mục | Giá trị |
|---|---|
| Sức mạnh (% của mẫu 2192 ở cấp 151: máu/công/thủ) | Tiểu Q, Tiểu Ma Thú 3/6/8; Su Su Sắt, Bạo Long Thú, Sơ Cấp 4/7/8; Siêu Cấp 5/8/8 |
| Đội hình | Tiểu Q đi một mình; Tiểu Ma Thú + 2 phụ; các boss + 4 phụ |
| Độ khó Đơn giản / Thường / Khó | Máu và công 100/150/200%; thưởng boss cuối 100/125/150% |
| Tiểu Q khi nói chuyện | Cho mảnh 50%, đòi đánh 25%, hồi 30% máu 15%, mất 20% máu (không chết) 10% |
| Số con cùng lúc | Tiểu Q 9, Bánh Răng 7, Tiểu Ma Thú 5 (không hiện lại) |
| Làm yếu Ác Ma Thú | Mỗi Tiểu Ma Thú bị hạ trừ 5% máu và công của cả hai dạng, tối đa 25% |
| Thưởng boss cuối | 10 vòng × 250%, 4 Mảnh Vụn Ấn Thạch `4673` khóa, 15 Hỗn Độn Ma Tinh `4913`, 5 Lông Vũ Chúc Phúc `3021` khóa |
| Rương `2443` | Một lần bạc khóa như rương các phụ bản khác |
| "1 lần mỗi 24 giờ" | Tính theo ngày, sang 00:00 (giờ Việt Nam) được vào lại |
| Trưởng phiên rời đi trước khi hạ boss cuối | Cả phiên kết thúc, người còn lại được đưa về map 88. Sau khi hạ boss cuối thì mọi người vẫn ở lại mở rương |

Đường đúng ở 579 dựa trên câu đố "Hy Vọng rồi Quang Minh" của Nấm Kỳ Quái: **Dũng Khí `2434` → Hy Vọng `2421` → Quang Minh `2441`**. Bánh Mật nói dối: rẽ phải (Cố Chấp) là đi xa hơn. Đứng ở bục nào cũng có đường ra.

| Bục | Cổng → bục đến |
|---|---|
| Xuất phát | `2434` → Bánh Mật; `2435` → Pyocomon; `2436` → Tiểu Hổ |
| Bánh Mật | `2421` → Quang Minh; `2422` → Bục trống; `2447` → Xuất phát; `2448` → Pyocomon |
| Bục trống | `2424` → Pyocomon; `2425` → Tiểu Hổ; `2426` → Xuất phát |
| Pyocomon | `2427` → Nấm; `2428` → Bục trống; `2429` → Bánh Mật; `2430` → Xuất phát |
| Tiểu Hổ | `2431` → Xuất phát; `2432` → Nấm; `2433` → Bánh Mật |
| Nấm | `2438` → Bục trống; `2439` → Bánh Mật; `2440` → Tiểu Hổ; `2423` → Xuất phát |
| Quang Minh | `2441` → **map 580**; `2437` → Nấm; `2449` → Xuất phát; `2450` → Bục trống |

## Điều cần nhớ

- Mảnh và bánh răng là số đếm chung của phiên, không phải vật phẩm trong túi.
- Client Flash không cho thành viên đang theo nhóm bấm NPC. Muốn chia nhau tìm Tiểu Q thì phải tạm rời nhóm hoặc rời hẳn nhóm.
- Boss chỉ gục một lần mỗi phiên, nên nếu hạ boss trước khi nhận nhiệm vụ thì lúc nhận nhiệm vụ được tính luôn.
- Chưa làm: gói đồ `4591` của Tiểu Ma Thú (không có ruột), "副神器" trong bài gốc, tự động hoàn thành phụ bản (tid 13–15 vẫn báo chưa mở).
- Không có dữ liệu đường đi của map 578–580, nên điểm đáp của cổng và chỗ đứng NPC cần xem lại khi chơi thử.
