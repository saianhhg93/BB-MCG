# Pet System

## Overview

Properties: petList, activePetObject, contractPet, evolutionPetObject, petMaxNum. Auto-battle settings: bs2/4/6/8/10 (skill/item assignments), p6/7/8/9 (HP/MP thresholds). Auto-battle logic checks thresholds before choosing heal, defense, or attack.

## Pet Leveling

Pet leveling now follows the Flash client `GamePredef.PET_LEVEL_EXP` table instead of the old quadratic formula. Server-side pet `Experience` remains the in-level remainder, while client-facing pet `exp` callbacks/DTOs add the cumulative base from `PetLogic.lvToExp(level)` so Flash progress and level-up thresholds stay aligned.

## Pet Attribute Points

Pet attribute-point flow now mirrors the character path: each pet level grants `5` distributable points, `Pet.RecalculateStats()` mirrors the remaining pool into `property.lastPoint`, and `changePetProperty(petId, {addStrength, addAgility, addStamina, addIntelligence, addEnergy})` spends those points into `Apt*Ex` plus `onUpdatePet`/`onRefreshPetProp` callbacks for the Flash pet panel.

## Pet Life Meter

Pet `life` is now a persisted battle-condition meter on `player.character_pets.life`, not an HP-derived display field. New pets start at `10000`, battles drain `10` from each owner-side pet participant on battle end, zero-life pets cannot enter battle or be swapped in, rest/follow states still work at zero life, and pet functional items restore this stored meter back up to the `10000` cap via `onUpdatePet(..., "life", ...)`.

## Pet Cache Read Order

`internal/infrastructure/cache/cached_pet_repo.go` must prefer `activeSessions` over `coldLoader` for pet reads (`FindByCharacterID`, `FindFollowingPet`, `Count`) and for `ClearFollowing`.

Reason: pet cold cache can be stale relative to the active session. If cold data is checked first, two visible bugs appear:

- `getFinalPraDefPet` / `finalPraMagDefPet` can fail with `following pet not found` even right after `onRefreshPetProp` shows `state:1`
- `initViewPetMngP` can return an old or empty pet list after relogin or after in-session pet changes

`CachedPetRepository.Save` and `Delete` should also keep cold pet cache in sync when possible so Redis cold data does not lag behind hot session state.

`initViewPetMngP` must return wrapped pet DTOs from `Pet.ToDTO()` and the top-level payload must be keyed by pet ID, not a positional slice. The Flash `PetManagerPanel.onInitViewPetMngP()` expects `pet.data`, flattens it client-side, then stores the result in `_core.player.petList` and later indexes that structure by `petId` in callbacks like `onUpdatePet` and `onRefreshPetProp`. Returning flattened `petDTOData()` breaks `_local_2.data.tid`, and returning a slice breaks `_core.player.petList[petId]`, so list display may work while pet callbacks silently miss.

## Pet Client State Contract

Flash pet UI does not treat `state` as the same thing as server-side `is_following`.

- `PetManagerPanel` and `MAIN_PET` read root `pet.state`, not just `pet.property.state`
- `state=1` is the active/battle pet shown in `MAIN_PET`
- `state=2` is the follow icon path in the pet list
- `state=3` is resting

Because of that, server DTOs must emit `state` at the root level and also keep `property.state` populated for refresh flows like `onRefreshPetProp`.

`PetPanel` also reads `pet.property.aptStrength`, `aptAgility`, `aptStamina`, `aptIntelligence`, and `aptEnergy` when building tooltip/final aptitude displays. Those aptitude keys need to be present in the property block, not only at the root DTO level.

`changePetState` only controls the active battle pet (`state=1`). It must not change `is_following` or send scene follow callbacks. Visible follow pets still belong to `startPetFollow` / `cancelPetFollow`, while combat setup and pet EXP rewards must resolve the battle pet from the pet list entry with `state=1`.

`initViewPetMngP` and `changePetState` should both refresh `creatureData` through `onUpdatePet(petId, "creatureData", data)` for every pet that needs panel rendering. `PetManagerPanel.updateView()` only sets `_core.battlePet` when both `state == 1` and `creatureData` are present.

## Pet Slot Opening Contract

`petOpenSlot` is a bag/pet-panel flow, not a responder-driven panel RPC. The Flash client calls `_core.remote.petOpenSlot()` directly and expects state changes through callbacks.

- Slot price is sourced client-side from `getTemplateData(29, 326).gold`, which is currently `20`
- Currency behavior is `goldBind` first, then `gold`
- `BagPanel` only blocks the call when `gold` would be needed but `gold` is still locked
- The required callbacks are `onMinusMoney(playerId, moneyType, cost, currentNum)` and `onUPP({petMaxNum: newSlotCount})`
- `CallBack.onUPP` already refreshes both the pet manager panel and the bag pet tab when `petMaxNum` changes
- The supported UI cap is `180` pet slots because `GamePredef.MAX_PET_PER_PAGE = 18` and the bag exposes 10 pet pages

## Pet Follow Scene Contract

Visible follow-pet rendering is scene-driven, not responder-driven.

- `startPetFollow` responder only updates `_core.showPetId` in `PetManagerPanel`
- the actual pet sprite in the map is controlled by scene callbacks
- `cancelPetFollow` must send `onCancelPet(ownerCid)`
- `startPetFollow` must send `onCancelPet(ownerCid)` first, then `onCreatePet({cid: ownerCid, petData})`

