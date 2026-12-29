# Dungeon Runs (`app/dungeonrun` & Kho Báu Đại Mạc)

Added in `FIX_80A` to provide persistent, party-isolated dungeon sessions backed by PostgreSQL and `SceneManager` instance isolation.

## Database Schema & Functions

Migration: `supabase/migrations/20261227124522_fix80a_instance_runs.sql` (schema `player`, RLS enabled, restricted to `postgres` and `service_role`).

- `player.instance_runs`: `id`, `dungeon`, `leader_id`, `channel_id`, `difficulty`, `started_at`, `end_at`, `status` (`active`|`ended`), `progress` (jsonb).
- `player.instance_run_members`: `(run_id, character_id)` PK, `join_order`, `status` (`in`|`left`), `reward_state` (`none`|`pending`|`claimed`), `reward` (jsonb). Unique partial index guarantees at most one `'in'` row per character.
- Functions (`SECURITY INVOKER`, `SET search_path TO ''`): `create_instance_run`, `list_active_instance_runs`, `update_instance_run_progress`, `mark_instance_run_member_left`, `set_instance_run_leader`, `end_instance_run`, `set_instance_run_member_pending_reward`, `claim_instance_run_member_reward`, `revert_instance_run_member_reward_pending`, `list_pending_instance_run_rewards`.

## Scene Isolation & Lifecycle

- `Connection` carries `instanceRunID` (`0` = outside dungeon).
- `SceneManager` keys rooms by `(mapID, instanceID)` per channel, tracks `connInstance` / `connLastInstance` (so leave broadcasts work even after `RemoveFromScene`), and exposes `BroadcastToSceneInstance` and 3-arg `GetSceneCharacterIDs`.
- All 6 `excludeConnID = 0` broadcast sites (`server.go`, `chat/say.go`, `item/friend_items.go`, `mount/dress.go`, `pet/helpers.go`, `title/activation.go`) route via `BroadcastToSceneInstance`.
- `AddToScene` / `MoveToScene` invoke `onLeave` **after releasing `SceneManager.mu`** whenever a connection moves from a run map to a non-run map (`mapID > 0`). Moving to map `0` (char select) or disconnecting does **not** mark the member left.
- `FollowLeaderToMap` pulls only members sharing the leader's `instanceRunID`.
- Bypass guards reject `ToMovable`, `returnFromAFKRemote`, and `UseTrack` targeting dungeon maps before consuming items or changing position.
- `ChangeLine` to another channel exits the run to map 9 before switching; same-channel `ChangeLine` keeps the run.
- Group leave/kick/disband evicts the leaving member (deferred if in battle via `PendingEvict`); when a 2-player group disbands, the remaining member stays in the run and inherits leadership (M3).
- `LifecycleScheduler` (30s) sends 10/5/1-minute warnings once each and evicts expired runs (skipping players currently in battle until their battle ends).

## Kho Báu Đại Mạc (Maps 500–504)

- Entry: NPC 198 / NPC 199, `MinLevel = 60`, `TicketID = 293` (Nghi Thức Thạch Bản), `MinPlayers = 1`, `Duration = 180m`. All non-AFK members are validated before consuming any ticket, with rollback on `CreateRun` failure.
- Exit: NPC 190 (floor 1) and NPC 194 (floor 5) with `"Rời phó bản"` (`KeepQuests: true`) to map 14.
- Locked gates (`1418/1457`, `1420/1459`, `1422/5418`, `1425/1462`): unlock on leader's quest finish in this run, or (Q1 daily repeat) after re-defeating the gate's boss(es) / opening a Floor 4 chest in this run. M3 leader promotion immediately unlocks gates already turned in by the new leader in this run.
- Elemental portals (`1427↔1428` .. `1441↔1442`) resolve to the paired gate `(PosX+100, PosY+100)`.
- Floor 4 chests (`195, 196, 197, 201, 202`): grant `295` for quest `1462` without gloves/MP (and allow re-claim if lost), unlock gate `1425` in Q1 state, and reject `OnProductReady`.
- Bosses (`684–689`) & Bồi Táng Phẩm (`898–908`, seeded to Lv 60 via `zzz_fix80a_desert_treasure.sql`): leader starts group battle on the NPC's exact map; M35 named constants scale HP/Atk/MAtk/Def/MDef; Q3 allows re-fighting killed bosses only when a roster member has an incomplete quest objective for that specific boss creature; Q8 allows one kill per Bồi Táng Phẩm per run.
- Pharaoh (`689`) victory queues 10-round `CalcClassQuestExp`/`CalcClassQuestMoney` (capped at Lv 160, character only) + `4673` ×1 (bound) + 50% `5122` ×1 (rolled once at victory). Claimed atomically on `OnStageBattlePlayEnd` or pre-login (`sendCallbacks=false` updates `char` in-place).

