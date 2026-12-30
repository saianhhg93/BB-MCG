# RESULT_FIX80A_R1

- **Commit nền:** `3af2a5e0`
- **Commit mới (duy nhất, cục bộ, không amend, không push):** `9406ce5b` — `fix(fix80a): resolve R1-R6 concurrency, mid-battle eviction, real-handler E2E, rollback, and leader checks`
- **Trạng thái repo:** `main...origin/main [ahead 75]`, working tree chỉ còn `?? .handoff/` (không stage `.handoff/`).
- **DB / Seed / `.as` / H5 / `quietMethods`:** Không thay đổi.

## Tóm tắt sửa lỗi `R1–R6`

### `R1` — Khoá đồng thời theo phiên (`MutateProgress`)
- **Nguyên nhân:** `MutateProgress` đọc `Progress`, gọi `UpdateProgress` ngoài lock rồi ghi đè lại bộ nhớ, làm mất cập nhật khi nhiều thành viên ghi tiến độ cùng lúc.
- **Sửa đổi:**
  - `internal/application/dungeonrun/service.go`, `service_rewards.go`, `desert_treasure.go`: thêm `runLocks map[int64]*sync.Mutex`, `logger *zap.Logger`, `SetLogger`, `lockRun(runID)`, `runLeaderID(runID)`. `MutateProgress` giữ per-run lock suốt chuỗi đọc → `UpdateProgress` → cập nhật bộ nhớ (nhả `s.mu` khi gọi DB), và dọn `delete(s.runLocks, runID)` khi `EndRun` hoặc `markLeft` kết thúc phiên.
  - `cmd/gameserver/main.go`: nối `dungeonRunService.SetLogger(log)`.
- **RED → GREEN:** `TestMutateProgress_ConcurrentQuestFinishesAndBossWithWarn` (`internal/application/dungeonrun/service_r1_fix80a_test.go`):
  - **RED:** `round 1 lost quest finishes: got [5] (len=1), want 5`.
  - **GREEN:** PASS (dưới `-race`).

### `R2` — Đuổi người bị mời ra giữa trận ngay sau `ClearBattle()`
- **Nguyên nhân:** `FlushPendingEvictAfterBattle` được gọi trước `ClearBattle()` trong `OnStageBattlePlayEnd`, nên `conn.IsInBattle()` vẫn `true` và người chơi bị chờ tick 30s.
- **Sửa đổi:**
  - `internal/presentation/rtmp/handlers/combat/{handler,stage_bridge,battle}.go`: thêm `postBattleClear` hook (`SetPostBattleClearHook`), gọi ngay sau `ClearBattle()` + `AckBattleCleanup` (cả nhánh `!firstClaim`).
  - `internal/presentation/rtmp/handlers/instance/{stage_playend,dungeon_lifecycle}.go`: gỡ gọi sớm `FlushPendingEvictAfterBattle` trong `OnStageBattlePlayEnd`; xử lý đuổi âm thầm khi phiên đã hết hạn.
  - `cmd/gameserver/main.go`: nối `combatHandler.SetPostBattleClearHook(dungeonLifecycle.FlushPendingEvictAfterBattle)`.
- **Kiểm chứng:** `TestDesertTreasure_MidBattleKickEvictsImmediatelyOnEndBattle` đi qua `GroupKick(2)` giữa trận → `combatSvc.EndBattle` → `combatH.EndBattle(2)` → xác nhận map về `9`, `instanceRunID == 0`, rời run ngay lập tức và vẫn nhận đủ quà Pharaoh (`4673`, `5122`). **PASS**.
  *(Ghi chú: bản code R2 được áp dụng trước khi chạy lại test handler thật, nên chứng minh qua test handler thật + phân tích nguyên nhân gốc tại `REVIEW_FIX80A.md` thay vì chụp log RED riêng.)*