The key for `onCancelPet` is the character id of the pet owner, because `ViewManager.addP()` stores pets by `_arg_1.cid`.

`petData` for `onCreatePet` must be a flat scene object compatible with `Core.createPet()`, not the wrapped panel DTO from `Pet.ToDTO()`. A dedicated scene DTO should include at minimum:

- pet identity: `id`, `cid`, `tid`, `name`, `level`
- combat bars: `currentHp`, `currentMp`, `hpMax`, `mpMax`, `life`
- appearance: `resCode`, `iconCode`, `colorCode`, `element`
- follow stats: `property`

Login and scene-enter payloads also need `showPetObj` when `showPetId > 0`; sending only `showPetId` is not enough for client rendering after relogin or when another player enters the room.

## Pet Skill Slot Opening Contract

`petOpenSkill` is a direct pet-panel RPC. The Flash client calls `_core.remote.petOpenSkill(petId, index)` and expects callback-driven updates instead of a responder payload.

- only `skill6..skill15` are paid unlock slots
- `skill1..skill5` are the default open slots and should normalize to `0`
- slot state meanings are `-1` = locked, `0` = open but empty, `>0` = learned skill template id
- base open costs by slot are `10, 20, 40, 70, 110, 160, 220, 290, 370, 460`
- the client multiplies those base costs by pet quality through `GamePredef.GOLD_PET_SKILLOPEN_Q`, which is `1x`, `3x`, or `10x` for `qLevel` `1`, `2`, or `3`
- the required success callbacks are `onMinusMoney(playerId, moneyType, cost, currentNum)` and `onUpdatePet(petId, "skillN", 0)`
- after `onUpdatePet`, the pet panel itself triggers `getFinalPraDefPet` and `finalPraMagDefPet`, so `petOpenSkill` does not need to push an extra pet property refresh callback

## Pet Guard Contract

`getPetGuardData`, `putDownPet`, and `movePetToPetGuardSid` are panel-driven pet guard RPCs. The shared refresh callback is `onUpdatePetGuardData(payload)`.

- `getPetGuardData` should both return the payload and emit `onUpdatePetGuardData`, because one guard panel uses a responder and the other calls it with `null`
- payload shape is `{lvData, petData}`
- `lvData` keys are `0..4`
- `petData` keys are `0..4`, `11..15`, `21..25`, `31..35`, `41..45`
- outer level key `0` is the shared outer guard level
- inside level keys `1..4` correspond to the four inner guard groups
- valid guard pets must satisfy creature `classIds == 10` and `useLv >= 50`
- one pet cannot appear in multiple guard slots at the same time
- current persistence is `player.characters.pet_guard_data jsonb`

`petguardout` and `petguardin` are separate client-visible currencies/items for the guard-upgrade UI, not placement-state fields. Their acquisition/spend flow is still unimplemented in the current Go server.

## Pet Skill Book Contract

`petBook` is a responder-driven pet panel RPC. The Flash client calls `_core.remote.call("petBook", new Responder(onBook), petId, bookItemId)`.

- the second argument is the dragged pet skill book item instance id from inventory, not a skill template id
- responder success is `f = 1`, `rf = true`, with `n` as the remaining stack count
- learn failure is `f = 1`, `rf = false`
- invalid or unusable skill book is `f = 2`
- invalid pet id, invalid drag source, or other bad input is `f = 3`
- usable pet skill books come from `data.data_tbl_item_template` with `type = 506` and `use_type = 2`
- the server can resolve the learned skill by exact item name match against `data.data_tbl_skill`, choosing the lowest skill level in that name family
- `petBook` learns into the first pet skill slot whose value is `0`; it must not write into locked slots with value `-1`
- duplicate and conflict checks need to compare the learned skill family, not only the exact skill id; the current server matches by shared `Name`, `CodeName`, or `ScriptReqL`
- after a successful learn, the server must emit `onUpdatePet(petId, "skillN", skillTemplateId)` and refresh pet derived properties so the panel updates final stats immediately
- passive pet skill bonuses are derived from `TBL_SKILL.buff_id` into `TBL_BUFF.prop*` and `prop_num*`, then merged into pet `final*` combat stats
- example mapping:
  - item template `3216` = `Thụ Bì Ngoại Sáo Siêu Cấp`
  - learned skill template `5527`
  - buff template `2113`
  - effect: `hpMax` and `finalHp` increase by `22%`

## Pet Skill Eligibility Rule

`TBL_SKILL.cre_kind` is not only a quality flag for pet skill books. For class-bound pet skills it encodes `classIds|qLevel`.

- the first segment matches `TBL_CREATURE.class_ids`
- the second segment is the minimum pet `qLevel`
- `petBook` should reject the book with responder failure `f = 2` when the pet class or quality does not match
- runtime validation should read from `pet.CreatureData` first, because `enrichPet()` refreshes that block from `TBL_CREATURE` before the learn flow continues
- example: `Thụ Bì Ngoại Sáo Siêu Cấp` uses `cre_kind = 3|3`, so only pets with `classIds = 3` and `qLevel >= 3` can learn it
- skills with `cre_kind = 0` are treated as unrestricted by pet class; this is an inference from live data where common books like `Man Lực`, `Ma Tâm`, and `Trì Độn` use `0`

## Pet Equipment Contract

