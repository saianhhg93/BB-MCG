# Daily Act Panel (DailyActPanel — ViewManager 20001)

## Scope
Server-side support for the Flash client's `DailyActPanel` ("Sự kiện hàng ngày"): diary task counters, vitality/activity points, online-minute counter, and the activity-chest claim button.

## RPCs
| Method | Direction | Args | Response |
|---|---|---|---|
| `getDailyPanelAwardState` | client → server | none | `{gameintro, txkcBtn, txkcBtn2, fback, autot, vip}` (all bool) |
| `getCharDiaryData` | client → server | none | `{<taskId>: count, ..., act: int, ad: bool}` |
| `getTodayOnlineTime` | client → server | none | `{t: minutes_today, f: online_step_claimed}` |
| `getDailyActAward` | client → server | `tier int16` (0..4) | `{f: bool}` |
| `updateDiaryData` | server → client (push) | — | `{id: string, val: int, act: int, num?: int}` |

## Persistence
- `player.character_daily_act` (character_id, day, vitality_points, award_claimed, awarded_tier, awarded_at, task_counts JSONB, first_login_at, online_seconds_offline, updated_at). PK: (character_id, day).
- `data.daily_act_award_rewards` (tier 0..4, threshold, item_id, quantity, bound, icon_giid, note).
- All access goes through schema-qualified Postgres functions: `player.get_character_daily_act`, `player.touch_character_daily_act_login`, `player.increment_character_daily_act_task`, `player.claim_character_daily_act_award`, `data.list_daily_act_award_rewards`.
- Migration: `supabase/migrations/20260510095051_daily_act_panel.sql`.

## Day boundary
Server-local `time.Now()` truncated to date. Same convention as Boss Daily and Daily Sign-In.

## Vitality flow
- One funnel: `DailyActService.IncrementTask(charID, taskID, countDelta, actDelta)`.
- Producers v1: `OnLogin` → task `"29"` (+1 count, +1 act). All other diary tasks (1..28, 30) remain to be wired by their owning features.
- Every increment broadcasts `updateDiaryData` to the character's connection if online.

## Award claim
- Client always sends one tier index per click (0..4). Single claim per day (`award_claimed` bool covers all tiers).
- Claim grants a configured item via `itemService.AddItemWithBind` on success. `awarded_tier` and `awarded_at` are recorded for audit.

## Online time
- Tracked as "first login of day" + offline carry-over seconds. Reported in **minutes** in `getTodayOnlineTime`. `f` returns 0 in v1 (the online-step gift machine still lives in the in-memory `Handler.rewardStates`).

## Broadcaster adapter
- `DailyActBroadcaster` interface is satisfied by `*rtmp.Server.BroadcastToCharacter` (added at `internal/infrastructure/rtmp/server.go` line 309). No separate helper file was created — the method lives directly on the RTMP server struct. Wire in `main.go` with `dailyActService.SetBroadcaster(rtmpServer)`.

## Bootstrap wiring
- `main.go` has two near-duplicate bootstrap paths. `dailyActService` is constructed and injected at **both** sites (search for `dailySigninService` to locate them). The event bus `Register(dailyActService)` call also appears twice correspondingly.

## File layout
- `internal/domain/dailyact/{record,award,repository}.go`
- `internal/application/activity/daily_act_service.go`
- `internal/infrastructure/persistence/postgres/daily_act_repository.go`
- `internal/presentation/rtmp/handlers/activity/{progress.go,rewards.go,daily_act.go,handler.go}` (existing files modified; `daily_act.go` created)
- `supabase/migrations/20260510095051_daily_act_panel.sql`
- `supabase/seeds/data_daily_act_award_rewards.sql`

## Out of scope (todo for owners)
- Wiring task ids 1..28 and 30 from their producing features (dungeons, quests, pet duel, friend-farm, monster-kill counters). Each calls `DailyActService.IncrementTask(charID, "<id>", delta, actDelta)`.
- Real values for `getDailyPanelAwardState` (currently hardcoded `gameintro=true`).
- Persisting the online-step `f` index across restarts.

