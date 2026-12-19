# FIX_35 — Sửa Lỗi Chiến Thú Hộ Vệ, Tiến Hóa, Thiên Phú Pet & Kiểm Toán Toàn Bộ Cộng Stat Pet (Flash + H5)

- **Ngày thực hiện:** 2026-12-19
- **Nhánh / Môi trường:** `main` (Docker Compose local `supabase-db` + `mcgame-server`, Flash RTMP `1935` + H5 WebSocket `8080`)
- **Log kiểm chứng:** [`logs/build_test_fix35_20261219.log`](../logs/build_test_fix35_20261219.log)
- **Seed idempotent:** [`supabase/seeds/zzz_fix35_pet_stat_features.sql`](../supabase/seeds/zzz_fix35_pet_stat_features.sql) (chạy lặp 2 lần `ON_ERROR_STOP=1`, không đổi DDL nên không phát sinh migration mới)

---

## 1. Hiện tượng

1. **Chiến Thú Hộ Vệ (`PANEL_PETGUARD` & `PANEL_PETGUARDINSIDE`):**
   - Cửa sổ **Chiến Thú Hộ Vệ** (dù đã đặt *Võ Sĩ Shiba* vào ô hộ vệ) vẫn hiện `Cấp Lv0`, mục `C.Thú T.Phú cần:` trống, `C.Thú T.Phú có: 0`, nút `Thăng` không khớp điều kiện.
   - Cửa sổ **Cường hóa Chiến Thú** hiện nhãn `Cấp`, `Tầng`, `Lệnh Bài cần` bị trống, 5 ô slot hiện chữ `Cấp` không có số, cột bên phải hiển thị **4 dòng chữ mặc định `Label`**, và giá trị chỉ số hiện `0.00`.
2. **Tiến hóa, Sách Tiến Hóa (`ID 29`), Khế Ước Pet & Thiên Phú Pet (`ID 35`):**
   - Nâng cấp Tiến hóa / Lông vũ tiến hóa / Khế Ước / Thiên Phú Pet / Bảo Thạch Tụ Linh / Chân Hồn Pet không thấy tăng stat trực tiếp trên Pet (hoặc cộng sai sang Nhân vật / sai đơn vị `×100` / bị cắt cụt `int(...)`), và phải relog hoặc không có hiệu lực trong combat.

---

## 2. Nguyên nhân gốc rễ

1. **Chiến Thú Hộ Vệ (`PetGuardPanel.as` / `PetGuardInSidePanel.as` / H5 `index.0323f.js`):**
   - **`lvData` khởi tạo 0-based sai chuẩn:** `defaultPetGuardState()` đặt `lvData["0".."4"] = 0`, trong khi `PET_GUARD_ADD` (outer) chỉ có khóa `1..5` và `data.data_tbl_pet_guard` (`pet_guard.xml`) chỉ có `lev = 1..30` (**không có `lev = 0`**). Vì `guardRow(costs, sid, 0)` trả `null`, Flash/H5 bỏ qua cập nhật `showCombine1..4` (giữ nguyên chữ mặc định `"Label"`), để `needText = "0"` và khóa nút cường hóa.
   - **`outerPetGuardCosts` có khóa giả `0: {30, 3000}`** (chính xác theo client là `1: {75, 7500}`, `2: {150, 15000}`, `3: {250, 25000}`, `4: {380, 38000}`).
   - **Thiếu `cData["petGuardData"]` khi login** (H5 đọc trực tiếp `player.data.petGuardData`).
   - **Chưa tính bonus stat Chiến Thú Hộ Vệ cho Pet** (`slot 0` Thánh Anh Thú và `slot 1..4` Chiến Thú), và chưa đẩy `onRefreshPetProp` + `onMinusMoney` + `onUPP` sau khi đặt/tháo/nâng cấp.
   - *(Lưu ý dữ liệu gốc: ở `lev = 1`, `data_tbl_pet_guard` thực sự có `prop_val1..4 = 0`, nên hiển thị `0.0000` / `0.0000%` tại Lv1 là dữ liệu chuẩn của game; bắt đầu có chỉ số từ Lv2 trở lên.)*
