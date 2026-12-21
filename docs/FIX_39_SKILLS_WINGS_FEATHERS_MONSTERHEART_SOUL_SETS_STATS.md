# FIX_39 — Tăng Cấp Skill, Chỉ Số Cánh & Lông Vũ, Túi Pet, Ma Tâm, Đổi Linh Hồn, Set Trác Việt, Hồn Khí, Mật Bảo & Tổng Kiểm Toán Stat (Flash + H5)

**Ngày:** 2026-12-21  
**Phạm vi:** 8 lỗi in-game + Tổng kiểm toán đường ống cộng stat nhân vật & Pet trên cả **Flash Client** và **H5 Client**.

---

## 1. Hiện tượng

1. **Lỗi 1 — Đã lên `Tông Sư` nhưng không tăng được cấp skill nhân vật:** Nhân vật `Tông Sư Hiệp Sĩ` cấp `158` đã thăng bậc nghề nhưng không nâng cấp được skill; không có cập nhật `onUPP`/`onInitViewProp` khi nâng skill bị động và thiếu RPC `skillLearn` cho NPC Skill Trainer (`SkillLearningPanel.as`).
2. **Lỗi 2 — Sai chỉ số Cánh gốc, Cánh Ánh Sáng, Cấp 10 & 10 Sao:** `Cánh Ánh Sáng` (`1675`) bị giảm 50% thay vì ~10%; `Tái thiết lập` không theo bảng `EQUIPT_QUALITY` (`2.3..3.5` cho Cam); `Tiến hóa` (`newWingAdvanced`) không scale `mainPropNum1/2` & `propNum1/2` theo `WING_PRO_TOTAL_ADD` (`+3%..+99%`); `Tẩy thuộc tính khóa` (`changeWingBind`) ghi số flat thay vì `%` (`0..21%`); và `equip_stats.go` cộng `bindMainPropNum1/2` của cánh dạng flat thay vì `%`.
3. **Lỗi 3 — Lông Vũ khảm vào cánh không tăng stat nhân vật & Pet:** Khảm lông vũ vào lỗ lẻ (`t1,t3,t5,t7,t9` — Người) và lỗ chẵn (`t2,t4,t6,t8,t10` — Pet) không cộng vào chỉ số nhân vật/Pet và không đẩy `onUPP`/`onInitViewProp`.
4. **Lỗi 4 — `Error #2044 / #2095` khi mở túi pet trên Flash:** Các nhánh `onDelCharactorSlot` thiếu guard `sid > 0`, `itemMultitoSel` truyền `int64` thô, và `UseMultiItem` không gọi `sendEffectCallbacks` & gửi `slotID` thô vào `onDelCharactorSlot`.
5. **Lỗi 5 — Ma Tâm (`ID 64`) 1 chìa khảm hết lỗ & kiểm tra stat:** `SetSlot` chỉ kiểm tra `BagContains` mà không trừ số lượng khỏi túi Ma Tâm; `RemoveSlot` không hoàn trả; thiếu lock chống race; `pushViewProps` chỉ gọi `onInitViewProp` mà thiếu `SendStatRefreshUPP`.
6. **Lỗi 6 — Đổi Linh Hồn (`changeSoul`) sai logic, vượt trần `[min, max]` và không tăng stat:** `templateMaxPropNum` fallback cứng `10` làm `Xuyên Phòng Ngự` nhảy lên `9%` (trần chuẩn `6%`); `changeSoulRollPropType` random chung `1..8` không phân nhóm Công/Thủ; `changeSoulPartial` đảo ngược field response (`apn`/`apropnum`/`apro`) và thiếu `SendStatRefreshUPP`; `ApplyActivePropBonus` map `ActivePropReduceHurt1/2` sang `finalPraDef/finalPraMagDef` thay vì `finalReduceHurt1/2`, còn `aggregateActiveSetStats` bỏ qua linh hồn trên trang bị có `active_equip_id = 0`.
7. **Lỗi 7 — Kiểm chứng & khóa 5 mốc Set chữ ký `Trác Việt`:** Xác nhận 5 mốc Công (VL & MP) / HP (`+2/+10`, `+5/+10`, `+8/+16`, `+15/+30`, `+20/+40`) theo Hình 6.
8. **Lỗi 8 — Hồn Khí chỉ nâng cấp 1 lần & học công thức Mật Bảo:** `DecoHoleService` thiếu `charLocks`, `decodeDecoHoleState` bỏ sót `Cid` & `intFromAny` chưa hỗ trợ `json.Number`/`string`; `use_books.go` chặn `rollbackBookUse` cho Mật Bảo nếu `skillService == nil`, và `mysterytreasure/learn.go` không rollback `st.LearnedRec` khi `Save` lỗi.
9. **Tổng Kiểm Toán Stat (Bảng `Nhân vật` + `Chi tiết`):** `PropRebornRate` (Miễn Tử) thiếu nhánh `addFloatBonus` nên mọi bonus float (Lông Vũ Miễn Tử, v.v.) bị rơi về `0`; `PropReduceHurt1`/`PropReduceHurt2` chưa có semantic key riêng; `applyHeiyaoshiBonus` chỉ đọc `"Buff"` hoa mà chưa fallback `"buff"`.

