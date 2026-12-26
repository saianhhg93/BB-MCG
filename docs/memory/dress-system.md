# Dress, Pet, and Battle Trace Alignment

Trace-driven compatibility work established these protocol rules:

- Dress recipe types follow the client and seed data exactly:
  - `data_tbl_recipe.type = 1` is a full activation recipe.
  - `data_tbl_recipe.type = 2` is a chip item.
  - Chip rows use `product` to point at the full recipe ID and `num` as the required chip count.
- Dress `makeAllChips` is a responder RPC that returns the updated `dressInfo` JSON string and should emit `onMidNote("Ghép thành công")` when at least one conversion succeeds.
- `onChooseCharactor` must seed `cData.dressInfo` for `Player.data` as a normalized JSON string with the DRESS_PANEL keys `book`, `recipe`, `bag.crystal`, `bag.jewel`, `extract`, `score`, `fakeDressId`, and `fakeFlyDressId`; expanding empty or partial storage on load avoids first-open panel gaps.
- The internal dress reset-tracking field `day` must stay server-side: `JSONUtil.JSONfy` rewrites hyphenated date strings and can corrupt the client-decoded `dressInfo` object so `book` becomes unusable.
- Admin player management now uses `set_dress_panel` to edit DRESS_PANEL state, and online updates should push the exact callback `onUpdateDressInto` after persisting the new `dressInfo`.
- `setFakeDress`, `unsetFakeDress`, and `setDressHide` should refresh the player model through a shared `resCode` resolver and `onSetRes({id,res})`. Priority is: active transform buff `resCode` first, then `dressHide`, then no-costume fallback to class/base `resCode`, then fake dress `resCode`, then the equipped costume item `resCode`.
- Flyer appearance should use one shared resolver too: no equipped flyer means no flyer visual, otherwise `fakeFlyDressId` overrides the equipped flyer's `resCode` / `wavCode`, and login, scene, and live `onFlyerOn` refreshes should all use that same result.
- `dressHide` should stay persisted in interface settings, be merged back on login, and use a `50ms` rate limit (`setDressHide = 50ms`, `setWingHide = 50ms` after `FIX_53`; `us` ignores `dressHide`/`wingHide` and allows `{}`).
- While a transform buff is active, login and scene payloads should suppress `dressResCode` so the transform appearance wins over costume/fake dress visuals.
- Dress panel `DRESS_PANEL[11]` is client-computed from `dressInfo.book` by loading each activated dress id from `TBL_DRESS` and summing `prop1..prop4 / prop_num1..prop_num4`; the server must also project those activated dress-book bonuses into the shared stat pipeline so live `onUPP` and future recalculations match the panel.
- Successful `activeDress` / `ensureBuyActive` calls should return the updated `dressInfo` string, immediately refresh the current player's stats, and decrement one `dressInfo.recipe[recipe_id]` entry alongside the consumed `bag.crystal` / `bag.jewel` costs.
- Legacy dress-info rows can still contain activation recipes for dresses already present in `book`; `checkSameDay` should normalize that stale `recipe` data once using each dress row's `recipe_id`, then return the cleaned `dressInfo` to the client.
- Dress spend handling should return typed spend data from the service layer. `goldExtractRecipe` adds `30` dress score, `tenExtractRecipe` adds `288`, and any dress-panel spend of gold, gold-bind, bạc, bạc khóa, or points should emit an `onSystemSay` chat notice from that spend summary. Gold-backed extracts must also push `onUPP` currency totals because `dressInfo` does not carry player gold.
- Dress panel reward payload keys are callback-specific: `tenExtractRecipe.planArr` items use `{recipeId, num}`, while `transformAllRecipe.produceArr` items must use `{recipeId, recipeNum}` for `RecipeAlertTen`.
- `transformRecipe` and `transformAllRecipe` recipe arrays can arrive as AMF ECMA arrays with `"0"`, `"1"`, `"2"` keys; decode them in index order before validating `dressInfo.recipe` counts.
- `recieveGoods` should mint a bound equipment item into the bag, emit normal item-add/chat callbacks, and stay repeatable after activation instead of flipping dress state to a permanent claimed marker.
- The granted item color for `recieveGoods` should come from `TBL_DRESS.color` (converted to equipment `colorCode`), not the linked equipment template color fields, because dress equipment templates often keep `color=-1` / `colorCode=0`.
- Equipped `Thời trang` items should contribute normal equipment stats and bound-property bonuses to character properties; the client only displays server-sent totals and does not recalculate them locally.
- In the shared stat pipeline, all direct-value bonuses must land before percentage scaling: attribute flats first, then direct flat/float bonuses, then the percent map. Mixed bonuses like `+Stamina`, `+HP`, and `%HP` must scale from the fully updated direct total.
- `onChooseCharactor` should also seed `cData.shishangdian`; until fashion-point persistence is implemented, send numeric `0` so DressPanel renders a stable `Điểm thời thượng` value instead of blank text.
- `getCharDetailData` should return only the flat detail-panel `final*` keys that `DetailPropPanel.updateView()` reads, but those values must come from the shared computed stat pipeline (`AggregateEquipmentStats` plus bonus providers like statfeature, buff, and dress), not from raw stored `Character.Final*` defaults alone.
- `internal/domain/character/detail_props.go` is the reusable source of truth for the detail-panel stat mapping. It carries each `final*` key plus the verified semantic prop id and any raw legacy/common/equipment prop ids the current codebase proves directly, and `DetailStatPropPayload` should be reused instead of re-hardcoding the detail key list in handlers.
- Player-facing `finalCriticalDamage` is a bonus-only prop for the detail/property panels; keep the hidden crit base at `150%` separately, expose only the extra bonus in DTOs, and apply that bonus only inside the critical-hit damage branch.
- `Language.as` exposes two useful client prop-id tables: `TIP_QILING_H` verifies the qiling/common-feature ids already used for combo/defy/reborn/final damage modifiers, while `BUFF_PROP_NAME_ARR` fills in additional status ids such as `30/50 = resist rage`, `43-46/49/51 = alternate resist ids`, and `52-57 = confusion/dizzy/poison/rage/sleep/light accuracy`. The character normalization layer now accepts those proven ids.
- Pet stat responder RPCs `getFinalPraDefPet` and `finalPraMagDefPet` must preserve the Flash responder contract: return `{key, value}` when the client passes a property label, and only return a bare numeric result when no label is provided.
- `onRefreshPetProp` payloads should always include stable defaults for `ee`, `ef`, and `en`, and Pet Manager initialization should proactively push a fresh property snapshot for the active pet.
- Combat playback damage metadata belongs on the hurt/defended action payload (`bid = 5/6`) under `sSObj`, using:
  - `hHp = -damage`
  - `cri = true` when critical
  - `attackEff = <effect id>`
