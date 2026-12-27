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

## Registering a New Dungeon (`FIX_80B` / `FIX_81`)

1. Register a `DungeonSpec` via `dungeonrun.RegisterSpec(...)` in `internal/application/dungeonrun/` (key, name, `StageKey`, `Maps`, `EntryMap`, `ExitMap`, `MinLevel`, `TicketID`, `TicketName`, `MinPlayers`, `Duration`).
2. Add dungeon-specific gate/boss/chest rules in a new file under `internal/application/dungeonrun/` and hook `stageDispatcher.Register(spec.StageKey, ...)`.
3. Route entry door/menu in `internal/presentation/rtmp/handlers/npc/instance_doors.go` and exit NPCs in `instanceExitSpecs`.
4. Add any required seed/data updates to `supabase/seeds/auto_apply_seeds.txt`.