## Declarative Framework (`FIX_80B`)

A dungeon is one `DungeonSpec` registered by `init()` in `internal/application/dungeonrun/<dungeon>.go`. Handlers only read declarations; they hold no dungeon-specific branches except the Kho Báu floor 4 chests.

| Field | Meaning |
|---|---|
| `Gates` | NPC or teleport gate: `QuestID` (`QuestToday` = finished today), `Needs` (NPCs beaten or marked), `RandomGroup` (one correct gate, drawn once per run and saved), `KeyItemID` (skips the draw) |
| `Battles` | Map, main creature, `Boss` / `Minions` scale (M36), `Needs`, `RequiredWins`, `Start` condition, `RefightItem`, `GrantItemID` / `MoneyChance` per member, `HideWhenDone` |
| `Actions` | `ActionStele`, `ActionMoneyChest`, `ActionGather`, `ActionQuiz`, `ActionScatter`, `ActionQuestShard` |
| `HiddenUntil` | NPCs that appear only after `Needs` |
| `Final` | Last boss reward: rounds, percent, drops, `OncePerDay` |

- **Progress** (`instance_runs.progress`): `Wins`, `KilledBosses`, `Marks`, `Claims` (member took it), `Owed` (member won but has not received it). A full bag keeps the item in `Owed`; it is retried after the next battle, on login, or by fighting again.
- **Daily final reward** (M39): `player.instance_daily_rewards` `(character_id, dungeon, day)`. `set_instance_run_member_daily_reward` inserts the day row and writes the pending reward in one statement, so two battles ending together pay once. The day changes at 00:00 Asia/Ho_Chi_Minh. Kho Báu is not limited. Entering again the same day shows who was already rewarded and asks first.
- **Visibility**: `HiddenNPCs` derives the hidden set from progress. Every progress change that alters it pushes `onCreateNpcs` to connected members on that map, outside the run lock. A member in battle gets it at `battlePlayEnd`. H5 replaces the whole list, Flash only receives the revealed NPCs, so a beaten monster stays drawn on Flash until the scene reloads.
- A key opens a random gate for that one crossing. It does not mark the gate as opened.
- The Flash client does not let a non-leader group member click NPCs (`NPCView.as`). Personal actions (examiners, flowers, chests, quest hand-in) need that member to leave the group temporarily (AFK), and AFK members are not followed or put in battle.

## Lục Tiên Cảnh (Maps 505–509)

- Entry NPC 969: level 80, item 1973, 120 minutes. Exits 966 and 983 lead to map 35.
- Gates: 968 (quest 3813 today) → 506; one of 970, 972, 994, 995, 1038 (quest 3814 today, key 1996) → 507, a wrong one returns the group to the start of floor 2; 1039 (3816) → 508; 819 (3817) → 509.
- Floor 3 examiners 973, 996, 997, 1002, 1003 ask a question from `data_tbl_answer`, each correct answer gives 2 × 1984. The correct answer never leaves the server and each question takes one answer. Floor 4 flowers give 1 × 1985 each.
- Fake leaders 993, 999, 1000, 1001 throw the player to a random floor 505–508.
- 967 needs someone in the battle on quest 3818. 984 needs the leader on 3821 or finished with it today, and gives the final reward: 10 rounds × 150%, 4673 ×1, 5 × 4913, 50% 5123.
- Seed: creature 626 drops 1998, quest 3818 awards 1977.

## Mê Huyễn Động (Maps 2003, 2004)

