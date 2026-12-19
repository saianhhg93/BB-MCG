# FIX_33 — Thời Hạn Vật Phẩm, Túi Tinh Linh, Pha Lê Ảo Năng, Mật Bảo, Hồn Khí, Túi Cánh & Kiểm Toán Cộng Stat (Flash + H5)

**Ngày:** 2026-12-19  
**Phạm vi:** 7 lỗi in-game trên cả **Flash Client** và **H5 Client** (kèm kiểm toán 5 mắt xích cho toàn bộ tính năng nâng cấp cộng stat nhân vật).

---

## 1. Hiện tượng

1. **Lỗi 1 — Vật phẩm có thời hạn hiện năm 1970 & mất sau 1 lần dùng:** `Tiêu Diêu Phù (7 ngày)` (`1515`) và các vật phẩm có thời hạn khác hiển thị `Hạn dùng đến: 7 giờ 0 phút ngày 1 tháng 1 năm 1970` (= Unix ms `0` / phút `10080` theo `UTC+7`) và bị xóa ngay sau 1 lần sử dụng.
2. **Lỗi 2 — Túi Tinh Linh mở ra vật phẩm rác:** Tại `Tinh Linh Thành (112, 162)`, các túi quà Tinh Linh bán bởi NPC `Sứ Giả Tinh Linh Thủ Hộ` (`1726`, Shop `96`) và các túi Tinh Linh cùng nhóm mở ra vật phẩm rác thay vì Tinh Linh tương ứng.
3. **Lỗi 3 — Pha Lê Ảo Năng (`ID 66`) không tác dụng lên chỉ số:** Kích hoạt, nâng cấp hoặc nạp năng lượng không làm thay đổi stat hiển thị trên nhân vật.
4. **Lỗi 4 — Không học được công thức Mật Bảo (`ID 51`):** Sử dụng cuộn công thức `5042..5107` không học được công thức chế tạo Mật Bảo.
5. **Lỗi 5 — Không trang bị được Hồn Khí Vương Tộc (`[Connection] method not found`):** Trên H5/Flash, mở tab `Hoàng Quan` và bấm `Trang bị` (hoặc tháo/ẩn/hiện) báo lỗi `method not found`.
6. **Lỗi 6 — Túi Cánh rơi nhầm cánh Pet & lệch phẩm chất (túi tím ra cánh cam):** Các túi cánh mở ra trang bị Pet (`kind=9`, `1280..1344`) thay vì cánh nhân vật (`kind=13`, `1675..1678`, `1911`) và túi tím bị đẩy thành màu cam.
7. **Lỗi 7 — Năng Lượng Tự Nhiên & kiểm toán đường ống cộng stat:** Một số tính năng nâng cấp không tăng stat ngay lập tức hoặc không phản ánh đủ vào bảng nhân vật/combat/relog.

---

## 2. Nguyên nhân gốc rễ

1. **Lỗi 1 (Thời hạn vật phẩm):**
   - `internal/presentation/rtmp/handlers/gamedata/{helpers,package_client}.go` ghi đè `recordData["t"] = templateData["t"]` (số phút như `10080` thay vì Unix ms hết hạn), khiến Flash/H5 hiểu thành `1970-01-01 07:00:10 UTC+7`.
   - Đường tạo vật phẩm không phải trang bị (`AddItemWithBindAndColor`, `AddItemToSlot`, `create_at_slot.go`) không khởi tạo `Properties["t"]`.
   - Logic dùng `Tiêu Diêu Phù` / vé dịch chuyển gọi `ConsumeItemByTemplateIDs`, xóa thẳng vật phẩm có hạn (`stack_max=1`, `t>0`) ngay lần dùng đầu tiên.
2. **Lỗi 2 (Túi Tinh Linh):**
   - `15` túi Tinh Linh trong `data.data_tbl_item_award` đang chứa loot rác (`517` dòng cũ; riêng `4030` trỏ nhầm Pet `254` thay vì Tinh Linh `11`).
   - `internal/application/item/effect_award.go` thiếu nhánh `awardTypeFairy = 86` gọi `fairyService.Adopt`.