2. **Tiến hóa Pet & Lông vũ tiến hóa (`PetEvolutionPanel.as`):**
   - `ToPetEnvolution` chưa tra `data_tbl_creature_handbook.evolution_id`, chưa nhân tư chất `×1.2`, chưa khởi tạo `envoInfo` (`{envo, round, stage}`), và trả thiếu `{pid, tid, envo}` + thiếu push `onUpdatePet`/`onRefreshPetProp`.
   - `Pet.RecalculateStats()` chưa cộng `apt*Evolution` từ `Property`, và `Pet.ToDTO()` hardcode `apt*Evolution = 0` và bỏ quên `envoInfo`.
   - `ToPetFeather` / `ToPetFeatherNextStep` vẫn dùng stub cũ (`featherInProgress`) thay vì luồng `round`/`stage`, trừ `npPnt`, và áp dụng bảng `PET_ENVOLUTION_FEATHER_STEP`.
3. **Sách Tiến Hóa (`ID 29` / `active_pet`) & Khế Ước Pet (`contract_pet`):**
   - Theo `Language.as:6501, 9428, 6743`, **CẢ HAI chỉ cộng cho Pet xuất chiến (KHÔNG cộng Nhân vật)**, riêng Khế Ước Pet chỉ áp dụng cho **Pet đã tiến hóa** (Thợ Săn `classId == 5` cộng thêm `extraNum`). Server cũ lại gọi `applyPetRelatedFeatureBonuses` vào `AggregateCharacterStatBonuses`!
   - `active_pet` thiếu bonus hoàn thành cả hệ (`PET_SERIE_PROP[1..8]`); `contract_pet` dùng `%` nguyên (`int`) nên các cấp đầu (`0.27%`, `0.13%`) bị cắt về `0`; handler `activePet`/`activePetGold` thiếu push `onRefreshPetProp`; `contractPet` chưa xử lý tiêu đá `4979` + `onEnsureBuyContract` và thiếu RPC `contractPetTen`.
4. **Thiên Phú Pet (`ID 35` / `pet_talent`):**
   - Server đọc `pet_stat_features` (theo `petID`, luôn rỗng) thay vì **`character_stat_features["pet_talent"]`** (`{tal, inTal, b}`) nơi `pettalent.Service` lưu thật.
   - Chưa chia `prop_val / 100.0` (bảng `data_tbl_pet_talent` lưu `×100`), chưa nhân thưởng Năng Lượng Thiên Phú (`100→2% .. 850→10%`).
   - **Sai tên callback push:** handler gửi `"onFillOrTakeTalentStone"`, trong khi H5/Flash lắng nghe **`"onFillOrTakeOffTalentStone"`**.
   - Thiếu `SetPetService` để đẩy `onRefreshPetProp` và thiếu push `onUPP` (`pvePoint`/`gold`).
5. **Bảo Thạch Tụ Linh (`ID 71` / `pet_stone_inlay`), Chân Hồn Pet (`ID 58` / `prs`), Trang Bị Pet & Combat:**
   - `pet_stone_inlay`: server không đọc `character_stat_features["pet_stone_inlay"]` theo `equ1..equ8` của Pet; handler thiếu `onRefreshPetProp` & `onUPP`.
   - `prs`: `applyPRSPetPropBonus` chưa chia `/100.0` cho nhóm prop `{13, 14, 31, 34, 59, 60, 61, 62, 63}` (xác nhận từ `PRSPanel.as:2885-2915`); handler thiếu `onRefreshPetProp`.
   - `pet_equip`: các handler cường hóa/đổi màu/đổi bind/đổi tiền tố/thăng hoa/khắc chế chưa đẩy `onRefreshPetProp` cho Pet đang mặc (`SurepetEquModBind` lại đẩy nhầm `onInitViewProp`).
   - `domain/pet/pet.go` (`Effective()`) và `combat/encounter.go`: cắt cụt `int(...)` cho các chỉ số `%`/`float64`, bỏ qua `finalDefy` khi tính `PropDefy`, và `finalCriticalDamage` dạng bonus `+53.16%` (dưới 150) bị kẹp thành `0`.
   - `pet_guard` chưa có dòng trong `data.data_tbl_stat_feature`; 5 tính năng Pet (`prs`, `active_pet`, `contract_pet`, `pet_talent`, `pet_stone`) đang gắn `target_scope = 'character'`.

