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

## Registering a New Dungeon (`FIX_81` onwards)

1. Declare a `DungeonSpec` in a new file under `internal/application/dungeonrun/` and call `RegisterSpec` from `init()`. `cmd/gameserver/main.go` registers the stage key and callbacks for every spec.
2. Add the entry door and exits in `internal/presentation/rtmp/handlers/npc/instance_doors.go`; the door `Key` must equal the spec `Key`.
3. Put data changes in an idempotent seed listed in `supabase/seeds/auto_apply_seeds.txt`.
4. `TestFix80B_RealDBStatsTable` and `TestFix80B_NPCsStandOnTheirDeclaredMaps` cover the new spec automatically against the compose database.
