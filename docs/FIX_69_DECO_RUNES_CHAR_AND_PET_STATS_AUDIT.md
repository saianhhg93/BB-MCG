# FIX_69 — Kiểm toán phù văn Hồn Khí của nhân vật và pet (2026-12-26)

## 1. Vì sao "Phù Văn Kháng Debuff Cam (Pet)" không hiện chỉ số
- Server vẫn tính đúng `+0.3`, nhưng gửi trong `finalDebuffResiRate`. **Cả Flash lẫn H5 đều không đọc trường này** (0 lần xuất hiện trong mã client), nên bảng không có gì để hiện.
- Khi vào trận, `encounter.go` cũng không chép Kháng Debuff cho pet, nên phù văn này thật sự không có tác dụng.
- `Phù Văn Sinh Mệnh (Pet)` chạy được vì `finalHp` là trường client có đọc.

**Cách sửa:** Kháng Debuff được cộng vào 6 dòng "Kháng …", Debuff Chính Xác vào 6 dòng "… chính xác", hiển thị `0.30` (không có `%`). Đây là **suy luận**: không client nào có dòng riêng cho hai chỉ số này, và 6 dòng đó là nơi duy nhất hiện được. Việc cộng chỉ làm trên gói gửi đi (`stats.ShowDebuffRates`), nên combat không tính hai lần.

## 2. Danh sách đầy đủ
`TBL_DECO_RUNE` có 1520 dòng = 19 loại × 4 phẩm × 10 cấp × 2 (`kind` 1 = người, 2 = pet). Người và pet có cùng giá trị. Đơn vị theo `DecoratePanel.updateDecoRuneProp`.

| propID | Loại | Lục Lv1 | Lam Lv1 | Tím Lv1 | Cam Lv1 | Cam Lv2 | Cam Lv10 | ID Cam Lv1 Người / Pet | Đơn vị |
|---|---|---|---|---|---|---|---|---|---|
| 1 | Sinh Mệnh | +187 | +375 | +750 | +1500 | +3000 | +15000 | 31 / 791 | số nguyên |
| 4 | Công VL | +47 | +93 | +187 | +375 | +750 | +3750 | 71 / 831 | số nguyên |
| 5 | Công MP | +37 | +75 | +150 | +300 | +600 | +3000 | 111 / 871 | số nguyên |
| 6 | Phòng VL | +150 | +300 | +600 | +1200 | +2400 | +12000 | 151 / 911 | số nguyên |
| 7 | Phòng MP | +150 | +300 | +600 | +1200 | +2400 | +12000 | 191 / 951 | số nguyên |
| 11 | Tốc Độ | +18 | +37 | +75 | +150 | +300 | +1500 | 231 / 991 | số nguyên |
| 8 | Chính Xác | +0.075 | +0.15 | +0.3 | +0.6 | +1.2 | +6 | 271 / 1031 | số lẻ, thô ÷10000, không có % |
| 9 | Né Tránh | +0.075 | +0.15 | +0.3 | +0.6 | +1.2 | +6 | 311 / 1071 | số lẻ, thô ÷10000, không có % |
| 13 | Bạo Kích | +0.0375 | +0.075 | +0.15 | +0.3 | +0.6 | +3 | 351 / 1111 | số lẻ, thô ÷10000, không có % |
| 31 | Kháng Bạo | +0.0375 | +0.075 | +0.15 | +0.3 | +0.6 | +3 | 391 / 1151 | số lẻ, thô ÷10000, không có % |
| 14 | Xuyên PN | +0.0312 | +0.0625 | +0.125 | +0.25 | +0.5 | +2.5 | 431 / 1191 | số lẻ, thô ÷10000, không có % |
| 61 | Kháng Xuyên | +0.0312 | +0.0625 | +0.125 | +0.25 | +0.5 | +2.5 | 471 / 1231 | số lẻ, thô ÷10000, không có % |
| 32 | Debuff Chính Xác | +0.0375 | +0.075 | +0.15 | +0.3 | +0.6 | +3 | 511 / 1271 | số lẻ, thô ÷10000, không có % |
| 58 | Kháng Debuff | +0.0375 | +0.075 | +0.15 | +0.3 | +0.6 | +3 | 551 / 1311 | số lẻ, thô ÷10000, không có % |
| 62 | Tăng Sát Thương VL | +0.06% | +0.12% | +0.25% | +0.5% | +1% | +5% | 591 / 1351 | số lẻ, thô ÷100, có % |
| 59 | Giảm Sát Thương VL | +0.06% | +0.12% | +0.25% | +0.5% | +1% | +5% | 631 / 1391 | số lẻ, thô ÷100, có % |
| 63 | Tăng Sát Thương MP | +0.06% | +0.12% | +0.25% | +0.5% | +1% | +5% | 671 / 1431 | số lẻ, thô ÷100, có % |
| 60 | Giảm Sát Thương MP | +0.06% | +0.12% | +0.25% | +0.5% | +1% | +5% | 711 / 1471 | số lẻ, thô ÷100, có % |
| 34 | Miễn Tử | +0.06% | +0.12% | +0.25% | +0.5% | +1% | +5% | 751 / 1511 | số lẻ, thô ÷100, có % |

