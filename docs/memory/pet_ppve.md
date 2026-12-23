# Pet PVE — Không Gian Điêu Khắc (Carve Space)

Solo pet tower: assemble up to 5 bound pets with per-pet AI command lists, challenge
floor-by-floor (max 150). Clears earn **Văn Chỉ (KP)** to level **Khắc Văn (KhacVan)**
carve-runes that buff pet stats; a **master carve level (mlv)** tracks overall progress.
Vietnamese label array: `Language.PET_PVE_PANEL`.

## Login wire vs. lazy panel — the key finding

`petPVEData` (and `petTalentInfo`, `petStoneBag`) are **NOT read by the client at
login** — each panel lazy-loads via its own RPC. BUT the real server
(`docs/database/sample_data/hs.json`) emits all three **populated from per-character
state** at login. Since the parity north star is hs.json, all three are emitted from
the persisted `character_stat_features` rows via `statfeature.BuildLoginBlobs`
(reshapers `buildPetPVEDataJSON` / `buildPetTalentInfoJSON` / `buildPetStoneBagJSON`,
wired in `auth/login_cdata_blobs.go`). The reshapers operate on the raw JSONB (no
cross-package import), mirroring `buildPRSInfoJSON`/`buildStoneSealInfoJSON`.

- `petPVEData` wire = `{p, mlv, ppveConfig}` (the ppveData half only — kpData is never
  in the login blob). It deliberately does NOT leak kp/freeTime/etc.
- `petTalentInfo` wire = `{tal, inTal, b}` (pet_talent state is already wire-shaped).
- `petStoneBag` wire = sparse Array, element[slot] = `[giid, stackNum, skillId]`
  (mirrors petstone `toArray`); empty bag → `[]`.

## Persisted state (feature_key `pet_pve`)

`internal/application/pet/ppve_service.go` `PPVEState`:

```
ppvefloor, todayFloor, kp, freeTime, goldTime, goldClgTime, awardTime,
gold4awardTimeDaily (int), mlv, lastResetDay, lastDailyDay,
p (map), ppveConfig (map)
```

`p` and `ppveConfig` are stored raw (`map[string]interface{}`) — combat is deferred so
the server is a persist+echo layer for them. `gold4awardTimeDaily` was changed from
string→int (counter). Floor progression stays on the atomic DB function
`player.ppve_challenge_next_floor`, which `||`-merges (shallow) so it preserves
p/mlv/ppveConfig/kp; the Go panel paths full-Upsert the encoded state.

## Wire split (onUpdatePPVEPanel)

Push `onUpdatePPVEPanel(kpData, ppveData, ppveConfig|null, clearFlag)`:
- `kpData` (`PPVEService.KPData`) = `{ppvefloor,kp,freeTime,goldTime,goldClgTime,awardTime,gold4awardTimeDaily}`
- `ppveData` (`PPVEService.PPVEData`) = `{p, mlv, ppveConfig}`  — **mlv = master carve level, NOT char.Level** (the old activity stub used char.Level — fixed)
- arg3 = saved config on `savePPVEConf`, else `null`; arg4 = `clearFlag` (false)

## Panel RPCs

Handlers in `internal/presentation/rtmp/handlers/activity/ppve_panel.go` (push-style,
null responder → return `nil,nil`), registered in `activity/handler.go`:

| RPC | Service method | Behavior |
|-----|----------------|----------|
| `initPPVEPanel` | `InitPanel` | load + daily reset (+persist if changed) → push kpData/ppveData, arg3=null |
| `getPPVERank` | — | push `updatePPRankView([], -1)` (cross-player leaderboard deferred) |
| `savePPVEConf` | `SaveConfig` | store `args[0]` config → push with arg3=config (client shows "Cài đặt thành công") |
| `increaseChallengeTimeByGold` | `IncreaseChallengeTime` | charge tiered gold [10,20,50] by goldTime (clamped), grant +1 freeTime, bump goldTime/goldClgTime |
| `exchangeKP` | `ExchangeKPFree` | consume 1 awardTime → +KP (placeholder magnitude) |
| `exchangeKPByGold` | `ExchangeKPByGold` | 25 gold → 50 KP, bump gold4awardTimeDaily |

`challengeNextFloor` (DB-backed floor advance, combat stubbed) stays in
`activity/ppve.go`; `replayPetPVEFight` delegates to `ReplayPetFight` in the petarena
handler. Insufficient-gold / no-free-exchange paths push `onMidNote` and mutate
nothing.

## Daily reset (two independent markers)

`applyPPVEDailyReset` resets off two keys so a reset lands regardless of which path
runs first on a new day (the DB challenge function only sets `lastResetDay`):
- `lastResetDay` → freeTime=3, todayFloor=-1
- `lastDailyDay` → goldTime=0, goldClgTime=0, awardTime=1, gold4awardTimeDaily=0

In practice `initPPVEPanel` always runs before any challenge (client calls it in
`showPanel`), so the gold counters reset on panel open.

## Security: consume-then-credit

Gold deduction (`char.Gold -= cost` + `chars.Update`) is persisted BEFORE the benefit
(KP / extra challenge) state save. A mid-failure leaves the player charged but
un-credited (safe-for-house), never the reverse. Gold uses `char.Gold` directly (NOT
`DeductCurrency(1,...)` — currency-type 1 is ArenaPoint, an ID collision with
`BasicCurrencyGold`).

