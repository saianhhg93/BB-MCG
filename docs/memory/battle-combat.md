# Battle & Combat System

## Battle System

Turn-based combat with action constants: ATTACK=-10, DEFENCE=-20, ESCAPE=-30, TIMEOUT=-40, SKILL=-50, ITEM=-60, CATCH=-70, POSITION=-80, RETURN=-90, PET=-100, AUTO=-110.

Battle Position Grid (5x4, 20 positions across 4 rows):

- Row 0 (Enemy Characters): positions 4, 2, 0, 1, 3
- Row 1 (Enemy Pets): 9, 7, 5, 6, 8
- Row 2 (Player Pets): 18, 16, 15, 17, 19
- Row 3 (Player Characters): 13, 11, 10, 12, 14
- Enemy side: 0-9, Player side: 10-19

Skill Target Types (12): SELF=1, SELF_PLAYER=2, SELF_PET=3, ENEMY=4, ENEMY_PLAYER=5, ENEMY_CRE=6, ENEMY_NOBOSS=7, TEAM=8, TEAM_PLAYER=9, TEAM_PET=10, ALL=11, PLAYER=12. Skill Area Types: V=1 (vertical), H=2 (horizontal), C=3 (cross), R=4 (random).

Battle Status Effects: NORMAL=0, DEFENCE=1, DIZZY=10, CONFUSION=20, SLEEP=30, POISON=40, FIRE=50, ICE=60, LIGHT=70, SILENCE=80, REBELLION=90, STONE=100.

Behavior IDs: Move=1 (300ms), Attack=3 (500ms), Die=4 (800ms), Hurt=5, Defend=6 (400ms), Skill/Item=7 (500ms), Back=10080 (300ms), TurnBack=10100 (100ms).

Action sequence per attack: MoveToTarget (bid=1) -> Attack (bid=3, includes tSObj.hHp) -> Hurt (bid=5) -> Die (bid=4, only if target dies) -> Back (bid=10080) -> TurnBack (bid=10100).

Battle command flow: Player selects actions for player + pet, builds command objects `{tid, action, id, level}`, queues in `_cmdAry`, and sends them in one `battleUpdateCmd(_cmdAry)` batch when both selections are ready. The client still has a 4-second send-delay gate, but `battleOnStart()` backdates `_newRoundTime`, so the first manual round can send immediately once choices are made.