### `R3` — Viết lại test E2E & bổ sung 6 kịch bản qua handler thật
- **File (đã tách `<= 400` dòng):**
  - `internal/presentation/rtmp/handlers/npc/desert_treasure_e2e_fix80a_test.go` (194 dòng): `TestDesertTreasure_FullTwoPlayerE2E` đi trọn 5 tầng bằng handler thật (`NpcScript("inst_door_enter_kho_bau_dai_mac")`, `SceneChange`, `ClickNpc`, `combatSvc.EndBattle` + `combatH.EndBattle`, `FinishQuest` qua event bus, `NpcScript("inst_exit_194")`), **không** gọi tắt `MarkLeft`.
  - `internal/presentation/rtmp/handlers/npc/desert_treasure_handlers_r1_fix80a_test.go` (180 dòng): thêm `TestDesertTreasure_MidBattleKickEvictsImmediatelyOnEndBattle`, `TestDesertTreasure_LeaderLeavesMemberStaysAndBecomesLeader`, `TestDesertTreasure_TwoPlayerGroupLeaveKeepsSurvivor`, `TestDesertTreasure_ChangeLineSameVsDifferentChannel`, `TestDesertTreasure_UseTrackBlockedWithoutConsumingItem`, `TestDesertTreasure_ThreePlayerBoss684QuestKillCredit`.
  - `internal/presentation/rtmp/handlers/npc/desert_treasure_e2e_repos_r1_test.go` (380 dòng), `desert_treasure_e2e_battle_repos_r1_test.go` (215 dòng), `desert_treasure_e2e_harness_r1_test.go` (293 dòng).
- **Lỗi harness đã xử lý trong quá trình chạy:** thêm `dtNoopBattleLogRepo`, trả `pkgerrors.ErrNotFound` từ `dtMemBattleRepo.GetByID`/`GetByParticipant` để fallback sang `endedBattles`, nối `questSvc.SetCharacterRepository`/`SetItemService`, tách người chơi 2 khỏi nhóm trong `UseTrack`, và để trưởng nhóm gọi `SceneChange(gate)` khi `FollowLeaderToMap` kéo cả nhóm sang tầng kế.
- **Kết quả:** **7/7 PASS** (`0.074s`).

### `R4` — Hoàn vé qua sổ cái khi tạo phiên lỗi
- **Sửa đổi:** `internal/presentation/rtmp/handlers/npc/dungeon_entry.go` — thay `consumeTicketQuiet`/`AddItemToSlot(..., false, ...)` bằng `takeTicketLedger` (`OpenLedger` dưới `LockCharacter`) và `rollbackTickets` dùng `tx.ledger.Undo` + `Drain` + `SendLedgerBagUpdates` để giữ nguyên `IsBound`, stack, slot và đồng bộ túi đồ về client.
- **RED → GREEN:** `TestDesertTreasureEntry_RollbackPreservesBoundAndSyncsSlots`:
  - **RED:** `is_bound: false`, lệch đồng bộ slot vé.
  - **GREEN:** PASS.

### `R5` — Chặn trưởng nhóm hết máu / đang chiến đấu / AFK bấm boss
- **Sửa đổi:** `internal/presentation/rtmp/handlers/npc/dungeon_battle.go` — chặn ngay đầu `tryHandleDesertTreasureBattleClick` nếu trưởng nhóm đang trong trận, AFK, không tải được nhân vật, hoặc `CurrentHP <= 0`.
- **RED → GREEN:** `TestDesertTreasureBattle_DeadLeaderRejected`:
  - **RED:** `dead leader must not start battle or pull alive member in, roster=[2]`.
  - **GREEN:** PASS.

