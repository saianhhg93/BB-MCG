# Wing & Feather System (`handlers/wing` + `application/wing`)

- **Migrated from:** `onlinecompat/psv_pet_wing.go` (`FEAT_05` — Phase 3, 19 RPCs).
- **Packages:** `internal/application/wing/` (`service.go`, `fusion_enhance.go`, `enhance_hole_star.go`, `feather.go`, `evolution_dye.go`) and `internal/presentation/rtmp/handlers/wing/` (`handler.go`, `fusion_enhance.go`, `feather.go`, `evolution_dye.go`).

## Core Data Model & Wire Contracts
- **Wing Equipment:** `TBL_EQUIPT_TEMPLATE.kind = 13`, `position = 22` (equipped `sid = 22`), max `StarLevel = 10`, color tiers `0..4`.
- **Two-digit `holeNum` encoding:** `Properties["holeNum"] = charHoles*10 + petHoles` (alternating `0 -> 10 -> 11 -> 21 -> 22 -> 32 -> 33 -> 43 -> 44 -> 54 -> 55`, capped at `22` for `color <= 2`, `33` for `color == 3`, `55` for `color == 4`). `internal/application/item/display_contract.go` explicitly preserves raw `holeNum` for `kind == 13` wings instead of overwriting with `GetDrilledHoleCount`.
- **Appearance (`curRescode`):** Evolution and dyeing store `curRescode` inside `Properties["flag"]` JSON. `internal/application/item/appearance.go` (`WingAppearanceResCode`) prefers `flag.curRescode` over template `ResCode`, and `changeWingRes`/`onSureChangeWingColor` broadcast `onWingOn {cid, resCode}` to self and scene.
- **Silver deduction:** Auto-deducts `MoneyBind` first, then `Money` (emitting `onUPP`).

## RPC Contracts & Pitfalls
- **`wingSeniorJoin(mainID, subIDs)`:** MUST accept `subIDs` as both `[]interface{}` (Flash) and `map[string]interface{}` (H5 `seniorCall`).
- **`changeWingPrefix` vs `changeWingBind`:** `changeWingPrefix` takes a single map `{e: wingID, i: matID}`, whereas `changeWingBind` takes 2 positional args `(wingID, matID)`.
- **Feathers (`kind == 14`):** Odd holes (`t1,t3,t5,t7,t9`) buff Character, even holes (`t2,t4,t6,t8,t10`) buff Pet. Per-side caps: `type 1401/1402/1403 <= 1`, `type 1404 <= 2`, and no duplicate stat `i1..i3` on the same side. `addWingFeather` & `featherUpdate` & `featherMix` resolve `SlotRef{idx, flag}` across bag (`flag=false`) or temp bag (`flag=true`, matching `SlotIndex`, `CalculateSID()`, or DB `ID`).
- **Notify-style panels:** `showNewWingPro`, `newWingAdvanced` push `onShowNewWingPro`; `changeWingColor`, `changeRMBWingColor` push `showWingColorPanel`; all return `nil, nil`.
- **Sứ Giả Đôi Cánh (`NPC 1571`, Map `30` — `FIX_32`):** `handlers/npc/wing_envoy.go` chặn `ClickNpc(1571)` trước `directShopID=87`, mở menu `onList` 4 mục (`wing_craft_panel` → `showWingFunc`, `wing_open_shop` → `onOpenShop(87)`, `wing_exchange_light_bag` → đổi `10 × 2843` lấy `1 × 3859`, `wing_info` → hướng dẫn qua `onList` kèm nút `Quay lại`). Seed `zzz_fix32_wing_light_bag_loot.sql` sửa `3859` rơi `1675` (*Cánh Ánh Sáng*).


## FIX_33 Notes (2026-12-19)
- Wing color contract is strictly **0-based** (`0=White, 1=Green, 2=Blue, 3=Purple, 4=Orange`). `display_contract.go` and `service.go` keep `color`/`colorCode` 0-based for `kind == 13` (do NOT subtract 1).
- `effect_gift_box.go` removed pet wings `1280..1344` (`kind=9`), retaining only player wings (`1675..1678`).
- `supabase/seeds/zzz_fix33_fairy_wing_boxes_and_stat_features.sql` fixes 11 player wing boxes (`2829, 2840, 3000, 3376, 3377, 3502, 3846, 4085, 4606, 5032, 5033`) to `type=19`, `kind=13`, and 0-based `quality` (`0/1/6/11/16`).

