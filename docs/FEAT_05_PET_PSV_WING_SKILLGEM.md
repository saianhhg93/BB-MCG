# FEAT_05 — Phase 3: Hệ Thống Pet Nâng Cao, PSV, Cánh/Lông Vũ & Ngọc Kỹ Năng (38 RPC + Stat Bonus + F03 Dual-Emit)

- **Ngày hoàn thành:** 2026-12-16
- **Phạm vi:** Phase 3 trong [Master Plan 6 Phase](plans/2026-12-16_02_FULL_FEATURES_IMPLEMENTATION_PLAN.md)
- **Tổng số RPC chuyển sang logic thật:** **38 RPC** từ `onlinecompat/psv_pet_wing.go` (`35`) và `onlinecompat/skill_equip_gem.go` (`3`)
- **Log kiểm thử, build & audit:** [`logs/build_test_phase3_20261216.log`](../logs/build_test_phase3_20261216.log)
- **Memory notes liên quan:** [`docs/memory/wing-and-feather.md`](memory/wing-and-feather.md), [`docs/memory/psv-and-skill-gems.md`](memory/psv-and-skill-gems.md), [`docs/memory/pet-system.md`](memory/pet-system.md), [`docs/memory/pet_ppve.md`](memory/pet_ppve.md)

---

## 1. Tóm Tắt Thực Hiện

Phase 3 chuyển toàn bộ **38 RPC** thuộc 4 cụm hệ thống **PSV (Pet Special View)**, **Ô Pet / Trang bị Pet / Nguyên Tố / Khế Ước / PPVE Carve**, **Cánh & Lông Vũ**, và **Ngọc Kỹ Năng** sang logic server-side hoàn chỉnh, đồng thời bật `bonus_ready = 1` cho `active_pet` (ID `12`) và `contract_pet` (ID `13`) (đạt **17/17** `data_tbl_stat_feature` sẵn sàng cộng chỉ số thực), hoàn thiện dual-emit F03 (`petPK` + `petArenaActPoint` / `paPnt` + `petArenaPoint`), và sửa hợp đồng hiển thị `holeNum` + `curRescode` cho Cánh.

Tình trạng gói compat sau Phase 3:
- `internal/presentation/rtmp/handlers/onlinecompat/`: còn **301 RPC** (đã xóa hẳn `psv_pet_wing.go` và `skill_equip_gem.go`).
- `internal/presentation/rtmp/handlers/stub/handler.go`: giữ nguyên **17 RPC**.

---

## 2. Danh Sách 38 RPC Đã Chuyển Sang Logic Thật

### 2.1. PSV — Pet Special View (`handlers/pet/psv.go` — 2 RPC)

| RPC | Handler / Service | Hành vi chính |
|---|---|---|
| `activatePSV` | `ActivatePSV` (`application/pet/psv.go`) | Tiêu `5` Thẻ PSV (`7329`), lưu `PSVData[petId]=1` trong `pet_guard_data` (tối đa `unlockNum=4`), gán `isShowPSV` và đẩy `onUpdatePet` + `onChangePSVVisible` + làm mới scene |
| `changePSVVisible` | `ChangePSVVisible` (`application/pet/psv.go`) | Bật/tắt `1 <-> 2` và cập nhật `isShowPSV` trên `Pet.ToSceneDTO()` khi pet đang follow |

### 2.2. Ô Pet, Trang Bị Pet, Nguyên Tố, Khế Ước & PPVE Carve (`handlers/pet`, `handlers/activity` — 14 RPC)