---

## 3. Giải pháp

### 3.1 Domain Pet & Combat Pipeline
- [`internal/domain/pet/equipment_bonuses.go`](../internal/domain/pet/equipment_bonuses.go): Thêm `PercentFloat map[int]float64` + `AddPercentFloat` (tính `%` thực bằng `math.Round` thay vì cắt nguyên), thêm `AddFeatureFloat` không xung đột với mã `26..32` hiện hữu, mở rộng `petFloatPropertyKey` cho đầy đủ các prop (`8,9,10,12,13,15,16,17..19,34,43..58,59..63,71,72`).
- [`internal/domain/pet/pet.go`](../internal/domain/pet/pet.go): Cộng `apt*Evolution` vào `RecalculateStats()`, thêm `finalDebuffResiRate` vào `zeroKeys`, xuất giá trị thật `apt*Evolution` và `envoInfo` trong `ToDTO()`, sửa `Effective()` đọc `float64` trực tiếp không cắt cụt `int`, cộng `finalPraDef + finalDefy`, chuẩn hóa `PropCritDmgBonus` cho giá trị `< 150`, bổ sung `PropDeathImmune`/`PropBreakDeathImmune`/`PropStunAcc`/`PropConfuseAcc`/`PropResistStun`/`PropResistConfuse`.
- [`internal/application/combat/encounter.go`](../internal/application/combat/encounter.go): Đồng bộ `CriticalDmg` (`150 + bonus` khi `< 150`) và `PraDef = round(finalPraDef + finalDefy)`.

### 3.2 Chiến Thú Hộ Vệ (`PANEL_PETGUARD` & `PANEL_PETGUARDINSIDE`)
- [`internal/application/pet/pet_guard.go`](../internal/application/pet/pet_guard.go): Chuẩn hóa `lvData` 1-based (`0: 1..5`, `1..4: 1..30`), sửa `outerPetGuardCosts` theo đúng `PET_GUARD_ADD` (`1:75/7500, 2:150/15000, 3:250/25000, 4:380/38000`).
- [`internal/application/pet/pet_guard_bonus.go`](../internal/application/pet/pet_guard_bonus.go): Tính bonus chuẩn theo `PetGuardPanel.as` / `PetGuardInSidePanel.as` (khớp `PET_GUARD_MAX_PROP` tới 4 chữ số thập phân: `(propVal/10000)*(1+inner/100)*(1+form/100)*(1+war/100)`), nối vào `pet.Service.enrichPet` mà không gây đệ quy.
- [`internal/presentation/rtmp/handlers/auth/login_payload.go`](../internal/presentation/rtmp/handlers/auth/login_payload.go): Phát thêm `cData["petGuardData"]` đã chuẩn hóa 1-based.
- [`internal/presentation/rtmp/handlers/pet/pet_guard.go`](../internal/presentation/rtmp/handlers/pet/pet_guard.go): Push `onUpdatePetGuardData`, `onMinusMoney` + `onUPP` (cả Gold và Token `petguardout`/`petguardin`), và `onRefreshPetProp` cho các Pet liên quan (`slot 0` và `slot 1..4`).