`petEquipOn` and `petEquipOff` are callback-driven pet panel RPCs. They use dedicated pet-equip item slots, not the normal character equipment range.

- `petEquipOn(petId, itemId)` takes the pet id and the dragged pet equipment item instance id from the bag
- `petEquipOff(petId, itemId)` takes the pet id and the equipped pet item instance id currently attached to that pet
- valid pet equipment templates come from `TBL_EQUIPT_TEMPLATE` with `kind = 9` and `position = 50..57`
- pet gear validation should check `req_level`, `req_class`, and `req_class_id`
- the client uses `GamePredef.SLOT_SID_PET_EQUIP = [1000, 1200]`, so pet-equipped item instances must move into real SIDs `1001..1200`
- server persistence now uses:
  - item `slot_type = 6` for pet-equipped items
  - pet `property.equ1..equ8` for slot ownership
  - pet `property.equipGroup` for a stable pet-equip SID group
- `Pet.ToDTO()` and `Pet.ToSceneDTO()` must both expose root `equ1..equ8`, because the pet manager panel and battle HUD read those fields directly
- callback order matters:
  - `petEquipOn`: `onUpdatePet`, then `onMoveItem`, then `onRefreshPetProp`, then `onPetEquipOn`
  - `petEquipOff`: `onMoveItem`, then `onUpdatePet`, then `onRefreshPetProp`, then `onPetEquipOff`
- `onPetEquipOn` payload shape is `{pid, pos, oldSid, newSid}`
- `onPetEquipOff` payload shape is `{pid, pos, sid}`
- in those pet-specific payloads, `oldSid`, `newSid`, and `sid` are item instance ids, not slot ids
- `player.character_items` has a unique constraint on `(character_id, slot_type, slot_index)`, so replace-equip flows need a temporary slot hop before moving the new item into the pet slot
- deleting a pet should move equipped pet items back into the bag before deleting the pet row, otherwise those items become unreachable

## Pet Bind And Skill Delete Contract

`bindedPetByPlayer` and `petDelSkill` are linked pet-panel RPCs.

- pet DTO `binded` must no longer be hardcoded; the server now resolves it from:
  - persisted `pet.property.binded`
  - fallback creature template `is_bind`
  - default `0`
- `bindedPetByPlayer(petId)` persists the lock state and emits `onUpdatePet(petId, "binded", 1)`
- `petDelSkill(petId, slotIndex, passwordHash)` uses the real skill slot index `1..15`
- `petDelSkill` requires the pet to be bound; when not bound, the server emits `onSystemSay("Phải khóa pet mới xóa được")`
- the delete cost item is `ItemConfig.ITEM_PET_SKILL_DEL = 1364`
- successful delete consumes one stack of that item and emits:
  - `onUpChaSlotStackNum(itemInstanceId, remainingStack, sid)` when the stack remains
  - `onDelCharactorSlot(itemInstanceId, sid)` when the stack is exhausted
  - `onUpdatePet(petId, "skillN", 0)`
  - `onRefreshPetProp`
- `petDelSkill` reuses the secondary password flow already used by protected pet RPCs and should cache the accepted hash with `setClientDP`
- clearing a pet skill must recompute passive pet skill bonuses immediately, because pet skill buffs are merged into final pet `final*` combat stats

## Pet Bag Item Summon Contract

Pet bag summon items are part of the normal item RPC flow, not a separate pet RPC.

- supported server entry point is `useItem(targetType, targetId, slotId)`
- supported pet-summon bag templates currently come from `data.data_tbl_item_template` with:
  - `use_type = 1`
  - `type = 508` or `550`
- the server resolves the summoned pet from normalized `item name + description`, not from `i1/i2`
- supported description patterns:
  - single pet: `Chứa pet <name>`
  - random one-of-many: descriptions containing `hoặc`
  - fixed-count multi-pet: `N pet <name>`
- unsupported for now:
  - choose-one descriptions such as `Có thể chọn nhận 1 trong 3`, `Chọn nhận 1 pet`, `Mở chọn nhận`
  - ambiguous generic bags like `pet hệ rồng`
  - direct `type = 509` pet keys
- successful item use now:
  - consumes the bag item stack as normal
  - emits the usual bag callback `onDelCharactorSlot` or `onAddCharactorSlot`
  - emits `onAddPet(petDto)` once for each contracted pet
- pet creation must go through batch contract logic with slot-capacity precheck so one bag cannot partially summon pets when the pet list is full
- the new pet batch path lives in `pet.Service.ContractPets`

## Pet Stat Bonus Channels (parity with character)

Pet `EquipmentStatBonuses` mirrors the character struct: `Flat`, `Percent`, `Float`. The aggregation pipeline routes raw equipment-template prop ids the same way characters do:

- raw 24 → `Percent[1]` (HP %) and raw 25 → `Percent[2]` (MP %), matching `character.EquipmentPropUsesPercent`
- raw 14, 26-32 → `Float` bonuses for special pet stats (Defy, ResiCritical, ResiDefy, EnhPhyHurt, EnhMagicHurt, BreakReborn, CriticalDamage, DebuffSuccRate)
- everything else → `Flat`, keyed by raw prop id (1=HP, 2=MP, 4=Atk, 5=MAtk, 6=Def, 7=MDef, 8=Hit, 9=Dodge, 11=Speed, 12=Combo, 13=Crit, 14=PraDef, 15-16=ReduceHurt1/2, 17-19=Resi*, 34=Reborn)

