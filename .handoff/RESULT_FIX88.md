# RESULT `FIX_88` — Quà trả nhầm pet, Sổ Tay Ma Thú 10 lượt, và Thức Tỉnh +5%

**Trạng thái:** Hoàn thành thi công & kiểm chứng đầy đủ — **DỪNG chờ Claude review**.
**Nhánh / Workspace:** `D:\MCG\MCG-Copy`, nhánh `sandbox/fix85`, nền `1b0bd019`.
**DB sandbox:** Postgres `127.0.0.1:55432` (`supabase-db`), Studio/MCP `55433`, đọc từ `docker/.env` (không in mật khẩu).
**DB / Client / `quietMethods`:** 1 file seed mới (`zzz_fix88_wrong_pet_gifts.sql`). Không migration, không sửa seed cũ, không sửa `.as`/SWF/H5 bundle, không sửa `quietMethods`, không `make game reset`, không `git push`, không `--amend`.

---

## 1. Các commit cục bộ (A → E + style)

| Phần | Commit | Thông điệp |
|---|---|---|
| **A** | `c04613b0` | `feat(seed): FIX_88 A - fix wrong pet gift awards, Platinum Egg, slot 2000745, and creature 2074` |
| **B** | `89a9a578` | `feat(item): FIX_88 B - lock 11 PRS soul items and item 1540 with usage hints` |
| **C** | `5e6d5c2b` | `feat(activity): FIX_88 C - set BossDaily cap to 10 in one shared constant` |
| **D** | `df08f7b6` | `feat(awaken): FIX_88 D - increase Awakening miss pity step from 1% to 5%` |
| **E** | `256eda13` | `docs: FIX_88 E - update boss-daily, events, item-inventory, stat-feature-foundation, and changelog` |
| **Style** | `5ee7d973` | `style: FIX_88 gofmt giftseed and shop slot test` |

---

## 2. Tóm tắt thay đổi theo từng phần

### Phần A — Dữ liệu (`zzz_fix88_wrong_pet_gifts.sql`)
- **`supabase/seeds/zzz_fix88_wrong_pet_gifts.sql`** (`43` dòng, UTF-8 không BOM, `BOM_CHECK=False`, idempotent trong `begin`/`commit`):
  - `1169` Chìa Khoá Kim Ngưu: `award_id` `455 → 367` (giữ `quality = 15`, `where item_id = 1169 and type = 12 and award_id = 455`).
  - `1444` Chứng Nhận Nuôi Pet Cực Phẩm: `award_id` `331 → 32` (giữ `quality = 19`, `where item_id = 1444 and type = 12 and award_id = 331`).
  - Xóa dòng `type = 12` của `1540` và 11 món Chân Hồn (`5303, 5304, 5305, 5342, 5351, 6187, 6196, 6201, 6295, 6527, 6528`).
  - `6983` Trứng Bạch Kim: xóa 2 dòng `type = 12`, thêm 7 dòng `type = 29` (`id` `357001..357007`, `"guaranteed": true`): `2335×26`, `4162×1`, `3836×1`, `4595×2`, `6769×16`, `653×4`, `6883×1`.
  - Shop slot `2000745` (`item_id = 1540`, shop `67`): đặt `is_enabled = false`.
  - Quái `2074`: sửa tên `Ma Nh?n` → `Ma Nhãn`.
- **`supabase/seeds/auto_apply_seeds.txt`**: nối dòng `apply zzz_fix88_wrong_pet_gifts.sql` vào cuối manifest.
- **`internal/testsupport/giftseed/giftseed.go`** (`125` dòng): thêm hằng số `WrongPetGifts = "zzz_fix88_wrong_pet_gifts.sql"`.
- **Test mới:**
  - `internal/application/item/gift_box_fix88_seed_test.go` (`71` dòng)
  - `internal/infrastructure/persistence/postgres/fix88_wrong_pet_gifts_db_test.go` (`125` dòng, dùng `openFix80ATestPool(t)` đọc cổng từ `docker/.env`)

### Phần B — Khoá mở và lời nhắc (`usageHints`)
- **`internal/application/item/usage_hint.go`** (`68` dòng): thêm 12 món (`1540` và 11 món Chân Hồn) với đúng nguyên văn lời nhắc theo mục B; thêm `hasUsageHint(templateID int) bool`.
- **`internal/application/item/package_cost.go`** (`90` dòng): thêm `hasUsageHint` vào `PackageOpenCost` và `IsChoicePackage`.
- **`internal/application/item/service.go`** (`2663` dòng, file cũ): chỉ thêm 4 dòng chặn `hasUsageHint(it.TemplateID)` trả `pkgerrors.ErrCannotUseItem` trong `UseItemOnTarget`.
- **Test mới:**
  - `internal/application/item/usage_hint_fix88_test.go` (`202` dòng)
  - `internal/presentation/rtmp/handlers/item/usage_hint_fix88_test.go` (`67` dòng)
  - `internal/presentation/rtmp/handlers/shop/slot_disabled_fix88_test.go` (`82` dòng)

