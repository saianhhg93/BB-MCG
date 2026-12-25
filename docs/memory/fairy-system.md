# Fairy (Tinh Linh)

Code: `internal/application/fairy/` (`guard.go` holds the guarding state), `handlers/fairy/`, `scene/fairy_visual.go`, `handlers/auth/login_fairy.go`.

- `changeFairyState` pushes `onUpdateFairy id,'state',value`, then `onFairyOn {cid, fairy:{resCode}}` or `onFairyOff cid` to the player and to the map.
- `resCode` is the creature model of the template (`rc`) as `int64`, or of the active skin. Sending the fairy id instead gives #2044 on Flash.
- One fairy guards at a time; turning one on rests the others. Deleting the guarding fairy sends `onFairyOff`.
- The guarding fairy is in the login data and in the scene row, so it survives a relog and a map change.
- All 22 fairy models (`NPC_CRE_300001`..`300022`, both base `.swf` and `_NEW.swf`) exist in `frontend/s/res` since `FIX_60`, so every fairy guards with its own model code (`guard.go` no longer caps at 18).
- No stat formula was found in either client, so a guarding fairy adds no stats.