---

## 2. Nguyên nhân gốc rễ & Bảng đối chiếu chi tiết

### 2.1. Lỗi 2 — Bảng chỉ số Cánh `Trước → Sau`

| Loại cánh / Mốc | Trước (`FIX_38`) | Sau (`FIX_39`) | Đối chiếu Hình 2 / Hình 3 |
|---|---|---|---|
| **Cánh Thiên Sứ / Ác Ma / Bích Không / Chiến Thần** (`1676..1678, 1911`) base | `300 / 1100 / 2300 / 2300`, bind `6` | `300 / 1100 / 2300 / 2300`, bind `6` | Giữ nguyên chuẩn DB |
| **Cánh Cam gốc `0*` Max (`×3.5`)** — `1676..1678` | Roll `[base, 1.5*base+4]` (sai ~3×) | **Tốc độ `1050` \| HP `3850` \| Phòng VL `8050` \| Phòng MP `8050` \| Khóa `21%`** | Khớp **100% Hình 2** |
| **Cánh Ánh Sáng (`1675`)** base & Cam `0*` Max (`×3.5`) | Base `150/550/1150/1150` (`-50%`) | Base **`270 / 990 / 2070 / 2070`**, Max **`945 / 3465 / 7245 / 7245`**, Khóa **`21%`** | Đúng chuẩn **`-10%`** |
| **Cánh Thiên Sứ `[Cấp 10]`, `10 sao`** (`×1.99` tiến hóa, `×2.6` sao trên `mainProp1/2`) | `newWingAdvanced` không scale stat; `bind` lưu flat | Mẫu roll `864/3104/6301/6394` → **Tốc độ `4472` \| HP `16060` \| Phòng VL `12539` \| Phòng MP `12725` \| Khóa `17%`** | Khớp **100% Hình 3** |

### 2.2. Lỗi 3 — Bảng Lông Vũ (Người & Pet)

- **Lỗ lẻ (`t1, t3, t5, t7, t9`):** cộng trực tiếp vào nhân vật qua `internal/application/item/wing_feather_stats.go`.
- **Lỗ chẵn (`t2, t4, t6, t8, t10`):** cộng trực tiếp vào Pet qua `internal/application/statfeature/pet_wing_feather.go` (trong `AggregateCharacterPetBonuses`).
- Toàn bộ 22 mã thuộc tính `FEATHER_PROP_*` (`1..22` từ `GamePredef.as` & `data.data_tbl_item_template`):
  - `1`: Công VL (`+1650` Cường Tráng) | `2`: Công MP (`+1650` Ác Ma) | `3`: Chính Xác (`+38` Cường Tráng) | `4`: Bạo Kích | `5`: Phòng Ngự (cả VL & MP, `+1650` Thủ Hộ) | `6`: Kháng Bạo Kích (`+16` Thủ Hộ) | `7`: HP (`+16500` Thần Ân) | `8`: MP (`+1650` Thần Ân) | `9`: Tốc Độ | `10`: Miễn Tử (`+10`) | `11..16`: Hỗn Loạn / Thất Hồn (Choáng) / Trúng Độc / Trào Phúng / Mê Hồn (Hôn Mê) / Thạch Hóa (`+27..30`) | `17..22`: Chống 6 hiệu ứng tương ứng (`+27..30`).