### Phần C — Sổ Tay Ma Thú 10 lượt
- **`internal/application/activity/boss_daily_service.go`** (`262` dòng): đổi `bossDailyDefaultTotal = 16` → `BossDailyDefaultTotal = 10` (một hằng số duy nhất).
- **`internal/presentation/rtmp/handlers/activity/boss_daily.go`** (`317` dòng): xóa hằng số trùng, dùng lại `appactivity.BossDailyDefaultTotal`.
- **Cập nhật test cũ theo U2:** `boss_daily_service_test.go` (`302` dòng), `boss_daily_vip_fix21_test.go` (`57` dòng, đổi `16/17 → 10/11`), `boss_daily_test.go` (`98` dòng).
- **Test mới:**
  - `internal/application/activity/boss_daily_fix88_test.go` (`110` dòng)
  - `internal/presentation/rtmp/handlers/activity/boss_daily_fix88_test.go` (`40` dòng)

### Phần D — Thức Tỉnh cộng 5%
- **`internal/application/awaken/gacha.go`** (`227` dòng): đổi `AwakenPityStepPercent` từ `1` → `5`, cập nhật ghi chú đầu file ghi nguồn `S31` (4399) / `S32` (Lezi), giữ `AwakenBuyGoldPerItem = 10` là giả định. Không thêm trần `awakenAdd`, không đổi tỉ lệ gốc/bạc/item `4913`/điểm.
- **Test mới:** `internal/application/awaken/gacha_fix88_test.go` (`109` dòng).

### Phần E — Tài liệu
- `docs/memory/boss-daily.md`: `total = 10`, nguồn VPT `6127`.
- `docs/memory/events-lottery-floppass.md`: cap `10 lượt` (`FIX_88`, nguồn VPT `6127`).
- `docs/memory/item-inventory.md`: thêm mục `FIX_88 Notes` ghi 12 món trong `usageHints`, các chốt chặn `hasUsageHint`, và cảnh báo dò tên nhầm `"Chân Hồn"` với `"Chấn Hồn"` (`797`).
- `docs/memory/stat-feature-foundation.md`: cập nhật dòng Awakening Round 20 sang `AwakenPityStepPercent=5` (`S31`/`S32`).
- `docs/CHANGELOG_FIXES.md`: thêm 1 dòng `FIX_88`.

*(Toàn bộ file `.go` mới/sửa có `0` comment inline trong thân hàm và `<= 317` dòng, ngoại trừ `service.go` cũ `2663` dòng chỉ thêm 4 dòng guard.)*

---

## 3. Bằng chứng ĐỎ → XANH cho từng test 🔴

- **Phần A (`c04613b0`):**
  - `go test -v -count=1 ./internal/application/item -run TestFix88Seed` → **FAIL**:
    - `TestFix88Seed_PlatinumEggHasSevenGuaranteedRows`: `open D:\MCG\MCG-Copy\supabase\seeds\zzz_fix88_wrong_pet_gifts.sql: The system cannot find the file specified.`
    - `TestFix88Seed_ManifestAppliesAfterOldGiftSeeds`: `manifest missing "apply zzz_fix88_wrong_pet_gifts.sql"`
  - `GOARCH=amd64 go test -v -count=1 ./internal/infrastructure/persistence/postgres -run TestFix88A` → **FAIL** (không skip, kết nối thẳng cổng `55432`):
    - `found 4 type=12 awards pointing to use_lv=0 or 496/531, want 0`
    - `found 11 award rows pointing to 797, want 0`
    - `item 1169 got (type=12 award=455 quality=15), want (12 367 15)`
    - `item 1444 got (type=12 award=331 quality=19), want (12 32 19)`
    - `item 6983 still has 2 type=12 rows, want 0`
    - `6983 items = map[531:1 798:1], want map[653:4 2335:26 3836:1 4162:1 4595:2 6769:16 6883:1]`
    - `slot 2000745: item_id=1540 is_enabled=true, want 1540/false`
    - `creature 2074 name = "Ma Nh?n", want "Ma Nhãn"`
    - `found 1 creatures with '?' in name, want 0`
  - Sau khi nạp seed: `TestFix88Seed`, `TestAutoApplyManifest_CoversAllZZZFixSeeds`, `TestFix88A` → **PASS**.