| RPC | Package / Method | Service | Hành vi chính |
|---|---|---|---|
| `petOpenSlots` | `handlers/pet/management.go:PetOpenSlots` | `application/pet/open_slots.go` | Mở nhiều ô túi pet tối đa `180`, trừ `goldBind -> gold`, trả `{flag:false}` an toàn (không ném `_error`) |
| `petEquLevelUp` | `handlers/pet/equip_upgrade.go:PetEquLevelUp` | `application/pet/equip_upgrade.go` | Nâng cấp trang bị pet lên `nextEquTid` bằng đá `2333`, scale spec equipment (`1.5x`/`2x`) và phí bạc |
| `petEquModColor` | `handlers/pet/equip_upgrade.go:PetEquModColor` | `application/pet/equip_upgrade.go` | Nâng phẩm chất trang bị pet bằng `2334`/`2335`, trả **chênh lệch đã tiêu** trong `num` theo H5 |
| `petEquModBind` | `handlers/pet/equip_upgrade.go:PetEquModBind` | `application/pet/equip_upgrade.go` | Tẩy thuộc tính khóa (`2809`), lưu roll chờ xác nhận |
| `surepetEquModBind` | `handlers/pet/equip_upgrade.go:SurePetEquModBind` | `application/pet/equip_upgrade.go` | Xác nhận (`1`) hoặc hủy lưu `bindMainPropNum1/2` |
| `petEquModPre` | `handlers/pet/equip_upgrade.go:PetEquModPre` | `application/pet/equip_upgrade.go` | Tẩy tiền tố (`3491`) cho màu `3..4`, lưu roll chờ xác nhận |
| `surePetEquModPre` | `handlers/pet/equip_upgrade.go:SurePetEquModPre` | `application/pet/equip_upgrade.go` | Áp dụng (`1`) hoặc hủy tiền tố chờ |
| `sublimePetEquip` | `handlers/pet/equip_upgrade.go:SublimePetEquip` | `application/pet/equip_sublime.go` | Thăng hoa trang bị pet qua `TBL_SUBLIMATION_PET`, tiêu `4841` hoặc `5` Gold/viên |
| `onValidateSublimePet` | `handlers/pet/equip_upgrade.go:OnValidateSublimePet` | `application/pet/equip_sublime.go` | Trả `bool` kiểm tra điều kiện Thăng Hoa trang bị pet |
| `restrainPetEquip` | `handlers/pet/equip_upgrade.go:RestrainPetEquip` | `application/pet/equip_sublime.go` | Khắc ấn ngũ hành (`1..6`) bằng `4842` hoặc `5` Gold |
| `onValidateRestrainPet` | `handlers/pet/equip_upgrade.go:OnValidateRestrainPet` | `application/pet/equip_sublime.go` | Trả `bool` kiểm tra đã Thăng Hoa (`sublimeId > 0`) |
| `elementPet` | `handlers/pet/equip_upgrade.go:ElementPet` | `application/pet/element_contract.go` | Chuyển ngũ hành pet (`0..6`), trừ bạc `level^2` (tối thiểu `100`) qua `MoneyBind -> Money` |
| `ensureBuyContractPet` | `handlers/pet/equip_upgrade.go:EnsureBuyContractPet` | `application/pet/element_contract.go` | Luyện khế ước pet 4 nhánh (`hp`/`speed`/`physics`/`magic`, max Lv `50`) bằng `4979` hoặc `10` Gold |
| `ppLevelUpPetIcon` | `handlers/activity/ppve.go:PPLevelUpPetIcon` | `application/pet/ppve_icon.go` | Nâng cấp Khắc Văn PPVE (`TBL_CARVE.costkp`), kiểm tra mốc tầng `[0,20,40,60,80,100]` và cập nhật `mlv` |

*(Bổ sung `addPetSublimationBonus` trong `equip_sublime.go` và nối vào `syncPetEquipmentBonuses` tại `equipment.go` để cộng chỉ số `TBL_SUBLIMATION_PET` vào thuộc tính pet.)*

### 2.3. Cánh & Lông Vũ (`handlers/wing/` & `application/wing/` — 19 RPC)

| Cụm | RPC đã chuyển | Ghi chú chính |
|---|---|---|
| Hợp thành & Thăng phẩm | `wingJoin`, `wingSeniorJoin` | Hợp thành `kind==13`, hỗ trợ `subIDs` cả Array (Flash) lẫn Map (H5 `seniorCall`) |
| Tiền tố, Khóa, Đục lỗ, Sao | `changeWingPrefix`, `sureChangeWingPrefix`, `changeWingBind`, `sureChangeWingBind`, `addWingHole`, `addWingStar` | Bảo toàn mã 2 chữ số `holeNum = charHoles*10 + petHoles` (`10..55`); sao `0..10` theo `EQUIPT_STAR_SUCCESS` |
| Lông Vũ (Feather) | `getFeatherData`, `addWingFeather`, `featherDel`, `featherUpdate`, `featherMix` | Hỗ trợ cả túi thường & túi tạm (`flag=true`), kiểm tra giới hạn loại `1401..1404` & không trùng stat theo từng phía Nhân vật (lẻ) / Pet (chẵn) |
| Tiến hóa & Nhuộm màu | `showNewWingPro`, `newWingAdvanced`, `changeWingRes`, `changeWingColor`, `changeRMBWingColor`, `onSureChangeWingColor` | Đọc `curRescode` từ `flag`, push `onShowNewWingPro` / `showWingColorPanel` và broadcast `onWingOn` ra scene |

### 2.4. Ngọc Kỹ Năng (`handlers/skillgem/handler.go` & `application/skillgem/service.go` — 3 RPC)

