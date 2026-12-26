# `FIX_68`: Chỉ số Hồn Khí và Phù văn Pet cho pet đang ra trận

**Ngày thực hiện:** 2026-12-26
**Trạng thái:** Test, vet, race, build đạt; `mcgame-server` đã rebuild. Chưa thử trong game.

## 1. Nguyên nhân

- Chỉ số cấp lỗ Hồn Khí chỉ cộng cho nhân vật; pet không nhận gì.
- Phù văn Pet cộng cho **mọi** pet, kể cả pet nghỉ, và không đẩy chỉ số pet khi gắn hoặc gỡ.
- Đổi pet không tính lại và không đẩy chỉ số của hai pet liên quan.

Lỗi khác tìm thấy trên cùng luồng:

- **HP ảo của nhân vật.** `activeFlag.r` là cờ "ô phù văn đã mở" (`1`). Khi vị trí chưa gắn viên nào, code đọc cờ này thành phù văn ID 1 (+187 HP mỗi ô). Lỗ Lv50 mở đủ 16 ô được thêm 2992 HP, rồi mất ngay khi gắn viên đầu tiên.
- Phù văn dạng tỉ lệ (chí mạng, Miễn Tử…) bị bỏ qua hoàn toàn, ở cả nhân vật lẫn pet.
- Hình dạng Hồn Khí đã kích hoạt có chỉ số nhưng chưa cộng cho ai.

## 2. Quy tắc

| Nguồn | Nhân vật | Pet đang Đấu | Căn cứ |
|---|---|---|---|
| Cấp lỗ (`TBL_DECO_HOLE`) | 100% | 100% | `targetType=3` ở cả 204 dòng |
| Hình dạng đã kích hoạt (`TBL_DECO_SHOW`) | 100% | 100% | `targetType=3` ở cả 20 dòng |
| Phù văn `kind=1` | Có | Không | `TBL_DECO_RUNE`, `TipDecoRune` |
| Phù văn `kind=2` | Không | Có | như trên |
| Mật Bảo (`TBL_MYSTRE`) | Có | Không | Bảng không có cột đối tượng |
| Bộ và liên kết bộ | Không | Không | Không có bảng chỉ số |

- `targetType` theo quy ước của `TBL_BUFF`: 1 người, 2 pet, 3 cả hai. Client không có hệ số riêng cho pet.
- Thánh Quang Lv50: HP +7500, Vật Lý +1875, Ma Pháp +1500, Tốc +750 cho mỗi bên.
- Đơn vị phù văn theo `DecoratePanel.updateDecoRuneProp`: thuộc tính 1, 4–7, 11 là điểm; 8, 9, 13, 14, 31, 32, 58, 61 chia 10000; 34, 59, 60, 62, 63, 71 chia 100.
- ID phù văn nằm ở `r1..r16` (`DecoratePanel.as:5211-5235`), không nằm trong `activeFlag.r`.
- Chỉ pet ở trạng thái Đấu (1) nhận. Pet Theo và Nghỉ không nhận.

## 3. Thay đổi

- `statfeature/deco_bonus.go` (mới): một nơi tính Hồn Khí cho cả nhân vật và pet; `mys_rune_bonus.go` chỉ còn Mật Bảo.
- `application/pet/state_change.go`, `handlers/pet/state_change.go` (mới, tách từ file cũ): đổi trạng thái thì tính lại và đẩy cả pet cũ và pet mới.
- `rtmp/utils/pet_soul_push.go`: `SendActivePetStats`, gọi từ `handlers/dress` và `handlers/rune`.
- `application/combat/service.go`, `handlers/combat/pet_state_callback.go`: pet gọi vào giữa trận có chỉ số ngay.
- `application/pet/duel_team.go`: pet đấu trường được tính như đang ra trận.
- `application/dress/deco_suit.go`: `actArr` liệt kê hình dạng đã kích hoạt.

Callback, giống nhau ở Flash và H5:

| Đối tượng | Callback |
|---|---|
| Nhân vật | `SendStatRefreshUPP`, `onInitViewProp` |
| Pet | `onUpdatePet` (`currentHp`, `currentMp`), `onRefreshPetProp` (khối chỉ số) |

Các RPC đẩy ngay: `addDecoHoleLevel`, `addDecoHoleLevelTenTimes`, `runeSet`, `runeRemove`, `activeDecoShow`, `updateActiveDecoShow`, `changePetState`. `runeUpLvl` chỉ nâng viên trong ô nâng cấp của túi, không đổi chỉ số viên đang gắn.

Không đổi dữ liệu DB, không có migration hay seed.

## 4. Thay đổi người chơi có thể nhận ra

- Pet nghỉ và pet đi theo mất chỉ số Phù văn Pet mà trước đây được cộng nhầm.
- Nhân vật mở ô nhưng chưa gắn phù văn sẽ giảm HP, do bỏ phần HP ảo.
- Pet rời trạng thái Đấu có HP tối đa thấp hơn, nên HP hiện tại bị giới hạn theo mức mới.

## 5. Kiểm chứng

- `statfeature/deco_bonus_fix68_test.go`: cấp lỗ, hình dạng, đủ 19 thuộc tính phù văn so với bảng của client.
- `handlers/dress/deco_pet_stats_fix68_test.go`: cường hóa đến Lv50, gắn và gỡ phù văn, relog qua `PlayerCache`, kích hoạt hình dạng, trên Flash và H5.
- `handlers/pet/deco_switch_fix68_test.go`: pet A nghỉ, pet B ra trận, trên Flash và H5.
- `application/combat/deco_pet_fix68_test.go`: pet vào trận từ đầu và pet gọi vào giữa trận.
- Phá code bốn cách (bỏ thưởng pet, cộng cho mọi pet, bỏ đẩy chỉ số, bỏ trạng thái pet gọi vào) thì test đều đỏ.