- Maps 2001 and 2002 have the same name but are ordinary maps. Entry NPC 1616: level 50, item 3018, 180 minutes. Exits lead to map 33.
- 1619 → gate 1620 appears → 1621 and 1622 → 1624 appears → 1624 → exit 1626 appears.
- 1621 and 1622 may be fought again while someone on quest 5242 has fewer than 20 × 3020.
- Final reward (1624): 10 rounds, 4673 ×1, 50% 5121.

## Thám Hiểm Di Tích (Maps 582–588)

- Entry NPC 2513: level 50, item 6104, 180 minutes. Exits lead to map 42.
- Map 582: elementals 2481–2485 give stones 6099–6103 to every member who won. Steles 2476–2480 take one each and are shared by the run; five filled steles open 2487.
- Maps 583–587: guards 2501–2505 must each be beaten twice to open 2492, 2493, 2496, 2499, 2507. Patrol 2511 (map 584) has a 30% chance of chest money per member on the first win.
- Chests 2488, 2491, 2489, 2497, 2490, 2506 pay one round of class quest money, once per member per run. Chest 2510 also needs both final bosses.
- Map 588: 2508 and 2509, then exit 2512 appears. Final reward (2509): 10 rounds, 4673 ×2.
- Assumed, not found in the data: which stone belongs to which stele, NPC positions on 583–588, guard formations and their EXP (guards and patrol 6000, minions 3000). They live in `zzz_fix80b_dungeons.sql`.
- Not built: Mê Huyễn chest 1625 and NPC 1623, Di Tích NPC 2494.

## Per-Run NPCs, Objectives and Difficulty (`FIX_81`)

| Field | Meaning |
|---|---|
| `Spawns` | NPCs that exist only inside the run: `Points` (one copy each), `Needs`, `GoneWith`, and `Initial` / `PerWin` / `MaxExtra` for copies that multiply |
| `Battles.Rank` | Formation built from the M40 table in `balance_m40.go` instead of database rows: `CreatureID` and `Followers` give names and looks, creature 2192 at `EnemyLevel` gives the stats |
| `Actions` | Also `ActionCollect` (`PerClaim` units per copy, shared total `Required`) and `ActionInfo` |
| `Timed` | Group that must be beaten inside `Window`; required count = `min(members, len(NPCIDs))` |
| `Hunts` | Ordinary monsters killed on a run map count toward an objective, once per battle |
| `QuestNeeds` | What the run must have done before a quest can be handed in |
| `Difficulties` | Stat and final reward percentages chosen at the door |

- **Spawn ids**: `1_000_000_000 + (runID % 1_000_000) * 1000 + index`. A click is accepted only if that copy stands on the player's map in the player's own run. Raw template ids of spawned NPCs, in clicks and in scripts, are refused.
- **Spawn state** is derived from `Progress` (`Marks`, `Wins`, `KilledBosses`, `Gone` slot bitmask, `DownAt`), so a restart shows the same NPCs. Changes send `onNpcOn` / `onNpcOff` to members on that map; a member in battle gets the difference at `battlePlayEnd`.
- Ranked battles use M40: percent of the model creature: elite 3% HP and 6% attack, mid boss 4% and 7%, final boss 5% and 8%, defense 8% for all; followers have 30% HP and 50% attack of the leader. Difficulty multiplies HP and attack, never defense.
- Gates need run progress, not a handed-in quest, so a quest already done that day never locks the run.
- `combat.MapBattleRecorder` reports every ordinary won battle once. Stage battles are excluded.
- Expired totems return when the lifecycle tick runs (30 s) or at the next totem win.

`FIX_93` added `FixedLeader`, `DailyTask`, `Share`, `Weaken`, `AnyMember`, `Landing`, `Standing` and `ActionTalk`; see [Thế Giới Số](digital-world.md).
`FIX_94` added `EntryBuffID` and `EntryBuffFor` (a buff given on entry that blocks the next entry); see [Không Gian Ma Chiến](war-space.md).

## Liệt Diễm Thâm Uyên (Maps 517–520)