3. **Lỗi 3 (Pha Lê Ảo Năng):**
   - `internal/domain/character/view_properties.go:59` ghi đè `props["finalCritical"] = base.Critical`, làm mất phần lẻ `FinalCritical` từ slot 7.
   - `internal/domain/character/effective.go` bỏ qua `FinalCritical` / `FinalCriticalDamage` / `FinalDefy`.
   - `internal/application/statfeature/magic_crystal.go` không đưa slot 7 (`statType == 13`) qua `bonuses.AddFinal(13, bonus)`.
   - `handlers/magiccrystal/actions.go` không đẩy `SendStatRefreshUPP` + `SendInitViewProp` sau khi nâng cấp/nạp.
4. **Lỗi 4 (Mật Bảo `ID 51`):**
   - Flash/H5 học công thức qua cuộn `5042..5107` (`type=516`, `recipeID = tid - 5041`), nhưng `handlers/item/use_books.go` lại đi vào `LearnRecipeSkillByFormulaName` và từ chối.
   - `handlers/mysterytreasure/make_actions.go` thiếu push cập nhật slot nguyên liệu đã tiêu, `updateMysTreBag`, `updateMysTreBook`, `updateMysTreMakeData`, `updateMysTreMakeTimes`, và `pushStatRefresh` khi mở khóa `BookFirst`.
5. **Lỗi 5 (Hồn Khí Vương Tộc):**
   - `internal/presentation/rtmp/handlers/dress/` thiếu đăng ký 4 Responder RPC: `equipDecoShow`, `equipOffDecoShow`, `hideDecoShow`, `showDecoShow`.
6. **Lỗi 6 (Túi Cánh & màu phẩm chất):**
   - `effect_gift_box.go` và seed `data_tbl_item_award` trỏ nhầm cánh Pet (`kind=9`, `1280..1344`) và dùng `quality` 1-based (`16` cho Tím thay vì `11`).
   - `display_contract.go` trừ 1 khỏi `colorCode` của cánh `kind=13` dù quy ước cánh là 0-based (`0..4`).
7. **Lỗi 7 (Kiểm toán 5 mắt xích cộng stat):**
   - `data.data_tbl_stat_feature` thiếu 4 dòng catalog: `pra_buff`, `mystery_treasure`, `deco_hole`, `events_phase6c`.
   - `explorer_medal` chỉ đọc 1 dòng `id` hiện tại thay vì cộng dồn `1..id`.
   - `medal` đọc sai key thay vì `bag["2001".."2005"]` + `charBuff.t` chia `100.0`.
   - `mystery_treasure` (`mysBook`) và `deco_hole` (phù văn nhân vật `Type==1`) chưa được tổng hợp vào stat nhân vật.
   - `combat/encounter.go` chưa gọi `ApplyCharacterElementState(ctx, char)` trước khi sao chép stat vào trận.
   - `handlers/prabuff/actions.go` chưa đẩy `SendStatRefreshUPP` + `SendInitViewProp` sau `addPracticeExp`.
   - Lưu ý xác minh từ client: **`astrology` (`ID 28` — *Sức Mạnh Tự Nhiên / Chiêm Tinh*)** là hệ thống tiền tệ (`npPnt` cho Tiến Hóa Pet), không trực tiếp cộng stat nhân vật; phần tăng stat thuộc **`pra_buff` (`ID 24` — *Ma Pháp Bí Trận*)**.

---

## 3. Giải pháp