## 3. Bảng kiểm toán
| Loại Phù Văn | Đối tượng | propID | Lv1 / Lv2 (Cam) | Trường UI Flash/H5 | Combat dùng? | Trước → Sau |
|---|---|---|---|---|---|---|
| Sinh Mệnh | Người | 1 | +1500 / +3000 | `finalHp` | Có | Đúng từ trước → giữ nguyên |
| Sinh Mệnh | Pet | 1 | +1500 / +3000 | `finalHp` | Có | Đúng từ trước → giữ nguyên |
| Công VL | Người | 4 | +375 / +750 | `finalAttack` | Có | Đúng từ trước → giữ nguyên |
| Công VL | Pet | 4 | +375 / +750 | `finalAttack` | Có | Đúng từ trước → giữ nguyên |
| Công MP | Người | 5 | +300 / +600 | `finalMAttack` | Có | Đúng từ trước → giữ nguyên |
| Công MP | Pet | 5 | +300 / +600 | `finalMAttack` | Có | Đúng từ trước → giữ nguyên |
| Phòng VL | Người | 6 | +1200 / +2400 | `finalDefence` | Có | Đúng từ trước → giữ nguyên |
| Phòng VL | Pet | 6 | +1200 / +2400 | `finalDefence` | Có | Đúng từ trước → giữ nguyên |
| Phòng MP | Người | 7 | +1200 / +2400 | `finalMDefence` | Có | Đúng từ trước → giữ nguyên |
| Phòng MP | Pet | 7 | +1200 / +2400 | `finalMDefence` | Có | Đúng từ trước → giữ nguyên |
| Tốc Độ | Người | 11 | +150 / +300 | `finalSpeed` | Có | Đúng từ trước → giữ nguyên |
| Tốc Độ | Pet | 11 | +150 / +300 | `finalSpeed` | Có | Đúng từ trước → giữ nguyên |
| Chính Xác | Người | 8 | +0.6 / +1.2 | `finalHit` | Có | Mất số lẻ (0.6 → 1; 0.075 → 0) → đúng số lẻ |
| Chính Xác | Pet | 8 | +0.6 / +1.2 | `finalHit` | Có | Mất số lẻ khi pet có kỹ năng bị động; combat làm tròn → đúng số lẻ |
| Né Tránh | Người | 9 | +0.6 / +1.2 | `finalDodge` | Có | Như Chính Xác → đúng số lẻ |
| Né Tránh | Pet | 9 | +0.6 / +1.2 | `finalDodge` | Có | Như Chính Xác → đúng số lẻ |
| Bạo Kích | Người | 13 | +0.3 / +0.6 | `finalCritical` | Có | Đúng từ trước → giữ nguyên |
| Bạo Kích | Pet | 13 | +0.3 / +0.6 | `finalCritical` | Có | Bị làm tròn khi pet có kỹ năng bị động → đúng số lẻ |
| Kháng Bạo | Người | 31 | +0.3 / +0.6 | `finalResiCritical` | Có | Đúng từ trước → giữ nguyên |
| Kháng Bạo | Pet | 31 | +0.3 / +0.6 | `finalResiCritical` | Có | Đúng từ trước → giữ nguyên |
| Xuyên PN | Người | 14 | +0.25 / +0.5 | `finalDefy` | Có | Chỉ xuyên phòng VL → xuyên cả VL và MP |
| Xuyên PN | Pet | 14 | +0.25 / +0.5 | `finalDefy` | Có | Như nhân vật → xuyên cả VL và MP |
| Kháng Xuyên | Người | 61 | +0.25 / +0.5 | `finalResiDefy` | Có | Đúng từ trước → giữ nguyên |
| Kháng Xuyên | Pet | 61 | +0.25 / +0.5 | `finalResiDefy` | Có | Đúng từ trước → giữ nguyên |
| Debuff Chính Xác | Người | 32 | +0.3 / +0.6 | 6 dòng "… chính xác" (`finalDizzy/Confusion/Sleep/Poison/Rage/Light`) | Có | Không hiện, combat không dùng → hiện 6 dòng, cộng tỉ lệ trúng debuff |
| Debuff Chính Xác | Pet | 32 | +0.3 / +0.6 | 6 dòng "… chính xác" (`finalDizzy/Confusion/Sleep/Poison/Rage/Light`) | Có | Như nhân vật → như nhân vật |
| Kháng Debuff | Người | 58 | +0.3 / +0.6 | 6 dòng "Kháng …" (`finalResiDizzy/…/Light`) | Có | Không hiện (combat có dùng) → hiện 6 dòng |
| Kháng Debuff | Pet | 58 | +0.3 / +0.6 | 6 dòng "Kháng …" (`finalResiDizzy/…/Light`) | Có | Không hiện, combat không dùng → hiện 6 dòng, giảm tỉ lệ dính debuff |
| Tăng Sát Thương VL | Người | 62 | +0.5% / +1% | `finalEnhPhyHurt` | Có | Đúng từ trước → giữ nguyên |
| Tăng Sát Thương VL | Pet | 62 | +0.5% / +1% | `finalEnhPhyHurt` | Có | Đúng từ trước → giữ nguyên |
| Giảm Sát Thương VL | Người | 59 | +0.5% / +1% | `finalPraDef` | Có | Hiện đúng nhưng combat tính thành xuyên phòng → giảm ST cuối |
| Giảm Sát Thương VL | Pet | 59 | +0.5% / +1% | `finalPraDef` | Có | Vào nhầm ô "Miễn Giảm VL" → đúng ô, giảm ST cuối |
| Tăng Sát Thương MP | Người | 63 | +0.5% / +1% | `finalEnhMagicHurt` | Có | Đúng từ trước → giữ nguyên |
| Tăng Sát Thương MP | Pet | 63 | +0.5% / +1% | `finalEnhMagicHurt` | Có | Đúng từ trước → giữ nguyên |
| Giảm Sát Thương MP | Người | 60 | +0.5% / +1% | `finalPraMagDef` | Có | Hiện đúng nhưng combat tính thành xuyên phòng → giảm ST cuối |
| Giảm Sát Thương MP | Pet | 60 | +0.5% / +1% | `finalPraMagDef` | Có | Vào nhầm ô "Miễn Giảm MP" → đúng ô, giảm ST cuối |
| Miễn Tử | Người | 34 | +0.5% / +1% | `finalRebornRate` | Có | Mất số lẻ (0.5 → 1; 0.06 → 0), combat không dùng → đúng số lẻ, cứu 1 lần/trận |
| Miễn Tử | Pet | 34 | +0.5% / +1% | `finalRebornRate` | Có | Có thể mất số lẻ, combat không dùng → như nhân vật |

