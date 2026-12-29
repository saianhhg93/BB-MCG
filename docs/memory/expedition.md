# Viễn Chinh Vô Ưu (`FIX_95`)

Hoạt động `34` (client gọi là CrossContention). Mở từ 12:00 thứ sáu đến 23:59 thứ bảy hàng tuần. Chiếm thành bằng trận đánh thật với quái canh gác, không còn so lực chiến.

## Mã nguồn

- `internal/domain/expedition/expedition.go`: lịch tuần, 39 khu, đường nối, 100 thành 5 màu mỗi khu. Test so với bảng `CROSS_CONTENTION_*` trong `GamePredef.as`.
- `internal/application/expedition/`: `balance_m48.go` (toàn bộ số), `service.go` (điều kiện tấn công), `attempts.go` (lượt, chỉnh đốn, mua bằng vàng), `fight.go` (mở trận, chốt trận), `reward.go` (chiến lợi phẩm), `award.go` (ba giải sau sự kiện).
- `internal/presentation/rtmp/handlers/expedition/`: 17 RPC của bảng, thông báo chờ tới khi màn hình trận đóng.
- Migration `20261229160724_fix95_expedition.sql`: bảng `player.expedition_{holds,scores,claims}` và 7 hàm. Mọi dòng gắn với ngày thứ sáu của tuần, nên tuần mới tự bắt đầu trắng, không cần dọn.
- Lượt trong ngày và giờ chỉnh đốn nằm ở `statfeature` (`FeatureCrossContention`, khóa `pve_*`).

## Luật có nguồn (script NPC `2022`–`2051`, client)

- Cấp 50 trở lên, nhóm 1–5 người, trưởng nhóm mở trận. Mỗi ngày 20 lượt, sau mỗi trận chỉnh đốn 10 phút. Mua 1 lượt 200 vàng, bỏ chỉnh đốn 10 vàng.
- Bắt đầu từ khu xuất phát (vòng ngoài, 16–39). Giữ 60 thành là chiếm khu: mở các khu kề bên và BOSS của khu đó. Mỗi BOSS chỉ bị hạ một lần mỗi tuần.
- Thưởng mỗi người khi thắng: Điểm Anh Linh (`pvePoint`) và EXP theo màu thành. Đồ (`3-1402`–`3-1406`) và điểm phong ấn trúng 1–5%, Thiên Phú Thạch 10–15%. BOSS chắc chắn có đủ đồ, điểm phong ấn, thạch, và Định Hướng Phù `4181`; Kinloss thêm huân chương `4179`.
- Điểm trận: thắng 3, thua 1. Cần 90 điểm để nhận giải điểm.
- Script Kinloss gõ nhầm `r = 1`; đã làm theo ý định là 1% ra thạch cấp 3.

## Số tự đặt (không tìm thấy nguồn)

| Mục | Giá trị |
|---|---|
| Sức mạnh quái thành theo loại khu 1–5 (hệ số máu/công/thủ so với mẫu `2192`) | 2/5/6, 2/5/6, 3/6/7, 3/6/7, 4/7/8; mỗi bậc màu thêm 10% máu và công |
| Số quái mỗi thành theo loại khu 1–5 | 3, 4, 4, 5, 5 |
| Sức mạnh BOSS theo loại khu 1–5 | 7/8/8, 8/8/8, 9/9/9, 10/10/9, 12/11/10; luôn 5 con |
| Cấp quái | Cấp cao nhất trong nhóm, tối thiểu 50/70/90/110/130 theo màu thành; BOSS tối thiểu 70/90/110/130/150 |
| Giới hạn cấp trên | Không có: cấp nào từ 50 cũng đánh được mọi thành |
| Khu xuất phát | Chọn theo tuần, giống nhau cho cả server |
| Giải chiếm đầu tiên | 10 Điểm Anh Linh × điểm màu (1/2/3/4/6) mỗi thành |
| Giải thời gian | 1 Điểm Anh Linh × điểm màu mỗi giờ giữ thành |
| Giải điểm trận | 500 Điểm Anh Linh và 1 Định Hướng Phù `4181` khóa |
| Hạn nhận giải | Từ 23:59 thứ bảy đến 12:00 thứ sáu kế tiếp |
| Hai nhóm cùng đánh một thành | Cả hai có chiến lợi phẩm, nhóm thắng trước giữ thành. Với BOSS chỉ nhóm hạ trước có thưởng |

## Điều cần nhớ

- Chỉ có một server nên cả server là một phe. Không có thành của đối phương, phần PVP "Rèn Luyện Đồng Đội" không xảy ra và server từ chối bán lượt PVP.
- Mọi người trong nhóm thắng đều đứng tên giữ thành. Ai bỏ thì chỉ người đó rời; thành trống khi người cuối cùng rời.
- Trận kết thúc sau 23:59 thứ bảy không được tính, và lượt không được trả lại. Trận không mở được thì trả lượt.
- Túi đầy: chiến lợi phẩm gửi qua thư. Thiên Phú Thạch không gửi thư được nên mất, có báo cho người chơi. Giải sau sự kiện thì bị từ chối để dọn túi rồi nhận lại.
- Bảng cũ `player.cross_contention_points` và 2 hàm của nó còn trong DB, không còn mã nào dùng.