### `R6` — Log lỗi ghi thưởng, tránh spam đổi trưởng nhóm, `gofmt`, tách file `<= 400` dòng
- `internal/application/dungeonrun/desert_treasure_m35.go`: ghi log lỗi khi `MutateProgress` hoặc `SetPendingReward` thất bại trong `OnStageBattleEnd`.
- `internal/application/dungeonrun/service.go` & `internal/presentation/rtmp/handlers/instance/dungeon_lifecycle.go`: thêm `MarkLeftSilent`, `expireRun` gọi `evictPlayer(..., false)` để không spam `"đã trở thành trưởng nhóm mới"`. Test `TestDungeonLifecycle_ExpireRunDoesNotSpamLeaderChangeNotices`: **PASS**.
- `internal/presentation/rtmp/handlers/instance/stage_playend.go`: sửa thứ tự import đúng `gofmt`.
- Chuyển `TransferLeader` và `EndRun` từ `service.go` (421 → **364 dòng**) sang `service_rewards.go` (140 → **197 dòng**).
- Cập nhật `docs/CHANGELOG_FIXES.md`.

## Kiểm tra dòng & comment nội tuyến
- File mới & `service.go` đều `<= 400` dòng:
  - `service.go`: 364
  - `service_rewards.go`: 197
  - `service_r1_fix80a_test.go`: 86
  - `desert_treasure_e2e_fix80a_test.go`: 194
  - `desert_treasure_handlers_r1_fix80a_test.go`: 180
  - `desert_treasure_e2e_repos_r1_test.go`: 380
  - `desert_treasure_e2e_battle_repos_r1_test.go`: 215
  - `desert_treasure_e2e_harness_r1_test.go`: 293
- Không có inline comment trong thân hàm (`INLINE_COMMENT_CHECK_DONE`).

## Kết quả kiểm chứng (`GOARCH=amd64`)
- `gofmt -w` + `gofmt -l` trên toàn bộ 21 file `.go` sửa/mới: **`GOFMT_CLEAN`**.
- `go vet ./...`: **PASS** (exit 0).
- `go test -p 4 -count=1 ./...`: **PASS** (exit 0).
- `CGO_ENABLED=1 go test -race -count=1` trên 19 gói liên quan (+ `combat/effectmap`): **PASS** (exit 0, **0 data race**):
  - `internal/infrastructure/rtmp` (8.547s)
  - `internal/application/dungeonrun` (2.024s)
  - `internal/application/quest` (2.406s)
  - `internal/application/combat` (25.355s)
  - `internal/application/combat/effectmap` (1.363s)
  - `internal/application/scene` (1.361s)
  - `internal/application/events` (1.346s)
  - `internal/presentation/rtmp/utils` (1.576s)
  - `internal/presentation/rtmp/handlers/npc` (2.572s)
  - `internal/presentation/rtmp/handlers/scene` (1.437s)
  - `internal/presentation/rtmp/handlers/group` (1.392s)
  - `internal/presentation/rtmp/handlers/quest` (1.453s)
  - `internal/presentation/rtmp/handlers/auth` (4.084s)
  - `internal/presentation/rtmp/handlers/item` (16.275s)
  - `internal/presentation/rtmp/handlers/combat` (1.505s)
  - `internal/presentation/rtmp/handlers/chat` (2.790s)
  - `internal/presentation/rtmp/handlers/mount` (1.351s)
  - `internal/presentation/rtmp/handlers/pet` (4.321s)
  - `internal/presentation/rtmp/handlers/title` (1.348s)
  - `internal/presentation/rtmp/handlers/instance` (1.425s)
- `go build -o bin/gameserver ./cmd/gameserver`: **PASS** (exit 0).

## Docker `mcgame-server`
- `docker compose -f docker/docker-compose.yml up -d --build mcgame-server`: **Built & Started** sạch.
- `docker logs --tail 30 mcgame-server`:
  - `Game data loaded {"tables": 92, "total_records": 177216}`
  - `Loaded active dungeon runs on startup {"count": 0}`
  - `Monolith server started {"rtmp_address": "0.0.0.0:1935", "public_http_address": "0.0.0.0:8080", "admin_http_address": "0.0.0.0:8081"}`
  - `RTMP server started {"address": "0.0.0.0:1935", "max_connections": 1000, "proxy_protocol": true}`
  - Không có lỗi khởi động.

**DỪNG chờ Claude review.**