## 4. Các lỗi đã sửa
| Mục | Lỗi | Sửa |
|---|---|---|
| (a) Số lẻ | Chính Xác, Né, Miễn Tử, Miễn Giảm của nhân vật là số nguyên; kỹ năng bị động của pet làm tròn lại các tỉ lệ | Giữ `float64` từ bảng phù văn tới combat |
| (b) Đúng ô | Pet đưa 59/60 vào ô 15/16; XPN từ kỹ năng/trang bị pet vào `finalPraDef`; kháng 20/23/30 của lông vũ pet bị bỏ | Mỗi `propID` về đúng ô client đọc |
| (c) Cộng đủ | Không có lỗi mới (đã sửa ở FIX_68) | Thêm test 8 phù văn cùng loại trên một Hồn Khí = `+2.4` |
| (d) Đẩy ngay | Gắn/tháo/thay đã đẩy đủ | Test `onInitViewProp` và `onRefreshPetProp` cho cả 19 loại |
| (e) Combat | Pet thiếu Kháng Debuff, Miễn Tử, Phá Kích; Debuff Chính Xác và Miễn Tử không được dùng; Giảm ST Cuối bị tính thành xuyên phòng | Xem mục 5 |

`runeUpLvl` (nuốt Exp) chỉ nâng viên đang nằm trong **ô nâng cấp của túi**, không nâng viên đang gắn. Vì vậy nâng cấp không đổi chỉ số; chỉ số đổi khi gắn viên đã nâng, và lúc đó được đẩy ngay.

