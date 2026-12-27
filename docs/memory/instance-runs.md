# Instance feature gates

Thám Hiểm Di Tích, Mê Huyễn Động and Lục Tiên Cảnh moved to persistent runs in `FIX_80B`: see [Dungeon runs](dungeon-runs.md). `internal/application/instancerun` no longer exists.

## FIX_66 / FIX_79 Feature Gates & Map Validation (2026-12-27)
- `internal/application/instance/feature_gate.go` keeps `Dota` and `HMTReset` closed (`false`, returning `"Tính năng này chưa mở."` without mutating state, gold, or items). **`Trials` and `NineFloor` were opened in `FIX_79`** with real stage combat — see [Stage runs](stage-runs.md). `TrialsOut` and read-only panel inits stay open. `ResetHMTProgress` already contains the ready-to-open 999g/weekly/no-active-room/no-pending-award logic.
- `scene.Service.GetTeleportDestinationFromMap` verifies `sourceGate.PosMapID` matches the player's current map and blocks teleports into closed empty maps `515`, `578`, `2005`.
- Empty-map doors (`hmt_challenge_start_`, `hmt_tele_515_`, `hmt_reset_confirm_`, `park_enter_`, `park_status_`, `chu_ma_dien_enter_`, `ao_ma_thap`, `the_gioi_so`) return `"Tính năng này chưa mở."` before deducting any ticket or gold.
