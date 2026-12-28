# Instance feature gates

Thám Hiểm Di Tích, Mê Huyễn Động and Lục Tiên Cảnh moved to persistent runs in `FIX_80B`: see [Dungeon runs](dungeon-runs.md). `internal/application/instancerun` no longer exists.

## FIX_66 / FIX_79 Feature Gates & Map Validation (2026-12-27)
- `internal/application/instance/feature_gate.go` keeps `Dota` closed (`false`, returning `"Tính năng này chưa mở."` without mutating state, gold, or items). **`Trials` and `NineFloor` were opened in `FIX_79`** with real stage combat — see [Stage runs](stage-runs.md). `TrialsOut` and read-only panel inits stay open. `HMTReset` was opened in `FIX_83`, see [Ảo Ma Tháp](ao-ma-thap.md).
- `scene.Service.GetTeleportDestinationFromMap` verifies `sourceGate.PosMapID` matches the player's current map and blocks teleports into closed empty maps `515`, `578`, `2005`.
- Empty-map doors (`park_enter_`, `park_status_`, `chu_ma_dien_enter_`, `the_gioi_so`) return `"Tính năng này chưa mở."` before deducting any ticket or gold.