- Entry level 90, item 2845, 180 minutes, exit to map 23. Final reward (1581): 10 rounds × 150%, 4673 ×2, 4913 ×8, 50% 5124, once a day.
- 517: 10 crystals 1561 give 3 shards each toward a shared 30; creatures 954 and 955 add one each. 10 guards 1562 open gate 1563 and chest 1564.
- 518: 12 patrols 1565 → Carl 1566 → gate 1567. 519: 9 fiends 1569 → Mamun 1578 → gate 1579. 520: 1582 → Abate 1581 → chest 1583 and exit 1584.
- Quest 5185 counts the shared total, no longer items in the bag, so `zzz_fix81_dungeons.sql` removes the loot rows of item 2825.

## Trở Về Lang Huyệt (Maps 510–514)

- Entry level 100, item 2016, 180 minutes, exit to map 28. Final reward (1065): 10 rounds × 200%, 4673 ×2, 4913 ×10, 50% 5125, once a day.
- 510: guards 1052–1055 → 5 trees (4 seeds each) → 15 hens → 10 mushrooms (3 each) → gate 1067.
- 511: totems 1058–1062 within 5 minutes, one per member (at most 5) → gates 1043 (east, 513) and 1044 (west, 512).
- 513: shaman 1063 is real, 1064 is an illusion and every win adds 2 more, up to 9 extra. 512: 25 goats (creature 718). Both sides open gate 1071 → 514.
- 514: the real wolf 1065 must fall twice; 1066 is an illusion.
- Encounters on map 512 give the goat 80% (it was 20%), so a solo player needs about 21 battles.
- 1070 duplicates 1067 and is not used.

## Quỷ Hút Máu (Map 69)

- Entry level 120, item 3444, 180 minutes, exit to map 67. Three difficulties: stats 100/150/200%, final reward 100/125/150%.
- Soldiers 1732–1735 → seals 1738 and 1739 (items 3440 from 1734, 3441 from 1735, one per member, each seal takes one) → 1736 and 1737 → king 1740 → legion 1741 → chest 1744 and exits 1743, 1745.
- Final reward (1741): 10 rounds × 200%, 4673 ×3, 4913 ×12, 50% 5126, once a day whatever the difficulty.
- A full bag keeps the seal item owed; clicking the seal pays it.

Chosen without a source in the data: positions of trees, hens, mushrooms, the map 519 grid, chests 1564, 1583, 1068 and gates 926, 1071; which soldier gives which seal item; followers of every ranked battle; the goat rate. The "Tự động hoàn thành phụ bản" option is not built.

## Rejoinable Dungeons (`FIX_82`)

- `DungeonSpec.Rejoin: true`: stepping out keeps the member in the run, the dungeon ends its own runs (the 30-second tick and the login code leave it alone), and players go to `ExitMap` instead of map 9.
- Such a dungeon keeps its state in `Progress.Ext` (free JSON), supplies its NPCs with `Service.SetSpawnSource` and the team's current map with `Service.SetHomeSource`. A login on any other map of the dungeon goes to the exit map without losing the place.
- `BuildFormation(source, level, scale, fighters)` builds enemies from any stat table; `BuildRankedFormation` (M40) uses it. `PickQuestion` serves quizzes from `data_tbl_answer`.
- First user: [Sunken City](sunken-city.md).

## Không Gian Đa Chiều (Maps 516, 577) (`FIX_87`)

- Entry NPC `1172` (*Lão Ông Điêu Linh*, map `55`): level `50`, item `2352` (*Sách Không Gian Đa Chiều*, 1-day expiry `t = 1440m`), `60` minutes, `MinPlayers = 1`, no `Battles`, no `Final`, no `QuestIDs`. Quest `5001` (*Trục Xoay Không Gian*) stays outside the run at Reck (`1166`, map `55`).
- Party entry (S1): each member pays one valid book `2352`. Expired books are skipped (never deleted); if a member has only expired books, entry reports `[name]: [Sách Không Gian Đa Chiều] đã hết hạn` (distinct from missing).
- Two-bag entry rule (K2): `checkEntryTicket` / `takeEntryTicketLedger` in `handlers/npc/dungeon_entry.go` accept tickets from `SlotTypeBag` and `SlotTypeQuestBag`, preferring `SlotTypeBag` first, for every declared dungeon. `hasBagTicket` / `takeTicketLedger` stay `SlotTypeBag`-only for gate keys and in-run items.
- Per-spec expiry flag (K1): `DungeonSpec.CheckTicketExpiry` enables expiry validation via `appitem.ResolveItemExpiryMs`. Enabled only for `khong_gian_da_chieu`.
- Gates & exits: `2199` (`516 → 577`), `2200` (`577 → 516`), exit `2201` (`516 → 55`). `instanceDoorSpec.RequiredMap` / `instanceExitSpec.RequiredMap` enforce caller map for `1172` (`55`) and `2201` (`516`) so remote `npcScript` calls do nothing.
- Mysterious Monster `591` (S2, K3): `handlers/combat/encounter_filter.go` allows only the `(map 577, creature 591)` pair through random-encounter filtering despite `boss_flag = 2`. Stats are clamped to `playerLevel + 5` like normal monsters while preserving `BossFlag = 2`. Maps `516` and `577` are excluded from wild encounters (no Tet drops).