### 2.3. Lỗi 4 — Danh sách callback luồng Mở Túi Pet đã rà soát

| Callback | Chữ ký chuẩn (Flash & H5) | Đã kiểm tra / sửa |
|---|---|---|
| `itemMultitoSel` | `(data: {packItemList, packGetNum}, itemID: Number)` | Ép `float64(usedItem.ID)` chuẩn AMF0 |
| `onAddPet` | `(petDTO: {data, pi, soulInfo})` | Preload Flash `tid > 2330` qua `rtmp.SendOnAddPet`, `SWFSafeSkillID`, non-nil `pi`/`soulInfo` |
| `onUpdatePet` | `(petID: Number, key: String, val: String)` | Khớp chữ ký 3 tham số |
| `onDelCharactorSlot` | `(itemID: Number, sid: Number)` | Chặn tuyệt đối `sid <= 0` ở `UseItem`, `UseMultiItem`, `SelMultiItemByIdx` (nguyên nhân `#2095/#1009`) |
| `onAddCharactorSlot` | `(itemDTO: Object)` | Đầy đủ ở cả `UseItem`, `UseMultiItem` (bổ sung `sendEffectCallbacks`), `SelMultiItemByIdx` |
| `onUpdateAchieve` | `(1, achievementID, {done: ts})` | Đủ 3 tham số qua `achievement/progression.go` |

*(Lưu ý: Nếu còn gặp `#2095` với túi đặc thù ngoài luồng trên, gửi nguyên dòng stacktrace không bị cắt mép để đối chiếu chính xác tên callback.)*

### 2.4. Lỗi 6 — Bảng `[min, max]` & Nhóm Công/Thủ toàn bộ Linh Hồn Trang Bị

| Mã `activeProp` | Thuộc tính Linh Hồn | Nhóm trang bị (`position`) | Khoảng `[min, max]` chuẩn | Mapping stat đích |
|---:|---|---|---:|---|
| `1` | Công Vật Lý | **Công** (`3, 6, 7, 8, 9, 11`) | `1% – 6%` | `PropAttack` (`%`) |
| `2` | Công Ma Pháp | **Công** (`3, 6, 7, 8, 9, 11`) | `1% – 6%` | `PropMagicAttack` (`%`) |
| `3` | Bạo Kích | **Công** (`3, 6, 7, 8, 9, 11`) | `1% – 6%` | `FinalAdds[13]` (`finalCritical`) |
| `4` | **Xuyên Phòng Ngự** | **Công** (`3, 6, 7, 8, 9, 11`) | **`1% – 6%`** | `PropDefy` (`finalDefy`) |
| `5` | Miễn Giảm Vật Lý | **Thủ** (`1, 2, 4, 5, 10, 12`) | `1% – 6%` | `PropReduceHurt1` (`finalReduceHurt1`) |
| `6` | Miễn Giảm Ma Pháp | **Thủ** (`1, 2, 4, 5, 10, 12`) | `1% – 6%` | `PropReduceHurt2` (`finalReduceHurt2`) |
| `7` | Miễn Giảm Toàn Bộ | **Thủ** (`1, 2, 4, 5, 10, 12`) | `1% – 4%` | `PropReduceHurt1` + `PropReduceHurt2` |
| `8` | Giới Hạn HP | **Thủ** (`1, 2, 4, 5, 10, 12`) | `1% – 6%` | `PropMaxHP` (`%`) |

### 2.5. Lỗi 7 — Bảng 5 mốc Set Chữ Ký `Trác Việt`

