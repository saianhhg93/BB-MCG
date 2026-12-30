# Stage Runs: Hành Lang Vô Tận, Kiếp Nạn Vô Ưu, Thí Luyện (`FIX_79`)

Shared stage progression framework added in `FIX_79` (reusable by `FIX_80`–`FIX_83`).

## Shared Package (`internal/application/stagerun/`)
- `constants.go`: Single source of truth for K1a (9 Nine Floor formations, NPCs `1823–1831`), K1b + K6 (5 Trials formations and corrected maps `561/559/558/560/576`), Corridor (`79–86`, portals `2293–2300`, bosses `2301–2308`, first-clear boxes `4926–4933`), and K2 boss balance table:
  - `nine_floor`: template `1307`, min level `130`, floor % `[50, 60, 75, 90, 100, 120, 150, 180, 220]`
  - `trials`: template `1307`, min level `130`, floor % `[60, 75, 90, 110, 140]`
  - `corridor`: template `2192`, min level `0`, floor % `[30, 40, 50, 60, 70, 80, 90, 100]`
  - Shared K2 multipliers: dual boss `70%` each, minion `30%` HP / `50%` Atk / level `-2`. Defense/MDefense/Speed unscaled.
- `formation.go`: `BuildFormation` validates every boss/minion ID exists in `gamedata.Manager` (no fallback substitution) and sets `BossFlag > 0` on every enemy so `NormalizeEncounterTemplateForPlayer` never downscales.
- `store.go`: `StateStore` wraps `player.character_stat_features` (`FeatureCorridor = "corridor"`, `FeatureNineFloor = "nine_floor"`, `FeatureTrials = "trials"`) with per-character mutexes. Read/write errors propagate and never overwrite saved state.
- `pending.go`: Idempotent `pending` reward queue (`FlushPending`) and atomic `GrantAtomic` using `item.Ledger` with rollback on save failure. Bag-full notice: `"Túi đồ đã đầy, quà vượt tầng được giữ lại"`. `mergeLedgerChanges` (`FIX_79_R2` S2) coalesces subsequent `Stacks` updates into `Added` and deduplicates `Stacks` by item ID so flushing multiple bundles of the same template emits a single `onAddCharactorSlot` or `onUpChaSlotStackNum` with the final total.
- `recorder.go`: `Dispatcher` routes `combat.Service.EndBattle` callbacks by `StageKey`. Deduplication lives in `Battle.MarkStageRecorded()` (only battles with `BossCtx.Source == "stage"` created via `combat.Service.StartStageBattle` record progress). Party leader check (`"Chỉ trưởng nhóm mới có thể khiêu chiến"`), `StageMinPlayers = 1`, and per-member eligibility helpers also live in `recorder.go`.
- `rtmp/utils/ledger_callbacks.go`: `SendLedgerBagUpdates` delegates stack updates to `SendInventoryChanges` (`onUpChaSlotStackNum` / `onDelCharactorSlot`) and emits `onAddCharactorSlot` for new items. `SendStageFlushResult` pushes `res.Changes` whenever `GrantedCount > 0`, even if a later bundle fails, and logs errors.
- Persistence retry (`FIX_79_R1`): all three `OnStageBattleEnd` hooks use `StateStore.UpdateWithRetry` (retry once + error log with `char_id`, `stage`, `floor`, `battle_id`).

## Systems
1. **Hành Lang Vô Tận (`stagerun/corridor.go`, `handlers/npc/corridor.go`):**
   - Persists `top` (0..8), `day` (ICT), `pending`. Accessible floor = `min(member.top)+1` (capped at 8); boss level = max member level.
   - First-clear queues bags `4926–4933`; daily bag K4 (`4934` = 30 Dũng Khí for top 1–4, `4935` = 60 Dũng Khí for top 5–8).
   - Portals derive floor strictly from `char.MapID`; floor 8 says `"Hiện chỉ mở 8 tầng"`. Removed `corridorFallbackCreatures` and dead bare `hlvt_*` cases.
2. **Kiếp Nạn Vô Ưu (`instance/nine_floor.go`, `handlers/instance/nine_floor.go`):**
   - `NineFloorOpen()` is now `true`, `NineFloorDailyMax = 1` (`df[3] = 1`).
   - D9 migration (`v = 2`) wipes legacy `f`, `digits`, `claimed` on first read when `v != 2`.
   - Level `130+`, rejects instance/PvP maps, starts real in-place group combat. Progress updates only on win.
   - K3 rewards: first-clear `3627` (*Linh Vũ*) ×2 (+ `3677` *Lông Vũ Ngũ Sắc* ×2 on floors 3/6/9). Daily (1/day shared between normal and direct 20g): `3627 × n` + `3677 × (n/3)`. Normal claim ignores client `floorID` and uses highest digit cleared today.
3. **Thí Luyện (`instance/trials_run.go`, `trials_nine.go`, `trials_panel.go`, `handlers/instance/trials.go`, `stage_playend.go`, `handlers/npc/trials.go`):**
   - `TrialsOpen()` is now `true`. `DotaOpen()` was removed in `FIX_100`, see [Đấu Trường Tu La](asura-arena.md).
   - K6 maps: F1 `561` (NPC `2098`, 15m), F2 `559` (`2100`, 15m), F3 `558` (`2102`, 20m), F4 `560` (`2099`, 20m), F5 `576` (`2101`, 25m). 3 lives per run.
   - D9 migration (`v = 2`) wipes `kt`, `sc`, `nf`, `n`, `endAt`, `life`, `run` while **preserving `a` and `at`**.
   - Daily attempt reset (5/day at 00:00 ICT) while preserving weekly `kt`. `kt`/`sc` only update on win before `endAt`. Stars: 70/60/40 for 0/1/2 losses (best kept). Does **not** record diary `38` (diary `38` is Kiếp Nạn Vô Ưu only).
   - `EnterTrialsFloor` persists attempt deductions for the entire party before moving DB positions, rolling back prior members under `StateStore.WithLock` (`FIX_79_R2` §3) if any save fails.
   - 30s timeout expiry in `events/lifecycle_scheduler.go` (skips active battles). Pre-login Corridor & NineFloor pending reward flush runs in `stagePreLoginHook` (`FlushStagePendingOnLogin`) **before** `sendOnChooseCharactorCallback` (`FIX_79_R2` S1) so `onChooseCharactor.i` already contains flushed rewards without emitting redundant bag callbacks; Trials resume/evict remains in `stageLoginHook` (`HandleStageLogin`) after `onChooseCharactor` (`trials_timer.go`). `trialsAwardTakeByGold` returns `"Tính năng này chưa mở."`.

## Reward Seed (`supabase/seeds/zzz_fix79_stage_rewards.sql`)
- Registered in `supabase/seeds/auto_apply_seeds.txt`. Updates 24 items (`4926–4935`, `4725–4734`, `4591–4592`, `4673–4674`) with `guaranteed: true` (86 rows total, idempotent).
- `handlers/item/reward_callbacks.go` emits immediate `onUPP` for `couragePoint`, `pvePoint`, and `stoneSealPoint` alongside `onAddMoney`.