## FIX_39 Updates (2026-12-21)
- **Wing Base Stats & Quality Formula:** `Cánh Ánh Sáng` (`1675`) normalized to `270/990/2070/2070` (`-10%` vs `1676..1678, 1911` `300/1100/2300/2300`, `bind_prop_num=6`) via `supabase/seeds/zzz_fix39_wing_light_base_stats.sql` (classified `apply` in `auto_apply_seeds.txt`). `promoteWingColor` and `ChangeWingPrefix` now roll within `EQUIPT_QUALITY` (`[2.3, 3.5]` for Orange) × `wingAdvanceMultiplier(lvl)`. `NewWingAdvanced` scales `mainPropNum1/2` and `propNum1/2` by `wingAdvanceMultiplier(lvl)/wingAdvanceMultiplier(startLvl)`. `ChangeWingBind` rolls percentage `[0, maxBind]` (max `21%` for Orange) and `item/equip_stats.go` applies bound wing `bindMainPropNum1/2` as `%`.
- **Feathers Stat Pipeline:** Character feathers (`t1, t3, t5, t7, t9`) are aggregated in `internal/application/item/wing_feather_stats.go`; Pet feathers (`t2, t4, t6, t8, t10`) are aggregated in `internal/application/statfeature/pet_wing_feather.go`. `handlers/wing` pushes `onUPP` + `onInitViewProp` via `pushWingStatRefresh` (wired in `cmd/gameserver/main.go`).

## FIX_45 Notes (2026-12-24)
- Wings never store or send `q`/`quality`: with either key the client prints a range instead of a number. `domain/item/wing_stats.go` (`RollWingStats`) is the only roller, for boxes, shop, craft, GM send, fusion and prefix wash.
- `application/wing/fusion.go`: both outcomes delete every sub wing under a per-character lock; storage errors restore them. Normal fusion takes exactly 4 subs; senior takes 4-10 (blue) or 4-16 (purple).
- Client pushes: `onDelCharactorSlot(id, sid)` per sub wing, `onChangeEquiptInst(dto)` for the main wing. `onUpdateItem` does not exist in either client.

## FIX_49 Notes (2026-12-24)
- Normal dye only exists for the four base wings and 1674; other wings are refused (`ErrWingNoDye`) before spending feathers. The model list was replaced in FIX_50.
- `curRescode` may be stored as a string; read it through `wingResCodeValue` and send `int64`. A code without a model falls back to the template look.
- `wingStar` and `hideWing` exist in neither client.

## FIX_50 Notes (2026-12-24)
- **Operation pattern:** `application/wing/operation.go` records what is spent (`take`, `takeTemplate`, `pay`, `grant`); `undo` gives it back on a storage error and `finish` builds the `Outcome`. Every RPC that changes something holds `lockCharacter`. `resolveWingItem` returns a copy.
- **Pushes:** `handlers/wing/outcome.go` sends silver, spent stacks, new items, `onChangeEquiptInst`, stats, `onRefreshPetProp` (even holes), then `onWingOn`. `handlers/item/wing_pet_refresh.go` refreshes the pet when a wing is put on or off.
- **Level panel (`onShowNewWingPro`):** `eid, num1, num2, level, curExp, nextExp, curAdd, nextAdd, basicPro, arr, curRescode`. The add objects are percentages; `basicPro` is the stat without the level bonus. Always send all of them: Flash reads them without a null check.
- **Forms:** `domain/item/wing_looks.go` (`WingLevelForms`), level 5 and 10, orange only. Level 10 codes of 1675/1676/1677 (`060003`, `041003`, `035003`) are inferred from the asset sets, not named by a client. `res_code_male2` / `res_code_female2` override them. A level up applies the new form unless the special dye `033003` is worn; `arr[3]` offers that dye on H5.
- **Client rules:** `featherUpdate` arg 4 is a Boolean (`true` = once). `featherDel` is priced by feather colour. Senior fusion uses `WING_ADVANCED_JOIN_RATE`. Bound star stones or feathers bind the wing; upgraded or mixed feathers are bound only through a bound input.
- **Open:** Light wing should need less exp, but no client gives the number.

## FIX_52 Notes (2026-12-24)
- **`setWingHide` implemented:** `internal/application/item/wing_visibility.go` (`WingHiddenFromCharacter`, `WingHiddenFromSettings`, `ApplyWingVisibilityToAppearance`) and `internal/presentation/rtmp/handlers/item/wing_hide.go` (rate limit `400ms` in `dispatcher.go`). Persists `wingHide` in `interfaceData` and applies visibility across `ResolveBattleAppearance`, scene entry, login payload, equip/unequip, wing upgrade/dye (`wing/outcome.go`), and `dress/fake.go` without changing stats.
