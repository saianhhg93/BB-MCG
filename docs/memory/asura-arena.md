# Đấu Trường Tu La (`FIX_100`)

Trong máy khách tên là Chiến Trường Tula, tên lệnh bắt đầu bằng `dota`. Thứ bảy, vào chờ từ 15:30, đánh từ 16:00 đến 18:00 ở map 78. Hai phe Liên Quân và Ác Ma, ba đường, phá thành của địch để thắng.

## Mã nguồn

- `internal/domain/asura/`: `contest.go` (lịch, mức thưởng), `field.go` (vị trí, máu, sát thương, tầm đánh, NPC), `match.go` (binh sĩ đi và đánh, tháp bắn, xử thắng thua). Mọi con số nằm ở hai file đầu.
- `internal/application/asura/`: `service.go` (chia phe, nhịp trận, lưu 10 giây một lần), `fight.go` (đánh binh sĩ, tháp, thành, tính điểm), `reward.go` (bảng điểm, nhận túi).
- `internal/presentation/rtmp/handlers/asura/`: `handler.go` (lệnh, menu NPC `2164`/`2165`), `field.go` (vào, ra, nhịp 2 giây, vùng hồi phục), `fight.go` (giao chiến), `view.go` (dữ liệu gửi máy khách).
- `internal/domain/combat/support_fire.go`: tháp bắn trợ chiến trong trận.
- `asura_repository.go` và migration `20261230053635_fix100_asura.sql`: bảng `player.asura_matches`, `player.asura_fighters`, 7 hàm `player.asura_*`. Mọi dòng gắn với ngày thứ bảy.
- `cmd/gameserver/asura.go`: danh sách kênh và map không được vào thẳng từ đó.

## Lệnh

- Nhận: `dotaGotoMap`, `dotaPlayerVSNPC(id)`, `dotaGetPanelData`, `dotaGetRankAward`, `dotaGetWinAward`, `dotaGetLossAward`. Đánh người chơi đi qua `PVPStartClient` (`handlers/pk/field_war.go`).
- `onGetDotaData`: cả chiến trường. Gửi 4 giây sau khi thấy người chơi trong map vì tải map xóa hết dữ liệu cũ, và gửi lại khi mở bảng.
- `onDotaSynchroData`, `onGetDotaRefreshNpc`: phần thay đổi và đội binh sĩ mới. Chỉ gửi cho người đã nhận cả chiến trường, vì máy khách đọc đơn vị lạ mà không kiểm tra.
- `onDotaGameEnd`: trận kết thúc. `onDataGetPanelData`: bảng; hạng đếm từ 0, danh sách trận theo khóa `3`, `4`.
- Id đơn vị: `950000000 + trận * 1000000 + số`. Số 1–12 là tháp, 21–26 là cửa thành, 31–34 là vùng hồi phục, từ 1000 là binh sĩ.

## Luật có nguồn

Nguồn: `DOTA_PANEL[36]` và `DotaPanel.as` của máy khách, mô tả vật phẩm `4751`–`4757`. Giờ kết thúc 18:00 theo quyết định `U5`.

- Từ cấp 80, tối đa 60 người một kênh, chia phe theo cấp. Trong trận không lập nhóm.
- Mỗi đường mỗi phe có 2 tháp và 1 cửa thành, ba cửa thành dùng chung 100.000.000 máu. Cứ 3 phút mỗi đường thêm 5 binh sĩ mỗi phe.
- Hạ binh sĩ 1 điểm, phá tháp 20 điểm. Điểm phe là tổng điểm cá nhân cộng số người chơi địch đã hạ.
- Phe thắng nhận `4751`, phe thua `4752`. Từ 30 điểm và trong 10 hạng đầu: hạng 1 `4754`, hạng 2 `4755`, hạng 3 `4756`, hạng 4–10 `4757`.

## Cách làm tự đặt

- Kênh thi đấu là kênh 4 và 5. Máy chủ ít hơn 5 kênh thì dùng hai kênh cuối. Mỗi kênh một trận.
- Máu tháp 40.000, binh sĩ 1.000; sát thương, tầm đánh, tốc độ đi trên máy chủ.
- Thắng một trận với tháp phá 1/4 tháp, với thành phá 1/20 thành. Thua thì tính phần máu đã đánh. Trận với quái tối đa 15 lượt.
- Cứ phá 2 tháp địch, binh sĩ phe mình tăng 1 cấp, tối đa cấp 2. Đội đã ra trận giữ cấp cũ.
- Đến gần quân địch thì bị tấn công. Sau mỗi trận được bảo hộ 15 giây. Đánh người chơi phải ở gần.
- Đánh binh sĩ hoặc người chơi gần tháp thì đầu mỗi lượt của mình, bên địch của tháp mất 10% máu.
- Vùng hồi phục hồi đầy mỗi 20 giây. Người gục sống lại tại đó.
- 18:00 thành nào còn nhiều máu hơn thì thắng, bằng nhau thì bốc thăm. Dưới 2 người thì hủy trận.
- Người đã chia phe được ra và vào lại trong trận. Hết trận 60 giây thì đưa mọi người về Đông Huyền Thành.
- Túi nhận được đến 16:00 thứ bảy sau. Cùng điểm thì cùng hạng, cùng nhận túi của hạng đó.
- Máy chủ khởi động lại giữa trận: giữ máu thành, tháp và điểm; binh sĩ trên đường mất, đội mới ra ngay.
