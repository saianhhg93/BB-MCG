# Advanced Equipment & Stat Feature Bonuses (`FEAT_04`)

- **Packages**:
  - `internal/application/item/`: `equip_advanced.go`, `equip_qiling_chongzhu.go`, `equip_phase2_stats.go`, `equip_stats.go`
  - `internal/presentation/rtmp/handlers/item/`: `equip_advanced.go`, `handler.go`
  - `internal/application/statfeature/`: `service.go`, `character.go`, `monster_heart_bonus.go`, `stoneseal_bonus.go`
  - `internal/application/dress/`: `deco_hole.go`, `deco_show.go`
  - `internal/presentation/rtmp/handlers/dress/`: `deco_show.go`, `handler.go`
  - `internal/application/explorermedal/`: `service.go`
  - `internal/application/prabuff/`: `service.go`
  - `internal/application/soul/`: `temp_transform.go`
  - `internal/presentation/rtmp/handlers/activity/`: `explorer_medal.go`, `employe.go`

## 1. Equipment Sublimation, Restrain, QiLing & ChongZhu (`8` RPCs)
- `onValidateSublime` / `onValidateRestrain` -> `_result bool` eligibility check (equipped/owned equip, `reqLevel >= 50` for sublime, `sublimeId > 0` for restrain).
- `sublimeEquip(equipID, dustID, autoBuy)`: reads `TBL_SUBLIMATION` (`rate + sublimeAdd*5`, `itemNum1` for attack slots `{3,6,7,8,9,11,50,51,52,56}`, `itemNum2` otherwise), consumes dust TID `4841` (or `5 gold/dust` if `autoBuy`), updates `Properties["flag"]` JSON (`sublimeId`, `sublimeAdd`, `sublimeElement`). Returns `{needConfirm}` if short and `!autoBuy`.
- `restrainEquip(equipID, dustID, element, autoBuy)`: consumes dust TID `4842` (or `5 gold`), updates `Properties["flag"].sublimeElement` (`1..6`).
- `getQiLingProp(equipID)` / `getChongZhuProp(equipID)`: MUST return `nil` (`null` in AMF0, NEVER `{}`) when `Properties["flag2"]` is empty so AS3/H5 loops `0..2` do not crash.
- `updateQiLingProp(equipID, autoBuy)` / `updateChongZhu(equipID, locks[], autoBuy)`: eligible for `reqLevel > 150 && kind in 1..4`; consumes QiLing Stone TID `5974` (`4` for QiLing, `6 + 5*locked` for ChongZhu, or `6 gold/stone`), updates `Properties["flag2"]`.
- **Stat Folding (`aggregateAdvancedEquipStats`)**: Equipped items fold `flag.sublimeId` (`TBL_SUBLIMATION` `prop1..prop4`) and `flag2` slots `0..2` into `EquipmentStatBonuses` (`{59,60,62,63}` stored as float `*100`).

## 2. `STAT_FEATURE` `bonus_ready=1` & `soultrain` (`F06`, `F11`, `F17`)
- **`data.data_tbl_stat_feature`**: Rows `6` (`stone_seal`), `11` (`monster_heart`), and `17` (`stars`) updated to `bonus_ready=1` in both live DB and `supabase/seeds/data_tbl_stat_feature.sql`.
- **`monster_heart` (`monster_heart_bonus.go`)**: Scales socketed hearts (`hadActHole`) by `TBL_CREATUREH_CONTAIN.num/10000` and combinations (`hadActCombine`) by `(talent/10000)*(contain.num/10000)`; divides `{59,60,62,63}` by `100` and other props by `10000` (matching `MonsterHeartPanel.as` & `TipMonsterHeart.as`).
- **`stone_seal` (`stoneseal_bonus.go`)**: Uses `statfeature.Service.SetItemRepository(itemRepo)` + `computeStoneSealAddBlock` and applies `math.Floor((n/10000)*100)/100`.
- **`stars` (`character.go:applyStarsBonus`)**: Already implemented in `AggregateCharacterStatBonuses`; now flagged `bonus_ready=1` and covered by unit tests.
- **`soultrain` (`mysteryCrystal` spend)**: `trainSoul` deducts `4700` `mysteryCrystal`, persists `player.character_progression`, and emits `onMinusMoneyNew(35)` + `onInitViewProp`.

## 3. Decorate (`5` RPCs) & Misc (`6` RPCs)
- **`deco_hole.go` / `deco_show.go`**: Fixed `ActiveFlag` from non-strict JS literal `"{r:{},s:{}}"` to strict JSON `'{"r":[0,...,0],"s":{}}'` for H5 `JSON.parse()` compatibility; implemented `initDecoratePanel`, `activeDecoShow`, `updateActiveDecoShow`, `addDecoHoleLevelTenTimes`, `changeShowLvl`.
- **Misc Group D (`6` RPCs)**: `magicWeaponAutoRepair`, `levelUpEMedalByGold` (plus `charge` preservation in `InitEMPanel`/`LevelUpEMedal`), `addPracticeExpBatch` (`amount = totalCurrency`), `transformExpInPanel` (single + color-filtered temp bag dissolve), `openMWSJEmpolyePanel`, `startEmployeProcess` (`employe_daily` feature state, cap `10/day`).

## FIX_51 Notes (2026-12-24)
- Player and pet gear share `Bench.SublimeStep` / `Bench.RestrainStep` (`application/item/equip_advanced.go`) on the workbench `application/item/bench.go`: character lock, refund on error, any dust stack, missing dust 5 unbound gold.
- `sublimeEquip` needs bound, excellent orange gear, `reqLevel >= 50`, max level 50. Restraining with the current element is refused for free. Worn gear refreshes stats at once.

## FIX_55 Jewels and the Durras stele (2026-12-25)
- `character.ApplyJewelBonus` maps `prop_type` 1..14 of type 503 stones for gear gems and stele stones: 3 is Stamina (not HP), 6 luck, 7..14 resistances (11 fire and 12 ice have no client field).
- Stele stones add their own `propl_num` when a piece is worn there; 0 when the gear gem in the same hole has the same property (`STONE_SEAL_CONF_NEGATIVE`).
