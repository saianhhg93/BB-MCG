# Pet Arena (Đấu Pet, ID 77)

Rewritten in [`FIX_42`](../FIX_42_FULL_PET_SYSTEMS_AUDIT.md) (2026-12-23). Code: `internal/application/petarena/`, `internal/domain/petarena/`, `handlers/petarena/`.

## Rules

- **Season** = one ICT week starting Monday. The event arena (`...Activity` RPCs) uses ids offset by 1000000 in a four-week cycle: three weeks with different lead pets, then one week closed. The cycle is a server choice.
- **Region** (`rid`) is a level group 0-5: 35, 75, 95, 115, 135, 155+. Team size is 2/3/4/5/5/5 seats; the event arena uses 3.
- **Formation**: bound pets, at most 5 levels above the owner, one per creature kind. The regular arena needs one pet with growth >= 1.9; the event arena needs its lead pet.
- **Turns**: every challenge spends one and starts a ten-minute wait. Daily reset is on the ICT day.
- **Prices**: extra turn `(max-19)*5` gold up to 30 turns; clearing the wait costs `ceil(seconds/30)` gold.
- **Points**: win +20, loss +5 arena points; event fights add +15/+5 event points.
- **Season award**: `round(coef[region] * 1.02^(200-rank))` arena points, coef 40/60/80/100/120/140, once per season.

## Wiring

- Fights run on `application/combat/pet_duel.go`, shared with the [carving tower](pet_ppve.md). Client seats: challenger 15-19, defender 5-9.
- Replays are stored with the battle (`postgres/pet_arena_replay.go`). Decode numbers as int64, never float64.
- H5 calls these RPCs through `net.notify`; new ones must be added to `ws_notify_rpcs.go`.
- `petFightResult` is not registered: no client calls it.
