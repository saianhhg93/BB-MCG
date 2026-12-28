# Sunken City (Thành Phố Chìm Đắm, `FIX_82`)

Replaces the single-battle Sunken City of `FEAT_07` / `FIX_27`. Runs on the dungeon framework of [dungeon-runs.md](dungeon-runs.md).

## Shape of a run

- Team of 3–5, level 50+, everyone standing at the port (map 67) on the leader's channel, not AFK and not fighting. One attempt per character per week. One unfit member refuses the whole team.
- 120 minutes, 5 lives for the whole team. A lost battle costs 1 life, lives at 0 or time over sends everyone to map 67 with a `fail` result.
- Five stages: 4 different floors drawn at random from 1–24, then the Sea King (floor 25, NPC 2694).
- Map of floor N: 1–7 = 621–627, 25 = **628**, 8–24 = 629–645 (`MapOfFloor`). The client only receives the floor and the map, it never derives one from the other.
- Beans per stage 20/30/50/100/200, plus 100 for a clear without losing a life, once per person per stage. The chest pays the person who opens it, the portal pays everybody who has not opened it.
- The week changes on Thursday 10:00 Vietnam time. Curses in turn: two rounds fewer, 4 lives, enemy attack +20%, enemy HP +25%.
- Ranking: only cleared runs. Last week's rank 1 / 2–5 / 6–20 gives 3 / 2 / 1 of item 4753. Titles 540 (clear), 541 (clear, no life lost), 542 (taking the rank 1 gift).
- `sunkenLeave`, a town scroll, a channel change or a disconnect keep the place in the run: `sunkenEnter` at the port brings the member back to the team's current floor. Leaving the group loses the place. While the run lasts the member cannot enter another dungeon.

## Code

| Part | Where |
|---|---|
| Numbers to tune | `internal/application/sunken/balance_m42.go` (enemy stats, rounds, curses), `floor_numbers.go` (floor mechanics) |
| State and HUD | `city.go`, stored in `Progress.Ext` of the run |
| Floors | `floors.go` (rule type), `floors_fight.go` (2, 4, 6, 9, 14, 15, 23, 24, 25), `floors_pick.go` (1, 5, 7, 8, 11, 12, 13), `floors_mind.go` (3, 16, 17, 18, 19), `floors_tide.go` (10, 20, 21, 22) |
| Enemies | `fights.go`: leader and followers from `data_tbl_npc_creature` of the NPC, stats from M42 × creature 2192 at the team's highest level |
| NPC positions | `places.go`: points of the map's `pl_battle` |
| Week, ranking | `week.go`, `record.go`, table `player.sunken_weekly`, functions `player.sunken_claim_week`, `sunken_week_status`, `sunken_mark_stage`, `sunken_set_gift`; ranking stays in `player.sunken_runs` |
| RPCs, clicks, clock | `internal/presentation/rtmp/handlers/sunken/{handler,play,outcome}.go`; `Run` ticks every 2 seconds |
| Clicks on its NPCs | `npc.SpawnRunner` (`handlers/npc/spawn_runner.go`): any dungeon with `Rejoin: true` handles its own clicks and scripts |

A step on a floor goes through `Service.play`, which changes a copy of the state and saves it before anything is sent. The handler lets one step per run through at a time (`hold` / `release`).
Results of a battle wait in `parcels` until the member's own battle screen has closed (`AfterBattle`).

## Floors

| Floor | To clear it |
|---|---|
| 1 | 3 key pieces in 12 chests, an empty chest is an ambush |
| 2 | 4 fights, each 10% stronger |
| 3 | 3 rooms with 3 doors, a right answer to the ghost sailor gives the clue, a wrong door is an ambush |
| 4 | Two guards within 5 minutes of each other |
| 5 | 3 fights with a captive sailor who must live |
| 6 | 3 fights won in rounds 3–6, 5–8, 7–10. Enemy HP 30/45/60% so that the window can be reached on stage 4 |
| 7 | Light the jewels in the order of the stele |
| 8 | The black pearl in 10 kelp bushes, hints by distance, 5 misses move it |
| 9 | 3 fights, the mine must fall before round 4 |
| 10 | 4 arms then the body, arms grow back after 5 minutes |
| 11 | 3 latches held by different people within 15 seconds |
| 12 | Touch the seahorse 5 times in 3 minutes |
| 13 | 10 pearls in 5 minutes, 20% chance of an eel |
| 14 | 3 fights, the tide heals the team 5% per round |
| 15 | 2 fights with twins: one falls, the other brings it back at 50% unless it falls in time |
| 16 | 3 fights, kill the jellyfish in the order of the stele |
| 17 | Turning one of 5 wheels also turns its neighbours, light all five. Every 8 turns wake an ambush |
| 18 | Every member in the room answers one question right |
| 19 | Repeat 3 growing sequences of shells |
| 20 | Pick a current: calm (2 fights), swift (1 fight in 10 rounds, +10 beans), whirl (50% free pass, else a 50% stronger fight) |
| 21 | 4 packs, one every 2 minutes; 3 packs waiting is a flood: 1 life and all packs gone |
| 22 | The chief, 20% stronger for each of the 4 towers still standing |
| 23 | 3 fights, double defence, 20% of the damage comes back |
| 24 | 2 fights against copies of the team |
| 25 | Sea King, 15 rounds. Lost health stays between attempts. Phase two at 50% |

Floor clocks stop while the team fights.

## Testing one floor

Set `SUNKEN_TEST_ROUTE=8,12,13,17` in `docker/.env` and restart the server: every new run uses these four floors and then the Sea King. The server logs a warning while it is set, a wrong value is ignored with an error. Remove it before opening the server to players.

## Not built

"Quà hạ Hải Vương" is named by the client but has no contents anywhere, so nothing is given for it.
