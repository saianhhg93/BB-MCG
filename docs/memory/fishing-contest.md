# Thi Câu Cá (`FIX_91`)

Chủ nhật 14:00–15:00 (ICT), kênh 1, map `102`. NPC `1572` (map 9) đăng ký, NPC `1595` (map 102) là quầy: cửa hàng `90`, đổi cá, xem hạng, rời nơi thi.

## Mã nguồn

- `internal/domain/fishing/contest.go`: lịch, mã vật phẩm/NPC/buff, điểm từng loại cá, hạn nhận thưởng.
- `internal/application/fishing/`: `service.go` (đăng ký, đổi cá), `cast.go` (điều kiện câu, kết quả, rương), `catch.go` (tỉ lệ), `extras.go` (Đàn Cá Hoàng Kim, rương), `shop.go` (cửa hàng 90), `prize.go` (chốt hạng, thưởng).
- `internal/presentation/rtmp/handlers/fishing/`: menu, lượt câu, vòng đời chạy theo `LifecycleScheduler` (30 giây một nhịp).
- `internal/application/item/effect_fishing_contest.go`: dùng mồi, Đèn Thần và vật phẩm đặc biệt. `internal/application/shop/fishing_contest.go`: chặn mua đồ thi ở mọi đường khác.
- DB: bảng `player.fishing_contest_entries`, các hàm `player.fishing_*`, `player.grant_timed_title`.

## Luật có nguồn

- Cấp 50 trở lên, đã học Câu Cá. Cần câu `1697` và mồi cấp 1 miễn phí; mồi 2–5 giá 30/80/160/200 điểm. Đồ thi có hạn 1 giờ.
- Mồi phải đúng cấp đàn cá (`1573`–`1577`). Cá `2972`–`2976` đổi 1/5/10/18/28 điểm. Mồi hiệu lực 5 phút, Đèn Thần 3 phút và chỉ ra vật phẩm đặc biệt.
- Bằng điểm thì ai đạt trước xếp trên. Ba hạng đầu có danh hiệu `142`/`143`/`144`, thành tựu `6060`/`6059`/`6058`; nhận bù trong 7 ngày.
- Rương `1605` tốn 10 điểm. Đàn Cá Hoàng Kim `1635` không cần mồi, cần tổng điểm trên 150, có số lượng giới hạn.

## Số tự đặt (không tìm thấy nguồn)

| Mục | Giá trị |
|---|---|
| Thời gian câu | Cấp 1–5: 18/19/20/21/22 giây; Hoàng Kim 15 giây; không tốn hoạt lực, không tăng độ thuần thục |
| Tỉ lệ đàn cấp 1 | cấp 1 70%, cấp 2 12%, cấp 3 3%, đặc biệt 6%, trượt 9% |
| Tỉ lệ đàn cấp 2–4 | đúng cấp 75%, thấp hơn 1 cấp 10%, cao hơn 1 cấp 4%, đặc biệt 6%, trượt 5% |
| Tỉ lệ đàn cấp 5 | cấp 5 79%, cấp 4 10%, đặc biệt 6%, trượt 5% |
| Vật phẩm đặc biệt | Cá Mập 35, Piranha 35, Rùa Nika 9, Mỹ Nhân Ngư 8, Cua Yêu 8, Đèn Thần 5 |
| Hoàng Kim | Phút 10/20/30/40/50, mỗi lần 4 phút, 20 con, tối đa 3 con/người; cá cấp 4 40%, cấp 5 60% |
| Rương | 5 rương ở phút 5/15/25/35/45/55; cá cấp 3 50%, cấp 4 30%, cấp 5 20% |
| Piranha, Cá Mập | cấp × 500 EXP; cấp × 100 bạc khóa |
| Thưởng hạng 1/2/3 | EXP cấp × 10000/6000/3000; bạc khóa cấp × 3000/2000/1000; danh hiệu 7 ngày kể từ lúc nhận |
| Đồ miễn phí | Một cần câu còn hạn; giữ tối đa 5 mồi cấp 1 |

## Điều cần nhớ

- Có hai loại điểm: tổng điểm thi trong bảng (chỉ tăng, dùng xếp hạng) và `FishingPoint` (ví để mua mồi, mở rương; còn dư thì giữ sang tuần sau).
- Không ghi nhân vật trong goroutine của lượt câu; chỉ thêm vật phẩm qua `Ledger`. Mọi lần đổi điểm đều giữ `LockCharacter`.
- Chốt hạng chỉ một lần mỗi mùa. Đổi cá đến sau lúc chốt bị từ chối và hoàn lại cá.
- Map `102` chỉ có người trong giờ thi: ngoài giờ, mỗi nhịp lịch đưa người còn ở đó về map 9.
- Mỹ Nhân Ngư và Cua Yêu (biến thân 1 giờ) chưa có hiệu ứng vì server chưa hỗ trợ biến thân; dùng thì báo và giữ lại vật phẩm.
- Mồi thường (`2391`–`2399`) vẫn cho bạc và EXP như cũ.
- RPC liên quan vẫn ghi log (chưa thêm vào `quietMethods`).