- **Phần B (`89a9a578`):**
  - `TestFix88B_UsageHintItemsNeverConsumedEvenWithLegacyAwards` → **FAIL** toàn bộ 12 món: `UseItem` trả `consumed=true`, `message="Đã mở Item."`, trừ stack `2→1`, giao pet `496`/`825`/`1344`/`797`; `UseMultiItem` lỗi `insufficient items`.
  - `TestFix88B_Handler_HintItemsShowMessageAndStayIntact` → **FAIL** cả Flash và H5: `UseItem(1540) stack=2, want 3`.
  - Sau khi sửa `usage_hint.go`, `package_cost.go`, `service.go`: `TestFix88B` (`app/item`, `h/item`, `h/shop`) và toàn bộ `app/prs` (kể cả `5303` & `30× 5351`) → **PASS**.

- **Phần C (`5e6d5c2b`):**
  - `TestFix88C_BattlePath_10thAllowed11thBlocked` → **FAIL**: `expected 11th battle attempt blocked by 10-turn daily cap`
  - `TestFix88C_CardPath_10thAllowed11thBlocked` → **FAIL**: `expected 11th card attempt blocked by 10-turn daily cap`
  - `TestFix88C_LegacyStateOverCap13BlockedThenResetsNextDay` → **FAIL**: `expected legacy n=13 battle blocked`
  - `TestFix88C_BossDailyGetData_TotalIs10WithServiceAndDefault` → **FAIL**: `default payload.total = 16, want 10`
  - Sau khi đổi sang hằng số duy nhất `BossDailyDefaultTotal = 10`: cả `app/activity` và `h/activity` → **PASS**.

- **Phần D (`df08f7b6`):**
  - `TestFix88D_MissAddsLiteralFiveAndTen` → **FAIL**: `1st miss got success=false awakenAdd=1, want false / 5`
  - `TestFix88D_BaseRate30WorstRollFails14TimesHitsOn15th` → **FAIL**: `attempt 1 got success=false awakenAdd=1, want false / 5`
  - `TestFix88D_LegacyNonMultipleOfFivePityAddsFive` → **FAIL**: `got success=false awakenAdd=4, want false / 8`
  - Sau khi đổi `AwakenPityStepPercent = 5`: toàn bộ 25 test `app/awaken` → **PASS**.

---

## 4. Kết quả nạp seed `zzz_fix88_wrong_pet_gifts.sql` hai lần

File kiểm tra `BOM_CHECK=False` (UTF-8 không BOM). `max_award_id` trước khi nạp là `356139`.

### Trước khi nạp
- `bad_use_lv_or_496_531 = 4` (`1169→455`, `1444→331`, `1540→496`, `6983→531`)
- `count_797 = 11`
- `1178→367`, `1806→367`
- `6983`: 2 dòng `type=12` (`531`, `798`)
- `slot 2000745`: `sid=67, item_id=1540, is_enabled=t`
- `creature 2074`: `Ma Nh?n`
- `bad_pets` (`player.character_pets`): `0`; `held_items` (`player.character_items`): `0`

### Lần 1 (`ON_ERROR_STOP=1`)
```
BEGIN
UPDATE 1
UPDATE 1
DELETE 14
DELETE 2
INSERT 0 7
UPDATE 1
UPDATE 1
COMMIT
```
- `11 rows` cho nhóm `item_id` kiểm tra: `1169→367 (q=15)`, `1178→367 (q=15)`, `1444→32 (q=19)`, `1806→367 (q=23)`, `6983` có 7 dòng `type=29` (`357001..357007`, `"guaranteed": true`).
- `bad_use_lv_or_496_531 = 0`, `count_797 = 0`, `slot 2000745 is_enabled = f`, `creature 2074 = Ma Nhãn`.

### Lần 2 (`ON_ERROR_STOP=1`)
```
BEGIN
UPDATE 0
UPDATE 0
DELETE 0
DELETE 7
INSERT 0 7
UPDATE 1
UPDATE 1
COMMIT
```
- Trạng thái sau lần 2 **giống hệt** lần 1 (11 dòng, `bad_use_lv_or_496_531 = 0`, `count_797 = 0`, `slot 2000745 is_enabled = f`, `creature 2074 = Ma Nhãn`).

### Nạp lại dữ liệu game cho `mcgame-server`
- Restart `mcgame-server`: `Game data loaded {"tables": 92, "total_records": 177223}` (giảm đúng `9` bản ghi từ `177232`: `-14 - 2 + 7 = -9`).