- Battle victory should push `onUpdateQuestKill` as a creature-ID to kill-count map so quest counters advance immediately after combat.
- `battleFieldGetInfo` must return the responder payload itself as a flat map keyed by battle position/battleId, with each entry carrying `keepRound`; wrapping the data in `{success, battleData}` breaks `BattleInfoCanvas.refreshData()` and makes every participant render as dead. The client can still ask for battle info after the final `onBattlePlayList` and before `battlePlayEnd`, so the handler should use the cleanup-aware battle lookup and return an empty map on a true stale miss instead of logging a warning/error response.
- Login now safely seeds these UI callbacks even without full backing systems:
  - `updateJewelOffPrice`
  - `allServerMailsWarning`
  - `initMountTimer` with empty `dressData` and `useDress = 0`
- `getDecoSuitProp(suitId, linkSuitId, linkId)` — decoration suit set-bonus query (M8):
  - Registered in `internal/presentation/rtmp/handlers/dress/handler.go`.
  - Handler in `internal/presentation/rtmp/handlers/dress/deco_suit.go`.
  - Service logic in `internal/application/dress/deco_suit.go` using `GetDecoShowsBySuitID` added to `internal/gamedata/cache.go` and `manager.go`.
  - Reply shape: `{actName, suitIdObj, suitProp, actArr, actFlag, linkProp, actLinkSuitFlag, actLinkSuitName}`.
  - `actArr` and `actFlag` are stubbed empty/false — player activation state comes from `player.character_decorations` which is not yet read by the Go character load path.
  - `suitProp` aggregates PropType1-4/PropNum1-4 across all `TBL_DECO_SHOW` items sharing the same `suit_id`.
  - `linkProp` is populated when `linkSuitId != suitId` and `linkSuitId > 0`; otherwise `"null"` string.
  - `actName` / `actLinkSuitName` comes from the lowest-ID DecoShow entry's `name` in the respective suit.
