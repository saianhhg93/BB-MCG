# Maze, Secret Treasure Hunt & Auto Task (`FEAT_08A`)

- **Report:** [FEAT_08A_MAZE_STH_AUTOTASK.md](../FEAT_08A_MAZE_STH_AUTOTASK.md)
- **Migration:** `supabase/migrations/20261216170841_feat_08a_maze_sth_autotask.sql` (`player.sth_rankings` + `upsert_sth_ranking`, `list_sth_score_ranks`, `list_sth_speed_ranks`)
- **Stat Features:** `FeatureMaze`, `FeatureSTH`, `FeatureAutoTask` in `internal/domain/statfeature/statfeature.go`
- **Static Getters:** `internal/gamedata/phase6_getters.go` (`GetMaze`, `ListMazes`, `GetMeventMap`, `ListMeventMaps`, `GetMeventType`, `ListMeventTypes`)

## Clusters & RPCs (44 total)

1. **Maze (`14` RPCs — `application/maze`, `handlers/maze`):**
   - `mazeEnter`, `mazeOut`, `mazeBegin`, `mazeAgain`, `mazeRefresh`, `mazeOpenBox`, `mazeOpenBoxAuto`, `mazeOpenBoxBatch`, `mazeChooseWay`, `mazeGetBoxInfo`, `mazeGetReward`, `mazeLottery`, `mazeShopBuy`, `mazeShopInfo`.
2. **Secret Treasure Hunt (`18` RPCs — `application/sth`, `handlers/sth`, `postgres/phase6a_sth_repository.go`):**
   - `getSTHInfo`, `openSTHPanel`, `joinSTH`, `rollSTH`, `moveSTH`, `sthTriggerEvent`, `sthBattleWin`, `sthFriendHelp`, `sthHelpFriend`, `sthQuickFinish`, `sthAddStep`, `sthRefreshMap`, `sthResetCD`, `sthBuyKey`, `sthGetAward`, `sthGetChestAward`, `sthGetRank`, `sthGetSpeedRank`.
3. **Auto Task & Sweep (`12` RPCs — `application/quest/{autotask_sweep,task_sweep}.go`, `handlers/quest/autotask_sweep.go`):**
   - `autoTaskStart`, `autoTaskQuick`, `autoTaskCancel`, `autoTaskGetInfo`, `autoTaskFinish`, `autoTaskRefresh`, `taskSweepStart`, `taskSweepFinish`, `taskSweepCancel`, `taskSweepGetInfo`, `taskSweepAddTimes`, `taskSweepGetAward`.

## Key Rules
- Every `.go` file in Phase 6A is split `<= 400` lines (`<= 392` actual) with `0` inline comments below `package`.
- Currency rewards/deductions run exclusively through `Character.AddBasicCurrency` / `DeductBasicCurrency` / `AddCurrency` / `DeductCurrency`.
- **`FIX_18` Guards (2026-12-18):** `sth.advanceGrid` sets `pendingStop=true` and `sth.ResolveStop` rejects calls without `pendingStop`, clearing it immediately. `maze.ConfirmStep` requires `inMaze && actNum > 0 && currentIndex < MazeTotalCells` and sets `lotteryPending` / `questionPending`, which `LotteryDraw` & `AnswerQuestion` consume atomically once per step.
- **`FIX_26` STH Entry Check (`2026-12-18`):** `handlers/sth/handler.go::STHPlayIsInGroup` (`sthPlayIsInGroup` Responder RPC) now returns `{"openflag": true, "group": !inTeam}` (or `{"openflag": false, "group": false}` without a valid character) instead of a raw boolean, matching Flash `SecretTreasureHuntPanel.ifShowPanel` (`#1069 Property openflag not found on Boolean`) and H5. Note: `SecretTreasureHuntPanel.showPanel` lines 1706–1708 `#1009` on first open stems from Flash Flex deferred child creation (`secretTreasureHuntPT/XY/Auto`) in read-only `.as`.
- **`FIX_66` Guards (`2026-12-26`):**
  - `AutoTaskSweepService` adds per-character locking, strict `autoTaskCatalog` lookup, duplicate/insufficient-silver checks before voucher/silver deduction, `DurationMs - 3000ms` completion gate, active-task requirement for `CompleteByGold`, and day rollover that resets only daily counts while preserving active/queued/finished tasks.
  - `TaskSweep` enforces a shared `5/day` quota across types (cancel does not refund), scales Type 3 multi-round quota and rewards, rejects `useBook=true` without item `3630` before charging silver/gold/quota, reports real `snum` (used count) and `st` (elapsed ms) in `initTaskSweepPanel`, computes proportional remaining gold in `taskSweepLeftTimeCheck` (matching Flash `TaskSweepPanel.as:2055` and H5 `calcGoldBuyout`; H5 `onBt1Click` reads `currentData.gold` for Type 3 while Flash computes `max(1, ceil(min*0.5))`), and handles both modes `1` and `2` of `taskFinishByGold`.
  - **`FIX_66_R1` (`N2`, `N3`):** When reopening an active sweep, `InitSweepPanelForChar` uses saved `sweepRounds` for both `battleCount` and `gold`, and clamps `st` to `totalMs - 2000ms` so H5/Flash clients count down 2s and trigger `taskSweepEnd` after offline expiry.
  - `maze.Service.AnswerQuestion` no longer trusts client `rightNum` or grants rewards (clears `questionPending` so players can continue until real quiz bank lands in `FIX_72`).