### 3.3 Toàn bộ tính năng Stat Pet & Live Push (`cmd/gameserver/main.go`)
- [`internal/application/statfeature/pet_bonus_aggregate.go`](../internal/application/statfeature/pet_bonus_aggregate.go): Thêm `AggregateCharacterPetBonuses(ctx, charID, pet)` gom `pet_talent` (`/100.0` + Power Energy `%`), `pet_stone_inlay` (theo `equ1..equ8`), `active_pet` (kèm full-series `PET_SERIE_PROP[1..8]`), và `contract_pet` (chỉ pet đã tiến hóa, `AddPercentFloat`, bonus Hunter `classId==5`).
- [`internal/application/statfeature/pet.go`](../internal/application/statfeature/pet.go): Sửa `applyPRSPetPropBonus` chia `/100.0` cho `{13,14,31,34,59,60,61,62,63}`.
- [`internal/application/statfeature/character.go`](../internal/application/statfeature/character.go): Gỡ `applyPetRelatedFeatureBonuses` khỏi stat Nhân vật.
- [`internal/application/pet/service.go`](../internal/application/pet/service.go): Auto-bind `CharacterPetFeatureBonusProvider`, merge `PercentFloat`, gọi `computePetGuardBonusesForPet`, thêm nil guard `s.petRepo` trong `GetActivePet`/`GetPetList`.
- [`internal/application/pet/evolution_feather.go`](../internal/application/pet/evolution_feather.go) & [`element_contract.go`](../internal/application/pet/element_contract.go): `EvolvePetWithHandbook`, `FeatherPet`/`FeatherPetNextStep` (bảng `PET_ENVOLUTION_FEATHER_STEP` + trừ `npPnt`), `TrainContractPet` (tiêu đá `4979`, `onEnsureBuyContract`, `times=1/10`).
- Handlers:
  - [`handlers/pet/{handler,helpers,enhancement,fusion,active,equip_upgrade}.go`](../internal/presentation/rtmp/handlers/pet/enhancement.go): Đăng ký `contractPetTen`, đẩy `onUpdatePet` + `onRefreshPetProp` + `onUPP` + `onDelPet` ở đầy đủ luồng Tiến hóa, Lông vũ, Khế Ước, Sách Tiến Hóa, Nuốt/Sao/Hợp/Tẩy và Trang bị Pet.
  - [`handlers/pettalent/{handler,actions}.go`](../internal/presentation/rtmp/handlers/pettalent/actions.go): Đổi callback sang **`onFillOrTakeOffTalentStone`**, nối `SetPetService`, đẩy `onRefreshPetProp` + `onUPP`.
  - [`handlers/petstone/{handler,actions}.go`](../internal/presentation/rtmp/handlers/petstone/actions.go): Nối `SetPetService`, đẩy `onRefreshPetProp` (`petStoneSet`/`removePetStone`) + `onUPP` (`compose`/`resolve`/`changeEnergy`).
  - [`handlers/prs/{handler,actions}.go`](../internal/presentation/rtmp/handlers/prs/actions.go): Nối `SetPetService`, đẩy `onRefreshPetProp` (`addSoulTreeLvl`, `activePRSShow`, `activePRSShowSpe`, `updateActivePRSShow`).
  - [`cmd/gameserver/main.go`](../cmd/gameserver/main.go): Wire `SetPetService(petService)` cho `prsHandler`, `petTalentHandler`, `petStoneHandler`.
- Seed [`supabase/seeds/zzz_fix35_pet_stat_features.sql`](../supabase/seeds/zzz_fix35_pet_stat_features.sql): Cập nhật `target_scope = 'pet', bonus_ready = 1, enable = 1` cho `prs`, `active_pet`, `contract_pet`, `pet_talent`, `pet_stone` và upsert dòng `id = 22` (`pet_guard`).

---

## 4. Bảng kiểm toán Stat Pet (5 mắt xích — 10 hệ thống)

