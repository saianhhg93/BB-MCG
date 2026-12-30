# RESULT `FIX_87` — Không Gian Đa Chiều & Nối NPC Sứ Giả Bí Cảnh `2351`

**Trạng thái:** Hoàn thành thi công & kiểm chứng đầy đủ — **DỪNG chờ Claude review**.
**Nhánh / Workspace:** `D:\MCG\MCG-Copy`, nhánh `sandbox/fix85`, nền `33448bb7`.
**DB / Client / `quietMethods`:** Không migration, không sửa seed, không sửa `.as`/SWF/H5 bundle, không sửa `quietMethods`, không `make game reset`, không `git push`, không `--amend`.

---

## 1. Các commit cục bộ (A → D)

| Phần | Commit | Thông điệp |
|---|---|---|
| **A** | `71147da2` | `feat(dungeonrun,npc): FIX_87 A - Khong Gian Da Chieu dungeon, ticket expiry, quest bag, and door map checks` |
| **B** | `edcb773d` | `feat(combat): FIX_87 B - allow Mysterious Monster 591 in map 577 random encounters` |
| **C** | `3613a03b` | `feat(npc): FIX_87 C - route NPC 2351 enter_secret_realm for H5 and Flash` |
| **D** | `8e1628fd` | `docs(dungeonrun,sth): FIX_87 D - update dungeon-runs, maze-sth-autotask, and changelog` |

---

## 2. Tóm tắt thay đổi theo từng phần

### Phần A — Không Gian Đa Chiều, vé 2 túi (K2), kiểm hạn vé (K1), kiểm map cửa vào/ra
- **`internal/application/dungeonrun/spec.go`** (`153` dòng): thêm cờ `CheckTicketExpiry bool` vào `DungeonSpec`.
- **`internal/application/dungeonrun/khong_gian.go`** (`44` dòng, mới): khai báo `khong_gian_da_chieu` (`StageKey: dungeon_khong_gian_da_chieu`), maps `[516, 577]`, `EntryMap: 516`, `ExitMap: 55`, `MinLevel: 50`, `TicketID: 2352` (`Sách Không Gian Đa Chiều`), `CheckTicketExpiry: true`, `MinPlayers: 1`, `Duration: 60m`, `Gates`: `2199` (`516 → 577`), `2200` (`577 → 516`). Để trống `Battles`, `Final`, `QuestIDs`, `EnemyLevel`, `Rejoin`.
- **`internal/presentation/rtmp/handlers/npc/instance_doors.go`** (`321` dòng):
  - Thêm `RequiredMap int` cho `instanceDoorSpec` và `instanceExitSpec`.
  - Thêm cửa `1172` (`RequiredMap: 55`, `TargetMap: 516`, đúng nguyên văn lời thoại mục A.2).
  - Thêm cửa ra `2201` (`RequiredMap: 516`, `TargetMap: 55`, `TargetName: "Điêu Linh Thôn"`, đúng nguyên văn lời thoại mục A.2).
  - Trong `handleInstanceDoorScript`, kiểm `RequiredMap` cho `inst_exit_*` và `inst_door_enter_*`; sai map thì trả `true, nil` (không trừ vé, không dịch chuyển).
- **`internal/presentation/rtmp/handlers/npc/dungeon_entry.go`** (`359` dòng):
  - Thêm `ticketLookupResult` (`ticketMissing`, `ticketExpired`, `ticketValid`), hàm thuần `selectEntryTicket`, `entryTicketTemplate`, `checkEntryTicket`, `takeEntryTicketLedger`.
  - Dùng `h.itemService.GetAllItems(ctx, charID)` lọc đúng `SlotTypeBag` và `SlotTypeQuestBag` (ưu tiên `SlotTypeBag` trước, sau đó `SlotIndex`, `ID`).
  - Khi `spec.CheckTicketExpiry == true`, dùng `appitem.ResolveItemExpiryMs(it, tpl)` so với `h.dungeonRuns.Now().UnixMilli()`, bỏ qua vé quá hạn (không xoá); nếu chỉ có vé quá hạn thì báo `[tên]: [Sách Không Gian Đa Chiều] đã hết hạn` (khác câu thiếu vé).
  - Giữ nguyên `hasBagTicket` và `takeTicketLedger` (chỉ túi thường) cho `dungeon_actions.go`, `dungeon_chest.go`, `dungeon_scripts.go`.
- **Test mới:** `internal/presentation/rtmp/handlers/npc/khong_gian_fix87_test.go` (`375` dòng), `internal/presentation/rtmp/handlers/npc/khong_gian_tickets_fix87_test.go` (`178` dòng).