Riêng khung Hồn Khí của client ghi đè khi có hai viên cùng loại, nên có thể hiện thiếu; server vẫn cộng đủ.

## 5. Công thức combat
- **Debuff:** tỉ lệ trúng = tỉ lệ kỹ năng + Debuff Chính Xác bên đánh − Kháng Debuff bên nhận (cộng cả buff). Buff có lợi không bị ảnh hưởng.
- **Xuyên phòng:** chỉ lấy XPN (`finalDefy`), dùng cho cả vật lý và ma pháp.
- **Giảm ST Cuối (59/60):** nhân thêm `1 − x%` sau Miễn Giảm, tối đa 75%. Mức tối đa này theo giới hạn Miễn Giảm đang có, client không quy định.
- **Miễn Tử:** đòn chí mạng (kể cả độc và phản đòn) có `Miễn Tử − Phá Kích của bên đánh` % gây 0 sát thương, tối đa 1 lần mỗi trận. Hiện chữ "Miễn Tử" qua trạng thái `reborn` có sẵn trên hai client.

## 6. Thay đổi người chơi sẽ thấy
- Ai nhiều Giảm ST Cuối sẽ **mất phần xuyên phòng tính nhầm** và trâu hơn.
- Pháp sư có XPN đánh đau hơn; Miễn Tử bắt đầu có tác dụng thật.
- Pet: phần Giảm ST Cuối chuyển từ dòng "Miễn Giảm" sang "Giảm STVL/STMP Cuối". Thay đổi này áp dụng cho mọi nguồn (hộ vệ, thiên phú, Chân Hồn, khắc ấn…).
- **Chính Xác, Né, Bạo Kích:** ô chính của cả hai client chỉ hiện phần nguyên (`CharactorPanel.as:5161-5163`, `PetManagerPanel.as:8899-8901`; H5 dùng `Math.trunc`). Phù văn `+0.6` vẫn được cộng và dùng khi đánh, nhưng số trên ô chỉ nhảy khi tổng vượt một đơn vị. Trước đây nhân vật thấy `+1` vì server làm tròn lên.

## 7. Kiểm tra
- `go vet ./...`, `go build`, `go test -p 4 -count=1 ./...` (156 gói) đạt; `-race -p 1` trên 12 gói có test: 0 data race. `handlers/rune` không có file test.
- Test mới: `rune_all_stats_fix69_test.go` (19 loại × người/pet × Flash/H5: gắn Lv1, thay Lv2, relog, tháo), hai file `rune_stats_fix69_test.go` (vào trận và công thức), `rate_decimals_fix69_test.go`.
- Gỡ thử 7 chỗ sửa, từng chỗ một: test đỏ cả 7.
- Test cũ phải đổi vì ghi lại hành vi sai: `effective_test`, `pet_guard_fix35_test`, `pet_stats_fix35_test`, `prs_pet_fix25_test`, `deco_bonus_fix68_test`, `equip_stats_test` (Miễn Tử 2.4 không còn làm tròn thành 2). `class_passive_fix63_e_test` chỉ đổi chữ ký hàm.
- Không đổi dữ liệu hay cấu trúc DB, nên không có seed hay migration.
- **Chưa thử trong game** trên Flash hoặc H5.
- Còn lại: `combat.Service.ExecuteAction` (đường đánh cũ, không qua `TurnProcessor`) chưa có Miễn Tử.