| Tính năng | Đối tượng cộng | `feature_key` | `bonus_ready` | Provider Wired | Unit / Formula | Live Push | Relog / Combat | Trạng thái |
|---|---|---|---|---|---|---|---|---|
| **1. `pet_evolution` & Feather** | Pet (bản thân pet) | *(trên `character_pets`)* | N/A | `EnrichPet` + `RecalculateStats` (`apt*Evolution`) | `apt* × 1.2` + `PET_ENVOLUTION_FEATHER_STEP` | `onUpdatePet` + `onRefreshPetProp` + `onUPP` | `envoInfo` + `apt*Evolution` lưu DB & vào `Effective()` | **ĐÃ SỬA** |
| **2a. `active_pet` (Sách Tiến Hóa `ID 29`)** | **Pet ONLY** | `active_pet` | `1` (`target_scope='pet'`) | `AggregateCharacterPetBonuses` (gỡ khỏi Char) | Per-entry + `PET_SERIE_PROP[1..8]`, `AddPercentFloat` | `updateActivatePetObj` + `onUPP` + `onRefreshPetProp` | Lưu `character_stat_features` & vào `combat` | **ĐÃ SỬA** |
| **2b. `contract_pet` (Khế Ước Pet)** | **Pet ONLY (đã tiến hóa)** | `contract_pet` | `1` (`target_scope='pet'`) | `AggregateCharacterPetBonuses` (gỡ khỏi Char) | `AddPercentFloat` (`0.27%`/`0.13%`), Hunter `+extraNum` | `onEnsureBuyContract` / `onUPP` / bag delta + `onRefreshPetProp` | Lưu `character_stat_features` & vào `combat` | **ĐÃ SỬA** |
| **3. `pet_talent` (Thiên Phú Pet `ID 35`)** | **Pet ONLY** | `pet_talent` | `1` (`target_scope='pet'`) | `AggregateCharacterPetBonuses` (`tal` + `inTal`) | `/100.0` × `(1 + powerRate%/100)`, đủ 19 prop | **`onFillOrTakeOffTalentStone`** + `onUPP` + `onRefreshPetProp` | Lưu `character_stat_features`, không cắt `int` | **ĐÃ SỬA** |
| **4. `pet_guard` (Chiến Thú Hộ Vệ)** | **Pet ONLY (`slot 0` & `1..4`)** | `pet_guard` (`id=22`) | `1` (`target_scope='pet'`) | `computePetGuardBonusesForPet` trong `enrichPet` | 1-based `lvData`, khớp `PET_GUARD_MAX_PROP` 4 số lẻ | `onUpdatePetGuardData` + `onMinusMoney` + `onUPP` + `onRefreshPetProp` | `cData.petGuardData` + lưu DB & vào `Effective()` | **ĐÃ SỬA** |
| **5. `prs` (Chân Hồn Pet `ID 58`)** | **Pet ONLY** | `prs` | `1` (`target_scope='pet'`) | `AggregatePetPRSBonuses` + `prsHandler.SetPetService` | Chia `/100.0` cho `{13,14,31,34,59,60,61,62,63}` | `updatePRSPanel` + `onUPP` + `onRefreshPetProp` | Lưu `character_stat_features` & vào `Effective()` | **ĐÃ SỬA** |
| **6. `pet_stone` (Bảo Thạch Tụ Linh `ID 71`)** | **Pet ONLY (qua trang bị)** | `pet_stone` / `pet_stone_inlay` | `1` (`target_scope='pet'`) | `AggregateCharacterPetBonuses` theo `equ1..equ8` | `prop_num` float giữ nguyên (không cắt `int`) | `onUPP` + `onRefreshPetProp` (`Set`/`Remove`) | Lưu `character_stat_features` & vào `Effective()` | **ĐÃ SỬA** |
| **7. `pet_equip` (Nâng cấp/Thăng hoa/Khắc chế)** | **Pet ONLY** | *(item `slot_type=6`)* | N/A | `syncPetEquipmentBonuses` + `addPetSublimationBonus` | Raw prop ID + `TBL_SUBLIMATION_PET` | `onRefreshPetProp` cho cả 6 RPC (gỡ `onInitViewProp` sai) | `syncPetByEquippedItem` lưu DB & vào `combat` | **ĐÃ SỬA** |
| **8. `pet_skill_books` (Bị động `kind==2`)** | **Pet ONLY** | *(trên `skill1..15`)* | N/A | `syncPetSkillBonuses` trong `enrichPet` | Chỉ cộng `skill.Kind == 2` (`FIX_19`) | `onUpdatePet` + `onRefreshPetProp` (`PetBook`, `PetDelSkill`) | Lưu DB & vào `combat` | **Verified OK** |
| **9. `psv` (Pet Special View)** | **Không cộng stat** (ngoại hình) | *(trong `pet_guard_data.PSVData`)* | N/A | `isShowPSV` trên `ToSceneDTO` | Thuần thẩm mỹ (`activatePSV`/`changePSVVisible`) | `onUpdatePet` + `onChangePSVVisible` + `onCreatePet` | Lưu DB & giữ nguyên khi relog | **Verified OK** |
| **10. `creature_handbook`** | **Cùng hệ với #2a (`active_pet`)** | `active_pet` | `1` | Đã gộp ở dòng `2a` | Per-entry + `PET_SERIE_PROP[1..8]` | Đã gộp ở dòng `2a` | Đã gộp ở dòng `2a` | **ĐÃ SỬA** |