### Phần B — Quái Vật Thần Bí (`591` ở map `577`)
- **`internal/presentation/rtmp/handlers/combat/encounter_filter.go`** (`63` dòng, mới): thêm `isAllowedBossRandomEncounter` (chỉ cho phép cặp `mapID == 577 && creatureID == 591`), `filterRandomEncounterCreatures`, `pickRandomMapCreature`, `selectRandomMapCreaturesWithRoll`.
- **`internal/presentation/rtmp/handlers/combat/encounters.go`** (`391` dòng): chỉ thay vòng lọc bằng `filterRandomEncounterCreatures(currentMapID, mapCreatures)` và thân `selectRandomMapCreatures` bằng `selectRandomMapCreaturesWithRoll(entries, count, nil, nil)`.
- **Test mới:** `internal/presentation/rtmp/handlers/combat/khong_gian_encounter_fix87_test.go` (`289` dòng).

### Phần C — NPC Sứ Giả Bí Cảnh (`2351`)
- **`internal/presentation/rtmp/handlers/npc/secret_realm.go`** (`20` dòng, mới): `handleSecretRealmEnter(ctx)` gửi `onSTHShowPanel` (0 tham số, không kèm `onNpcMsg`) khi `ctx.Connection.IsWebSocket()`, và gửi `onNpcMsg(2351, "Hãy bấm biểu tượng [Thám Hiểm Bí Cảnh] ở khu hoạt động để tham gia.")` khi Flash.
- **`internal/presentation/rtmp/handlers/npc/npc_script.go`** (`560` dòng — file cũ 558 dòng, chỉ tách `case "enter_secret_realm":` sang `h.handleSecretRealmEnter(ctx)`, 3 mục còn lại giữ nguyên).
- **Test mới:** `internal/presentation/rtmp/handlers/npc/secret_realm_fix87_test.go` (`67` dòng).

### Phần D — Tài liệu
- `docs/memory/dungeon-runs.md`: thêm mục **Không Gian Đa Chiều (Maps 516, 577) (`FIX_87`)**.
- `docs/memory/maze-sth-autotask.md`: thêm ghi chú định tuyến NPC `2351` `enter_secret_realm` (H5 vs Flash, icon `59`).
- `docs/CHANGELOG_FIXES.md`: thêm 1 dòng `FIX_87`.

---

## 3. Lưu ý quan trọng cho Claude review

### 3.1 `ExitMapOf` khi hết 60 phút (không sửa khung dùng chung)
- Rời thủ công qua NPC `2201` (`inst_exit_2201`): về map `55` (Điêu Linh Thôn), đóng phiên qua `OnSceneLeaveRun`.
- Hết 60 phút (`DungeonLifecycle.Tick` → `expireRun`): theo quy ước hiện có của `internal/application/dungeonrun/rejoin.go:63-72` (`ExitMapOf`), mọi phó bản `Rejoin: false` khi bị evict bởi timeout/disconnect sẽ về `SafeReturnMapID` (`9`, Đông Huyền Thành) — khớp thông báo trong `dungeon_lifecycle.go` và các test cũ (`dungeon_lifecycle_fix80a_test.go`, `fix83_tower_test.go`). Phiên đóng sạch không lỗi dù `Final == nil`, vào lại phải có Sách khác.
- Không sửa `ExitMapOf` / `dungeon_lifecycle.go` để tránh phá hành vi của các phó bản cũ.

### 3.2 Xác minh activity `59` cho Flash
- `SELECT * FROM data.list_activity_configs() WHERE id = 59`: `id=59`, `name='Thám Hiểm Bí Cảnh'`, `style_name='mijinglixian'`, `sort_type=59`, `enable=t`, `type=2`, `flag=50`.
- `AdaptActivityListForFlash` (`internal/infrastructure/rtmp/callback_activity_flash.go`) dùng `FlashMaxActivityStyleID = 83`, nên icon `59` được gửi nguyên vẹn cho client Flash.

