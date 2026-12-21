# Monster Heart (Ma Vật Tâm)

## Feature Overview

Panel system where the player drags monster-heart items from a bag into a 5-box × 7-hole grid. The panel state (`{bag, data}`) is persisted in the generic feature-state store under `FeatureMonsterHeart = "monster_heart"`.

## Protocol

- `initMonsterHeartData` → `_result {bag, data}` (NOT a push; uses Responder in AS3).
- `monsterHeartSet [bagItemID, holePos, box, type]` → no Responder; server pushes `onInitViewProp` then `updateMonsterHeartPanel [{bag, data}]`, and recalculates active combinations (`recomputeCombines` via `TBL_CREATUREH_COMBINE`).
- `monsterHeartReMove [holePos, box]` → no Responder; server pushes `onInitViewProp` then `updateMonsterHeartPanel [{bag, data}]`, and recalculates active combinations (`recomputeCombines`).
- `openHoleMonsterHeart [box, holePos]` (`FEAT_04`) → unlocks hole by Gold (`TBL_CREATUREH_POINT.goldnum`), persists `hadActHole[box][holePos] = -1`, pushes `onUPP({gold})` + `updateMonsterHeartPanel`.
- `openHoleMonsterHeartJingang [box, holePos, hintItemID?]` (`FEAT_04`) → unlocks hole by Diamond (`item_id=16`, `TBL_CREATUREH_POINT.quality/num`), consumes bag items (`onUpChaSlotStackNum`/`onDelCharactorSlot`), pushes `updateMonsterHeartPanel`.
- `resolveMonsterHeart [heartTplID, count]` (`FEAT_04`) → dissolves hearts from bag into `Character.MonsterHeart` (`exp * count`), pushes `onAddMoney("monsterHeart")` + `updateMonsterHeartPanel`.
- `upgradeMonsterHeartBox [box]` (`FEAT_04`) → upgrades `heartBoxLev[box]` (`1..6`) via `monsterHeart` exp (fallback gold per `TBL_CREATUREH_CONTAIN`), pushes `onInitViewProp`, `onUPP`/`onAddMoney`, `updateMonsterHeartBox`.
- `upgradeMonsterHeartItem [isAll, heartTplID, batchSize, useJingshi, useByGold]` (`FEAT_04`) → fuses `2..5` hearts (`batchSize*20%`, optional `+20%` via `mhJingshi` or `800 gold`) into `heartTplID+1`, emits `onUpgradeMonsterHeartItem`.

## Stat Bonus Calculation (`FEAT_04`)

- `data.data_tbl_stat_feature` ID `11` (`monster_heart`) has `bonus_ready=1`.
- `internal/application/statfeature/monster_heart_bonus.go`: `applyMonsterHeartBonus` multiplies socketed heart `propnum` by `TBL_CREATUREH_CONTAIN.num / 10000` and combination `p_num1..3` by `(talent/10000) * (contain.num/10000)`, dividing props `{59,60,62,63}` by `100` and all other props by `10000` (matching `MonsterHeartPanel.as` & `TipMonsterHeart.as`).

`type` (4th arg of `monsterHeartSet`) is the item's `monsterHeartType` category — advisory, not validated server-side (bag ownership check covers security).

## Wire Shape

```
{
  bag: {
    ji: {<itemId>: {itemId, n}, ...},
    lon: {...},
    mo: {...},
    ren: {...},
    shou: {...},
    te: {...},
    zhi: {...}
  },
  data: {
    hadActCombine: {1: {<itemId>: {color, talent}}, ..., 5: {...}},
    hadActHole:    {1: {1: itemId|-1, ..., 7: itemId|-1}, ..., 5: {...}},
    heartBoxLev:   {1: 0, ..., 5: 0}
  }
}
```

Empty hole value is `-1`.

## Open Questions

**OQ10 resolution**: `initMonsterHeartData` returns real state (populated `{bag, data}`) via `_result`. The two connect-time `_error` replies in the live log were transient server flakes — the panel-open call succeeds. Mirroring `_error` would break the panel. Decision: implement real init.

## Code Layout

- Application: `internal/application/monsterheart/`
  - `state.go` — `State`, `NewState()`, `DecodeState()`, `Encode()`, bag/hole helpers.
  - `helpers.go` — `intKey`, `parseIntKey`, `anyInt`, `IsValidBox`, `IsValidHole`.
  - `service.go` — `Service.Load`, `SetSlot`, `RemoveSlot` using `FeatureMonsterHeart` feature-state key.
- Handler: `internal/presentation/rtmp/handlers/monsterheart/`
  - `handler.go` — `Handler`, `RegisterHandlers`, `charIDFromCtx`, `pushViewProps`.
  - `init.go` — `InitMonsterHeartData`.
  - `actions.go` — `MonsterHeartSet`, `MonsterHeartReMove`, `toInt` helper.
  - `wire.go` — `stateToWire`, `emptyPanelWire`.
  - `init_test.go` — basic empty-state assertion.

## Notes

- `initMonsterHeartData` was previously a stub in `internal/presentation/rtmp/handlers/activity/icon_panels.go`. It was moved to the new monsterheart handler package (M8 Batch 2 refactor). The activity handler's `RegisterHandlers` no longer registers it.
- No currency is spent by set/remove. No `onAddMoney`/`onMinusMoney` callbacks needed.
- `pushViewProps` emits `onInitViewProp` after set/remove (matching live sequence). `onUPP` is NOT sent (the live log shows `onInitViewProp` only for these two RPCs).
- Security: `bagItemID` is validated against player-owned bag (`BagContains`); `box` and `holePos` are validated against server-side allow-lists before any state mutation.
- `type` arg (monsterHeartSet arg[3]) is accepted but not validated server-side per research note OQ5.
- `FOR UPDATE` is not used since the feature-state store uses `UpsertCharacterFeatureState` (single-row upsert on PK); concurrent double-send risk is low for UI drag operations.

## FIX_36 Notes (2026-12-20)
- `internal/application/item/pet_gift_catalog.go:isNonPetBoxTemplate` now excludes `"ma tâm"` / `"ma vật tâm"`, preventing Monster Heart chests from ever matching creature `1128` (`Ma Tâm【BOSS 3 Chuyển Sinh】`).
- `internal/application/item/monster_heart_boxes.go` maps all 13 Ma Tâm chests (`5842..5850, 5885, 5886, 5889, 5890`) directly to their exact `TableType=29` `Ma Tâm (...) [Tím/Cam/Đỏ]` items (`5770..5841`), synced via `supabase/seeds/zzz_fix36_monster_heart_boxes_and_corridor.sql`.

## FIX_39 Updates (2026-12-21)
- **Strict 1-1 Key/Slot Consumption & Concurrency:** `State.BagContains` requires `entry.N > 0`. `SetSlot` acquires per-character mutex `charLocks`, calls `State.TakeBagItem(bagItemID)` (decrementing bag count by 1 and removing 0-count entries), and places the item into the hole. `RemoveSlot` clears the hole and returns 1 item via `State.ReturnBagItem(resolveHeartCategory(prev), prev)`.
- **Live Push:** `handlers/monsterheart/handler.go` `pushViewProps` now emits both `SendStatRefreshUPP` (`onUPP`) and `SendInitViewProp` (`onInitViewProp`).