| `QualityType` | Bộ trang bị | Bonus Công (VL & MP) | Bonus HP | Trạng thái |
|---:|---|---:|---:|---|
| `10` | Toàn trang bị **Trác Việt Lam** | `+2%` | `+10%` | Đã kiểm chứng trong `MakerSetBonuses` & E2E audit |
| `11` | Toàn trang bị **hỗn hợp Tím** | `+5%` | `+10%` | Đã kiểm chứng |
| `15` | Toàn trang bị **Trác Việt Tím** | `+8%` | `+16%` | Đã kiểm chứng |
| `16` | Toàn trang bị **hỗn hợp Cam** | `+15%` | `+30%` | Đã kiểm chứng |
| `20` | Toàn trang bị **Trác Việt Cam** | `+20%` | `+40%` | Đã kiểm chứng |

### 2.6. Bảng Kiểm Toán Stat Thực Tế (`stat_pipeline_audit_test.go`)

| Nguồn stat | Key / Provider | Cơ bản đổi? | Chi tiết đổi? | Live push `onUPP`/`onInitViewProp` | Relog | Combat | Kết luận |
|---|---|---:|---:|---:|---:|---:|---|
| Trang bị gốc + Sao + Bảo thạch | `item/equip_stats.go` | Có | Có | Có | Có | Có | **PASS** |
| **Linh Hồn trang bị (`activeProp`)** | `item/equip_stats.go` + `ApplyActivePropBonus` | Có (`1,2,3,8`) | Có (`finalDefy`, `finalReduceHurt1/2`) | Có (đã thêm `SendStatRefreshUPP`) | Có | Có | **ĐÃ SỬA & PASS** |
| **Set chữ ký `Trác Việt`** | `item/maker_set.go` + `MakerSetBonuses` | Có (HP, Công VL/MP) | — | Có | Có | Có | **PASS (5/5 mốc)** |
| **Cánh + Thuộc tính khóa `%`** | `application/wing/*` + `item/equip_stats.go` | Có (Speed, HP, Def, MDef) | — | Có (`pushWingStatRefresh`) | Có | Có | **ĐÃ SỬA & PASS** |
| **Lông Vũ (Người — `t1,3,5,7,9`)** | `item/wing_feather_stats.go` | Có (HP, MP, Atk, Def, Hit, Speed) | Có (`Sleep`, `Poison`, `RebornRate`, `Resi*`) | Có (`pushWingStatRefresh`) | Có | Có | **ĐÃ SỬA & PASS** |
| **Lông Vũ (Pet — `t2,4,6,8,10`)** | `statfeature/pet_wing_feather.go` | Có (Pet HP, MP, Atk, Def, Speed) | Có (Pet `ResiCritical`, Khống chế) | Có | Có | Có | **ĐÃ SỬA & PASS** |
| **Ma Tâm (`monster_heart`)** | `statfeature/monster_heart_bonus.go` | Có | Có (`finalDefy`, `ResiCritical`,...) | Có (đã thêm `SendStatRefreshUPP`) | Có | Có | **ĐÃ SỬA (1-1 key + push) & PASS** |
| **Hồn Khí & Phù Văn (`deco_hole`)** | `statfeature/mys_rune_bonus.go` | Có | Có | Có | Có | Có | **ĐÃ SỬA (`charLocks`/`Cid`/`intFromAny`) & PASS** |
| **Mật Bảo (`mystery_treasure`)** | `statfeature/mys_rune_bonus.go` | Có | Có | Có | Có | Có | **ĐÃ SỬA (rollback) & PASS** |
| **Pha Lê Ảo Năng (`magic_crystal`)** | `statfeature/magic_crystal.go` | Có | Có | Có | Có | Có | **PASS** |
| **Ma Pháp Bí Trận (`pra_buff`)** | `statfeature/prabuff_bonus.go` | Có | Có (`finalPraDef/MagDef`) | Có | Có | Có | **PASS** |
| **Hắc Diệu Thạch (`heiyaoshi`)** | `statfeature/character.go` | Có | Có (`finalDefy`, `Resi*`,...) | Có | Có | Có | **ĐÃ SỬA (fallback `"buff"`) & PASS** |
| **Chiến Linh / Ấn Thạch / Tinh Bàn / MYTC / Huy Chương / Luyện Hồn / Danh Hiệu** | `statfeature/character.go` & providers | Có | Có | Có | Có | Có | **PASS** |
| **Skill nhân vật** | `application/skill/service.go` + `handlers/combat/` | Có | — | Có (`pushSkillCharacterRefresh`) | Có | Có | **ĐÃ SỬA (`skillLearn` + cost + push) & PASS** |
| **Pet (`Thiên Phú`, `Bảo Thạch`, `Handbook`, `Contract`, `DecoRune`, `Lông Vũ Pet`)** | `statfeature/pet_bonus_aggregate.go` | Có | Có | Có | Có | Có | **PASS** |