## Quiet methods
- `getCharDiaryData`, `getDailyPanelAwardState`, `getTodayOnlineTime`: already `true` (silenced) in `dispatcher.go`.
- `getDailyActAward`: set to `false` during dev (dispatcher.go line 98); flip to `true` only after the first end-to-end claim is confirmed by the user.


## FIX_22 Update (2026-12-18)
- `internal/application/activity/daily_act_events.go` tracks per-session online duration in `sessionStarts` (excluding offline time), auto-completes task `"33"` at `1800s`, and handles `EventBus` task recording (`OnMonsterKilled`, `OnBattleEnded`, `OnQuestFinished`, `OnGearStrengthened`, `OnItemUsed`).
- Online seconds flush atomically via `player.add_character_daily_act_online_seconds` in `postgres/daily_act_repository.go` and `dailyActService.OnDisconnect` wired in `cmd/gameserver/main.go`.

## FIX_28 Update (2026-12-18)
- `daily_act_events.go` classifies quests via `Name`/`FinishNPC` into real `data_tbl_diary` IDs (`1..8, 17, 19, 20`), maps monster kills to `"30"/"31"`, removes erroneous `"3"/"5"/"6"` cross-mappings, and applies 30-min delta ticks for `"33"`.
- Wired nil-safe `DailyTaskRecorder` hooks across `boss_daily.go` (`37`), `ppve_panel.go` (`48`), `handlers/instance` (`38/43`), `handlers/petarena` (`46`), `handlers/maze` (`36`), `handlers/minigame` (`26`), `handlers/astrology` (`9`).
- `handlers/activity/onboarding.go::GetDailyPanelAwardState` computes real booleans for `txkcBtn`, `txkcBtn2`, `fback`, `autot`, `vip`, `gameintro`.

## FIX_77 — Chặn cày quái, phân loại nhật ký theo `type`/`sub_type`, vật phẩm & trừ điểm năng nổ
- **D3:** `OnMonsterKilled` không ghi mục `30`/`31` nữa. Giữ hook `RecordEventMonsterKill(ctx, charID, taskID, count)` chỉ nhận `"30"`/`"31"` cho cụm sự kiện sau này.
- **D2 (`FIX_77_R1` `N3`):** Thêm `events.LoopQuestFinishedListener` (`EmitLoopQuestFinished`) mang số vòng `ft`. `FinishQuest` phát cả `EmitLoopQuestFinished` lẫn `EmitQuestFinished` để thành tựu (loại `1` và loại `16`) vẫn đếm nhiệm vụ vòng; `DailyActService.OnQuestFinished` bỏ qua `type == 7` để không đếm hai lần. `classifyQuestDiaryTask(questID, loopRound)` xét `type`/`sub_type` trước (`3->1`, `9->2`, `7-6->3`, `7-7->4`, `7-2->5`, `7-4->19`, `7-5->20`, `7-16->17`, `7-9` vòng `50/100/150/200` -> `13/14/15/16`, `7-*` khác -> `""`); fallback tên/NPC chỉ cho loại khác (`6, 7, 8`).
- **D4:** Vật phẩm `214` (*Nguồn Hoạt Lực*, `+100`) và `5374` (*Thuốc Hoạt Dược*, `+10`) cộng qua `DailyActService.AddActivityPoints` (lỗi thì không trừ vật phẩm).
- **D1 (`FIX_77_R1` `N8`):** Số dư năng nổ = `vitality_points - task_counts["spent"]`. `vitality_points` không giảm khi tiêu nên không tụt mốc rương ngày. `GetState` chỉ trả các khoá task dạng số (ẩn `"spent"`, `"item"`). Dùng 2 hàm Postgres `player.spend_character_daily_act` và `player.refund_character_daily_act` (cùng `player.count_quest_completions_since`), quyền thực thi thu hẹp chỉ cho `postgres` và `service_role`.
