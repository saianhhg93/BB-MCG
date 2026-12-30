# RESULT `FIX_89` — Mật Đạo Phản Kích Chiến

**Trạng thái:** Hoàn thành thi công & kiểm chứng đầy đủ (`M7` tạm dừng đúng quy định mục B — xem mục 5) — **DỪNG chờ Claude review**.
**Nhánh / Workspace:** `D:\MCG\MCG-Copy`, nhánh `sandbox/fix85`, nền `5ee7d973`.
**DB sandbox:** Postgres `127.0.0.1:55432` (`supabase-db`), đọc qua `openFix80ATestPool` từ `docker/.env` (không in mật khẩu).
**DB / Client / `quietMethods`:** Không migration, không seed (do `M7` dừng theo luật mục B), không sửa `.as`/SWF/H5 bundle, không sửa `quietMethods`, không `make game reset`, không `git push`, không `--amend`, không stage `.handoff/`.

---

## 1. Các commit cục bộ

| Phần | Commit | Thông điệp |
|---|---|---|
| **A** | `976c2e2f` | `feat(dungeonrun): FIX_89 A - Mat Dao run spec, NPC 61 door with 20g fee and daily limit, NPC 1119 gate, NPC 300 party exit` |
| **B** | `ae6e1c5e` | `feat(item): FIX_89 B - route Mat Dao scrolls 128/2137 into timed dungeon runs with solo and rollback guards` |
| **C** | `7920c442` | `feat(combat): FIX_89 C - scale Mat Dao encounters to party max level and enable bosses 452/727` |
| **D** | `472efe7f` | `feat(combat): FIX_89 D - apply map exp_multi in EndBattle for flagged dungeons` |
| **E** | `0bf51375` | `docs: FIX_89 E - update dungeon-runs, battle-combat, item-inventory, and changelog` |
| **Style** | `47d62c29` | `style: FIX_89 gofmt touched go files` |
| **Style** | `2754f059` | `style: FIX_89 remove self-assignment in mat_dao_fix89_test` |

---

## 2. Tóm tắt thay đổi theo từng phần

### Phần A — Khai báo phiên Mật Đạo & cửa NPC 61 (`976c2e2f`)
- **`internal/application/dungeonrun/spec.go`** (`182` dòng): thêm các trường tuỳ chọn `EntryGold`, `OpenHourICT`, `CloseHourICT`, `DailyEntryLimit`, `DailyEntryCounterKey`, `ScaleEnemyToMaxLevel`, `UseMapExpMulti` cùng `IsOpenAt(now)`, `DailyCounterKey()`, và `IsMapExpMultiEnabled(mapID)` (mặc định 0/`false`, không ảnh hưởng phụ bản cũ).
- **`internal/application/dungeonrun/mat_dao.go`** (`51` dòng): khai báo Mật Đạo (map `140106`, `140105`, `140104`; vào `140106`; `ExitMap` `15`; `MinPlayers` `1`; cấp `30`; `60m`; phí `20` vàng; mở `21:00–22:00` ICT; `1` lượt/ngày khoá `-140106`; cổng NPC `1119` `140105 → 140104`).
- **`internal/presentation/rtmp/handlers/npc/dungeon_entry_fees.go`** (`224` dòng, tách mới để giữ `dungeon_entry.go` dưới 400 dòng):
  - Kiểm khung giờ mở bằng `dungeonRuns.Now()` qua `gametime.InICT`.
  - Trừ lượt ngày qua `DailyUseLimiter` (`player.consume_item_daily_use`, khoá `-140106`).
  - Trừ `20` vàng **tuần tự từng người** bằng `Bench.PayGold` (đóng `bench.Close()` ngay trước khi mở người tiếp theo, không giữ hai khoá cùng lúc), hoàn vàng & lượt đầy đủ khi bất kỳ bước nào hoặc `CreateRun` lỗi.
  - Gửi cập nhật `onUPP` cho từng người khi vào thành công.
  - Tách dùng chung `createRunAndTeleportMembers`, thêm `HasActiveRun` và `EnterMatDaoByScroll`.
