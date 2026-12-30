# Đại Tiệc Pháp Thuật: Nông Dân Chính Hiệu, Cân Lượng Đại Sư, Siêu Trí Tuệ (`FIX_101`)

Ba trò giải đố, mỗi người chơi mỗi trò một lần mỗi ngày. Mở từ bảng "Đại Tiệc Pháp Thuật" (`AnniversaryPanel`, hoạt động 63). Luật có nguồn nằm ở `ANNIVERSARY_LANG[5..26]` trong `Language.as`.

## Luật chung

- Ván được chia khi mở bảng lần đầu trong ngày và lưu sau mỗi thao tác. Đóng bảng hay thoát game không được chia ván mới. Qua ngày (giờ Việt Nam), ván chưa bấm Dừng/Kết thúc bị bỏ, không có điểm.
- Mua thêm lượt trừ Vàng (không khóa) trước, lưu ván sau. Lưu lỗi thì trả lại Vàng.
- Thao tác bị từ chối vẫn trả về ván hiện tại kèm lời nhắc, vì client vẽ lại bảng từ câu trả lời.
- `score` gửi 0 cho tới khi ván kết thúc: client chỉ thay `{num}` một lần.

| Trò | RPC | Luật có nguồn |
|---|---|---|
| Nông Trại | `getFarmMasterData`, `openUpWasteland`, `clearRock`, `addFarmMasterTimes`, `endFarmMaster` | Ô 7×7, thỏ ở góc dưới bên trái, không vào lại ô đã trồng. 3 Thuốc Nổ miễn phí, thêm 50 Vàng/lần |
| Cân Đá | `getWeightMasterData`, `addStoneToSteelyard`, `removeStoneFromSteelyard`, `addWeightMasterTimes`, `seeTheTrueWeight`, `endWeightMasterGame` | Tối đa 10 viên, có loại nặng cố định và loại ngẫu nhiên. 3 Xẻng miễn phí, thêm 20 Vàng; Nhìn Trộm 50 Vàng |
| Khối Ma Thuật | `getMagicCubeData`, `moveMagicCubeByClient`, `addmoveMagicCubeTimes`, `changeMagicCube`, `replaceMagicCube`, `endMagicCubeGame` | 15 lần di chuyển miễn phí, thêm 10 Vàng; Đổi màu 10 Vàng, Đổi ô 100 Vàng; mục tiêu 9 ô giữa cùng màu |

Khi bàn cân từ 2000 trở lên, client che số cuối, từ 2500 che hai số cuối. Server gửi số đã làm tròn xuống nên client bị sửa cũng không xem được.

## Xếp hạng, quà và shop

- `updateAnniversaryRank(1|2)` trả `onUpdateAnniRank` loại 1 (hôm nay) và 4 (tuần này, thứ hai đến chủ nhật). Bằng điểm thì ai đạt trước đứng trên.
- Các thẻ liên server (loại 2, 3, 5, 6) trả danh sách rỗng, quà bị từ chối, vì chỉ có một server.
- `getAnniversaryAward(1)`: quà hạng hôm qua, túi `5739`–`5743`. `getAnniversaryAwardFinal(1)`: quà hạng tuần trước, túi `5754`–`5758`. Chỉ nhận được trong ngày hoặc tuần kế tiếp, túi khóa.
- Sứ Giả Sinh Nhật (NPC `1944`, map 9, 3060/1200) bán Shop Chu Niên `112` bằng Điểm Chu Niên (tiền tệ 49). Ngày của NPC trong dữ liệu là năm 2018 nên server đưa vào danh sách NPC như NPC sự kiện, không sửa dữ liệu gốc.

## Cách làm tự đặt (chờ duyệt)

Dữ liệu gốc không có cách tính điểm. Mọi số dưới đây nằm trong `internal/domain/magicparty`:

- Mỗi điểm cuối ván đổi ra 1 Điểm Chu Niên.
- Nông Trại: 1 điểm mỗi ô đã trồng, tính cả ô xuất phát, tối đa 49. Có 8 Nham Thạch, không nằm sát thỏ lúc đầu. Thuốc Nổ dùng được cho đá ở xa.
- Cân Đá: mục tiêu 2600–3400. Sáu loại cố định 50, 100, 150, 200, 300, 400; năm loại ngẫu nhiên 1–100, 50–150, 100–300, 200–500, 1–600. Lệch 0 được 50 điểm, tới 10 được 40, tới 30 được 30, tới 60 được 20, tới 150 được 10, xa hơn được 5, bàn cân trống được 0. Nhìn Trộm có tác dụng tới khi đặt hoặc bỏ viên đá tiếp theo.
- Khối Ma Thuật: năm màu, mỗi màu 9 ô, xếp ngẫu nhiên. Số ô cùng màu nhiều nhất ở mặt giữa: 9 được 50 điểm, 8 được 40, 7 được 30, 6 được 20, 5 được 12, 4 được 8, ít hơn được 5.
- Quà xếp hạng cần nằm trong 10 hạng đầu và có ít nhất 60 điểm (ngày) hoặc 300 điểm (tuần).

## Mã và dữ liệu

- `internal/domain/magicparty` (luật), `internal/application/magicparty` (lưu, trừ Vàng, cộng điểm, quà), `internal/presentation/rtmp/handlers/magicparty` (RPC), `magic_party_repository.go`.
- Bảng `player.magic_party_games`, `player.magic_party_claims` và 5 hàm `player.magic_party_*`, migration `20261230061803_fix101_magic_party.sql`.
- Kết thúc ván: ghi điểm một lần trong DB rồi mới cộng Điểm Chu Niên; cộng lỗi thì mở lại ván.
- RPC mới vẫn ghi log (`quietMethods` chưa bật).
