# Không Gian Ma Chiến và Dê Con II (`FIX_94`)

Phụ bản một tầng, map `47`, dùng khung [Dungeon runs](dungeon-runs.md). Không có bảng hay migration mới.

## Mã nguồn

- `internal/application/dungeonrun/war_space.go`: khai báo phụ bản, tỉ lệ rơi linh kiện. `balance_m47.go`: toàn bộ số tự đặt.
- `internal/application/warspace/`: `service.go` (Ma Chiến còn sống hay không, cổng mở ở đâu), `assembly.go` (lắp ráp).
- `handlers/warspace/`: hội thoại và NPC hiện trên map. `handlers/npc/dungeon_breath.go`: `EntryBuffID`/`EntryBuffFor` của khung phụ bản (vào thì nhận trạng thái, còn trạng thái thì không vào được).
- `combat.SetLootRateRule`: đổi tỉ lệ rơi theo map. `scheduleboss.SetKillObserver`: báo khi hạ boss có lịch.

## Luật có nguồn (VPT 4106, 4399 34838, dữ liệu game)

- Cửa có phí: NPC `1094` ở Quyến Cố Thành (map 30), cấp 80, 175 vàng hoặc kim phiếu mỗi người.
- Cửa miễn phí: hạ Ma Chiến (NPC `171`, cấp 110) ở Phục Ma Cốc (map 23) trên Kênh 1 thì cổng `242` hiện ở một nơi trên đại lục trong 1 giờ, server thông báo nơi mở. Cấp 50.
- Ở tối đa 1 giờ. Còn Thiếu Dưỡng Khí (buff `1175`) thì không vào lại được bằng cửa nào.
- Quái Vật Thần Bí (quái `591`) rơi Đầu `1879`, Tay Chân `1880`, Nguồn Năng Lượng `1881`, Thân `1882`. Đưa cả bốn và 1 Quy Nguyên Đơn (Thần Thú) `1526` cho Nghiên Cứu Gia XX (NPC `377`, map 9) để nhận pet Dê Con II `728`, phẩm chất 13.

## Số tự đặt (không tìm thấy nguồn)

| Mục | Giá trị |
|---|---|
| Thiếu Dưỡng Khí | 90 phút tính từ lúc vào |
| Tỉ lệ rơi mỗi linh kiện | 40% mỗi con `591` bị hạ ở map 47, tính riêng từng món |
| Ma Chiến hồi sinh | 9 giờ 30 phút sau khi chết, theo công thức boss có sẵn |
| Nơi mở cổng | Một trong 8 map 5, 15, 23, 26, 33, 34, 40, 41, chọn theo giờ boss chết |
| Lối ra trên map 47 | Cổng `242` ở (840, 520), về Quyến Cố Thành |

## Điều cần nhớ

- "Kênh 1" là kênh có mã nhỏ nhất trong `gateway_config`. Boss và cổng miễn phí chỉ có ở kênh đó, cửa có phí có ở mọi kênh.
- Thời điểm boss chết lưu ở `player.schedule_boss_state`, nên khởi động lại không làm mất cổng hay đổi chỗ. Ma Chiến không đi qua bộ hẹn giờ boss chung vì cấu hình là hạng `mythic`.
- Cả nhóm cùng đánh Ma Chiến, trưởng nhóm mở trận. Bỏ chạy không tính là hạ boss, luật này áp dụng cho mọi boss có lịch.
- Quái `591` cũng có ở map 577 (Không Gian Đa Chiều) nhưng ở đó không rơi linh kiện.
- Quái `591` chiếm 1% mỗi lượt chọn quái, nên theo ước tính người đi một mình gặp khoảng 1 con mỗi giờ. Muốn đủ bộ nhanh hơn thì tăng `WarSpacePartRate`.
- Nhiệm vụ gốc `3620` bị client ẩn vì đặt cấp 200, nên việc lắp ráp là menu của NPC `377`, chỉ hiện khi có ít nhất một linh kiện.
- Hết giờ thì người chơi được đưa về Đông Huyền Thành (map 9).
- Chưa làm: nhiệm vụ đổi Dê Con cũ `4341`/`4342`.