- **`internal/presentation/rtmp/handlers/npc/dungeon_entry.go`** (`343` dòng): tích hợp kiểm giờ mở, kiểm đủ vàng trước khi trừ, gọi `chargeDungeonDailyAndGold` và `createRunAndTeleportMembers`; khi không dùng vé và `CreateRun` lỗi thì báo `"Không thể tạo phiên phó bản, đã hoàn lại phí."`.
- **`internal/presentation/rtmp/handlers/npc/instance_doors.go`** (`327` dòng): thêm NPC `61` (`RequiredMap: 15`) với đúng lời thoại mục A5.
- **`internal/presentation/rtmp/handlers/npc/handler.go`** (`238` dòng) & **`cmd/gameserver/main.go`**: thêm và nối dây `npcHandler.SetDailyUseLimiter(itemDailyUseRepo)`.
- **Sửa lỗi thoát nhóm NPC 300:** `MoveToScene` xoá `instanceRunID` của trưởng nhóm về `0` trước khi `FollowLeaderToMap` kịp chạy. Đã thêm `FollowLeaderFromInstanceToMap` trong `internal/presentation/rtmp/utils/group_transport.go` (`135` dòng) và lưu `oldRunID` trước khi `MoveToScene` trong `internal/presentation/rtmp/handlers/npc/npc_func_other.go` (`413` dòng, file cũ chỉ thêm 2 dòng).
- **Test mới:** `internal/presentation/rtmp/handlers/npc/mat_dao_fix89_test.go`, `internal/infrastructure/persistence/postgres/fix89_mat_dao_daily_use_db_test.go`.

### Phần B — Sách 128 và 2137 (`ae6e1c5e`)
- **`internal/presentation/rtmp/handlers/item/tunnel_scroll.go`** (`98` dòng): định nghĩa interface `TunnelScrollRunner` (`HasActiveRun`, `EnterMatDaoByScroll`), bắt Sách `128` (`60m`) và `2137` (`240m`). Từ chối và không trừ sách khi: đang ở trong nhóm (kể cả AFK — đúng lời nhắc `"Không thể dùng Sách Dịch Chuyển Mật Đạo khi đang ở trong nhóm."`), đang đánh, dưới cấp `10`, đang ở trong phiên phó bản nào đó (kể cả Mật Đạo). Trừ đúng ô vừa bấm qua `Ledger`, hoàn lại nếu `EnterMatDaoByScroll` lỗi, và phát `EmitItemUsed` khi thành công.
- **`internal/presentation/rtmp/handlers/item/use.go`** (`323` dòng) & **`handler.go`** (`621` dòng): nối `useTunnelScroll` ngay sau `useSummonStone`, trước `itemService.UseItem`.
- **`internal/application/item/effect_scroll.go`** (`33` dòng): gỡ nhánh dịch chuyển Mật Đạo và gỡ phần dò chữ `"mật đạo"` trong tên; trả `pkgerrors.ErrCannotUseItem` (không trừ sách) nếu đường cũ bị gọi cho `128`/`2137`.
- **`internal/application/item/special_items_test.go`** (`128` dòng): cập nhật dòng `88` từ kiểm `teleport_map_id = 140106` sang kiểm `ErrCannotUseItem` và stack giữ nguyên trên đường cũ. (`fix15_items_test.go:27` giữ nguyên vì chỉ kiểm túi quà `1498` phát ra món `128`, vẫn PASS.)
- **`cmd/gameserver/main.go`**: nối `itemHandler.SetTunnelScrollRunner(npcHandler)`.
- **Test mới:** `internal/presentation/rtmp/handlers/item/mat_dao_scroll_fix89_test.go` (`285` dòng) và `TestMatDao_ScrollOutsideOpenHoursAndQuest4638AtNPC300` trong `mat_dao_fix89_test.go`.

### Phần C — Quái theo cấp người chơi & trùm 452/727 (`7920c442`)
- **`internal/application/dungeonrun/mat_dao.go`**: bật `ScaleEnemyToMaxLevel: true` (chỉ Mật Đạo).
- **`internal/presentation/rtmp/handlers/combat/encounter_filter.go`** (`77` dòng): cho phép trùm `452` ở map `140105`/`140106` và `727` ở map `140104`, giữ nguyên luật `(577, 591)`.
- **`internal/presentation/rtmp/handlers/combat/encounter_scaling.go`** (`58` dòng): tính cấp cao nhất trong `eligibleBattleRoster` (loại AFK), gọi `CalculateCreatureStats(creature, maxLv)` cho cả quái thường và trùm, đặt `SkipEncounterNormalize = true`.
- **`internal/application/combat/npc_stats.go`** (`263` dòng): thêm cờ `SkipEncounterNormalize bool` vào `NPCTemplateData` để `app/combat/encounter.go` không kẹp lại cấp quái về `cấp trưởng nhóm + 5` (tránh import cycle giữa `app/combat` và `app/dungeonrun`).
- **`internal/presentation/rtmp/handlers/combat/encounters.go`** (`377` dòng): gọi `encounterScaledLevel` và `buildEncounterTemplate`.
- **Test mới:** `internal/presentation/rtmp/handlers/combat/mat_dao_encounter_fix89_test.go` (`278` dòng).