---

## 5. Rà soát các đường mở quà trong `h/item/` & tham chiếu 16 lượt

### Rà soát `h/item/` (Phần B)
- `UseItem`, `UseMultiItem` / `openPackageBatch`, `OnUsePackageByMoney`, `SelMultiItemByIdx`, `UseWeddingBag`, `UseRedBag`: đều đi qua `applyItemEffect` (chạy `usageHintResult(tpl)` đầu tiên) hoặc bị chặn qua `PackageOpenCost` / `IsChoicePackage` (`hasUsageHint`).
- `ItemToTarget` → `Service.UseItemOnTarget`: **không đi qua `applyItemEffect`** — đã bổ sung guard `if hasUsageHint(it.TemplateID) { return nil, pkgerrors.ErrCannotUseItem }` trước khi trừ stack.

### Rà soát số `16` Sổ Tay Ma Thú (Phần C)
- Đã grep toàn bộ `internal/`, `cmd/`, `dashboard/`, và `frontend/`: không còn chỗ nào khác ghi giới hạn `16` lượt cho BossDaily ngoài 5 file đã sửa (`boss_daily_service.go`, `boss_daily.go`, `boss_daily_service_test.go`, `boss_daily_vip_fix21_test.go`, `boss_daily_test.go`).
- Xác nhận chỉ còn duy nhất 1 hằng số `BossDailyDefaultTotal = 10` ở `internal/application/activity/boss_daily_service.go:20`.

---

## 6. Kiểm chứng tổng thể (`GOARCH=amd64`)

- **`gofmt -l`** trên các file `.go` LF thay đổi (sau commit `5ee7d973`): **rỗng** (`slot_disabled_fix88_test.go` và `giftseed.go` đã format sạch). Lưu ý 4 file cũ có sẵn CRLF trong `HEAD` (`1b0bd019`) không đổi line-ending: `boss_daily_service.go`, `boss_daily_service_test.go`, `gacha.go`, `boss_daily_test.go`.
- **`go vet ./...`:** `VET_EXIT=0`.
- **`go build -o bin/gameserver ./cmd/gameserver`:** `BUILD_EXIT=0`.
- **`GOARCH=amd64 go test -count=1 ./...`:** `TEST_EXIT=0`.
- **`CGO_ENABLED=1 GOARCH=amd64 go test -race -count=1` (7 gói):**
  - `internal/application/item`: PASS (`61.759s`)
  - `internal/application/activity`: PASS (`1.367s`)
  - `internal/application/prs`: PASS (`1.400s`)
  - `internal/application/awaken`: PASS (`1.630s`)
  - `internal/presentation/rtmp/handlers/item`: PASS (`42.451s`)
  - `internal/presentation/rtmp/handlers/activity`: PASS (`2.072s`)
  - `internal/presentation/rtmp/handlers/shop`: PASS (`1.391s`)
  - **`RACE_EXIT=0`**.
- **Test DB thật (chạy thẳng từ host qua cổng `55432`, KHÔNG skip):**
  - `GOARCH=amd64 go test -v -count=1 ./internal/infrastructure/persistence/postgres -run TestFix88A` → `PASS` (`0.12s`, `DB_TEST_EXIT=0`, `0` skipped).
- **Dựng lại `mcgame-server`:** `docker compose --env-file docker/.env -f docker/docker-compose.yml up -d --build mcgame-server` → exit `0`. Log khởi động:
  ```
  2026-12-29T19:30:05.341+0700 INFO gamedata/manager.go:69 Game data loaded {"tables": 92, "total_records": 177223}
  2026-12-29T19:30:05.348+0700 INFO bossloot/service.go:54 boss loot loaded {"entry_count": 30, "boss_count": 10}
  2026-12-29T19:30:05.353+0700 INFO gameserver/main.go:1140 Loaded active dungeon runs on startup {"count": 0}
  2026-12-29T19:30:05.353+0700 INFO gameserver/main.go:1363 Monolith server started {"rtmp_address": "0.0.0.0:1935", "public_http_address": "0.0.0.0:8080", "admin_http_address": "0.0.0.0:8081"}
  ```

---

## 7. Khác biệt so với TASK

- Thêm 1 commit nhỏ `5ee7d973` (`style: FIX_88 gofmt giftseed and shop slot test`) để sửa `gofmt` trên 2 file LF mà không dùng `--amend`.
- Không có khác biệt nào về hành vi, dữ liệu DB hay phạm vi so với `TASK_FIX88.md`.