- `addDecoHoleLevel(position)` — decoration hole level-up (M8 Batch 2):
  - Registered in `internal/presentation/rtmp/handlers/dress/handler.go`, handler in `deco_hole.go`.
  - Service in `internal/application/dress/deco_hole.go` — `DecoHoleService`.
  - State persisted under `FeatureDecoHole = "deco_hole"` in `character_feature_states` JSONB.
  - `FeatureDecoHole` constant added to `internal/domain/statfeature/statfeature.go`.
  - `GetDecoHolesByPosition` added to `internal/gamedata/cache.go` and `manager.go` (not used currently, available for future queries).
  - TBL_DECO_HOLE data: positions 1-4 use base template IDs 1, 2, 3, 4. `next_id` chains to the next level. `cost_sil` is DecoSilver (CurrencyDecoSilver=216). `rate` is success % (100=certain, 0=max-level stop).
  - Live account had `hid=54,104,154,204` for positions 1-4 (level 50 = max), hence no deduction visible in log.
  - Wire-shape: `{position: {activeFlag, cid, did, hid, id, isShow, n, position, r1..r16, showLvl}}` — all values are AMF strings.
  - `showLvl` = current template's `level` field from TBL_DECO_HOLE.
  - `r1..r16` = per-slot rune stat bonuses (populated when runes are inserted; all "0" for new holes).
  - `DecoHoleService` wired in `cmd/gameserver/main.go` via `dressHandler.SetDecoHoleService(decoHoleService)`.
  - Currency callback: `onAddMoney(charID, "decoSilver", -spentAmount, newBalance)` emitted only if deduction > 0.
  - `addDecoHoleLevel` is NOT in `quietMethods` (leave verbose until user confirms E2E).


## FIX_33 Notes (2026-12-19)
- Added 4 missing Responder RPCs for *Hồn Khí Vương Tộc* in `internal/application/dress/deco_show.go` and `internal/presentation/rtmp/handlers/dress/{deco_show,handler}.go`: `equipDecoShow`, `equipOffDecoShow`, `hideDecoShow`, `showDecoShow`. None are blocked in `ws_notify_rpcs.go`.
- `applyDecoRuneBonus` (`statfeature/mys_rune_bonus.go`) now aggregates socketed character runes (`Type==1`) from `deco_hole` into character stats.

## FIX_36 Notes (2026-12-20)
- `buildSuitProps` (`internal/application/dress/deco_suit.go`) skips `t == 5` and caps `suitProp` to at most 2 entries to match `DecoratePanel.as` (`suitProp0`, `suitProp1`) and prevent `#1069 suitProp2`.
- `applyDecoRuneBonus` (`statfeature/mys_rune_bonus.go`) now aggregates `TBL_DECO_HOLE` level stats (`hid`), reads socketed runes from `r1..r16` (the `activeFlag.r` fallback was wrong and is gone since FIX_68), filters `Kind == 1` for character stats, and `applyCharDecoPetRuneBonuses` aggregates `Kind == 2` runes into pet bonuses.
- `handlers/dress/{deco_hole,deco_show}.go` and `handlers/rune/rune_socket.go` now push `SendExpAndLevelUpCallbacksWithEquipment`/`onUPP` + `onInitViewProp` immediately after upgrades/socketing.