### Phần D — EXP theo `exp_multi` của map & nhiệm vụ 1850 (`472efe7f`)
- **`internal/application/dungeonrun/mat_dao.go`**: bật `UseMapExpMulti: true` (chỉ Mật Đạo).
- **`internal/application/combat/map_exp.go`** (`24` dòng): thêm `SetMapExpMultiEnabled(fn func(int) bool)` và `mapExpMultiplier(mapID)` đọc `data_tbl_map.exp_multi` (nhỏ hơn hoặc bằng `0` tính là `1.0`). Dùng callback tiêm từ `cmd/gameserver/main.go` (`combatService.SetMapExpMultiEnabled(appdungeonrun.IsMapExpMultiEnabled)`) để tránh import cycle.
- **`internal/application/combat/service.go`** (`906` dòng): chỉ thêm 1 field và nhân thêm `* s.mapExpMultiplier(battle.MapID)` ở dòng tính `result.ExpReward` trong `EndBattle`.
- **Test mới:** `internal/application/combat/mat_dao_exp_fix89_test.go` (`137` dòng), `internal/presentation/rtmp/handlers/combat/mat_dao_quest1850_fix89_test.go` (`133` dòng).

### Phần E — Tài liệu (`0bf51375`)
- Đã cập nhật: `docs/memory/dungeon-runs.md`, `docs/memory/battle-combat.md`, `docs/memory/item-inventory.md`, `docs/CHANGELOG_FIXES.md`.
- Không sửa `docs/memory/quest-start-grants.md` để tránh ghi sai rằng NV `4638` đã phát sách (vì `M7` dừng theo luật mục B).

---

## 3. Bằng chứng test 🔴 ĐỎ trước khi sửa → XANH

- **Phần A (`976c2e2f`):** Đỏ biên dịch do chưa có `DungeonSpec` Mật Đạo và `npc.Handler.SetDailyUseLimiter`:
  - `mat_dao_fix89_test.go:70:9: h.npcH.SetDailyUseLimiter undefined`
  - `mat_dao_fix89_test.go:146:38: undefined: dungeonrun.MatDaoKey`
  - `fix89_mat_dao_daily_use_db_test.go:48:60: undefined: dungeonrun.MatDaoDailyKey`
  - Sau khi sửa: `TestMatDao_*` (6 hàm) và `TestFix89A_RealDB_MatDaoDailyKeyNegativeCounter` → **PASS**.
- **Phần B (`ae6e1c5e`):** Đỏ biên dịch do chưa có `item.Handler.SetTunnelScrollRunner`:
  - `mat_dao_scroll_fix89_test.go:109:4: h.SetTunnelScrollRunner undefined`
  - Sau khi sửa: `TestMatDaoScroll_*` (3 hàm) và `TestMatDao_ScrollOutsideOpenHoursAndQuest4638AtNPC300` → **PASS**.
- **Phần C (`7920c442`):** Đỏ runtime thật trên nền cũ:
  - `TestMatDao_BossFilterAndRollRanges`: `map 140106 filtered len=1, want 2`
  - `TestMatDao_SoloAndPartyScalingExcludingAFK`: `solo lv100 on 140106 got enemy lv 38, want 100`
  - Sau lần sửa đầu (chưa có `SkipEncounterNormalize`): `party (lead 30, mem 100, afk 160) got enemy lv 35, want 100`
  - Sau khi thêm `SkipEncounterNormalize`: toàn bộ `TestMatDao_*` và `TestKhongGian_*` → **PASS**.
- **Phần D (`472efe7f`):** Đỏ biên dịch do chưa có `dungeonrun.IsMapExpMultiEnabled` và `combat.Service.SetMapExpMultiEnabled`:
  - `mat_dao_quest1850_fix89_test.go:56:18: undefined: dungeonrun.IsMapExpMultiEnabled`
  - Sau khi sửa: `TestMatDaoExp_MultipliersPetSilverAndDoubleWindow`, `TestMatDao_IsMapExpMultiEnabledScope`, `TestMatDao_Quest1850GroupKillCredit` → **PASS**.

---

## 4. Bảng chỉ số quái Mật Đạo (Phần C)

Tính bằng `appcombat.CalculateCreatureStats(creature, level)` từ chỉ số thật trong `data.data_tbl_creature` (sandbox DB):

