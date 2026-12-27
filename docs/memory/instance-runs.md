# Instance runs: Thám Hiểm Di Tích and Mê Huyễn Động

Code: `internal/application/instancerun/run.go` (rules and progress), `handlers/npc/instance_run.go` (clicks and victories), `handlers/scene/npc_filter.go` (which NPCs a character sees), `handlers/combat/instance_victory.go` (hook in `battlePlayEnd`).

| Map | Rule |
|---|---|
| 582 | Elementals 2481..2485 drop stones 6099..6103. Steles 2476..2480 take one each. Five filled steles open portal 2487 |
| 583..587 | Portals 2492, 2493, 2496, 2499, 2507 are open. Their original conditions are unknown |
| 588 | Bosses 2508 and 2509 are beaten before exit 2512 appears |
| 2003 | 1619 is beaten before portal 1620 appears |
| 2004 | 1621 and 1622 are beaten before boss 1624 appears, and 1624 before exit 1626 |

- Mê Huyễn Động is maps 2003 and 2004 (`copy_flag` 3). Maps 2001 and 2002 have the same name but are ordinary maps.
- Progress is per character, in memory. It starts over at the entrance and is lost when the server restarts. Group members on the same map share it, but each fight is solo.
- `onCreateNpcs` replaces the NPC list on H5 and only adds to it on Flash. H5 gets the whole list, Flash only the NPCs that appeared. On Flash a beaten monster stays visible until the next scene load, and clicking it shows a message.
- A click on an instance monster also counts for an active quest on that NPC.
- Assumed, not found in the data: which stone belongs to which stele (from the trigram elements), some NPC positions, and monster levels and EXP. The seed header lists them.
- Not built: chests 1625, 2488..2491, 2497, 2506, 2510, NPCs 2494 and 1623, guards 2501..2505 and 2511.

## FIX_66 / FIX_79 Feature Gates & Map Validation (2026-12-27)
- `internal/application/instance/feature_gate.go` keeps `Dota` and `HMTReset` closed (`false`, returning `"Tính năng này chưa mở."` without mutating state, gold, or items). **`Trials` and `NineFloor` were opened in `FIX_79`** with real stage combat — see [Stage runs](stage-runs.md). `TrialsOut` and read-only panel inits stay open. `ResetHMTProgress` already contains the ready-to-open 999g/weekly/no-active-room/no-pending-award logic.
- `scene.Service.GetTeleportDestinationFromMap` verifies `sourceGate.PosMapID` matches the player's current map and blocks teleports into closed empty maps `515`, `578`, `2005`.
- Empty-map doors (`hmt_challenge_start_`, `hmt_tele_515_`, `hmt_reset_confirm_`, `park_enter_`, `park_status_`, `chu_ma_dien_enter_`, `ao_ma_thap`, `the_gioi_so`) return `"Tính năng này chưa mở."` before deducting any ticket or gold.