### 3.3 Xác minh DB nền trước thi công
- `data.data_tbl_npc`: `1166` (map 55), `1172` (map 55), `2199` (map 516), `2200` (map 577), `2201` (map 516), `2351` (map 9).
- `data.data_tbl_map`: `55` (`t=1`, safe `800,180`), `516` (`t=-1`, `copy_flag=3`, safe `1500,1300`), `577` (`t=-1`, `copy_flag=3`, safe `1225,700`).
- `data.data_tbl_item_template` `2352`: `Sách Không Gian Đa Chiều`, `t=1440`, `stack_max=1`, `type=508`, `use_type=4`.
- `data.data_tbl_quest` `5001`: `min_level=50`, `max_level=160`, `start_npc=1166`, `finish_npc=1166`, `rt=2`, `rn=50000`, `lm=1`, thưởng `2352` x1 bound.
- `data.data_tbl_map_creature`: map `516` có 4 dòng (`832–835`, Lv50); map `577` có 16 dòng thường (`587–590`, rate `0..99`, `boss_flag=0`) + 1 dòng `591` (Lv102, rate `99..100`, `boss_flag=2`, `exp=10000`).
- `data.data_tbl_creature_loot`: `591` có 8 dòng loot (gồm `5683` rate 1000, `1526` rate 50, `4838`/`4839` rate 1).

---

## 4. Bằng chứng ĐỎ → XANH

- **Phần A (trên nền `33448bb7`):**
  - Chạy `go test -v -count=1 ./internal/presentation/rtmp/handlers/npc -run TestKhongGian` → **FAIL** toàn bộ ca mới (`TestKhongGian_SoloEntryAndPrompt`: no `onList`; `TestKhongGian_PartyEntryAndValidation/*`: không dịch chuyển/không báo lỗi; `TestKhongGian_TicketPriorityAndExpiry/*`: không vào được; `TestKhongGian_OldDungeonQuestBagAndNoExpiryCheck/*`: không vào được — lưu ý 2 subtest này ban đầu báo thiếu cấp 60 do setup test dùng cấp 50, đã nâng cấp 60 trước khi chạy XANH).
  - Sau khi thi công: toàn bộ `TestKhongGian_*` **PASS**.
- **Phần B (trên nền `71147da2`):**
  - Chạy `go test -v -count=1 ./internal/presentation/rtmp/handlers/combat -run TestKhongGian` → **FAIL compile** vì chưa có hàm `filterRandomEncounterCreatures` và `pickRandomMapCreature` (ghi rõ theo `TASK_FIX87.md` §1).
  - Sau khi thi công: toàn bộ `TestKhongGian_*` và cả package `handlers/combat` **PASS** (`0.434s`).
- **Phần C (trên nền `edcb773d`):**
  - Chạy `go test -v -count=1 ./internal/presentation/rtmp/handlers/npc -run TestSecretRealm` → **FAIL**:
    - `H5_enter_secret_realm_sends_only_onSTHShowPanel`: `got []`
    - `Flash_enter_secret_realm_sends_guide_onNpcMsg`: `got [[2351 Tính năng đang phát triển]]`
    - 2 subtest `other_three_options_unchanged_*`: **PASS**
  - Sau khi thi công: toàn bộ `TestSecretRealmEnvoy_H5AndFlash` và cả package `handlers/npc` **PASS** (`6.908s`).

---

## 5. Kết quả 3 phép thử gỡ bỏ (mutation tests)

Mỗi phép thử chạy trực tiếp trên mã đã commit, không commit, khôi phục ngay bằng `git checkout -- <file>`:

1. **Tắt kiểm hạn vé** (`dungeon_entry.go`: `if checkExpiry {` → `if false && checkExpiry {`):
   - `FAIL: TestKhongGian_PartyEntryAndValidation/one_expired_book`
   - `FAIL: TestKhongGian_TicketPriorityAndExpiry/expired_plus_valid_keeps_expired_and_takes_valid`
   - `FAIL: TestKhongGian_TicketPriorityAndExpiry/expired_in_bag_plus_valid_in_quest_bag_takes_quest_bag`
2. **Tắt kiểm map của script** (`instance_doors.go`: `exitSpec.RequiredMap > 0 &&` và `door.RequiredMap > 0 &&` → `false &&`):
   - `FAIL: TestKhongGian_GatesAndRemoteScriptGuards`
   - `FAIL: TestKhongGian_RemoteEntryAndExitFromMap9`
3. **Bỏ điều kiện chỉ map 577** (`encounter_filter.go`: bỏ `mapID == khongGianFloor2MapID && `):
   - `FAIL: TestKhongGian_FilterAndRollRange`

---

## 6. Kiểm chứng tổng thể (`GOARCH=amd64`)