## FIX_49 Notes (2026-12-24)
- Hồn Khí `showLvl` is the look (1, 2 or 3, opened at hole level 1, 30 and 50), not the hole level. `dress/deco_visual.go` repairs saved values that are too high.
- Clients build map characters only from the row, so `scene/visual_state.go` puts the real `decoInfo` and `prsUseId` in it. Empty values hide the effects after login and map change.
- Activating, enhancing, showing and hiding broadcast `onDeco{Head,Light,Foot,Bottom}{On,Off}` to the map; changing the Chân Hồn form broadcasts `onReplacePRSShow`. The deco names come from H5, since the Flash `CallBack.as` decompile is incomplete.

## FIX_53 Notes (2026-12-24)
- `handlers/item/dress_appearance.go` (`pushDressState`) is the single dress-visual emitter used by `SetDressHide`, `sendEquipAppearanceCallbacks`, and `sendUnequipAppearanceCallbacks`: active transform emits only `onSetRes`; visible dress emits `onEquipOn(dressFlag:true)` then `onSetRes`; hidden/unequipped emits `onEquipOff(dressFlag:true)` (when a non-zero dress `resCode` is known), `onSetRes` (base), then `onEquipOn(dressFlag:false)` for any equipped weapon.
- `infrastructure/rtmp/callback_appearance_ws.go` copies `dressResCode` into `resCode` (preserving `string` vs `int64` type and leaving `dressResCode` intact) on WebSocket (H5) connections only for `onChooseCharactor`, `onCreateChars` (map and slice shapes), and `onScenePlayerEntered`. Caller maps/slices are shallow-copied so Flash payloads are never mutated.
- H5 bundle `frontend/h5/assets/main/index.0323f.js` (patched by `scripts/patch_h5_hide_toggle`) lowers `setDressHide`/`setWingHide` client throttle to `0x96` (150 ms) and reverts the checkbox tick on rejection.

## FIX_57 Notes (2026-12-25)
- Price of one Hồn Khí level (`dress/deco_level.go`): `cost_num` is Bí Ngân (`char.DecoSilver`) and `cost_sil` is Ngân Phiếu (`char.MoneyBind`). Each is pushed with `onAddMoney` (`decoSilver`, `moneyBind`). A failed roll spends both.
- On a refusal the handler still returns the current state, because both clients rebuild the panel from the reply.
- The 16 rune holes (`activeFlag.r`, index `2*i` pet and `2*i+1` character) open in pairs at level 5, 10, 15, 20, 25, 30, 40, 50. Old rows are repaired on load. A closed hole refuses a rune, and replacing a rune puts the old one back in the bag. Undoing a removal goes through `RestoreRuneSlot`, which ignores the lock (FIX_59).
- Award type 119 is a rune (`item/award_rune.go`, `rune/grant.go`); it pushes `onRuneBagUpdate` and `onAddDecoItem {t:119,id}`. Boxes 5132..5216, 5238..5243 and 5280 are seeded in `zzz_fix57_deco_mystery_instances_fairy.sql`.

## FIX_68 Notes (2026-12-26)
- Hồn Khí hole levels and activated appearances (`activeFlag.s`) count in full for the character and the fielded pet (`targetType=3`). The code is in `statfeature/deco_bonus.go`.
- `activeFlag.r` only marks open rune holes with `1`. Rune ids are `r1..r16`; reading the flags as ids gave phantom HP.
- `addDecoHoleLevel`, `addDecoHoleLevelTenTimes`, `activeDecoShow` and `updateActiveDecoShow` push the character and the fielded pet through `pushStatRefresh`.
- No table defines a suit or link bonus, so `actFlag` stays false. `actArr` lists the activated appearances.
- Details: [`FIX_68`](../FIX_68_DECO_ENHANCE_AND_RUNE_PET_STATS.md)

## FIX_69 Notes (2026-12-26)
- All 19 rune kinds are tested per row, socketed, replaced, removed and after a relog (`handlers/dress/rune_all_stats_fix69_test.go`).
- `runeUpLvl` only upgrades the rune in the bag's up-slot, never a socketed one, so it changes no stats.
- Details: [`FIX_69`](../FIX_69_DECO_RUNES_CHAR_AND_PET_STATS_AUDIT.md)