---

## 3. Giải pháp (File đã tạo/sửa)

- **Lỗi 1 (Skill):** `internal/application/skill/service.go`, `internal/presentation/rtmp/handlers/combat/{handler,battle,skill_callbacks}.go`, test `internal/application/skill/fix39_skill_test.go`.
- **Lỗi 2 & 3 (Cánh & Lông Vũ):** `internal/application/wing/{service,fusion_enhance,evolution_dye}.go`, `internal/application/item/{equip_stats,wing_feather_stats}.go`, `internal/application/statfeature/{pet_bonus_aggregate,pet_wing_feather}.go`, `internal/presentation/rtmp/handlers/wing/{handler,feather,fusion_enhance,evolution_dye}.go`, `cmd/gameserver/main.go`, seed `supabase/seeds/zzz_fix39_wing_light_base_stats.sql`, `supabase/seeds/auto_apply_seeds.txt`, test `internal/application/wing/fix39_wing_test.go`.
- **Lỗi 4 (Túi Pet):** `internal/presentation/rtmp/handlers/item/use.go`.
- **Lỗi 5 (Ma Tâm):** `internal/application/monsterheart/{state,service}.go`, `internal/presentation/rtmp/handlers/monsterheart/handler.go`, test `internal/application/monsterheart/fix39_monsterheart_test.go`.
- **Lỗi 6 & 7 (Đổi Linh Hồn & Set Trác Việt):** `internal/presentation/rtmp/handlers/item/change_soul.go`, `internal/domain/character/equip_stats.go`, `internal/application/item/equip_stats.go`, test `internal/presentation/rtmp/handlers/item/fix39_change_soul_test.go`.
- **Lỗi 8 (Hồn Khí & Mật Bảo):** `internal/application/dress/{deco_hole,deco_show}.go`, `internal/application/mysterytreasure/learn.go`, `internal/presentation/rtmp/handlers/item/use_books.go`, tests `internal/application/dress/fix39_deco_hole_test.go`, `internal/application/mysterytreasure/fix39_learn_test.go`.
- **Tổng Kiểm Toán Stat:** `internal/domain/character/equip_stats.go`, `internal/application/statfeature/character.go`, E2E test `internal/application/statfeature/stat_pipeline_audit_test.go`.

---

## 4. Cách kiểm tra

- Full log lưu tại: [build_test_fix39_20261221.log](file:///d:/MCG/logs/build_test_fix39_20261221.log).
- `git diff --unified=0 -- "*.go"`: `0` inline comment mới.
- `GOARCH=amd64 go vet ./...`: `exit 0`.
- `GOARCH=amd64 go build -o bin/gameserver.exe ./cmd/gameserver`: `exit 0`.
- `GOARCH=amd64 go test -p 4 -count=1 ./cmd/... ./internal/... ./pkg/... ./scripts/...`: **100% PASS** (bao gồm `onlinecompat`, `deploytool` manifest test, và `stat_pipeline_audit_test.go`).
- `CGO_ENABLED=1 GOARCH=amd64 go test -race -p 1 -count=1` trên 14 package đã chạm: **`0` data race**.
- Seed `supabase/seeds/zzz_fix39_wing_light_base_stats.sql` chạy 2 lần liên tiếp với `ON_ERROR_STOP=1`: `SEED_RUN1=0`, `SEED_RUN2=0`, `public.gateway_config` nguyên vẹn.
- Docker `mcgame-server`: rebuild thành công, `Up`, nạp đủ `92` bảng / `179,421` bản ghi, `0` panic / `0` duplicate RPC.