Pet battle empty ping: the Flash client can emit zero-arg `battleUpdateCmd` round-start pings (`AMF0 body = 0x05`, transaction_id=0`) when a pet is present. The server should not synthesize defend commands from those pings. Empty pings should wait only while at least one live player character still owes a command; if no live player-character input is required, the server must advance the round with pending or server-generated commands so pet-only or already-lost states can resolve cleanly.

Pet battle follow-up: `BattleUpdateCmd` accumulates partial player-side command submissions in `Battle.PendingCommands` and waits until every alive `SidePlayer` character (pets excluded from this check) has a command before calling `ProcessRound()`. Pet commands are auto-generated server-side via `generatePetCommands()` in `turn_processor.go` if not provided by the client.

Battle action `PET=-100` is a player-side pet roster command, not a playback action. The client sends it from bag-panel pet summon and recall flows with `id=<pet instance id>`. The server must resolve that pet ID to a real owned pet and translate it into `onBattlePlayList` behavior IDs `BH_RETURN(15000)`, `BH_RETURNED(17000)`, `BH_SUMMON(16000)`, and `BH_SUMMONED(18000)`. Treating `-100` like a normal attack makes pet switching appear broken even though the wire command arrives correctly.

Pet switch playback also needs two follow-throughs the Flash client depends on: append a trailing `BH_TURNBACK(10100)` after the cast sequence so the player returns to idle, and push `onUpdatePet(petID, "state", value)` updates so `_core.battlePet` flips to the newly active pet (or clears to rest when the current pet is recalled).

When a queued attack loses its target because that participant was removed earlier in the round, the miss fallback must use `tid=-1` instead of the default zero value. Leaving the missing-target attack at `tid=0` makes the Flash client animate enemy slot `0`, which looks like an unrelated creature was targeted.

## Battle Flow

Start: Client walks on map, `cbom` RPC triggers random encounter, server creates Battle, sends `onBattleStart`. onBattleStart fields: `battleFieldId`, `nid`, `battleType` (1=PVE, 2=PVP, 3=Arena, 4=Boss), `mapId`, `battleData`, `guest`, `sneakFlag`.

Turn: Client sends `battleUpdateCmd`. Server accumulates live player-side commands until the round is complete, then calls `ProcessRound()`: generates NPC commands, sorts actors by Speed (descending), executes each command, generates action sequence, sends `onBattlePlayList`. The payload is an array of sequential action groups; actions inside the same inner array run together, and `BattleStage.nextActionRound()` waits on the `delay` value of the last action in that group before advancing.

Timeout turns must finalize through the same combat end path as manual rounds. If timeout processing produces a dead-all-players or dead-all-enemies state, the server must recheck `CheckVictory()`, persist `EndBattle(...)`, clear battle deadlines, and send the same `{end, type, result}` semantics as the normal `battleUpdateCmd` handler. Leaving timeout results as playback-only causes battles to stay active until disconnect even when the character is already dead.

End: When all enemies or all players dead. Server adds `{end: true, type: endMarkerType, result: 1|0|2}` via `combat.EndMarkerType(battle, winner)` (`type=1` **only** for `BattleTypeStarInstance` win; `type=0` for StarInstance loss/escape, normal wins/losses/escapes, and `nil`), sends `onEndBattle`. After battle ends, the follow-up `onUPP` must use the same equipment/stat-feature bonus pipeline as normal character refreshes; rebuilding the payload from base stats makes boosted HP snap down to the unbuffed max after `battlePlayEnd`.

Participant (cList) fields: `id`, `type` (2=character, 12=creature, 39=pet), `name`, `side` (0=player, 1=enemy), `level`, `hpMax`, `hp`, `mpMax`, `mp`, `spMax`, `sp`, `battleId` (position 0-19), `resCode`, `attack`, `defense`, `speed`, `isAlive`.

State object fields (sSObj/tSObj): `hHp` (damage playback HP value), `rHp` (new HP after healing), `uMp` (new MP), `cri` (critical hit), `frontEff`, `skillEff`, `bullet`. The Flash client renders hurt popups as `oldHp - hHp`, so lethal overkill hits must send an unclamped display `hHp` value even though server-side participant HP still clamps to `0`.

## Skill System Backend Flow

The current backend skill-system slice is driven by seeded gamedata plus per-character ownership rows:

- `data.data_tbl_class.start_skill` stores pipe-delimited starter skill IDs per class. `internal/application/character/service.go` now learns those skills immediately after a successful character create by calling the existing skill service.
- `data.data_tbl_creature_skill` stores `(cid, position, sid)` rows for creature-template skills. `internal/gamedata/cache.go` exposes `GetCreatureSkills(cid)` sorted by `position`, and both pet contract flow and combat AI reuse that lookup.
- New pets still normalize slots through `ensurePetSkillSlots`, then the first five open slots are seeded from `GetCreatureSkills(templateID)`. Closed slots remain `-1`.
- Combat skill metadata still flows `gamedata.Manager -> application/combat.GamedataSkillAdapter -> domain/combat.SkillGetter -> TurnProcessor`.
- NPC AI skill-pool resolution now prefers creature-template skills from gamedata, but `NPCAISelector.SelectCommand` still short-circuits to basic attack today; only the skill-pool plumbing changed.
- Player `battleUpdateCmd` skill actions now pass through a `HasSkill` ownership check in the combat handler. Unknown player skills are rejected before turn processing. Pet skill commands are intentionally not checked there because pet skills live in pet property slots rather than `player.character_skills`.
- `skillLearnByClient` is Flash-responder based: the client expects a `Boolean`, not a map payload. Normal skill learn/upgrade now runs through `internal/application/skill`, preserves the learned-entry family by `code_name`, optionally reapplies `position`, and refreshes the client via `onSkillUpdate` plus `onMWeaponSkillUpdate`.
- Skill hotbar and auto-battle settings now round-trip across reconnects without a schema change. Character-side `interfaceData` keys persist under `player.characters.pm_process_data["interfaceData"]`, while active-pet battle settings persist in `player.character_pets.property`. Login rebuilds `interfaceData` from defaults plus the character bucket and the active pet bucket, `uif` saves generic interface keys, `skillSetUserBar` stores `stN/sidN`, `skillSetBattle` stores character `btN/bsN` or pet `btN/bsN`, and pet DTO `pi` now mirrors persisted `p6-p9`, `bs2/4/6/8/10`, and `bt2/4/6`.
- Combat skill playback now distinguishes close skills from ranged casts through `TBL_SKILL.type`-derived range metadata. Close skills (`type = 1`) approach the target for single-target playback, while remote/magic/support battle skills stay in place. The same range metadata also drives melee-vs-ranged row modifiers so remote physical skills are not penalized like melee attacks.
- Random map encounters now pick `TBL_MAP_CREATURE` rows by rolling against each row's `[startRate, endRate)` range per enemy slot, so duplicate creatures remain possible and rare tail ranges are preserved.
- Battle loot now comes from `TBL_CREATURE_LOOT`, filtered by active quest `qid`, persisted immediately into inventory/pet storage during `EndBattle()`, and sent to each player only from the post-battle `battlePlayEnd` callback path.
- Scene player payloads now go through one enrichment path for `sceneLogin`, `sceneChange`, `createChars`, and room-changing `toMovable`: active-pet display data is attached consistently, `getCharStateClient` returns real normal/battle state instead of `0`, scene payloads include `inBattle` and `state`, and grouped players also carry `inGroup`, `isLeader`, `groupAfk`, and `mList`. Movement broadcasts (`udcp` / `udcr`) now include `mList` too, because the Flash client's `onCR` follow logic uses that chain to move grouped characters correctly.
- `TBL_SKILL` is split across several different concerns rather than a single combat-formula contract. High-confidence battle fields are `type`, `targetType`, `targetNum`, `areaAttack`, `useMp`, `useSp`, `useHp`, `buffId`, `buffRate`, `buffRound`, and `attackNum` (`attackNum` = how many attack-play / damage-hit repetitions the skill should perform; each play deals damage once, and combat now repeats skill-hit playback/damage from it until the count is exhausted or the target dies); learn/progression fields include `reqLevel`, `reqClass`, `reqCL`, `price`, `expSkill`, `dexSkill`, `costGuildContrib`, `gold`, `guildDevExp`, `guildDevMoney`, and `useEnv`; pet/special-case fields include `creKind`, `scriptReqL`, `restoreSid`, `restoreStoneSid`, `exStoneSid`, `useItemId`, and `useItemType`. Fields like `multiAttack`, `element`, `exSid1/2/3`, `useItemNum`, and `isTest` still need deeper evidence before they should drive new server behavior.
- Battle skill-name display uses `sSObj["skill"]`. The Flash client handles `GamePredef.BS_SKILL` inside `BattleCreatureView.battleState()`, forwards it through `BattleStage.showSkill()`, and renders it with `SkillCanvas.flash()`. Server-side skill playback should keep the name on the opening action of the skill sequence so close-range skills flash their name reliably too.
- Skill playback now uses category-aware visuals: physical skills serialize attack behavior (`bid = 3`) instead of the generic magic-cast behavior, while magic/support skills stay on skill behavior (`bid = 7`). The live client battle-state path clearly consumes `frontEff`, `attackEff`, `skillEff`, `bullet`, `gfe`, and `gbe`, but current evidence still does not prove live battle-state handling for `buffEff` or plain `backEff`.
- Battle effects are also gated by the player setting `interfaceData["he"]`: login applies `useEffect = !GLOBAL_SETTING["he"]`, `BattleStage.useEffect` sets `CreatureView.LOAD_EFFECT`, and the effect loaders early-return when that flag is off. Missing battle effects can therefore be a client setting issue even when the server payload is correct.
- The previous short placeholder defaults such as `3004001` and `3001002` are not reliable battle-effect asset IDs. A real captured battle payload uses `attackEff: 2080130010008`, so the server now uses that observed encoded ID as the conservative default for physical hit playback and stops inventing default `frontEff` / `skillEff` / `bullet` IDs.
- `BattleStage` applies `sSObj` to the source view and `tSObj` to the target view. If a hit effect should appear on the target, it must live on `tSObj`; putting it on `sSObj` makes the client render it on the attacker.
- Skill targeting must treat client `tid` as either a participant ID or a battle position. Normal attacks already had that fallback, but `TargetResolver.ResolveTargets()` originally did not, which let skill commands like `tid: 0` fall through to random enemy selection. The resolver now falls back to `GetParticipantByPosition()` when numeric position lookup is needed.
- The current combat adapter still uses `exp_skill` and `dex_skill` as heuristic combat values, but decrypted client learn/upgrade flows also use them as progression requirements. Treat that mapping as provisional rather than a proven original-game damage contract.

## Battle Animation Effects

Updated in `FIX_74` (2026-12-26). The previous notes about a `data_tbl_skill_effect` table, a `battle_effect.go` file, and `3000001–3005999` ID ranges were inaccurate and are replaced below.

### Client playback completion contract (`BattleStage.as:830`)

`onBattlePlayList` is a slice of sequential steps; actions inside one step run in parallel. The client initializes `_actionCount = step.length` and decrements it once per completion signal before advancing:

- A normal action (`bid != 11500`) reports completion **once**.
- `bid = 11500` does **not** report completion by itself.
- Each `bullet`, `gfe`, or `gbe` field adds **one** completion signal (`bullet` on arrival; `gfe`/`gbe` immediately).
- Therefore `bullet`, `gfe`, and `gbe` must **only** appear on `bid = 11500` actions, with **exactly one** field per action. `bullet` requires `tid >= 0`; `gfe`/`gbe` requires `delay > 0` to hold the stage so the hit does not overlap the effect.
- `sSObj` renders on `sid`, `tSObj` renders on `tid`. Self-executed hurt/idle actions carry per-target effects in `sSObj`. `buffEff` and `backEff` are ignored by both clients and are never emitted.

### Step splitting (`internal/domain/combat/playback_rounds.go`, `playback_effects.go`)

`BuildPlaybackRounds` splits any skill opener carrying `BulletID > 0`, `GlobalFrontEffID > 0`, or `GlobalBackEffID > 0` (including single-target, multi-hit, combo, extra-shot, and pet-repeat hits) through the shared `buildMultiTargetSkillRounds` path:

1. **Cast** (`bid = 7` or `3`, `tSObj = {}`, standalone fields stripped)
2. **Global** (`sid = tid = actorPos`, `bid = 11500`, `sSObj = {gfe}` or `{gbe}`, `delay = GlobalEffMS`, deduplicated once per `(Round, ActorID, ActorPosition, SkillID, effID)`)
3. **Bullet** (one `bid = 11500` action per target, `sSObj = {bullet}`, skipped if `tid < 0`)
4. **Hurt / Settled** (`hHp`, `cri`, `skillEff` in `sSObj` strictly after its own bullet step)
5. **Follow** (`idle` or `die`)

Multi-target, multi-hit skills play in waves: hit 1 of every target, then hit 2, and so on. Each wave has one cast step, one bullet step and one hurt step, and a unit appears at most once per hurt step. A single-target chain that moves to a new target after a kill stays sequential. Every other skill with neither bullet nor global effect keeps the legacy playback sequence (verified by `testdata/fix74_playback_invariance_baseline.json`).

### Support skill effects (`internal/domain/combat/support_effects.go`)

- Support openers (class, pet, artifact) carry `FrontEffID` and `GlobalFrontEffID`/`GlobalEffMS` only — never `SkillEffID`.
- Per-target `skillEff` lives on each target's `stateAction` via `appendSupportStateAction`: allies (including self) always receive `skillEff` even with no HP/buff change; enemies receive `skillEff` only when a state change actually landed (resisted debuffs stay silent).
- Exceptions: `executeClassGuard` places `skillEff` on the guarded ally; `executeClassRandomStrike` places `skillEff` once on the caster before invoking the chosen sub-skill.

### Effect resolver (`internal/application/combat/effectmap/`)

`skill_effects.json` is embedded via `go:embed`. It is a **BB-MCG design mapping** (650 groups in `FIX_75`: 159 class groups + 491 pet/creature/boss/item groups, 6 elements, 14 types using 81 cataloged Flash/H5 codes, plus `ticks` and `catch`), **not** original game server data. The `name` field in JSON is strictly informational and never read at runtime.

Priority order (stops at first match):
1. `skills[code_name]` (selecting `elements[element]` when present)
2. `elements[element]` for damage types `{1, 2, 3, 4, 8, 23}` and `element` `1..6` (`area` when `target_num >= 2`, else `single`; keeps `bullet` only for types `2` and `4`)
3. `types[type]` (`enemy` for `target_type` in `{4, 5, 6, 7, 11}`, else `ally`; paired with `single`/`area`)
4. Fallback: damage types use `domaincombat.DefaultImpactEffectID` (`2080130010008`), others empty.

Post-rules and DB overrides (`internal/application/combat/skill_effects.go`):
- `target_num < 2` strips `global` and `global_ms`.
- Passive skills (`kind == 2`) receive zero visual effects.
- `front_eff_id`, `skill_eff_id`, `bullet_id` override per field independently: `> 0` uses DB value, `== 0` uses table, `< 0` suppresses (`0`). `attack_eff_id` passes through directly from DB. Global effects come strictly from the table.

### `FIX_75` Additions (2026-12-26, `D1 = a`)

- **Wave grouping (`dc/playback_waves.go`):** `BattleAction.HitIndex` (internal only) groups consecutive same-skill segments into `wave = max(HitIndex, lastWave[target]+1)`. Caster state (`skill`, `frontEff`, `uMp`, `uHp`, `uSp`) emits on wave 1 only (keeping last cost values). `gfe` plays once for the whole cast.
- **DoT tick effects (`dc/tick_effects.go`):** `effectmap.TickEffect(buffID, status)` populates `BuffSpec.TickEffID` / `SkillInfo.TickEffID`. `ProcessTurnStart` picks the source with the largest HP loss (earlier wins ties) and `beginActorTurn` writes at most one `skillEff` on `dotAction` alongside `hHp`. Suppressed when damage-immune, death-saved, or MP-only.
- **Catch text effects (`dc/pet_actions.go`, `ac/catch.go`):** `effectmap.CatchEffect(success)` sets `010010` (success) or `010011` (normal miss `rate >= 0`) on `catchAction.SkillEffID` without changing `catchF` or `BehaviorID = 10160`. Blocked catches (`rate = -1`) and invalid targets show no text.
- **40 creature debuffs (`ac/creature_debuff.go`, `dc/creature_debuff.go`):** For pure enemy-target type-6 debuff skills with a real harmful `data_tbl_buff` effect whose keyword status was missing/wrong, `SkillInfo.CreatureDebuff` runs **only for creature actors** via `debuffLandsOn(actor, target, info.BuffRate*100, spec.Harmful)` (characters and pets stay on legacy paths). Five skills are intentionally excluded: `3990`, `4894`, `3984`, `6903`, `2845`.

## BattleService (Background Worker)

Runs two tickers: Check Ticker (every 5s) calling `checkTurnTimeouts()`, and Cleanup Ticker (every 1m) calling `cleanupStaleBattles()`. Config: `TurnTimeout`: 30s, `CheckInterval`: 5s, `StaleTimeout`: 10m, `CleanupInterval`: 1m.

API: `SetTurnDeadline(battleID, playerID)`, `ClearTurnDeadline(battleID, playerID)`, `ClearBattleDeadlines(battleID)`, `GetRemainingTime(battleID, playerID)`, `GetStats()`, `OnRoundProcessed()`.

## Damage Formula

Damage calculation in `internal/domain/combat/damage.go` uses all character combat stats:

1. **Dodge**: `clamp((defender.Dodge - attacker.Hit) / 100, 0, 0.5)`
2. **Base damage**: `(attack * multiplier + skill.BaseDamage) * (1 + level * 0.02)`
3. **Defense penetration**: PraDef/PraMagDef (both from XPN, `finalDefy`) reduced by defender ResiDefy (max 80%)
4. **Defense reduction**: `C / (C + effectiveDef)` where `C = 300 + level * 5`
5. **Enhancement**: `+EnhPhyHurt%` or `+EnhMagicHurt%`
6. **Damage reduction**: `-ReduceHurt1%` or `-ReduceHurt2%` (max 75%), then Giảm ST Cuối `-FinalCutPhyPct%` or `-FinalCutMagPct%` (max 75%)
7. **Critical**: `clamp((crit - resiCrit) / 100, 0, 0.5)` -> `damage * (1 + critDmg/100)`
8. **Variance**: `* [0.9, 1.1]`, floor 1

**Combo**: After primary hit, chance = `min(attacker.Combo / 100, 25%)` for a second strike at 60% damage. Cannot chain.

**Counter-attack**: After all damage, chance = `min(defender.Counter / 100, 30%)` for defender to strike back at 50% multiplier. Cannot chain.

Participant struct carries 10 additional combat stats from equipment: Counter, Combo, PraDef, PraMagDef, ReduceHurt1, ReduceHurt2, ResiCritical, ResiDefy, EnhPhyHurt, EnhMagicHurt.

## Combat Encounter Balance

`basicBattleRate` interpretation: Client stores values like `50` for normal field maps. Server treats whole-number map rates as per-thousand values, so `50` becomes `5%` (previously treated as 50%). Standard `50` rate maps tuned to approximately 6%.

Encounter template normalization: Random encounter enemies built from capped level. Creature combat stats use template `att*` fields instead of pet-quality `apt*` values. Large raw `life` values normalized before mapping to battle HP.

## Revive System

Implemented all revive handlers: `ReliveUseItem`, `FreeRelive`, `BBGoldRelive`, `BBNormalRelive`. All restore HP/MP, save to DB, send `onUPP`. HP restoration also added in `ToSafe` (scene_handler.go) for cancel-on-revive-dialog.

## Battle System: Solo vs Pet Mechanics

Full client-side research from decompiled ActionScript: `docs/research/2026-04-11_00_BATTLE_SOLO_VS_PET_RESEARCH.md`.

**Battle grid**: 4x5 grid with 20 positions (0-19). Enemy slots are `0..9`, player slots are `10..19`. On the player side, `10..14` is the back row and `15..19` is the front row. The `setBp(bool)` RPC controls which participant gets the front row for the current connection: `bP=true` puts the player character in front (`15..19`) and the pet behind (`10..14`); `bP=false` does the reverse.

**Solo vs Pet**: Solo sends 1 command per round (immediately). With pet sends 2 commands (batched after both select actions). If player dies with pet alive, player auto-defends and pet continues.

**Battle start protocol**: Server sends `onBattleStart` RTMP client callback (not RPC response). Triggers: `hitNpc` (proximity), `clickBoss` (boss click), `clickNpc` (NPC click), or server-initiated random encounter on `CheckBattleOnMove`.

**`onBattleStart` data**: Top-level fields: `battleFieldId`, `cList`, `guest`, `sneakFlag`, `bossFlag`, `airBattle`. `cList` is keyed by raw battle slot. Participant `type` values follow the Flash constants: `2=character`, `12=creature`, `39=pet`. With `bP=true`, reference pet battles place the pet at battle slot `10` and the player character at battle slot `15`; with `bP=false`, those two player-side rows swap. Participant DTO fields are type-specific: creatures include `bossFlag` and `withCloud`; pets include `cid` and optional `c`; players include `sp`, `spMax`, `star`, `ee`, `ef`, `en`, and optional `wp`.

**Battle-start callback contract**: Match the original Flash flow before `onBattleStart`. Send `onUpdatePet(petId, "currentHp", value)` for the active player pet, then `onSetCharState {cid, state: 5}`, then `onBattleStart`. Do not mutate the pet `id` at battle start. The client uses `onSetCharState` to move the player object into `ST_BATTLE`, and missing that callback can push the client onto the empty/no-arg `battleUpdateCmd` path.

**Grouped PVE start/playback**: For grouped PVE, `onBattleStart` is sent to every player-character participant individually, then `onBattlePlayList` is fanned out through battle watchers so all grouped members and spectators receive the same playback stream.

**Grouped round readiness**: Shared PVE rounds wait for live player-character commands only. Pet actions may still arrive from the client, but the turn processor can auto-generate pet behavior, so pets no longer block grouped round execution.

**Grouped timeout and cleanup**: Timeout resolution now merges already-submitted commands and fills timeout commands for every still-missing player character in the battle once per expired battle. If no live player characters are missing, timeout processing must use the already-submitted commands as-is instead of inventing a fallback timeout command. Ended battles are cached briefly so each participant can still complete `battlePlayEnd` after the active battle is removed.

**Grouped reward split**: Shared PVE EXP and money are stored as per-survivor shares before reward application, so each surviving grouped character receives one equal split of the total character reward pool.

**Grouped disconnect handling**: When one grouped participant disconnects and other live player characters remain, keep the battle active. Persist the disconnecting character's live HP/MP/SP, queue `ClientActionEscape` for that actor in `PendingCommands` as the grouped-leave variant, remove only that participant's deadline, and let the normal shared round emit `BH_ESCAPE` (`10130`) then `BH_ESCAPED` (`10170`) so the remaining clients see the member leave in turn order instead of through an out-of-band callback.

**Battle watcher cleanup**: Grouped battle playback fans out through `battle.Watchers`. Disconnecting members must be removed from that watcher list before later `onBattlePlayList` broadcasts or the server will keep trying to write callbacks to dead RTMP connections and spam timeout errors in Docker logs.

**Action playback**: Server sends `startSequence(actionGroups)` — array of action groups executed sequentially, actions within each group run simultaneously. Each action: `{sid, tid, bid, sSObj, tSObj, delay, end, result}`. The Flash client advances to the next group after the final action's `delay`, so end-of-turn pacing belongs on the terminal action in that group chain (for the current server flow, `BH_TURNBACK` is the safe place to add inter-actor delay). Behavior IDs: 0=idle, 1=run, 3=attack, 7=magic, 10080=return, 10100=turnback, 12000=revive, 14000=swap, 16000=summon.

**Auto-battle**: Separate priority chains for player (`battleAuto`) and pet (`battlePetAuto`): HP threshold → MP threshold → team heal → pet heal → auto-defence → main attack skill → fallback normal attack.

**Existing server implementation**: `internal/presentation/rtmp/handlers/combat/battle.go` (HitNpc), `encounters.go` (CheckBattleOnMove), `internal/domain/combat/battle.go` (ToDTO with cList).

## FIX_61 Battle SP & Artifact Active Skills (2026-12-25)
- Each character enters battle with `CurrentSP = MaxSP` (`150` if unset) while keeping outside-battle SP in `Participant.SavedSP` / `HasSavedSP`. All 6 `onBattleStart` entry paths push `onUPP {currentSp: target.CurrentSP}` beforehand via `rtmputils.SendBattleStartCharacterSP` (strict match by character ID and `ParticipantTypeCharacter`). Battle-end (`EndBattle` / `battlePlayEnd`) pushes `rtmputils.SendBattleEndCharacterSP` even if loading/saving the character fails and before any WebSocket early return; disconnect persists `PersistedSP()` only.
- Character skills with `use_env = 5` and a hardcoded entry in `application/combat/artifact_skill_profile.go` run via `domain/combat/artifact_skill_executor.go`, emitting `uSp`, `hMp`, `rMp`, `hSp`, and per-target `buffAdd`/`buffDel`. `TurnProcessor.canPaySkill` checks artifact SP cost (including Vô Tận Thiên Khung's discount). Pet/creature/class skill paths are unchanged.
- `StatusBind` (`120`, `Họa Địa Vi Lao`) blocks acting/skills and grants `DamageImmune` while bound (including turn-start legacy poison/fire DoT and negative buff ticks through the final bound turn: `hasDamageImmune` is checked before `ProcessTurnStart`). `BuffSpec` also supports `HealReducePct`, `SPCostReducePct`, `DamageDealtPct`, `DamageTakenPct`, and `ShareOwnerPetOnly`.

## Battle System: Client Protocol Alignment (2026-04-11)

Fixed 11 gaps between server implementation and Flash client expectations based on decompiled ActionScript research.

**ParticipantType constants**: Research doc incorrectly listed 1/2/3. Actual Flash client GamePredef.as values: TBL_CHARACTOR=2, TBL_CREATURE=12, TBL_PET=39. Server values were already correct — do NOT change them.

**DTO field types**: Flash client reads resCode, bossFlag, withCloud, iconCode, colorCode as Numbers. Server was sending formatted strings. Now sends int values directly. bossFlag is always present (not conditional). Pet DTOs include cid (owner character ID).

**Behavior IDs**: Keep existing defend/defended mappings for client compatibility: defend stays 0 and defended stays 6. Added TurnTo (BH_TURNTO) = 10110 for melee sequencing without changing the older defend animation behavior.

**Melee vs Magic movement**: Melee attacks (ActionTypeAttack) follow: TurnTo -> MoveToTarget -> Hit -> Hurt -> Back -> TurnBack. Stationary magic/heal skill casts do not return to idle on the client by themselves, so they must end with `TurnBack` after the cast resolves. Counter attacks also include TurnTo before movement.

**Skill name display**: sSObj.skill field set on ActionTypeSkill actions so client can flash skill name on screen.

**CheckVictory with pets**: Battle continues as long as ANY participant on a side is alive. If player character dies but pet lives, battle continues (pet fights, dead player auto-defends). Battle ends only when all participants on one side are dead.

**Battle end result semantics**: result: 1 = Win (show battle report), result: 0 = Lose, result: 2 = Fled. Server previously sent result=1 for all non-flee endings.

**Battle trigger RPCs**: `hitNpc` and `clickBoss` route through the combat handler. `clickNpc` is owned by the NPC handler; normal NPCs open interaction UI there, while quest-battle NPCs such as type `20` bridge back into combat by starting a standard PVE battle from the active quest kill target.

Files changed: internal/domain/combat/battle.go, turn_builder.go, turn_executor.go, internal/presentation/rtmp/handlers/combat/handler.go, commands.go.

## FIX_19 — Buff/Debuff, Passive Guard, Timeout Finalization & Party Disconnect (2026-12-18)

- **Passive skills (`kind == 2`):** Blocked in `turn_executor.go`, skipped by `npc_ai.go`, and filtered out of `GetCreatureSkillIDs` in `skill_adapter.go`.
- **Buff/Debuff branching:** `SkillInfo` now carries `Kind` and `BuffEffect` (resolved from `data_tbl_buff` text + fallback IDs `1..10`); `executeBuffOrDebuffSkill` applies status effects directly instead of dealing damage.
- **Timeout finalization & deduplication (`application/battle/service.go`):** `checkTurnTimeouts` and `ProcessPendingRound` call `finalizeTimedOutBattle` (`EndBattle` + `SetRoundComplete` + `ClearBattleDeadlines`) on battle end, re-arm alive player deadlines when continuing, emit `"type": 0, "result": 0|1|2`, and avoid duplicate `onBattlePlayList` sends when `WatcherCount() > 0`.
- **Empty ping & shutdown:** `shouldAutoDefendEmptyPing` only triggers when `CurrentRound == 1 && !BootstrapAutoDefendFired`; `cmd/gameserver/main.go` stops `battleService` on shutdown.
- **Party disconnect:** `HandleCharacterDisconnect` keeps battles alive iff `otherAlive > 0` (regardless of whether the disconnecting player was already dead) and `main.go` triggers `ProcessPendingRound` if `battle.HasAllPlayerCommands()` is satisfied after clearing the disconnected turn deadline.

## `FIX_27` — Double Exp Window & Sunken Combat Hook (2026-12-18)
- **Double Exp (`18:00–22:00` ICT):** `combat.Service.expMultiplier()` checks `IsDoubleExpWindow(s.nowFn().In(gametime.ICT))` (`18 <= hour < 22`) and applies `2.0x` EXP multiplier (`SetNowFunc` available for deterministic unit tests).
- **Sunken (`ID 85`) EndBattle hook:** `combat.Service` holds `SunkenBattleRecorder` (`SetSunkenBattleRecorder`, wired in `cmd/gameserver/main.go`); `EndBattle` notifies `sunkenService.OnSunkenBattleEnd(ctx, mapID, playerIDs, won)` for Sunken dungeon maps `621..645`.

## `FIX_40` — Skill Upgrade H5/Flash Parity, Combat Balance, Pet HP=1 & Relive Flow (2026-12-23)
- **Skill upgrade (`handlers/combat/battle.go`, `application/skill/service.go`, `ws_notify_rpcs.go`):** `parseSkillLearnPosition` now accepts H5 string `position` (`""` ignored, numeric parsed) and `parseFlexibleSkillInt` parses `skillID` flexibly; `skillTemplateAllowsClass` strips `@` (awakened classes like `|6@|`), `validateClassRankRequirement` accepts `RebirthLvl > 0`, `chargeNormalSkillCost` supports split `MoneyBind+Money` / `GoldBind+Gold`, and `skillLearnByClient` is in `wsNotifyOnlyRPCList` for H5 WS.
- **Combat damage & skill adapter (`application/combat/skill_adapter.go`, `domain/combat/{battle,damage,turn_executor}.go`, `application/combat/encounter.go`):** Removed mistaken `ExpSkill` -> `BaseDamage` and `DexSkill` -> `Multiplier` mapping; multiplier parses directly from skill description and `applySkillLevelScaling` only runs for fallback IDs `<= 1005`. `CalculateDamageWithAccuracy` uses float64 stat precision (`PraDefPct = FinalPraDef + FinalDefy`, `EnhPhyHurtPct`, `CriticalPct`, `BreakRebornPct`) and attack-relative defense scale `defScale = max(300 + level*5, attack*0.75)`.
- **Revive (`handlers/combat/relive.go`, `handlers/combat/battle.go`, `handlers/scene/movement.go`):** Split revive handlers out of `recovery.go`. `ReliveUseItem` handles 0-arg Flash/H5 calls by consuming stand-in doll (`1479`/`721`) if in bag, else auto-buying with `18` Gold (`onMinusMoney` + `onUPP` with effective MaxHP/MaxMP), or on insufficient Gold emitting Vietnamese `onSystemMidMsg` + safe-point fallback (`HP >= 1` + `onCharTeleport`) to eliminate infinite death popup loops. `EndBattle` does not overwrite already-revived `char.CurrentHP > 0` back to `0`.

## FIX_45 Notes (2026-12-24)
- Never send behaviour `11500` (`BH_NOTHING`): neither client ends it, so playback stops and no new turn opens. Use the idle behaviour (`0`).
- Skills without a valid target use target position `-1`, which both clients accept.
- Every round runs under `Battle.LockRound()`. Re-arm deadlines only through `ArmRound` (`application/battle/deadlines.go`), also for the guest side in PvP.
- `application/battle/watchdog.go` recovers battles whose deadline was lost, and aborts with an end marker after 3 failed rounds. Stale cleanup uses last activity, not start time.
- `handlers/combat/round_support.go` holds the hooks shared by normal, group and timed-out rounds.

## FIX_47 Notes (2026-12-24)
- Pet active skills run from a `PetSkillProfile` (`application/combat/pet_skill_profile.go` builds it from the row, buff and Vietnamese description; `domain/combat/pet_skill_executor.go` runs it). Only `req_class` `|100|` skills cast by pets use it; monsters keep the old path.
- `handlers/combat/pet_skill_command.go` maps the id the client shows to the skill the pet really casts.
- `BuffSpec.HasIcon` false means Flash has no row for the buff: never send it, playback stops.

## FIX_54 Notes (2026-12-24)
- `combat.EndMarkerType(battle, winner)` (`internal/domain/combat/star_end_marker.go`) returns `1` only for `BattleTypeStarInstance` wins and `0` otherwise across command, round-support, and timeout battle end paths (`endPlaybackForBattle`; `watchdog.go` stays on `endPlayback` → `type: 0`).
- `battlePlayEnd` is dual-mode on WebSocket (H5): normal battles and StarInstance losses return `nil` (still emitting EXP/money/item/`onSetCharState` callbacks for normal battles), while StarInstance wins return `{r: 1, s}` (with non-nil fallback if `OnBattleEnd` errors). RTMP (Flash) keeps `{success, rewards}` for normal battles and `{r: 1, s}` for StarInstance wins.
- Battle items act on the chosen ally and spend from the bag of the player behind the actor (`domain/combat/item_executor.go`).
- Skill 3191 has no data at all; 3984, 3990 and 4894 have a buff without numbers. Buff props 41 and 42 are not applied.

## FIX_49 Notes (2026-12-24)
- Clients draw a buff icon only from `sSObj.buffAdd{id}` of an action whose `sid` is the bearer; `buffDel` is processed first. `domain/combat/skill_buffs.go` builds both for character skills.
- `application/combat/battle_appearance.go` fills `gender`, `wingResCode`, `dressResCode`, `prsUseId` and `decoInfo` of the battle row. Neither client draws Hồn Khí in battle.
- `gender` 1 is female; the res and icon codes in `encounter.go` follow that.
- All 4,934 skills have 0 for every effect code and no source of the original ids is known. Do not invent any.
- `StatusDefence` from a character skill shows an icon but does not reduce damage yet.

## FIX_62(B) & FIX_62(C1) Notes (2026-12-25)
- **SP lifecycle (`FIX_62(B)`):** Removed `SavedSP`/`HasSavedSP`/`PersistedSP()`. Battle starts with `combat.ClampSP(char.CurrentSP, maxSP)` (`0` stays `0`, never auto-refilled) and persists/pushes remaining `CurrentSP` on battle end and disconnect (`service.go`, `battle.go`, `group_battle.go`, `battle_sp_push.go`).
- **SP potions & healer (`FIX_62(B)`):** `npc_func_other.go` refills `CurrentSP = MaxSP` and pushes `currentSp`. Battle `ItemHandler.ExecuteItemUse` returns `(hp, mp, sp, consumed)`, supports SP potions `2427=15, 2430=20, 2431=25, 2568=35, 2569=50` via `TargetState["rSp"]`, drops the `i1/i2` fallback, and never consumes 0-effect items.
- **Class skill profiles (`FIX_62(C1)`):** Added ID-keyed `ClassSkillProfile` (`application/combat/class_skill_profile*.go` → `domain/combat/class_skill_executor.go`), gated strictly on `actor.EntityType == ParticipantTypeCharacter`. Fixed `mapCombatTargetType` for `13 -> TargetTeam`, `14/15 -> TargetSelf`. Covers Priest (`1943..1952`, `30501..30510`, `6067..6076`, `6147..6156`, `1955..1964`, `30601..30610`), Hunter (`2124..2133`, `50201..50210`, `2185..2194`, `50401..50410`, `3426`, `50601`), Warrior (`60601`, `1726..1735`, `1746..1755`), and Musician (`2012..2021`, Q3: target loses MP only, no caster MP gain).

## FIX_62(C2/C3) & N3 Notes (2026-12-25)
- **Buffs & reactions (`FIX_62(C2)`):** Extended `BuffSpec` / `StatusEffect` with `TickCap`, `GuardTargetID`, stacking revenge, capped thorn reflect, hit-heal shield, absorb-to-HP, `resolveGuardTarget`, `triggerDeathBomb`, `counterStunChance`, `propMaxHP`, `propDodge >= 0`, negative `ReduceHurt1/2` (clamped `[-0.75, 0.75]`), `TauntNPCOnly`, `ResiDefyBonus`, `ResiCritBonus`, `skillRampCounts`, and `commandSpeedFactor`. `encounter.go` now copies `Spirit` and `Agility`. Profiles split by class (`class_skill_profile_{warrior,musician,priest,mage,hunter,assassin}.go`); `N3` guard test verifies all 15 real untouched skill families remain unchanged.
- **Conditional damage, lifesteal & healing (`FIX_62(C3)`):** Added `class_skill_profile_c3_{warrior,priest,music_hunter,assassin}.go` covering `Khai Sơn Chi Lực` & `!`, `Phá Toái` & `!`, `Thuẫn Kích` & `!`, `Xung Kích` & `!`, `Hậu Phát Chế Nhân` (Q4), `Thần Chi Mệnh` & `!`, `Quang Minh Hộ Thân` & `!` (with HoT `67..76`/`30201..30210`), `Thần Ân Khôi Phục!`, `Âm Hưởng Cuồng Triều`, `Phấn Lực Đầu Cầu`, `Hoành Tảo Thiên Quân` (+30% temp speed), `Ám Hồn` & `!`, `Huyết Mê Cuồng Sát` & `!`, `Ngưng Khí Quyết`, `Táng Thần` & `!`, and `Hồng Liên Xung Trảm`. `kind=3` auxiliary rows `Trúng Độc!` (`50701..50710`) and `Cường Dũ!` (`30801..30810`) stay excluded. Non-DB tuning numbers are centralized in `internal/domain/combat/class_skill_constants.go`. `TestFIX62_AllAppendixSkillIDsAccountedFor` cross-checks `.handoff/FIX62_SKILL_IDS.md`.

## FIX_62(C4) & N12 Notes (2026-12-25)
- **Archer elemental chain (`FIX_62(C4)`):** Added `class_skill_profile_c4_archer.go` covering all 200 Archer IDs (100 base + 100 upgraded `!` `40101..41010`), leaving `DamageMult = 0` so `Template.Multiplier` from DB descriptions is never overridden. Audited all 200 DB rows: `0` mismatches between `element` and description (`1→[2]`, `2→[3,4,5,6]`, `3→[4,1]`, `4→[5,1]`, `5→[6,1]`, `6→[3,1]`).
- **Per-participant chain persistence & Q5 tuning:** Stored `ElementChain *ElementChainState` (`Elements`, `ExpiresRound`) on `Participant` so chains persist across fresh `TurnProcessor` instances per round, are consumed/cleared on next cast or expiry, and stay isolated to `ParticipantTypeCharacter`. Named Q5 constants in `class_skill_constants.go`: `ClassSkillElementChainProcChance = 50.0`, `ClassSkillElementChainDamageBonusPct = 30.0`, `ClassSkillElementChainCritBonus = 20.0`, `ClassSkillPhiVuExtraShotChance = 50.0`. `Phi Vũ!` (`40101..40110`) adds a second shot for `1..10%` of primary hit damage.
- **`N12` fix:** `TurnProcessor.effective` now computes `ResiDefyBonus` and `ResiCritBonus` on top of `resolvePctStat(...)` so integer-only base resistance fields are preserved.

## FIX_65 Notes: Pet Catching & In-Battle Catch Items (2026-12-26)
- **Soft difficulty formula (`catchable` 1–12):** `catchable` is difficulty `1–12` (`0` = uncatchable), NOT a boolean flag. `CatchHandler.AttemptCatch` takes `CatchRequest{ActorID, CreatureEntityID, CreatureLevel, CurrentHP, MaxHP, ItemCatchPoints, ItemCatchRatePct}`. Formula: `points = PhucPhap(0..10) + maxActiveProp27(0..10)`, `deficit = max(0, difficulty - points)`, `rate = clamp(base + hpBonus ± levelDelta + maxActiveProp39 - deficit*5, 5, 95)`. Excess points grant no bonus. `SelfCatch` reports total catch points (not character level).
- **In-battle catch items (8 IDs, `use_type=3`, prop 27 or 39):** Read dynamically from `gamedata` (`item → skill_id → buff_id`): `789` (+1, 10r), `805/1481` (+2, 10r), `790/1480` (+3, 10r), `29` (+10, 10r), `3399` (+50%, 5r), `3400` (+100%, 5r). Attached to the **bag owner character** via `BuffSpec` + `newBuffEffect` + `addShownEffect` (`buffAdd`/`buffDel`), taking **MAX** per property so weaker items never overwrite stronger ones and two items of the same prop don't stack. Consumed 1 per use (including 30-day items `1480`/`1481`), only when owner alive, battle active, and DB consume succeeds. Reuse refreshes duration.
- **Bag sync & blocked catch feedback:** All in-battle item uses (including potions) emit `onUpChaSlotStackNum` / `onDelCharactorSlot(id, sid)` (SID captured before deletion) to the bag owner on BOTH `battleUpdateCmd` and `application/battle/timeout_rounds.go`. Blocked catches (`difficulty <= 0`, `creLv > charLv+5`, pet bag full, or `ContractPet` save error) return `catchF.rate = -1` (no RNG rolled for the first 3) and send a private non-blocking `onSystemMidMsg` to the catcher on both normal and timeout paths. Normal misses keep positive `rate` with no toast. `onAddPet` remains sent once at battle end (`combat/battle.go:506`).

## FIX_64 §9.1 Notes: Updated Pet-Catching Formula & 4 Tuning Keys (2026-12-26)
- **Replaced `FIX_65` catch rate formula:** Removed `levelDelta` add/subtract bonus and old `pet_catch_base_rate` key. New formula in `internal/application/combat/catch.go` (`calculateCatchRateDetailed`): `base = BaseHigher (50)` if `charLv > creLv`, `BaseEqual (36)` if `charLv == creLv`, `BaseLower (5)` if `charLv < creLv` (within `<= 5` levels; `> 5` still blocked with `rate = -1`); `points = PhucPhap(0..10) + maxActiveProp27(0..10)`; `deficit = max(0, difficulty - points)`; `rate = clamp(base + round((1 - hpRatio) * missingHPBonus(65)) + itemRateBonusPct + guildRateBonusPct - deficit * deficitPenalty(2), 5, 95)`. `guildRateBonusPct` parameter is prepared (currently passed `0`, wired in Part E for *Thuật Bắt Thú*).
- **4 new `rate_tuning` keys (`PetCatchRateConfig`):** `pet_catch_base_higher` (`50`, `0..100`), `pet_catch_base_equal` (`36`, `0..100`), `pet_catch_base_lower` (`5`, `0..100`), `pet_catch_deficit_penalty` (`2`, `0..20`); kept `pet_catch_missing_hp_bonus` (`65`, `0..100`). Old DB row `pet_catch_base_rate = 20` is left untouched in `public.game_tuning` and ignored by code. Also cleaned up `N3` dead helpers (`calculateCatchRateWithParams`, `calculateCatchRateWithBonus`, `calculateCatchRate`, `minCatchRateBonus`, `maxCatchDisplayValue`).

## FIX_69 Notes (2026-12-26)
- Debuff landing: skill rate + caster accuracy (prop 32) - target resistance (prop 58), sheet plus buffs (`debuff_resist.go`).
- Miễn Tử (`death_immune.go`): once per battle a lethal hit, reflection or DoT tick deals 0, chance `RebornPct - BreakRebornPct`. The `reborn` state goes in its own action, never beside `hHp`. The old `Service.ExecuteAction` path does not have it.
- Giảm ST Cuối (`FinalCutPhyPct`/`FinalCutMagPct`) multiplies after ReduceHurt, capped at 75%.
- Details: [`FIX_69`](../FIX_69_DECO_RUNES_CHAR_AND_PET_STATS_AUDIT.md)

### `FIX_76` Additions (2026-12-26): active fairy skills

- `Participant.FairySkills` holds the five places of the guarding fairy's list; `fairyTurn` casts at the end of `beginActorTurn`, `onHitEffects` runs in `executeCommand` before the reactions.
- `BuffSpec.OnHit` (chance, debuff, damage tick, lifesteal) and `LostHPStep` / `AttackPerLostHP` are new. Fights without a guarding fairy draw no extra random numbers.
- See [Fairy](fairy-system.md).

## `FIX_82` Notes: rules of one battle (2026-12-28)

- `BossContext.Rules` (`internal/domain/combat/battle_rules.go`) can give one battle its own round limit, a round window to win in, a captive who must live, an enemy that must die before a round, a kill order, twins that revive each other, a team heal per round, reflected damage, copies of the players, kept boss HP and a second phase. A battle without rules is unchanged (30 rounds).
- `internal/application/combat/battle_rules.go` applies them at the start. `handlers/combat/battle_card.go` adds `type`, `floor`, `from`, `to` and the round limit to `onBattleStart`.
- `StageBattleResult` now carries the leader's remaining HP and the players.
- The Sunken City hook of `FIX_27` in `EndBattle` is gone.

## `FIX_89` Notes: Mat Dao scaling, bosses, and map `exp_multi` (2026-12-29)

- `DungeonSpec.ScaleEnemyToMaxLevel` (enabled only for `mat_dao`): `handlers/combat/encounter_scaling.go` scales random encounter creatures (including bosses) to the max level of fighters in `eligibleBattleRoster` (excluding AFK) and sets `NPCTemplateData.SkipEncounterNormalize = true` so `app/combat/encounter.go` does not re-clamp them to the leader's level + 5.
- `handlers/combat/encounter_filter.go`: `isAllowedBossRandomEncounter` allows boss `452` on maps `140105`/`140106` (1% DB rate) and boss `727` on map `140104` (4% DB rate), keeping `(577, 591)`.
- `DungeonSpec.UseMapExpMulti` (enabled only for `mat_dao`): `app/combat/map_exp.go` reads `data_tbl_map.exp_multi` inside `EndBattle` via injected predicate `combatService.SetMapExpMultiEnabled(appdungeonrun.IsMapExpMultiEnabled)` (avoiding an import cycle between `app/dungeonrun` and `app/combat`). Values `<= 0` fall back to `1.0`. Stacks with the 18:00–22:00 ICT double-EXP window (4.0x floor 1/2, 5.0x floor 3). Silver and drop rates are unchanged; pet EXP derives from `result.ExpReward` and scales once. Map `576` is untouched.
