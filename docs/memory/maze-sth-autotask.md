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
3. **Auto Dungeon (`6` RPCs — `application/autodungeon`, `handlers/quest/auto_dungeon.go`):**
   - `getAutoTaskData`, `autoTaskStart`, `autoTaskCancel`, `autoTaskComplete`, `autoTaskCompleteByGold`, `autoTaskGetAward`.
4. **Task Sweep (`7` RPCs — `application/quest/{autotask_sweep,task_sweep}.go`, `handlers/quest/autotask_sweep.go`):**
   - `initTaskSweepPanelByClient`, `getTaskBattleTime`, `taskSweepSure`, `taskSweepCancel`, `taskSweepEnd`, `taskSweepLeftTimeCheck`, `taskFinishByGold`.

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

## Tự động hoàn thành phụ bản (`FIX_90`)

- **Package & State:** tách sang `internal/application/autodungeon` để tránh vòng import với `app/quest` / `app/dungeonrun`. Lưu trạng thái ở khóa riêng `FeatureAutoDungeon` (`auto_dungeon`), không đè lên `FeatureAutoTask` của quét Tinh Cung. `queue` là mảng có thứ tự, tự động tiến khi offline.
- **Migration (`20261229132923_fix90_auto_dungeon.sql`):** 3 hàm SQL (`player.reserve_auto_dungeon`, `player.release_auto_dungeon`, `player.has_cleared_dungeon`), quy ước `run_id = 0` trong `player.instance_daily_rewards` là suất của tự động hoàn thành (chung 1 lần thưởng/ngày với tự đánh; Kho Báu Đại Mạc giới hạn 1 lần tự động/ngày nhưng tự đánh vẫn không giới hạn).
- **Bảng `tid` & từ chối:** nhận 9 `tid` (`1, 2, 3, 4, 7, 10, 11, 12, 16`); giá bạc theo bảng H5 (`100k–200k`), vàng hoàn thành nhanh gốc `9/10/12` (giảm dần theo thời gian còn lại, ít nhất `1`). `13–15` báo chưa mở; `5, 6, 8, 9` báo hiện chỉ có độ Dễ.
- **Lượt & giới hạn:** miễn phí theo cấp thật (`<100`: `0`, `100–119`: `1`, `>=120`: `2`); hết lượt hoặc dưới cấp 100 tốn Sách `3630`. Tối đa `5` lần bắt đầu/ngày, tách riêng khỏi quét Tinh Cung.
- **Thưởng & nguyên tử:** rút thưởng boss cuối (`dungeonrun.CalcFinalRewardForSpec`) một lần lúc bắt đầu rồi lưu lại. `Start` kiểm đủ 8 điều kiện rồi giữ suất → trừ vé/sách → trừ bạc (ưu tiên bạc khoá) → lưu trạng thái, lỗi bước nào hoàn ngược hết. `Cancel` đang chạy trả EXP theo số trận đã xong (dưới 3 phút là 0, không hoàn phí/suất); `Cancel` đang chờ kiểm chỗ túi trước, hoàn bạc đúng loại + vé/sách khoá + nhả suất (giảm lượt ngày chỉ khi còn cùng `ReserveDay`). `GetAward` kiểm chỗ cho toàn bộ vật phẩm trước, lỗi hoàn ngược giữ nguyên thưởng.
- **Task Sweep guard:** `TaskSweepSure` kiểm `len(args) < 3` trước khi đọc `args[2]`, tránh panic. Không cài `autoTaskSweepSure`/`autoTaskSweepCancel` vì Flash không bao giờ gọi.