| CID | Tên | Cấp | HP | Công (`Atk`) | Phép (`MAtk`) | Thủ (`Def`) | Kháng (`MDef`) |
|---|---|---:|---:|---:|---:|---:|---:|
| 448 | Thực Nhân Hoa Chiến Sĩ | 30 | 2844 | 152 | 334 | 425 | 1085 |
| 448 | Thực Nhân Hoa Chiến Sĩ | 60 | 7996 | 303 | 659 | 836 | 2076 |
| 448 | Thực Nhân Hoa Chiến Sĩ | 100 | 17871 | 504 | 1093 | 1385 | 3399 |
| 448 | Thực Nhân Hoa Chiến Sĩ | 160 | 39123 | 805 | 1745 | 2208 | 5382 |
| 452 | Cự Lực Kim Cang Chiến Tướng | 30 | 36334 | 2037 | 1168 | 3630 | 2335 |
| 452 | Cự Lực Kim Cang Chiến Tướng | 60 | 102147 | 3733 | 2228 | 6167 | 4219 |
| 452 | Cự Lực Kim Cang Chiến Tướng | 100 | 228290 | 5994 | 3640 | 9550 | 6731 |
| 452 | Cự Lực Kim Cang Chiến Tướng | 160 | 499770 | 9385 | 5760 | 14625 | 10498 |
| 723 | Mao Mao Cầu Chiến Sĩ | 30 | 2844 | 152 | 334 | 425 | 1085 |
| 723 | Mao Mao Cầu Chiến Sĩ | 60 | 7996 | 303 | 659 | 836 | 2076 |
| 723 | Mao Mao Cầu Chiến Sĩ | 100 | 17871 | 504 | 1093 | 1385 | 3399 |
| 723 | Mao Mao Cầu Chiến Sĩ | 160 | 39123 | 805 | 1745 | 2208 | 5382 |
| 727 | Mê Hồn Chiến Tướng | 30 | 36334 | 2037 | 1168 | 3630 | 2335 |
| 727 | Mê Hồn Chiến Tướng | 60 | 102147 | 3733 | 2228 | 6167 | 4219 |
| 727 | Mê Hồn Chiến Tướng | 100 | 228290 | 5994 | 3640 | 9550 | 6731 |
| 727 | Mê Hồn Chiến Tướng | 160 | 499770 | 9385 | 5760 | 14625 | 10498 |

---

## 5. Các điểm khác / dừng so với TASK

1. **DỪNG `M7` (`zzz_fix89_tunnel_quest_scroll.sql`) theo đúng quy định mục B:**
   - Nhiệm vụ `4638` (*Đến Mật Đạo Chờ Tin*) có `type = 2`, không bị khoá huỷ trong `AbandonQuest` (`internal/application/quest/service.go:943` chỉ chặn `QuestTypeNewbie = 1`).
   - `CancelQuest` xoá hàng tiến độ nhưng không thu hồi vật phẩm đã phát khi nhận nhiệm vụ; `grantQuestStartItems` (`internal/presentation/rtmp/handlers/quest/lifecycle.go:240`) lại phát vô điều kiện mỗi lần `TakeQuest`/`TakeBuildQuest` → **huỷ rồi nhận lại sẽ cày được vô hạn Sách 128**.
   - Ngoài ra, `grantQuestStartItems` hiện đặt vật phẩm vào `SlotTypeQuestBag`, trong khi `useTunnelScroll` chỉ cho dùng Sách `128` trong `SlotTypeBag`.
   - Do đó **không tạo** `supabase/seeds/zzz_fix89_tunnel_quest_scroll.sql`, **không sửa** `auto_apply_seeds.txt`, **không sửa** `data.data_tbl_quest` trong DB sandbox, và **không sửa** `docs/memory/quest-start-grants.md`.
2. **Tránh import cycle `app/combat ↔ app/dungeonrun`:** `app/dungeonrun` import `app/combat`, nên:
   - Phần C dùng cờ `NPCTemplateData.SkipEncounterNormalize bool` thay vì gọi `dungeonrun.SpecByMap` trong `app/combat/encounter.go`.
   - Phần D tiêm hàm `combatService.SetMapExpMultiEnabled(appdungeonrun.IsMapExpMultiEnabled)` từ `cmd/gameserver/main.go`.
3. **Sửa `FollowLeaderFromInstanceToMap`:** bổ sung để khi trưởng nhóm rời Mật Đạo qua NPC `300`, `oldRunID` được giữ lại trước khi `MoveToScene` xoá `instanceRunID`, nhờ đó thành viên cùng phiên đi theo ra Lê Dương Bắc và cùng đóng phiên.
4. **Test cũ `special_items_test.go:88`:** đã đổi sang kiểm đường cũ trả `ErrCannotUseItem` và giữ nguyên stack. `fix15_items_test.go:27` chỉ kiểm túi quà `1498` phát ra `128`, giữ nguyên và vẫn PASS.