---

## 5. Cách kiểm tra

1. **Inline comments check:** `git diff --unified=0 -- "*.go"` và kiểm tra toàn bộ file `.go` mới → **`0` inline comment mới**.
2. **Build & Test (lưu đầy đủ vào [`logs/build_test_fix35_20261219.log`](../logs/build_test_fix35_20261219.log)):**
   - `GOARCH=amd64 go vet ./...` → **`VET_EXIT=0`**.
   - `GOARCH=amd64 go build -o bin/gameserver.exe ./cmd/gameserver` → **`BUILD_EXIT=0`**.
   - `GOARCH=amd64 go test -p 4 -count=1 ./...` → **`TEST_EXIT=0`, `143` PASS / `0` FAIL**.
   - `CGO_ENABLED=1 GOARCH=amd64 go test -race -p 1 -count=1` (12 package: `domain/pet`, `application/{pet,statfeature,combat,pettalent,petstone,prs}`, `handlers/{pet,pettalent,petstone,prs,auth}`) → **`RACE_EXIT=0`, `12/12` PASS, `0` data race**.
3. **Seed idempotent:** Chạy `supabase/seeds/zzz_fix35_pet_stat_features.sql` **2 lần liên tiếp** qua `cmd /c "docker exec -i supabase-db psql -U postgres -d postgres -v ON_ERROR_STOP=1 < ..."` → cả 2 lần `UPDATE 5` / `INSERT 0 1`, `data.data_tbl_stat_feature` có **`22` dòng** (`6` dòng `target_scope = 'pet'`, đều `bonus_ready = 1, enable = 1`).
4. **Kiểm tra Flash + H5:** Các test handler `TestFIX35_PetGuardHandlerFlashAndH5`, `TestFIX35_EvolutionFeatherAndContractHandlersFlashAndH5`, `TestFIX32_ActivePetAndGoldDispatchFlashAndH5`, `TestFIX35_PetTalentLivePushCallbackNames`, `TestFIX35_PetStoneLivePush`, và `TestFIX35_PRSAddSoulTreeLvlPushesRefreshPetProp` đều phủ cả `!IsWebSocket()` (Flash) và `IsWebSocket()` (H5).
5. **Docker Live Verify:** Đã rebuild & khởi động lại `mcgame-server` bằng `docker compose -f docker/docker-compose.yml up -d --build mcgame-server` (xác nhận `Up`, nạp đủ bảng/bản ghi, `0` panic / duplicate RPC).