### Code & Wiring
- **Lỗi 1:** Tạo [expiry.go](file:///d:/MCG/internal/application/item/expiry.go) (`ComputeTemplateExpiryValue`, `ParseInstanceExpiryMs`, `IsTimedReusableItem`, `ResolveItemExpiryMs`, `populateItemProperties`, `UseOrConsumePreferredItem`). Sửa `display_contract.go`, `service.go`, `create_at_slot.go`, `handlers/gamedata/{helpers,package_client}.go`, `handlers/item/{friend_items,radar,transport}.go`, và test `helpers_test.go`.
- **Lỗi 2 & 6:** Thêm `awardTypeFairy = 86` + `FairyGranter` trong `effect_award.go`, `GrantedFairies` trong `effect.go`, emit `onAddFairy` trong `reward_callbacks.go`, wire `itemService.SetFairyGranter(fairyService)` ở `cmd/gameserver/main.go`. Xóa cánh Pet `1280..1344` khỏi `effect_gift_box.go`; giữ 0-based `color`/`colorCode` (`0..4`) cho `kind=13` trong `display_contract.go` và `service.go`.
- **Lỗi 4:** Tạo [learn.go](file:///d:/MCG/internal/application/mysterytreasure/learn.go) (`LearnRecipe`, `UnlearnRecipe`, `ErrRecipeAlreadyLearned`, `advanceSkillPoints`). Cập nhật `make.go`, `handlers/item/{handler,use_books}.go`, `handlers/mysterytreasure/{handler,make_actions}.go`, và wire 2 chiều tại `cmd/gameserver/main.go`.
- **Lỗi 5:** Thêm `EquipDecoShow`, `EquipOffDecoShow`, `HideDecoShow`, `ShowDecoShow` trong `internal/application/dress/deco_show.go` và đăng ký 4 Responder RPC tương ứng tại `handlers/dress/{deco_show,handler}.go` (không chặn trong `ws_notify_rpcs.go`).
- **Lỗi 3 & 7:** Sửa `domain/character/view_properties.go` (giữ kiểu `int` khi bằng `base.Critical`, trả `float64` khi có phần lẻ), `domain/character/effective.go` (fallback `Critical` khi `FinalCritical==0`, cộng gộp `FinalPraDef+FinalDefy` vào `PropDefy`, giữ nguyên `PropPhysDmgCut`/`PropMagDmgCut` theo hợp đồng test cũ), `statfeature/magic_crystal.go` (`AddFinal(13, bonus)`), `statfeature/character.go` + [mys_rune_bonus.go](file:///d:/MCG/internal/application/statfeature/mys_rune_bonus.go), `combat/encounter.go` (`ApplyCharacterElementState`), và push `SendStatRefreshUPP`/`SendInitViewProp` ở `handlers/magiccrystal` & `handlers/prabuff` (wire qua `cmd/gameserver/main.go`).

### Seed SQL Idempotent
- Áp dụng [zzz_fix32_wing_light_bag_loot.sql](file:///d:/MCG/supabase/seeds/zzz_fix32_wing_light_bag_loot.sql) và [zzz_fix33_fairy_wing_boxes_and_stat_features.sql](file:///d:/MCG/supabase/seeds/zzz_fix33_fairy_wing_boxes_and_stat_features.sql) (2 lần liên tiếp, `ON_ERROR_STOP=1`).
- Thay `517` dòng loot sai bằng `41` dòng chuẩn (`15` túi Tinh Linh `type=86` + `11` túi Cánh nhân vật `type=19, kind=13` + `3859` từ `FIX_32`) và thêm `4` dòng `data.data_tbl_stat_feature` (`pra_buff`, `mystery_treasure`, `deco_hole`, `events_phase6c`).

### Bảng 15 Túi Tinh Linh đã sửa (`type = 86`)
| `item_id` | Tên túi | `award_id` | Tinh Linh nhận |
|---:|---|---:|---|
| `3393` | Túi Quà Thiên Sứ Poli | `1` | Thiên Sứ Poli |
| `3394` | Túi Quà Rocky | `2` | Rocky |
| `3395` | Túi Quà Băng Nữ Koura | `3` | Băng Nữ Koura |
| `3396` | Túi Quà Puca | `4` | Puca |
| `3397` | Túi Quà Rồng Xanh Abu | `5` | Rồng Xanh Abu |
| `3398` | Túi Quà Yêu Tinh Nicole | `6` | Yêu Tinh Nicole |
| `3609` | Túi Quà Miya | `7` | Tuần Lộc Miya |
| `3817` | Túi Quà Thần Tiên | `8` | Thiên Sứ Bụt |
| `3818` | Túi Quà Minions | `9` | Minions |
| `4010` | Túi Quà Tinh Linh Casper | `10` | Casper |
| `4030` | Túi Quà Tinh Linh Thần Chết | `11` | Thần Chết |
| `6609` | Túi Quà Hàn Sương Băng Long | `12` | Hàn Sương Băng Long |
| `6610` | Túi Quà U Minh Độc Phượng | `13` | U Độc Minh Phượng |
| `6611` | Túi Quà Thiên Sứ Thánh Quang | `14` | Thánh Quang Thiên Sứ |
| `7242` | Túi Cặp Ma Thuật | `17` | Cặp Ma Lực |

### Bảng 12 Túi Cánh Nhân Vật (`type = 19`, `kind = 13`, `quality` 0-based)
| `item_id` | Tên túi | Cánh nhận (`award_id`) | `quality` | Phẩm chất |
|---:|---|---|---:|---|
| `2829` | Túi Quà Cánh Sơ Cấp | `1675, 1676, 1677, 1678` (25% mỗi cái) | `0` | Trắng |
| `2840` | Túi Quà Cánh Bích Không | `1678` ×4 | `6` | Lam |
| `3000` | Túi Quà Cánh Ác Ma | `1677` | `0` | Trắng |
| `3376` | Túi Quà Cánh Xanh Dương | chọn 1: `1676 / 1677 / 1678` | `6` | Lam |
| `3377` | Túi Quà Cánh Tím | chọn 1: `1676 / 1677 / 1678` | `11` | Tím |
| `3502` | Túi Quà Cánh Cao Cấp | `1675, 1676, 1677, 1678` (25% mỗi cái) | `6` | Lam |
| `3846` | Túi Quà Cánh Cam | chọn 1: `1676 / 1677 / 1678` | `16` | Cam |
| `3859` | Túi Quà Cánh Ánh Sáng Trắng (`FIX_32`) | `1675` | `0` | Trắng |
| `4085` | Túi Quà Tranh Bá Cánh | `1675, 1676, 1677, 1678` (25% mỗi cái) | `0` | Trắng |
| `4606` | Túi Quà Cánh Chiến Thần Hoàng Kim | `1911` | `16` | Cam |
| `5032` | Túi Quà Cánh Ánh Sáng Lục | `1675` | `1` | Lục |
| `5033` | Túi Quà Cánh Ánh Sáng Lam | `1675` | `6` | Lam |

### Bảng Kiểm Toán 5 Mắt Xích Cộng Stat (Lỗi 7)
| Tính năng | `feature_key` | `bonus_ready` | Provider Wired | Unit/Formula | Push `onUPP` | Relog/Combat | Trạng thái |
|---|---|---:|---|---|---|---|---|
| Pha Lê Ảo Năng (`ID 66`) | `magic_crystal` | `1` | Có (`statfeature`) | **Đã sửa** slot 7 `AddFinal(13)` + `view_properties`/`effective.go` | **Đã sửa** | OK | **Đã sửa** |
| Sức Mạnh Tự Nhiên (`ID 28`) | `magic_array` | `1` | Chỉ tiền tệ `npPnt` | Tiền tệ tiến hóa Pet | `onAddMoney` | OK | OK (không cộng stat) |
| Ma Pháp Bí Trận (`ID 24`) | `pra_buff` | `1` (**mới**) | Có (`statfeature`) | OK | **Đã sửa** | OK | **Đã sửa** |
| Hắc Diệu Thạch (`ID 57`) | `heiyaoshi` | `1` | Có | OK | Có | OK | OK |
| Chiến Linh (`ID 61`) | `war_sprite` | `1` | Có | OK | Có | OK | OK |
| Ma Vật Tâm (`ID 64`) | `monster_heart` | `1` | Có | OK | Có | OK | OK |
| Ấn Thạch (`ID 39`) | `stone_seal` | `1` | Có | OK | Follow-up live push | OK | OK (lưu/relog/combat chuẩn) |
| Tinh Bàn (`ID 2`) | `stars` | `1` | Có | OK | Có | OK | OK |
| Mật Bảo (`ID 51`) | `mystery_treasure` | `1` (**mới**) | **Đã sửa** (`applyMysteryTreasureBonus`) | **Đã sửa** (`mysBook`) | **Đã sửa** (`BookFirst`) | OK | **Đã sửa** |
| Đồ Giám Ma Ấn (`ID 82`) | `events_phase6c` | `1` (**mới**) | Có (`mytc` suit) | OK | Follow-up live push | OK | OK (đã có DB row) |
| Huy Chương Thám Hiểm (`ID 72`) | `explorer_medal` | `1` | Có | **Đã sửa** cộng dồn `1..id` | Follow-up live push | OK | **Đã sửa** |
| Huy Chương Thánh Giả (`ID 26`) | `medal` | `1` | Có | **Đã sửa** `bag["2001".."2005"]` + `charBuff.t / 100` | Follow-up live push | OK | **Đã sửa** |
| Luyện Hồn (`soultrain`) | `soul` | `1` | Có | OK | Có | OK | OK |
| Danh Hiệu (`title`) | — | — | Có | OK | Follow-up live push | OK | OK |
| Thời Trang / Hồn Khí / Phù Văn | `deco_hole` | `1` (**mới**) | **Đã sửa** (`applyDecoRuneBonus` `Type==1`) | **Đã sửa** | **Đã sửa** (equip/hide/show) | OK | **Đã sửa** |
| Nguyên Tố (`element`) | — | — | Có | OK | Có | **Đã sửa** (`encounter.go`) | **Đã sửa** |

---

## 4. Cách kiểm tra

- **Unit test mới (Flash & H5):**
  - `internal/application/item/expiry_fix33_test.go` — hạn dùng `now + 7 ngày`, tái sử dụng không mất.
  - `internal/application/item/fairy_wing_fix33_test.go` — `awardTypeFairy = 86` + màu cánh 0-based.
  - `internal/application/mysterytreasure/learn_fix33_test.go` — học công thức, chặn trùng, tăng `skiLvl`/`skiPt`.
  - `internal/presentation/rtmp/handlers/dress/deco_equip_fix33_test.go` — `equipDecoShow`/`equipOffDecoShow`/`hideDecoShow`/`showDecoShow`.
  - `internal/application/statfeature/stats_audit_fix33_test.go` — `MagicCrystal` slot 7, `ExplorerMedal` cộng dồn `1..id`, `Medal` `bag[2001]/100`, `MysteryTreasure`, `DecoRune`.
- **Quality Gate:**
  - `git diff --unified=0 -- "*.go"` → `0` inline comment mới.
  - `GOARCH=amd64 go vet ./...` → `exit 0`.
  - `GOARCH=amd64 go build -o bin/gameserver.exe ./cmd/gameserver` → `exit 0`.
  - `GOARCH=amd64 go test -p 4 -count=1 ./...` → PASS toàn repo (gồm `onlinecompat/handler_test.go`; xem `logs/build_test_fix33_20261219.log`).
  - `CGO_ENABLED=1 GOARCH=amd64 go test -race -p 1 -count=1` trên `12` package đã chạm → `0` data race.
- **Database & Docker Live Verify:**
  - Seed `zzz_fix32_wing_light_bag_loot.sql` và `zzz_fix33_fairy_wing_boxes_and_stat_features.sql` chạy 2 lần liên tiếp `exit 0` (idempotent).
  - Xác nhận DB: `15/15` túi Tinh Linh `type=86`, `12/12` túi Cánh `type=19, kind=13`, `21/21` dòng `data_tbl_stat_feature` `enable=1, bonus_ready=1`, `1515` (`t=10080, stack_max=1`), `1036` (`t=-1, stack_max=99999`).
  - `docker compose -f docker/docker-compose.yml up -d --build mcgame-server` → `Up`, nạp `92` bảng / `179,291` bản ghi, `0` panic / duplicate RPC.
- **Lưu ý dữ liệu cũ trên nhân vật test:** Các vật phẩm có thời hạn (như `Tiêu Diêu Phù (7 ngày)`) đã mua trước `FIX_33` cần mua lại để có `Properties["t"]` mới (Unix ms); các túi Tinh Linh / túi Cánh đã mở trước khi chạy seed không tự thu hồi đồ cũ — mở túi mới để nhận đúng Tinh Linh / cánh nhân vật đúng phẩm chất.