| RPC | Hành vi chính |
|---|---|
| `skillGemInit` | Nạp động `66` sách kỹ năng (`Type == 505`) khớp `TBL_SKILL`, luôn trả non-nil `books` & map `gems` từ `FeatureSkillGems` |
| `skillGemSet` | Kiểm tra `equipSid ∈ {3, 7}`, Stone Seal `lvl >= 5 & >= 10` lỗ, từ chối sách cùng nghề (`book.Cls == char.ClassID`) hoặc trùng `tid` giữa `3`/`7`, trả **`"data": stoneSealData`** |
| `skillGemRemove` | Xóa ngọc đã khảm khỏi `FeatureSkillGems` và trả **`"data": stoneSealData`** để H5 giữ nguyên `charFlag` |

---

## 3. Hoàn Thiện `STAT_FEATURE`, F03 Dual-Emit & Hiển Thị Cánh

1. **Database & Seed (`supabase/seeds/data_tbl_stat_feature.sql` & `supabase-db`):** Bật `bonus_ready = 1` cho `active_pet` (ID `12`) và `contract_pet` (ID `13`), nâng tổng `17/17` hàng sẵn sàng. Không cần migration DDL mới vì toàn bộ lưu qua `pet_guard_data`, `character_pets.property`, `character_items`, `character_stat_features`.
2. **`active_pet` & `contract_pet` bonus (`internal/application/statfeature/pet_features_bonus.go`):** Tính cộng chỉ số từ `TBL_CREATURE_HANDBOOK` và `TBL_PET_CONTRACT` (cộng thêm `ExtraNum1..4` khi `char.ClassID == 5`).
3. **F03 Pet Arena dual-emit (`Character.ToDTO` + `petarena/rewards.go` + `handlers/petarena/fights.go`):** `ToDTO()` phát đồng thời `paPnt`/`petArenaPoint` và `petPK`/`petArenaActPoint`; `PetArenaFightActivity` cộng cả `paPnt` + `petPK_202504`, phát `onAddMoney` và `onUPP` 2 khóa.
4. **Hợp đồng hiển thị Cánh (`application/item/{display_contract,appearance}.go`):** Miễn ghi đè `holeNum` cho `kind == 13` và ưu tiên `flag.curRescode` trong `resolveWingAppearanceResCode`.

---

## 4. 6 Bộ Unit Test Mới & Tham Số Cân Bằng

- **6 bộ unit test mới cho Phase 3:**
  - `internal/application/statfeature/phase3_bonus_test.go`
  - `internal/application/pet/psv_test.go`
  - `internal/application/pet/equip_upgrade_test.go`
  - `internal/application/wing/wing_test.go`
  - `internal/application/skillgem/service_test.go`
  - `internal/presentation/rtmp/handlers/petarena/dual_emit_test.go`

| Hệ thống | Giá trị mặc định / Quy tắc | Vị trí | Ghi chú |
|---|---|---|---|
| Tiến hóa Cánh (`newWingAdvanced`) | `wingEvolutionExpReq = [100..1000]`; `10` exp/`3627`, Bùa `3628` crit x2/x5 | `internal/application/wing/service.go` | Có thể cân chỉnh bảng EXP nếu cần tăng/giảm tốc độ tiến hóa |
| Nhuộm màu Cánh | Nhuộm thường (`5×3677`); Nhuộm RMB (`1×3762 -> res 2070390033003`) | `internal/application/wing/evolution_dye.go` | Mở rộng thêm bộ res tùy biến theo từng Cánh nếu bổ sung asset |
| Khế ước Pet & Thăng hoa Pet | Tự mua đá Khế ước = `10` Gold; bụi Thăng hoa/Khắc ấn = `5` Gold | `internal/application/pet/{element_contract,equip_sublime}.go` | Nhất quán với hệ trang bị nhân vật |

---

## 5. Kết Quả Kiểm Chứng

- **`go vet ./...` (`GOARCH=amd64`):** `exit 0`.
- **`go build -o bin/gameserver.exe ./cmd/gameserver` (`GOARCH=amd64`):** `exit 0`.
- **`go test -p 4 -count=1 ./...` (`GOARCH=amd64`):** **`exit 0` — 100% package PASS**.
- **Audit chuẩn `CLAUDE.md` (28 file `.go` mới):** `AUDIT_FAIL=0` — toàn bộ đều ≤ 381 dòng và 0 inline comment.
- **Docker `mcgame-server`:** Build và khởi chạy thành công (`Up`), nạp **92 bảng / 179,810 bản ghi**, Admin HTTP tại `0.0.0.0:8080`, RTMP tại `0.0.0.0:1935`, sạch lỗi.
