# Maze, Secret Treasure Hunt & Auto Task (`FEAT_08A`)

- **Report:** [FEAT_08A_MAZE_STH_AUTOTASK.md](../FEAT_08A_MAZE_STH_AUTOTASK.md)
- **Migration:** `supabase/migrations/20261216170841_feat_08a_maze_sth_autotask.sql` (`player.sth_rankings` + `upsert_sth_ranking`, `list_sth_score_ranks`, `list_sth_speed_ranks`)
- **Stat Features:** `FeatureMaze`, `FeatureSTH`, `FeatureAutoTask` in `internal/domain/statfeature/statfeature.go`
- **Static Getters:** `internal/gamedata/phase6_getters.go` (`GetMaze`, `ListMazes`, `GetMeventMap`, `ListMeventMaps`, `GetMeventType`, `ListMeventTypes`)

## Clusters & RPCs (44 total)

1. **Maze (`15` RPCs — `application/maze`, `handlers/maze`), rewritten in `FIX_83`, see the section below:**
   - `getMazePreDate`, `refreshMaze`, `enterMaze`, `getMazeData`, `mazeLeave`, `mazeBuyRecoverNum`, `mazeBuySkipNum`, `mazeConfirm`, `mazeSkip`, `answerMazeQuestion`, `getMazeShopItem`, `buyMazeShopItem`, `getMazeLottery`, `mazeDrop`, `mazeRecover`.
2. **Secret Treasure Hunt (`18` RPCs — `application/sth`, `handlers/sth`, `postgres/phase6a_sth_repository.go`):**
   - `getSTHInfo`, `openSTHPanel`, `joinSTH`, `rollSTH`, `moveSTH`, `sthTriggerEvent`, `sthBattleWin`, `sthFriendHelp`, `sthHelpFriend`, `sthQuickFinish`, `sthAddStep`, `sthRefreshMap`, `sthResetCD`, `sthBuyKey`, `sthGetAward`, `sthGetChestAward`, `sthGetRank`, `sthGetSpeedRank`.
3. **Auto Task & Sweep (`12` RPCs — `application/quest/{autotask_sweep,task_sweep}.go`, `handlers/quest/autotask_sweep.go`):**
   - `autoTaskStart`, `autoTaskQuick`, `autoTaskCancel`, `autoTaskGetInfo`, `autoTaskFinish`, `autoTaskRefresh`, `taskSweepStart`, `taskSweepFinish`, `taskSweepCancel`, `taskSweepGetInfo`, `taskSweepAddTimes`, `taskSweepGetAward`.

