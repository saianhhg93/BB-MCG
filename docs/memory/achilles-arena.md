# Trận Chiến Achilles (`FIX_99`)

Thứ bảy 19:00–22:00 ở map 60. Hệ thống ghép cặp 1 chọi 1 mỗi 2 phút, giữa các lượt người chơi tự truy sát nhau bằng Gai Achilles.

## Mã nguồn

- `internal/domain/achilles/contest.go`: lịch, lượt ghép, map, NPC, mức thưởng. Mọi con số của sự kiện nằm ở đây.
- `internal/application/achilles/`: `service.go` (phí vào, trừ và hoàn Gai), `reward.go` (thưởng sau trận, thành tựu, số trận thắng).
- `internal/presentation/rtmp/handlers/achilles/`: `handler.go` (menu NPC `1522`, `1523`, các lệnh bị khóa bên trong), `field.go` (vào, ra, nhịp 5 giây, bảng điểm trên màn hình), `fight.go` (ghép cặp, truy sát, kết quả trận).
- `internal/infrastructure/persistence/postgres/achilles_repository.go` và migration `20261230010258_fix99_achilles.sql`: bảng `player.achilles_fighters`, `player.achilles_attacks`, 4 hàm `player.achilles_*`. Mọi dòng gắn với ngày thứ bảy.
- `handlers/pk/field_war.go`: `assassinate` và nút PK (`PVPStartClient`) ở map 60 cùng đi vào một chỗ. `getCrossBattleRank` trả Anh Hùng Bảng.
- `RPCDispatcher.SetForbids`: chốt chặn trước mọi lệnh, dùng để khóa Shop, nhóm và giao dịch trong map 60.

## Lệnh gửi về máy khách

- `DFUpdate({visible, style: 1, score, nextRound, rankReset})`: bảng ở góc màn hình. `score` là số trận thắng, `nextRound` là số mili giây tới lượt ghép sau. Flash tự ẩn bảng khi tải map, nên bảng được gửi ở nhịp sau khi thấy người chơi trong map.
- `onUpdateCrossDFRank({cid, name, level, assasi, total, serverId})`: một dòng của Anh Hùng Bảng. Máy khách chỉ hỏi cả bảng một lần, sau đó cập nhật bằng lệnh này.

## Luật có nguồn

Nguồn: mục 1402 trong trợ giúp của máy khách gốc và bài 4213 của VPT.

- Từ cấp 50, vào qua NPC `1522` ở Quyến Cố Thành (map 30), kênh đầu tiên. Mỗi lần vào tốn 10.000 Bạc.
- Ghép cặp mỗi 2 phút theo cấp gần nhau. Sau trận ghép bị Mệt Mỏi (`1179`) 1 phút, không bị ghép.
- Thắng được (cấp đối thủ / 10) Điểm Đấu Trường và 1 Huy chương Achilles. Thua trận ghép được 2 điểm, thua trận truy sát không được gì.
- Truy sát tốn 1 Gai Achilles (`2702`) dù thắng hay thua, tối đa 5 lần với cùng một người. Shop 85 (NPC `1520`) và cửa hàng vàng có bán Gai.
- Sau mọi trận được Bảo Hộ Tấn Công (`1867`) 20 giây.
- Hạng theo tổng số trận thắng. Trận truy sát thắng sau trận thứ 50 không tính vào tổng, nhưng vẫn có thưởng.
- Trong đấu trường không dùng Shop, không lập nhóm, không giao dịch.
- Thành tựu: `4011` dùng Gai, `4012`/`4013` thắng 10/100 người, `4014`/`4015` thua 1/10 lần.

## Cách làm tự đặt

- Chỉ có một đấu trường ở kênh đầu tiên như VPT. Bản gốc chia ba tuyến cấp 50–80, 50–110, 50–150 và có hàng đợi khi đầy; hai phần này không làm.
- Số người lẻ thì bốc thăm một người chờ lượt sau.
- Hết lượt mà chưa phân thắng bại: trận ghép mỗi bên được 2 điểm, trận truy sát không ai được gì, không ai có trận thắng.
- Người gục được hồi phục miễn phí tại chỗ. NPC `1523` trị thương miễn phí.
- Trận bắt đầu trước 22:00 vẫn được tính khi kết thúc muộn.
- Đang có nhóm thì phải rời nhóm mới vào được. Đổi kênh trong map 60 thì bị đưa về Quyến Cố Thành.