Application order inside `applyEquipmentBonuses`: flat → float → percent (percent applied LAST so it scales the flat additions, mirroring character's `applyPct`). Percent is supported only for HP/MP/Atk/MAtk/Def/MDef/Speed - the same canonical seven from `character.applyPercentBonus`.

Skill bonuses (`SkillStatBonuses`) still apply AFTER `applyEquipmentBonuses` via a separate pass. This means equipment % and skill % currently compound multiplicatively across the two passes (within each pass, multiple sources sum first per character formula). If/when full additive aggregation between equipment and skills is required, fold skill bonuses into the equipment accumulator before applying.

### Pet attribute key fix (2026-05-06)

Raw equipment-template attribute prop ids match the character canonical mapping in `character.EquipmentPropToStat`:

- `20 = Strength` (was correct)
- `21 = Stamina` (was incorrectly read as Agility)
- `22 = Intelligence` (was correct)
- `23 = Spirit/Energy` (was correct)
- there is **no raw template key for Agility from main equipment** - characters get Agility only from gems

`pet.RecalculateStats` now reads `attrBonus[21]` into the Stamina line; the Agility line takes only `AptAgilityEx` with no equipment contribution.

## Pet PVE Tower (PPVE) Contract

`challengeNextFloor` is a new inbound RPC (M8 Batch 2). It is fully registered and wired.

- Request body: `[null]`
- Server immediately pushes `changePPLoadingState(charId)` then returns empty `_result`.
- After bookkeeping, pushes `onSendReplayPPVEPanel(result, floorNum, replayId, rankList, myRank)`.
- Live wire shape from catalog_in.md: arg1=-1 (result), arg2=140 (floor), arg3="ts_cid" (replayId), arg4=rankList array, arg5=-1 (myRank).
- PPVE state is persisted via `FeaturePetPVE` (domain/statfeature constant added in M8) into the generic character feature state store.
- `PPVEService` lives at `internal/application/pet/ppve_service.go`.
- Handler lives at `internal/presentation/rtmp/handlers/activity/ppve.go`.
- State fields: `ppvefloor`, `todayFloor`, `kp`, `freeTime`, `goldTime`, `goldClgTime`, `awardTime`, `gold4awardTimeDaily`, `mlv`, `lastResetDay`.
- Daily reset: `freeTime` resets to 3, `todayFloor` resets to -1 on first challenge of a new calendar day.
- Max floor cap: `PPVEMaxFloor = 150`; no advance beyond that.

Open questions (combat-resolution stub):
- Full PPVE combat simulation against defending pets is NOT modeled. `challengeNextFloor` auto-advances floor by 1 on every challenge (always succeeds while free challenges remain).
- Live capture shows result arg1=-1 which client routes into `addPPLog`. The exact meaning of -1 (win/loss/replay code) is not confirmed.
- No kp reward on floor advance is implemented yet; kp management is deferred.
- `onUpdatePPVEPanel` and `GetPPVERank` still return partial/empty data — fixing those is a separate task.

## FIX_16 Pet Innate Skills, UI-Combat Stat Parity & Silent Preload

- **Innate skill seeding order (`internal/application/pet/contract.go`):** `seedDefaultPetSkills` must collect unique skill IDs in order from `data_tbl_creature_handbook` (`skill_id1..4` via `GetCreatureHandbookByCreatureID`) -> `data_tbl_creature_skill` -> `creature.skill`, then call `syncPetSkillBonuses`, `RecalculateStats()`, and initialize `CurrentHP = MaxHP`, `CurrentMP = MaxMP`.
- **UI-Combat stat parity (`internal/application/combat/encounter.go`):** `combat.Service.getBattlePet` uses `BattlePetProvider.GetActivePet` (wired via `SetPetService`) so battle participants receive the exact same `enrichPet` bonuses (equipment, soul, talent, contract, guard, sublimation, stone, passive skills) shown in `PetManagerPanel`.
- **Skill multiplier fallback (`internal/application/combat/skill_adapter.go`):** Attack skills with `dex_skill <= 0` (e.g. `7017`, `7038`, `6712`, `6984`) resolve `Multiplier` from `tpl.Description` via `resolveDescriptionMultiplier` (defaulting to `1.0`) instead of `0`.
- **Silent template preload (`internal/infrastructure/rtmp/connection_creature_cache.go`):** `PreloadCreatureTemplates` sends `onSay` on `channelId = 4` (`MSG_CHANNEL_BATTLE`) with `msg = ""`, triggering Flash `TextUtil.decodeChatMsg` -> `gdc(12, tid)` without printing to World chat (`channelId = 1`).

## FEAT_05 — Pet Slots, Equipment Upgrades/Sublimation, Element, Contract & F03 Dual-Emit
- **Multi-slot opening (`petOpenSlots`):** Opens `count` pet bag slots up to cap `180`, charging `goldBind` first then `gold`, and never returning AMF `_error` (returns `{flag:false}` cleanly).
- **Pet equipment upgrades (`handlers/pet/equip_upgrade.go` + `application/pet/{equip_upgrade,equip_sublime}.go`):** `petEquLevelUp` (`2333`), `petEquModColor` (`2334`/`2335`, returns **spent delta** in `num`!), `petEquModBind`/`surepetEquModBind` (`2809`), `petEquModPre`/`surePetEquModPre` (`3491`), `sublimePetEquip`/`onValidateSublimePet` (`4841` or `5` Gold), `restrainPetEquip`/`onValidateRestrainPet` (`4842` or `5` Gold). `syncPetEquipmentBonuses` adds `addPetSublimationBonus` from `TBL_SUBLIMATION_PET` (raw prop IDs via `Prop1..4`/`PropNum1..4`).
- **Element & Contract (`element_contract.go`):** `elementPet` (`level^2` min `100` silver via `MoneyBind -> Money`), `ensureBuyContractPet` (`4979` Contract Stone or `10` Gold, updates `FeatureContractPet` state).
- **Active Pet & Contract Pet Bonuses (`statfeature/pet_features_bonus.go`):** Connected `bonus_ready=1` (IDs `12` & `13` in `data_tbl_stat_feature`); `applyContractPetBonus` adds `ExtraNum1..4` when `char.ClassID == 5`.
- **F03 Pet Arena dual-emit (`handlers/petarena/fights.go` + `application/petarena/rewards.go` + `Character.ToDTO`):** `Character.ToDTO()` emits both `paPnt`/`petArenaPoint` and `petPK`/`petArenaActPoint`. `PetArenaFight` awards `paPnt`; `PetArenaFightActivity` awards both `paPnt` + `petPK_202504` (`onAddMoney` + dual-key `onUPP`).

## FIX_19 — Pet Gift Alias Priority, Passive Skill Bonuses & Seed Asset Ordering (2026-12-18)
- **Flash/H5 asset seed ordering:** `supabase/seeds/zzz_flash_asset_compat.sql` (renamed from `zz_flash_asset_compat.sql`) runs after `zz_pet_skills_stats_sync.sql`, preserving 13-digit `icon_code`/`res_code` for Pet `2331/2332` and Skills `7059..7080`; short-code overrides were removed from `scripts/sync_pet_xml/main.go` and `zz_pet_skills_stats_sync.sql`.
- **Pet gift alias safety (`pet_gift_catalog.go`):** `curatedPetAliasTargetIDs` overrides `bestExact` when the exact-name creature is `Tier > 2` (blocking boss/trash mob matches like `455` while preserving playable Tier 1–2 pets).
- **Passive-only pet skill bonuses (`skill_books.go`):** `syncPetSkillBonuses` only accumulates stat bonuses when `skill.Kind == 2`, preventing active buff/attack skills from permanently adding hidden stats to the pet panel/combat stats.

## FIX_20 — Pet Cache Isolation, `EnrichPet` Combat Sync, `SWFSafeSkillID`, Silent `onAddPet` & H5 XML Parity (2026-12-18)
- **`CachedPetRepository` & `PlayerData` isolation:** `domain/pet/clone.go` (`Pet.Clone()`) deep-copies `Property`/`CreatureData`/`SoulInfo` so `PlayerData.GetPet`/`GetPets`/`SetPet`/`AddPetWithoutDirty` never expose shared pointers; `UpdatePet` & `ClearFollowingPets` mutate under lock; offline `ClearFollowing` always calls `delegate.ClearFollowing(ctx, characterID)` and syncs `coldLoader`.
- **`RecalculateStats` & `EnrichPet` parity:** `RecalculateStats()` prefers `p.Apt* > 0` before falling back to `CreatureData`, and preserves battle-drained `CurrentHP`/`CurrentMP` instead of auto-healing 0-HP pets (initializes full HP/MP only at `NewPet`/`NewPetFromCreature`). `apppet.Service.EnrichPet` is reused across combat (`ResolveBattlePetSelection`, `applyPetRewards`) and pet equipment upgrades/sublimations (`syncPetByEquippedItem`), with `persistBattlePetVitals` writing battle HP/MP back cleanly.
- **Centralized `onAddPet` & `SWFSafeSkillID` parity:** `rtmp.SendOnAddPet` + `Connection.IsWebSocket()` skip creature preload on H5 WebSocket and use silent `channelId: 4` preload on Flash (`combat/battle.go`, `quest/lifecycle.go`, `item/use.go`, `adminhttp/player_action_grants.go`, `auth/login_callbacks.go` `150ms`, and `itemMultitoSel` for Flash `TableType == 12` pets `> 2330`). `SWFSafeSkillID` applies consistently to `ToDTO()["property"]["skill1..15"]`, `ToDetailDTO()["skills"]`, and Flash `onUpdatePet` in `pet/fusion.go`.
- **Pet gift parser, bag filter & H5 XML parity:** `creatureSummonAliases` strips ASCII & `【...】` labels before diacritic removal; `parseExactPetQuality` matches color tokens on diacritic-preserving lowercase text (so `"cấm"` item `7018` never matches `"cam"`); `isPetItem` includes template `type == 506`. `zzz_fix20_pet_skill_data_cleanup.sql` + `scripts/sync_h5_xml` cleaned `creature_handbook` (`65`), 4 orphan skill `buff_id`, 19 orphan `creature_skill` rows, 22 `icon_code <= 0` skills, and exported 12 missing skills into `frontend/h5/data/{skill,creature_handbook,creature_skill}.xml(.gz)`.

## `FIX_24` `PetSoulPanel` `#1009` Fix (`ToDTO` Top-Level `pi` & `soulInfo`, 2026-12-18)
- Both Flash (`PetManagerPanel.as:10805-10826`, `11407-11426`) and H5 (`PetStore`) skip `"pi"` and `"soulInfo"` when flattening `dto.data` onto the pet object before executing `delete dto.data`.
- `(*Pet).ToDTO()` (`internal/domain/pet/pet.go`) now emits normalized `"pi"` and `"soulInfo"` (`{data, openNum, openNum2}` with non-nil `data` map) at **both** the top level of the wrapper map AND inside `data`, preventing `TypeError #1009` in `PetSoulPanel/updatePetSoulBagView()` on Flash and preserving real soul slot state on H5.

## `FIX_25` Chân Hồn Pet (`PRS`) Full Lifecycle & Pet Combat Stats (2026-12-18)
- **Initial state & upgrade (`internal/application/prs/`):** `defaultTid` is `"1"` (`stateFromMap` / `buildPRSInfoJSON` normalize `""`/`"0"` -> `"1"`). `AddSoulTreeLvl` locks `s.mu`, reads `curTpl := GetPrsTree(currentTid)`, advances to `curTpl.NextID` (`ErrMaxTree` if `<= 0`), deducts `curTpl.CostStone` of `CurrencyRealSoulStone` (`226`), and rolls back currency on state save error.
- **Collect & 3-chip swap:** `FreeCollect` deducts `1` `CurrencyRealSoulWater` (`228`), adds `+25` stone (`226`), and rolls `10%` chip; `GoldCollect` deducts `148` gold, adds `+25` stone, rolls `20%` chip else `+148` `CurrencyRealSoulCrystal` (`227`); `GoldCollectThree` deducts `888` gold, adds `+150` stone, runs `6` rolls (`>= 1` guaranteed chip + `+148` crystal per miss). `SwapChip`/`SwapChipTimes` require 3 distinct `chipId`s across `excBag[1..3]` and pre-check `chipBag` capacity. `ActiveShow` multiplies `limit_time * 60000`.
- **Flash/H5 handler & WS notify parity:** `handlers/prs` emits `onMinusMoney`, `onAddMoney`, `onUPP`, `updatePRSPanel` across mutators, and `onSystemMidMsg` on errors. `ws_notify_rpcs.go` suppresses `_result` for all 13 `PRS` mutators on H5 WS while preserving Responder `initPRSPanel`.
- **Combat Pet Bonus Aggregation:** Character-side `applyPRSBonus` was removed; `statfeature.Service.AggregatePetPRSBonuses(ctx, charID)` sums `TBL_PRS_TREE` rows with `level <= curLevel` plus permanent (`actArr`) and non-expired (`actLimitObj`) `TBL_PRS_SHOW` forms, mapping PRS prop IDs (`1,4,5,6,7,11,13,14,31,34,59,60,61,62,63`) into `domainpet.EquipmentStatBonuses` and merging via `pet.Service.enrichPet` (`PetPRSBonusProvider`).

## `FIX_27` Pet Arena Gold Sinks & Season Reward Payout (`ID 77`, 2026-12-18)
- `petarena.CharacterRepository` now includes `Update(ctx, char)`.
- `BuyExtraFight` (`addPetFightNum` / `addPetFightNumActivity`): ignores client `args[0]`, calculates server-side cost `(curMax - 19) * 5` Gold (cap `30`), deducts Gold and emits `addArenaNum` / `addArenaNumActivity` `{"f": true, "max": newMax}` + `onUPP`.
- `ClearCooldown` (`clearArenaCD` / `clearArenaCDActivity`): deducts `100` Gold (`clearArenaCDGoldCost`) before clearing `CooldownUntil`.
- `ClaimSeasonReward` (`getPetRankAward`): credits `gold` and `exp` directly to the character (`onUPP`).

## `FIX_35` Pet Evolution, Feather, Contract, Talent, Stone, PRS & Equip Live-Refresh (2026-12-19)
- **Evolution & Feather (`application/pet/evolution_feather.go`):** `EvolvePetWithHandbook` evolves via `data_tbl_creature_handbook.evolution_id`, multiplies base `Apt*` by `1.2`, and initializes `envoInfo` (`{envo, round, stage}`); `FeatherPet` / `FeatherPetNextStep` deduct `npPnt` and write `apt*Evolution` from `PET_ENVOLUTION_FEATHER_STEP`; `Pet.RecalculateStats()` adds `apt*Evolution` and `Pet.ToDTO()` emits real values + `envoInfo`.
- **Contract Pet (`application/pet/element_contract.go`):** `TrainContractPet` (`contractPet`, `contractPetTen`, `ensureBuyContractPet`) consumes stone `4979`, pushes `onEnsureBuyContract` when lacking without `autoBuy`, applies fractional `%` (`AddPercentFloat`) ONLY to **evolved** active pets (Hunter `classId==5` adds `extraNum`).
- **Character-scoped Pet stat aggregation (`statfeature/pet_bonus_aggregate.go`):** `AggregateCharacterPetBonuses(ctx, charID, pet)` now merges `pet_talent` (`/100.0` + Power Energy `2..10%`, 19 props), `pet_stone_inlay` (by `equ1..equ8`), `active_pet` (with `PET_SERIE_PROP[1..8]`), and `contract_pet` into Pet ONLY (removed `active_pet`/`contract_pet` from Character stats). `PRS` rate props `{13,14,31,34,59,60,61,62,63}` now scale `/100.0`.
- **Live push parity:** Fixed `pettalent` push callback typo (`onFillOrTakeTalentStone` → `onFillOrTakeOffTalentStone`), wired `SetPetService` on `prs`, `pettalent`, and `petstone` handlers, and pushed `onRefreshPetProp` across Evolution, Feather, Contract, ActivePet, PetGuard, PetEquip upgrades, PetTalent, PetStone, and PRS.

## `FIX_40` Post-Battle Pet HP=1 Floor & Potion Recovery (2026-12-23)
- `persistBattlePetVitals` (`application/combat/rewards.go`) floors dead battle pets to `CurrentHP = 1` instead of `0`, and `sendBattlePetProgressCallbacks` (`handlers/combat/pet_progress_callbacks.go`) emits `onUpdatePet(..., "currentHp", ...)` and `"currentMp"` after battle.
- `pet.Service.enrichPetPreservingVitals` safely normalizes legacy DB pets at `CurrentHP == 0` up to `1`, and `getPetAndValidate` guards against nil pet pointers.
- `potionEffectHandler` (`application/item/effect_potion.go`), `handlers/item/use.go`, and `handlers/item/recover.go` support healing pets via both single-item `useItem(2, petId, slotId)` and bulk `fullHpRecoverByItem`/`fullMpRecoverByItem`, emitting `sendRecoverPetCallbacks`.


## `FIX_41` Pet Star, Skill Upgrade, Gear & Colour (2026-12-23)

- **Star**: `GrowRateAdd` = raw pill growth, sent as root `growRateAdd` (tooltips add the milestone themselves). `EffectiveGrowRateAdd()` adds the 9-12 star milestone and feeds `RecalculateStats` and `property.growRateAdd` (panels). `property.starGrowAdd` tracks the pill share so a reset removes only that part.
- **`petStar(petId, pillId, safeId|null)`** returns `{petId, starNum, growRateAdd, starSlotId, num, starSafeNum, flag}`; a rejected request returns `null` plus `onSystemMidMsg`.
- **`petUpSkill(petId, slot)`**: H5 uses `net.notify`, Flash has no responder, so results are callbacks only. Next level is resolved by `code_name`, never `id + 1`.
- **Gear from the bag** arrives as `useItem(2, petId, itemId)`; `equipPetItemFromBag` routes it to `EquipPetItem`. `item.Service.EquipItem` refuses kind 9 / position 50-57.
- **Gear groups** come from worn items (`slot_index / 8`), not from `property.equipGroup` of other pets.
- **Colour**: always go through `petEquDisplayColor` (0-based); `color_code` is 1-based with 0 = unset. Max stat multiplier is `EQUIPT_QUALITY[display*5]`.
- **Locking**: star, skill, gear and colour operations share `lockPetUpgrade(charID)`.
- Details: [`FIX_41`](../FIX_41_PET_STAR_SKILL_UPGRADE_AND_PET_EQUIP.md)

## `FIX_42` Refining, Virtualization, Evolution & Contract (2026-12-23)

- **Refine tabs** (`application/pet/refine.go`): `petXsd` = aptitude (item type 507, propType 2), `petPzXsd` = growth inside the colour band (propType 4), `petXd` = refund spent points, divine beasts only (propType 1). The pet must be bound; a worse roll keeps the old value.
- **Virtualization** (`petEat` / `ensurePetEat`) grants an *aptitude* (`apt*Ex`), not a skin. The material pet is always destroyed. When a virtual value exists, the roll waits in `property.eatPending` for confirmation.
- **Evolution** needs a bound pet whose handbook entry is active. **Feather** has per-stage success rates, protection charm 3911, and falls back to the last multiple of three on failure.
- **Contract**: 20 exp per training; x2 15% and x3 5% are server-chosen odds.
- **Gear repair**: `repairPetEqu` / `repairPetEquAll` live in `application/item/pet_repair.go`. Combat does not reduce durability yet.
- The `FIX_27` arena notes above are superseded by [Pet Arena](pet-arena.md).
- Details: [`FIX_42`](../FIX_42_FULL_PET_SYSTEMS_AUDIT.md)

## FIX_45 Notes (2026-12-24)
- Dị Tướng (`activatePSV`, `changePSVVisible`) runs under `lockPetUpgrade` and explains failures with `onSystemMidMsgOrNote`. The panel exists only in H5; card 7329 is spent there, 5 at a time.

## FIX_47 Notes (2026-12-24)
- Items on a pet: `application/item/pet_consumable.go`. A refusal is a `PetItemRefusal` (shown to the player, nothing spent). The level card 7250 has package type 550, so `useMultiItem` must check `IsPetConsumable` before the package path.
- Growth cap: owner level + 5, at most 160. Loyalty is always 100, so loyalty water is refused.
- Secret books: `application/pet/skill_book_secret.go` holds the prerequisite table. Books find their skill through `TBL_SKILL_POOL` (`prop_type` = `pi`). Thánh Thú books have no prerequisites in any source.
- Gear enhancement: `application/pet/equip_skills.go`. The pet stores the base skill; `EffectiveSkillID` / `BattleSkillIDs` give the enhanced one. Send skill ids with `utils.PetSkillWireID` (Flash needs the SWF-safe id).
- Mệnh Hồn slots: `domain/pet/soul_slots.go` derives them from the level (80/100/120/140 -> 5/6/7/8); stored `openNum` only adds. Gem stats: `application/pet/soul_bonuses.go`.
- Enhanced names use `◆`/`★`. `scripts/patch_item_text` rewrites them in both clients.
- Real rows for tests: `internal/testsupport/petseed`.

## FIX_48 Notes (2026-12-24)
- 167 of the 238 Thuộc tính I/II sets name a skill (28 skills); the other 71 name none in any source. `attribute_gear_fix48_test.go` covers every piece.
- Tịnh Hồn Sam / Tịnh Hồn Sam Ma are passives rolled before each turn: `application/combat/pet_turn_proc.go` pairs them with their kind 3 rows, `domain/combat/turn_procs.go` runs them.
- `scripts/patch_item_text/rows.go` can add rows to the Flash tables (straight code, no jumps). Skills 7059-7061 and 7068-7073 are there now, so they left `swfSkillCompatMap`; 7065-7067 and 7074-7080 are still shown under other names.
- A new pet's skills come from `data_tbl_creature_handbook` by `relate_id`, then `data_tbl_creature_skill`.

## FIX_49 Notes (2026-12-24)
- Special pets 2279, 2281, 2290, 2292, 2331 and evolved 2280, 2282, 2291, 2293, 2332 have regression rows in `testsupport/petseed` (`SpecialPets`).
- Kim Lan Tinh Trạch (2331/2332) uses its own models `2060100100061`/`2060100100062` (`NPC_CRE_100061`/`100062`) and icon `3060100500011` (`NPC_CRE_500011.jpg`, PNG bytes under `.jpg` name) since `FIX_60`, applied via `supabase/seeds/zzz_fix60_kim_lan_models.sql`. The old 059/060/500010 overrides were removed from `supabase/seeds/zzz_flash_asset_compat.sql`.
- An evolved pet granted directly takes its skills from the handbook row whose `evolution_id` is its template (`GetCreatureHandbookByEvolvedID`).
- `isShowPSV` in the battle row affects H5 only.

## FIX_51 Notes (2026-12-24)

- All pet gear pages (`petEquLevelUp`, `petEquModColor`, `petEquModBind`, `petEquModPre`, `sublimePetEquip`, `restrainPetEquip`) need BOUND gear, run on `appitem.Bench` and refund on error. A level-up drops open bind/prefix previews.

## FIX_67 Notes (2026-12-26)

- `seniorPetJoin` takes one array `[main, sub1, ...]`. Flash encodes it as an AMF0 ECMA array, H5 as a strict array; read arrays with `rtmputils.AMFArrayValues`, which keeps index order.
- Senior fusion (`application/pet/fusion_senior.go`): blue 4-10 subs and 1 pill (item 3014) in total, purple 4-16 subs and 2 pills each. Below 4 is refused, as in both clients. The clients send no pill id, so stacks are used in bag order.
- Material pets that fight, follow, are mounted or sit in a pet guard slot are refused in senior fusion only. Bound ones are allowed and bind the main pet.
- A refusal answers `null` plus `onSystemMidMsg`; `flag=false` means the roll failed and the material pets are gone.
- Order: validate, take pills (`Bench`), save the main pet, delete the subs. The clients know `onDelPet`, not `onDeletePet`.
- Details: [`FIX_67`](../FIX_67_ADVANCED_PET_FUSION.md)

## FIX_68 Notes (2026-12-26)
- Only a pet in state 1 (Đấu) gets Hồn Khí and pet rune stats. Resting and following pets get none.
- `ChangeState` (`application/pet/state_change.go`) recalculates the demoted and the fielded pet before saving; the handler pushes `onUpdatePet` and `onRefreshPetProp` for both.
- A pet called in during a battle gets the bonus on a clone, so the stored state does not change early. Pet arena fighters count as fielded.
- Details: [`FIX_68`](../FIX_68_DECO_ENHANCE_AND_RUNE_PET_STATS.md)

## FIX_69 Notes (2026-12-26)
- Props 59/60 are Giảm STVL/STMP Cuối: `finalPraDef`/`finalPraMagDef`, not `finalReduceHurt1/2` (props 15/16). Prop 14 is XPN: `finalDefy`.
- `domain/pet/rate_bonuses.go` holds the rate rows. They keep decimals; do not round them.
- `ToDTO` and `ToSceneDTO` add Kháng Debuff and Debuff Chính Xác to the control rows on the outgoing copy only.
- Details: [`FIX_69`](../FIX_69_DECO_RUNES_CHAR_AND_PET_STATS_AUDIT.md)

## Pet tooltip data (`FIX_76`)

- The tooltip of Flash asks `gdc(39, petId)` and links ask `getDataPackageClient(39, petId)`; it reads `close`, `life`, `att*`, `apt*`, `skill1..15` from the **root** of `data`.
- The stored row (`player.get_pet_client`) has none of `close`, `life`, `att*`, and keeps skills inside `property`. Both RPCs therefore answer from `petService.GetPetForDisplay` + `Pet.ToDTO()` (`handlers/gamedata/pet_instance.go`), for pets of any player.
- `envo` ("aptStrengthEvolution:12,...") is added only when the pet has evolved.
- Flash drops its cached pet row by itself (`Slot.checkDelay`, `PetFuncPanel`), so no extra push is needed after a change.