- **`gofmt -l`** trên toàn bộ file `.go` thay đổi so với `33448bb7`: **rỗng**.
- **Số dòng & inline comment:** mọi file `.go` mới/sửa đều `<= 391` dòng (ngoại trừ `npc_script.go` cũ 558 → 560 dòng, chỉ tách `case "enter_secret_realm":`), **0** inline comment trong thân hàm.
- **`go vet ./...`:** `VET_EXIT=0`.
- **`make build`:** `Build complete: bin/gameserver` (`BUILD_EXIT=0`).
- **`GOARCH=amd64 go test -count=1 ./...`:** **exit 0** (toàn bộ package có test đều PASS).
- **`CGO_ENABLED=1 GOARCH=amd64 go test -race -count=1` (6 gói):**
  - `internal/application/dungeonrun`: PASS (`2.036s`)
  - `internal/application/item`: PASS (`37.138s`)
  - `internal/presentation/rtmp/handlers/npc`: PASS (`17.039s`)
  - `internal/presentation/rtmp/handlers/combat`: PASS (`1.495s`)
  - `internal/presentation/rtmp/handlers/instance`: PASS (`1.370s`)
  - `internal/presentation/rtmp/handlers/scene`: PASS (`1.372s`)
- **Test DB thật (2 lượt liên tiếp, KHÔNG skip):**
  - Lưu ý: container `supabase-db` không expose cổng `54322` ra host (`5432/tcp` nội bộ), nên đã biên dịch test binary Linux (`bin/postgres_fix87.test`, đã xoá ngay sau khi chạy) và chạy qua container tạm `--rm` trên network `mcgame-copy_default` với `FIX80A_TEST_DB_URL`.
  - Lượt 1 (`RUN1_EXIT=0`): `TestFix80B_RealDBStatsTable`, `TestFix80B_NPCsStandOnTheirDeclaredMaps`, `TestFix81_RealDBStatsTable`, `TestFix81_TemplatesQuestsAndItemsExist` (16 quests checked) — **PASS**, **0 skip**.
  - Lượt 2 (`RUN2_EXIT=0`): tương tự — **PASS**, **0 skip**.
- **Vệ sinh DB sandbox:** `player.characters = 2`, `player.instance_runs (status='active') = 0`.
- **`git diff --name-only 33448bb7`:** chỉ 15 file trong `docs/` và `internal/` (KHÔNG có `supabase/`, `frontend/`, `.as`, `.swf`, `bin/`, `.handoff/`, `dispatcher.go`).
- **`git status -sb`:** `## sandbox/fix85`, chỉ untracked `?? .handoff/`.

---

## 7. Dựng lại `mcgame-server` & Log khởi động

Lệnh: `docker compose --env-file docker/.env -f docker/docker-compose.yml up -d --build mcgame-server` → **exit 0**.

```
2026-12-29T18:59:44.952+0700 INFO gameserver/main.go:204 Starting MCGame Server {"environment": "development", "name": "BB MCG", "mode": "monolith", "line_id": 0}
2026-12-29T18:59:44.975+0700 INFO postgres/db.go:49 Database connection established {"host": "db", "port": 5432, "database": "postgres"}
2026-12-29T18:59:45.003+0700 INFO postgres/db.go:49 Database connection established {"host": "db", "port": 5432, "database": "postgres"}
2026-12-29T18:59:45.037+0700 INFO redis/client.go:35 Connected to Redis {"addr": "redis:6379", "db": 0}
2026-12-29T18:59:49.155+0700 INFO gamedata/manager.go:69 Game data loaded {"tables": 92, "total_records": 177232}
2026-12-29T18:59:49.186+0700 INFO bossloot/service.go:54 boss loot loaded {"entry_count": 30, "boss_count": 10}
2026-12-29T18:59:49.191+0700 INFO gameserver/main.go:1140 Loaded active dungeon runs on startup {"count": 0}
2026-12-29T18:59:49.191+0700 INFO gameserver/main.go:1363 Monolith server started {"rtmp_address": "0.0.0.0:1935", "public_http_address": "0.0.0.0:8080", "admin_http_address": "0.0.0.0:8081"}
2026-12-29T18:59:49.191+0700 INFO rtmp/server.go:162 RTMP server started {"address": "0.0.0.0:1935", "max_connections": 1000, "proxy_protocol": true}
2026-12-29T18:59:49.191+0700 INFO adminhttp/server.go:294 Public HTTP/WebSocket server starting {"addr": "0.0.0.0:8080"}
2026-12-29T18:59:49.191+0700 INFO adminhttp/server.go:301 Internal Admin HTTP server starting {"addr": "0.0.0.0:8081"}
```

*(Cảnh báo duy nhất là `ADMIN_DASHBOARD_SECRET` dùng giá trị mặc định trong môi trường dev — không liên quan `FIX_87`.)*