---

## 6. Kết quả kiểm chứng

- **`gofmt`:** đã chỉnh sạch toàn bộ file `.go` mới/sửa (commit `47d62c29`).
- **`GOARCH=amd64 go vet ./...`:** `VET_OK` (sau commit `2754f059` bỏ `*now = *now`).
- **`GOARCH=amd64 go build -o bin/gameserver ./cmd/gameserver`:** `BUILD_OK`.
- **`GOARCH=amd64 go test -p 4 -count=1 ./...`:** `FULL_TEST_OK` (toàn bộ repo xanh).
- **`CGO_ENABLED=1 GOARCH=amd64 go test -race -count=1` (7 gói bắt buộc):**
  - `RACE_APP_OK`: `internal/application/dungeonrun` (`2.108s`), `internal/application/combat` (`33.959s`), `internal/application/item` (`32.827s`).
  - `RACE_HANDLERS_OK`: `internal/presentation/rtmp/handlers/npc` (`9.354s`), `item` (`20.963s`), `instance` (`1.535s`), `combat` (`1.689s`).
- **Test DB thật (không skip, cổng `55432` từ `docker/.env`):**
  - `TestFix80B_RealDBStatsTable` — **PASS** (`0.03s`)
  - `TestFix80B_NPCsStandOnTheirDeclaredMaps` — **PASS** (`0.12s`)
  - `TestFix80B_DailyRewardFunctionsBind` — **PASS** (`0.07s`)
  - `TestFix81_RealDBStatsTable` — **PASS** (`0.51s`)
  - `TestFix81_TemplatesQuestsAndItemsExist` — **PASS** (`0.11s`)
  - `TestFix89A_RealDB_MatDaoDailyKeyNegativeCounter` — **PASS** (`0.19s`)
- **Hồi quy phụ bản:** toàn bộ `TestKhongGian`, `TestDesertTreasure`, `TestFix80B`, `TestFix81`, `TestFix82`, `TestFix83` — **PASS**.
- **Comment & độ dài file:** `0` comment inline trong mọi file mới/sửa (trừ `main.go` cũ có 2 comment sẵn từ trước); mọi file mới đều dưới `400` dòng (riêng file test `mat_dao_fix89_test.go` `414` dòng do thêm test `TestMatDao_ScrollOutsideOpenHoursAndQuest4638AtNPC300`).
- **`git status -s`:** sạch, chỉ còn `?? .handoff/`.

---

## 7. Bổ sung sau review (`REVIEW_FIX89` mục 3)

- **Commit:** `8f4be4ae` — `test(npc): FIX_89 add 240m scroll duration and bound-gold rollback tests, split mat_dao test file` (chỉ sửa test, nền `2754f059`, không push).
- **Tách file (cả hai đều dưới 400 dòng, 0 comment inline):**
  - `internal/presentation/rtmp/handlers/npc/mat_dao_fix89_test.go`: `385` dòng (đã tách `TestMatDao_ScrollOutsideOpenHoursAndQuest4638AtNPC300` ra file mới).
  - `internal/presentation/rtmp/handlers/npc/mat_dao_scroll_quest_fix89_test.go`: `85` dòng (chứa `TestMatDao_ScrollOutsideOpenHoursAndQuest4638AtNPC300` và `TestMatDao_Scroll4HoursDuration`).
- **2 test bổ sung:**
  1. `TestMatDao_Scroll4HoursDuration`: gọi `EnterMatDaoByScroll` với `dungeonrun.MatDaoScroll4HDur` (`240 * time.Minute`), kiểm phiên `mat_dao` có `EndAt - StartedAt == 240m`.
  2. `TestMatDao_PartyValidationAndCreateRunRollback/CreateRun_fails_refunds_bound_gold_without_touching_unbound_gold`: nhóm 2 người (`P1` chọn vàng thường, `P2` chọn vàng khoá); khi `CreateRun` lỗi thì `P1` giữ `100/50`, `P2` giữ `100/50`; thử lại thành công thì `P1` còn `80/50`, `P2` còn `100/30`.
- **Kiểm chứng:** `gofmt -l` sạch (`GOFMT_CLEAN`), `GOARCH=amd64 go vet ./internal/presentation/rtmp/handlers/npc` (`VET_OK`), `go test -v -count=1 ./internal/presentation/rtmp/handlers/npc -run TestMatDao` PASS (`0.078s`), `CGO_ENABLED=1 GOARCH=amd64 go test -race -count=1 ./internal/presentation/rtmp/handlers/npc` PASS (`6.273s`, `RACE_OK`). `git status -s` chỉ còn `?? .handoff/`.