## Key Rules
- Every `.go` file in Phase 6A is split `<= 400` lines (`<= 392` actual) with `0` inline comments below `package`.
- Currency rewards/deductions run exclusively through `Character.AddBasicCurrency` / `DeductBasicCurrency` / `AddCurrency` / `DeductCurrency`.
- **`FIX_18` Guards (2026-12-18):** `sth.advanceGrid` sets `pendingStop=true` and `sth.ResolveStop` rejects calls without `pendingStop`, clearing it immediately.
- **`FIX_26` STH Entry Check (`2026-12-18`):** `handlers/sth/handler.go::STHPlayIsInGroup` (`sthPlayIsInGroup` Responder RPC) now returns `{"openflag": true, "group": !inTeam}` (or `{"openflag": false, "group": false}` without a valid character) instead of a raw boolean, matching Flash `SecretTreasureHuntPanel.ifShowPanel` (`#1069 Property openflag not found on Boolean`) and H5. Note: `SecretTreasureHuntPanel.showPanel` lines 1706–1708 `#1009` on first open stems from Flash Flex deferred child creation (`secretTreasureHuntPT/XY/Auto`) in read-only `.as`.
- **`FIX_87` NPC `2351` (*Sứ Giả Bí Cảnh*) Entry Routing (`2026-12-29`):** Option `enter_secret_realm` (`handlers/npc/secret_realm.go`) sends `onSTHShowPanel` on H5 (`IsWebSocket()`) with no `onNpcMsg`, and sends `onNpcMsg(2351, "Hãy bấm biểu tượng [Thám Hiểm Bí Cảnh] ở khu hoạt động để tham gia.")` on Flash (activity icon `59` is enabled and delivered untouched by `AdaptActivityListForFlash`). The other three options remain `"Tính năng đang phát triển"`.
- **`FIX_66` Guards (`2026-12-26`):**
  - `AutoTaskSweepService` adds per-character locking, strict `autoTaskCatalog` lookup, duplicate/insufficient-silver checks before voucher/silver deduction, `DurationMs - 3000ms` completion gate, active-task requirement for `CompleteByGold`, and day rollover that resets only daily counts while preserving active/queued/finished tasks.
  - `TaskSweep` enforces a shared `5/day` quota across types (cancel does not refund), scales Type 3 multi-round quota and rewards, rejects `useBook=true` without item `3630` before charging silver/gold/quota, reports real `snum` (used count) and `st` (elapsed ms) in `initTaskSweepPanel`, computes proportional remaining gold in `taskSweepLeftTimeCheck` (matching Flash `TaskSweepPanel.as:2055` and H5 `calcGoldBuyout`; H5 `onBt1Click` reads `currentData.gold` for Type 3 while Flash computes `max(1, ceil(min*0.5))`), and handles both modes `1` and `2` of `taskFinishByGold`.
  - **`FIX_66_R1` (`N2`, `N3`):** When reopening an active sweep, `InitSweepPanelForChar` uses saved `sweepRounds` for both `battleCount` and `gold`, and clamps `st` to `totalMs - 2000ms` so H5/Flash clients count down 2s and trigger `taskSweepEnd` after offline expiry.
  - The maze never trusts the `rightNum` a client reports. Since `FIX_83` the server asks and judges the questions itself.

## Mê Trận (`FIX_83`)

- **Frame:** a one-player dungeon run (`me_tran`, map 2007, 60 minutes). The walk is saved in the progress of the run, so it survives a restart and a login on the same channel. `FeatureMaze` only keeps the day: chest colour, free refreshes, entries. An unfinished walk from before `FIX_83` gives its entry back once.
- **Entry:** level 120+, alone, once a day. The entry comes back if the maze cannot be opened. Refresh the chest colour twice for free, then 5 gold at 70%. The best colour costs nothing more.
- **Board:** 6 columns and 9 rows, GO is cell 0 and END is cell 53. `Route` goes right and down, 13 moves. 25 actions, one per move. The end pays the chest, no actions left means out without a chest. About 97% of walks reach the end if no cell is skipped.
- **Cells:** 14 kinds, weights from `data_tbl_maze.rate`. A cell must be settled or skipped before the next move. Battles pay 20/30/40/100% of `BasicGetExp[level]` on a win; a loss costs 20% health of the character and the pet and the walk goes on. A right answer pays 10%.
- **Luck** raises attack, defence, speed and health by 20% in the remaining battles (`BattleRules.PlayerBoostPct`).
- **Trades** (shop, dropping prizes, extra charges, refresh) are all or nothing. The lottery needs room for every open prize, otherwise a full bag could be used to draw again.
- **Daily activity 36** counts when the end is reached, not at the entry.
- **Clients:** H5 gets `showMazeDiscPanel`, `showMazeShopPanel`, `showMazeLotteryPanel`. The Flash client has no listener for them, so it gets the same choices as a menu. NPC 2573 inside the maze always opens that menu. Questions are a menu on both.
- **`mazeRecover`** takes `{recover: true}` and one charge, only in the maze and outside battle. The old version healed by any number the client sent, on any map.
- **Numbers:** `internal/application/maze/balance_m44.go` (`M26`, `M27`, `M44`).