## Mật Đạo Phản Kích Chiến (Maps 140106, 140105, 140104) (`FIX_89`)

- Entry NPC `61` (*Trưởng Cận Vệ Mật Đạo*, map `15`): level `30`, no ticket, `MinPlayers = 1`, `60` minutes, `ExitMap = 15`, no `Rejoin`, no `Battles`, no `Final`.
- **New `DungeonSpec` fields** (zero value = disabled, so older dungeons are unchanged):
  - `EntryGold` — per-member gold fee charged sequentially via `Bench.PayGold` (selected gold type: `SelectedGoldType == 4` unbound gold, else bound gold), rolled back on failure.
  - `OpenHourICT` / `CloseHourICT` — daily open window in ICT (`gametime.InICT`).
  - `DailyEntryLimit` / `DailyEntryCounterKey` — daily per-character entry cap backed by `DailyUseLimiter` (`player.consume_item_daily_use`). Defaults to `-EntryMap` if key is `0`.
  - `ScaleEnemyToMaxLevel` — random encounters scale to the highest fighter level in `eligibleBattleRoster` (excluding AFK) and set `SkipEncounterNormalize`.
  - `UseMapExpMulti` — `EndBattle` multiplies EXP by `data_tbl_map.exp_multi` via `combatService.SetMapExpMultiEnabled(dungeonrun.IsMapExpMultiEnabled)`.
- **Sourced vs assumed rules (M1–M5):**
  - M1 (inferred from 4399 guide): 1 entry/day per character via NPC `61` (counter key `-140106`, resets 00:00 ICT).
  - M2 (21:00 open & 60m duration sourced; staying past 22:00 assumed): entry allowed `21:00:00–21:59:59` ICT; each run stays the full 60 minutes.
  - M3 (inferred from item names): Scroll `128` = `60m`, Scroll `2137` = `240m`.
  - M4 (Lv 10 & solo-only from item data; any-hour/no-fee/no-daily-limit assumed): scrolls work anytime without gold fee or NPC `61` quota.
  - M5 (20g sourced; per-member & selected gold type assumed): 20 gold per member.
- Gates & exit: NPC `1119` (`140105 → 140104`); scene gates `1477`/`1478`/`1947`; NPC `300` exits to map `15` `(1763, 637)` for 1000 silver (`FollowLeaderFromInstanceToMap` pulls party members in the same run).
- `M7` (Quest `4638` start grant of Scroll `128`) was **stopped**: Quest `4638` is `type = 2` (abandonable), `CancelQuest` does not revoke start-granted items, re-accepting grants unlimited Scroll `128` (and `grantQuestStartItems` inserts into `SlotTypeQuestBag`).

## Registering a New Dungeon (`FIX_81` onwards)

1. Declare a `DungeonSpec` in a new file under `internal/application/dungeonrun/` and call `RegisterSpec` from `init()`. `cmd/gameserver/main.go` registers the stage key and callbacks for every spec.
2. Add the entry door and exits in `internal/presentation/rtmp/handlers/npc/instance_doors.go`; the door `Key` must equal the spec `Key`.
3. Put data changes in an idempotent seed listed in `supabase/seeds/auto_apply_seeds.txt`.
4. `TestFix80B_RealDBStatsTable`, `TestFix80B_NPCsStandOnTheirDeclaredMaps` and the `TestFix81_*` tests in the same package cover the new spec automatically against the compose database.