## Deferrals

- Combat resolution (challenge/replay outcome) — stubbed; `challengeNextFloor` returns
  result code -1 and advances the floor via DB only.
- `goldClgTime` is display-only ("Lượt chiến mua"); the functional gate is `freeTime`
  (the DB function only knows freeTime), so a purchase bumps freeTime to be usable.
- **`ppLevelUpPetIcon` (`FEAT_05` — Phase 3):** Implemented in `application/pet/ppve_icon.go` (`LevelUpPetIcon`) and `handlers/activity/ppve.go`; validates floor unlock tiers `[0, 20, 40, 60, 80, 100]`, charges `TBL_CARVE.costkp`, increments slot `p["s{part}"]["{icon}"]`, and recalculates `mlv` (`totalLevels / 20`, capped `48`).

## Resolved (rounds 24–26)

- Combat result (round 25): `ChallengeNextFloor` success now sends `BATTLE_WIN(1)` (was -1);
  server has no combat engine — floor-advance == win, denial stays -1.
- Free-exchange KP magnitude (round 24): `TBL_CARVE_AWARD.freeExchagne[PPVEFloor+1]` (clamp 150),
  50 kept as the unwired/row-missing fallback.
- Cross-player rank (round 26): `getPPVERank` + post-challenge rank args now live via Postgres
  fn `player.get_ppve_rank(p_char_id, p_limit)` (migration `20260615060638_ppve_get_rank.sql`):
  `character_stat_features`(pet_pve) ⋈ `characters`(name,class_id) ⋈ `character_progression`(level),
  filtered `(state->>'ppvefloor')::int > 0`, ordered floor DESC (tiebreak character_id ASC),
  `row_number()-1` = 0-based rank; returns jsonb `{rank:[{cid,name,classId,level,floorNum}…top
  p_limit], myRank}` (cid/classId TEXT; myRank over the full set, -1 if unranked). Go: domain
  `PPVERankRow`/`PPVERankResult`; `StatFeatureRepository.PPVEGetRank`; `PPVERankProvider` iface +
  `SetRankProvider` + `GetRank` (limit `PPVERankLimit=50`); `ChallengeNextFloor` populates
  rankList+myRank best-effort; handler pushes `updatePPRankView(rankList, myRank)`. Only
  `goldClgTime` enforcement remains deferred for this feature.

## quietMethods

None of the 6 panel RPCs are quieted yet — await in-client confirmation before adding
to `quietMethods` (ask first).

Related: [[stat-feature-foundation]].


## FIX_22 Update (2026-12-18)
- `application/pet/ppve_service.go` now evaluates character pet power in `ChallengeNextFloor` (with `ppveService.SetPetRepository(petRepo)` wired in `cmd/gameserver/main.go`), caps `ExchangeKPByGold` at `20/day` pushing `onUPP` gold updates, and syncs `goldClgTime` via updated `player.ppve_challenge_next_floor`.

## FIX_28 Update (2026-12-18)
- `application/pet/ppve_replay.go`: `ChallengeNextFloor` now simulates round-by-round fights via `petarena.NewBattleSimulator()`, caches up to `ppveMaxCachedReplays = 500` replays in memory (`GetReplay`), fills missing aptitudes/`CreatureData` defaults for `RecalculateStats()`, and only advances floors when `Won == true`.
- `handlers/petarena/{handler,fights}.go`: Wired `PPVEReplayProvider` (`ppveService`) so `replayPetPVEFight` plays back real `onBattleReplay` → `onBattlePlayList` → `onWatchEnd` frames.

## FIX_26 Update (2026-12-18)
- `application/pet/ppve_parts.go` (`normalizePPVEParts`) & `ppve_panel.go` (`PPVEData`): always emit `p.s0`..`p.s7` containing icon slots `"0".."5"` (default `0`, preserving persisted map or legacy array carve IDs) so `PetPVESystem.updatePPVEPanel` / `pppeClick` on Flash and H5 never trigger `PET_PVE_PANEL[13]` (`"Lỗi dữ liệu, vui lòng đóng bảng mở lại"`).

## FIX_42 Update (2026-12-23) — supersedes the FIX_22/FIX_28 combat notes and the "combat stubbed" deferral

- `challengeNextFloor` runs the saved formation (`duel_team.go`) on the shared duel engine (`application/combat/pet_duel.go`). There is no power gate. Only a win spends a turn.
- A win pays `TBL_CARVE_AWARD` of the floor: KP plus one `ItemID`, granted by `handlers/activity/ppve.go`.
- Guardians are server-defined (no client table): level = floor, `1+(floor-1)/30` of them, at most 5.
- Carving bonuses (`carve_bonus.go`) apply in duels only. An icon may lead the other unlocked icons by at most 5 levels.
- Gold KP exchanges are limited by the floor's `PayExchangeTime`; extra turns cost 10/20/50 and stay at 50, with no cap.
- State changes hold a per-character lock. Refusals go out in Vietnamese through `onMidNote` (`ppve_messages.go`).
- Replays use the pet arena frame format; do not push `onWatchEnd` after them, it closes the replay.
