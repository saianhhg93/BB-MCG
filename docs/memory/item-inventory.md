# Item & Inventory System

## Item-Use Target Gate

The Flash item-use contract uses `useType` only as a target gate (`1` character, `2` pet, `3` either, `4` not directly usable) before branching by item `type` and special item IDs. The choose-one package panel contract is `useItem` -> server callback `itemMultitoSel({packItemList:{idx:{ti,ii,n,q}}, packGetNum}, sid)` -> client RPC `selMultiItemByIdx(packItemSid, selectedIdx)`; the responder returns `0` to close the panel or a positive remaining count to keep it open. Current server support matches this choose-one flow, but generic item use still misses full server-side `useType` target enforcement, general pet-target consumable routing, paid package `usePackageByMoney` / `onUsePackageByMoney`, and `onItemUseCallBack` confirmation wiring. See `docs/research/2026-04-25_02_ITEM_USE_PANEL_CONTRACT_RESEARCH.md`.

## Core Data Tables

TBL_CHARACTOR=2, TBL_CHARACTOR_SLOT=9, TBL_CREATURE=12, TBL_EQUIPT_INSTANCE=18, TBL_EQUIPT_TEMPLATE=19, TBL_ITEM_INSTANCE=28, TBL_ITEM_TEMPLATE=29, TBL_MAP=33, TBL_NPC=35, TBL_PET=39, TBL_QUEST=45, TBL_SKILL=52, TBL_BUFF=66.

Slot object: `{id, sid, type, itemId, stackNum, tid}`.

Client item category constants used by the Flash client:

- Kinds: `1=ITEM_KIND_MAINHAND`, `2=ITEM_KIND_SUBHAND`, `3=ITEM_KIND_DEFENCE`, `4=ITEM_KIND_JEWELRY`, `5=ITEM_KIND_ITEM`, `6=ITEM_KIND_MATERIAL`, `7=ITEM_KIND_PET`, `8=ITEM_KIND_MAGICWEAPON`, `9=ITEM_KIND_PETEQU`, `10=ITEM_KIND_FLYER`, `11=ITEM_KIND_DRESS`, `12=ITEM_KIND_GATHER`, `13=ITEM_KIND_WING`, `14=ITEM_KIND_FEATHER`.
- Kind `1` / main hand: `100=HAMMER`, `101=STICK`, `102=GUN`, `103=SWORDONE`, `104=GUITAR`, `105=BAT`.
- Kind `2` / sub hand: `200=SHIELD`, `201=BOOK`, `202=CUFF`, `203=KNIFE`, `204=PICK`, `205=GLOVE`.
- Kind `3` / defence: `300=HAT`, `301=CLOTHES`, `302=TROUSERS`, `303=BELT`, `304=SHOE`, `305=SHOULDER`.
- Kind `4` / jewelry: `400=NECKLACE`, `401=RING`, `402=JEWELRY1`, `403=JEWELRY2`.
- Kind `5` / item: `500=REEL`, `501=MEDICINE`, `502=FOOD`, `503=JEWEL`, `504=STAR`, `505=SKILLBOOK`, `506=CREBOOK`, `507=PETFUNC`, `508=QUEST`, `509=KEY`, `510=MW_REPAIR`, `511=MW_SKILL_RESET`, `512=PETEQU_LEVELUP`, `513=PETEQU_MODCOLOR`, `514=MW_TRANS`, `515=FISHING_TOOL`, `516=FORMULA`, `517=TEMP_BAG`, `518=WING_ENHANCE`, `521=FAIRY_SKILL_ITEM`. Extra client-only item-related constants: `519=MW_PROP_RESET`, `520=TARGET_ITEM`, `522=MW_STAGE_EIGHT`, `523=SUBLIME`, `524=RESTRAIN`, `527=QILINGSTORE`, `551=STAR_ADD`, `552=STAR_SPEED`.
- Kind `6` / material: `600=DIAMOND`, `601=METAL`, `602=WOOD`, `603=JADE`, `604=CLOTH`, `605=FUR`, `610=FISH`, `611=PLANT`, `612=HERB`.
- Kind `7` / pet: `700=PET_HUMAN`, `701=PET_MONSTER`, `702=PET_PLANT`, `703=PET_MACHINE`, `704=PET_DEVIL`, `705=PET_DRAGON`.
- Kind `8` / magic weapon: `800=MAIN_MAGICWEAPON`, `801=SUB_MAGICWEAPON`.
- Kind `9` / pet equip: `900=PETEQU_SPUR`, `901=PETEQU_NECK`, `902=PETEQU_BELL`, `903=PETEQU_WING`, `904=PETEQU_ARMOR`, `905=PETEQU_CUFF`, `906=PETEQU_DRAGON1`, `907=PETEQU_DRAGON2`.
- Kind `10` / flyer: `1000=FLYER_SUBTYPE`.
- Kind `11` / dress: `1100=DRESS_SUBTYPE`.
- Kind `12` / gather: `1200=GATHER_GLOVE`, `1201=GATHER_ROD`.
- Kind `13` / wing: `1300=WING`.
- Kind `14` / feather: `1400=FEATHER_MIX`, `1401=FEATHER_A`, `1402=FEATHER_B`, `1403=FEATHER_C`, `1404=FEATHER_D`.

## Item Instance Field Mapping

Key mappings (Go -> Flash client):

- `TemplateID` -> `tid`, `cid`, `giid`, `tplId`
- `ID` -> `id`, `itemId`
- `StackCount` -> `stackNum`, `stackCount`
- `IsBound` -> `binded` (NOT "isBound")
- `EnchantLevel` -> `enchantLv`
- `StarLevel` -> `starLv`, `upgradeNum` (client tooltip reads this for star display)
- `ColorCode` -> `color`, `colorCode` (instance overrides template)
- `Durability` -> `endure` (NOT "durability")
- `MaxDurability` -> `maxEndure`
- `SlotType` -> `slotType`, `SlotIndex` -> `slotIndex`
- `CalculateSID()` -> `sid` (computed global slot ID)
- `ItemType` -> `itemType`, `type` (table type 28 or 18)

Item Template fields all use camelCase JSON tags: `itemLevel`, `color`, `colorCode`, `iconCode`, `reqLevel`, `reqClass`, `bindType`, `propType`, `proplNum`, `useType`, etc.

Combined DTO structure: `{"type": 28, "inst": {...}, "temp": {...}}`.

Field priority: Instance `color` overrides template `color`. Instance `binded` for binding checks. Template `itemLevel` for display.

Missing fields fix: `f` (field data JSON string, `"{}"` when empty), `t` (type value from template, defaults to `-1`).

## SID Boundaries

`CalculateSID`/`ParseSID`: Bag=2101..2310, Quest bag=2311..2340, Pet item bag=2341..2370.

## Item RPC Argument Hardening

Flexible integer parser for mixed types (`float`, `int`, `int64`, unsigned ints, numeric strings). Applied to `UseItem`, `DropItem`, `EquipOn`.

## Inventory Bag Fix

Warm inventory logic aligned with slot enums. Slot capacities from domain constants (`DefaultBagSlots`, `DefaultQuestBagSlots`, `DefaultPetItemBagSlots`, `EquipSlotMax`).

## Equipment Property Name Mapping

Equipment properties (numeric ID -> Vietnamese name): 1=Gioi han HP, 2=Gioi han MP, 3=Nang luong, 4=Cong vat ly, 5=Cong ma phap, 6=Phong vat ly, 7=Phong ma phap, 8=Chinh xac, 9=Ne tranh, 10=Phan kich, 11=Toc do, 12=Lien kich, 13=Bao kich, 14=Xuyen phong ngu, 20=Luc (STR), 21=Nhan (AGI), 22=Tri (INT), 23=Than (SPI), 24=Gioi han HP (%), 25=Gioi han MP (%), 27=Khang bao kich, 28=Khang debuff, 29=Khang xuyen.

Active soul properties: 1=Cong vat ly, 2=Cong ma phap, 3=Bao kich, 4=Xuyen phong ngu, 5=Giam sat thuong vat ly, 6=Giam sat thuong ma phap, 7=Giam sat thuong, 8=Tang HP.

## Equipment Flag Fields

`flag`: For standard/pet equipment: `sublimeId`, `sublimeElement`, `sublimeAdd`. For spirit weapons (slots 15-20): `propType` and `propVal`. Example: `{sublimeElement:1,sublimeAdd:0,sublimeId:50}`.

`flag2`: Ky Linh (spirit companion) data. 3 lines (indexes 0-2), each with `t` (property code), `v` (current value), `max` (maximum cap). Example: `{0:{t:60,v:0.025,max:0.025},1:{t:5,v:2500,max:2500},2:{t:59,v:0.011,max:0.025}}`.

`flag3`: Pet equipment stone slots. Keys `1..6` represent pet stone slots. Example: `{1:[1,1,12345],2:[1],3:[1]}`.

## Material Mixing

RPCs: `materialMixOne(num, itemID, tempBagFlag)` and `materialMixAll(num, itemID, tempBagFlag)`. `num` = quantity consumed per attempt (2-5).

Quality system (ColorCode): 0=White, 1=Green, 2=Blue, 3=Purple, 4=Orange, 5=Red (max). Client display: `color = Math.ceil(quality / 5)`.

Success rate: Normal materials (colorCode != 4): `num * 20%`. Rare materials (colorCode == 4, orange): `num * 6%`.

Response format: `{"slotId": <id>, "num": <remaining stack>, "flag": <success bool>, "finalNum": <quantity produced>}`.

## Equipment Quality & Prefix System

Equipment items have a `ColorCode` (0-5) determining display color and Vietnamese quality prefix (`preNameType`).

ColorCode to Prefix & Color: 0=(none), 1=Binh Thuong/White, 2=Cuong Hoa/Green, 3=Tinh Xao/Blue, 4=Hoan My/Purple, 5=Trac Viet/Orange-Yellow.

Quality -> ColorCode: `(quality + 4) / 5` clamped to [0, 5]. Quality 1-5->1, 6-10->2, 11-15->3, 16-20->4, 21-25->5.
Quality -> PrefixType: `quality % 5` (where 0 becomes 5), cycles 1-5 within each tier.
ColorCode -> Representative Quality: `((colorCode - 1) * 6) + 1`.

Equipment creation now derives `preNameType` from `ColorCode` instead of hardcoding `0`. Falls back to template color data when caller doesn't provide color code.

## Equipment Active List Sync

`equipActiveList` built from currently worn equipment. Key = `sid`, value = `true` when template's `activeEquipId > 0` AND required template currently equipped; otherwise `false`.

Emitted at: `onChooseCharactor` (login), `onEquipActiveList` in `equipOn`, `equipOff`, and auto-equip flow of `useItem`.

## Check Equip Edit Compatibility

Registered no-op handler for `checkEquipEdit` RPC. Client probes this when opening equipment/wing panels. Returns no pending state. If server later persists interrupted equipment-edit workflows, should load saved object and trigger `onGetEquipEditObj`.

## Equipment Display Contract

Implemented a shared application-layer equipment display contract in `internal/application/item/display_contract.go`.

Primary entrypoints:

- `BuildClientItemDTO(it *domainitem.Item)`
- `BuildClientItemDTOList(items []*domainitem.Item)`
- `ApplyEquipmentDisplayContract(recordData, templateData)`

Purpose: keep all runtime equipment payloads aligned with the Flash client tooltip contract used by `TipEquip`, `EquipFunc`, inventory callbacks, `equiptList`, and gamedata hydration.

Centralized behavior now includes:

- color-tier fallback resolution in this order: instance `colorCode` -> instance `q` / `quality` -> instance display `color` -> template `colorCode` -> template `color`
- display alias normalization for `color`, `colorCode`, and `preNameType`
- bind normalization to client string flags `binded = "0" | "1"`
- template fallback injection for `mainProp1/2`, `mainPropNum1/2`, `prop1/2`, `propNum1/2`, `activeProp`, `activePropNum`, `bindMainPropNum1/2`, `holeNum`, `endureMax`
- default compatibility fields for `element`, `maker`, `flag`, `flag2`, `flag3`, `t`, and `t1..t10`
- durability alias population for `endureLeft` and `endureMax`

Current runtime coverage:

- item RTMP handlers now route equipment callbacks through the shared builder instead of using raw `ToDTO()` for bag, equip, temp bag, craft, prefix-change, jewel, maker, mix, bind, and use-item flows
- `sendInventoryUpdate` and `getInitSlot` use the shared builder
- appearance sync now uses the shared builder for `equiptList`
- gamedata normalization delegates to `ApplyEquipmentDisplayContract` instead of maintaining separate handler-local color/prefix logic

This was intentionally implemented as application-layer composition, not repository formatting, so domain rules stay in `internal/domain/item/display.go` while presentation only sends normalized payloads.

Focused tests cover:

- equipment DTO normalization from template fallbacks
- quality-driven fallback for `colorCode`, display `color`, and `preNameType`
- default compatibility values for `flag` and `t1..t10`
- durability alias output and bind normalization

Quest reward equipment now randomizes core prop-line assignment from the template stat pool (`mainProp1/2`, `prop1/2`) before rolling the numeric values from the client `EQUIPT_QUALITY[q-1..q]` range. This keeps reward equipment template-derived while no longer forcing a fixed prop layout.

Crafted equipment produced by `newMake` now uses the same template-pool prop shuffle and multiplier-based value rolls when a preview-selected quality is applied. The plain `UpdateEquipmentQuality` path remains non-rerolling so systems like change-prefix do not overwrite existing rolled stats.

## Item Handler RPCs (40+ methods)

Equipment: `equipOn`, `equipOff`, `getInitSlot`, `isEquSid`. Inventory: `moveItem`, `moveItemNum`, `dropItem`, `bagSort`, `moveItemToPage`, `itemToTarget`. Item Use: `useItem`, `useItemGold`, `useMultiItem`, `useTransport`, `useTransportGroup`. Recovery: `fullHpRecoverByItem`, `fullMpRecoverByItem`. Repairs: `repair`, `repairAll`. Appearance: `setDressHide`, `checkEquipEdit`, `checkLimitWingEffect`, `checkSameDay`. Temp Bags: `getTBag`, `openTempSlot`, `openmxTempSlot`, `mxBagSort`, `tempBagSort`, `oneKeyOpenAllMXTemp`. Equipment Modifications: `changePrefix`, `sureChangePrefix`, `changeSoul`, `sureChangeSoul`, `changeElement`, `sureChangeElement`, `changeBind`, `sureChangeBind`, `changeLevel`. Equipment Operations: `equResolve`, `starOne`, `starAll`, `getStarNum`. Sockets: `getHoleNum`, `holeDig`, `getJewelData`, `jewelSet`, `jewelDel`, `jewelUpdateOne`, `jewelUpdateAll`. Crafting: `newMake`, `getMakeColor`, `materialMixOne`, `materialMixAll`. Item Management: `bindItem`, `changeName`. Social: `useSeek`, `useTrack`, `useFootle`, `useAntiFootle`, `useSnowBall`, `useHalloweenCard`, `useFestFootle`, `useRadar`.

### Transport Scrolls (Track A)

`useTransport(mapID)` consumes a regular transport scroll (priority: 1036, 1363, 2946, 1515, then senior IDs as fallback) and teleports the caller. `useTransportGroup(mapID)` validates group leadership via `groupService.IsGroupLeader`; non-leaders are charged the regular cost. `useItemGold({tid, mid})` is the client's "I have no scroll, pay gold" path — server still tries the matching item priority list defensively before charging gold. All three share `chargeAndTransport` -> `performTransport` in `internal/presentation/rtmp/handlers/item/transport.go`. If the player has no item, gold is deducted from `Money` (when `SelectedMoneyType == 2`) or `MoneyBind` (otherwise) — costs: regular `transportRegularGoldCost = 1000`, senior/group `transportSeniorGoldCost = 5000`. When neither item nor gold is available, the client receives `onSystemMidMsgOrNote` and the teleport is aborted. Item path emits `onDelCharactorSlot`/`onUpChaSlotStackNum`; gold path emits `onUPP` with the updated money field. Map validation rejects `mapID` with `MapTemplate.T <= 0`.

### Social Prank Pattern (Track C)

`useFootle`/`useAntiFootle`/`useSnowBall`/`useHalloweenCard`/`useFestFootle` all share `applySocialPrank(ctx, args, rpcName, templateIDs, buildMessage)` in `friend_items.go`. The helper resolves the target by name, validates same-channel + same-map, consumes one item from `templateIDs`, sends `onDelCharactorSlot`/`onUpChaSlotStackNum`, and broadcasts `onExcludeRedMsg` to the scene. `buildMessage(src, target *Character) string` builds the per-item message body.

### Radar / NPC Locator (Track B)

`useRadar(npcName)` looks up NPCs via `gameData.GetNPCsByName` (filters `Fd > 0`), prefers same-map candidates over the first match, consumes one of `[1397, 1484, 1615]`, and replies with `onNpcPos([{name, posMapId, posX, posY}])`. Returns `onNpcPos(nil)` without consuming when no NPC matches.

### Item Type Stub Coverage

`internal/application/item/service.go` `phase4Stubs` covers types 510, 511, 514, 515, 517, 518, 519, 521, 522, 523, 524, 525, 527, 551, 552 — these emit `"loại vật phẩm <name> chưa được hỗ trợ"` and do **not** consume the item. Types 514, 522, 525 were added in this pass to prevent silent item destruction when the type has no real handler.

## Potion Healing System

Healing potion templates have `I1=I2=0` in the database. Heal amounts are hardcoded server-side in `internal/application/item/potion.go` to match the Flash client (`PortraitCanvas.as`). HP potions: template IDs 1, 2, 4, 110, 113, 321, 371, 1975 (300-9000 HP). MP potions: template IDs 158, 125, 126, 127, 322, 370, 1974 (300-7000 MP). The `applyItemEffect` function uses `GetPotionHealAmount()` to resolve heal amounts when I1/I2 are zero. The `fullHpRecoverByItem`/`fullMpRecoverByItem` RPCs consume multiple items from lowest to highest heal amount until HP/MP is full. The client sends item arrays with `{sid: itemDatabaseID, priority: healAmount - boundStatus}`.

## UseItem Effect Registry (Hybrid Architecture)

Item use effects are dispatched through a two-tier system in `internal/application/item/`. Each handler implements `CanHandle(tpl)` and `Apply(ctx, uctx, char, item, tpl)` returning an `ItemEffectResult`. The `UseContext` carries RPC parameters (targetType, targetID, petID, quantity).

Dispatch tiers:

1. **Type registry** (`typeHandlers[tpl.Type]`) — deterministic lookup by item template Type field
2. **Award table** (`awardEffectHandler`) — items with `data_tbl_item_award` entries
3. **Fallback chain** — `boxEffectHandler` (UseType 1), `walletEffectHandler`, `buffEffectHandler`, `defaultEffectHandler`

### ItemTemplate `use_type` semantics

The Flash client uses `useType` first as a target-eligibility gate, not as the full item-effect dispatcher:

- character target accepts only `useType = 1` or `3`
- pet target accepts only `useType = 2` or `3`
- actual behavior after that still branches mostly by template `type` and a few special item IDs / RPC paths

High-confidence meanings:

- `1` = character-target usable
- `2` = pet-target usable
- `3` = usable on either character or pet
- `4` = not directly usable / material-style item

Observed examples only, not the authoritative meaning:

- `useType = 1` commonly appears on skill books, bags, gift boxes, and other direct character-use items
- `useType = 2` commonly appears on pet buffs and pet skill-book style items
- `useType = 3` commonly appears on consumables that can target either the player or a pet, including many healing/battle items

Server-side rule of thumb: treat `useType` as a coarse access gate, then let the shared UseItem registry decide the real effect from `type`, award rows, and any special-case handlers. Do not treat older documentation examples of `use_type = 10` as confirmed live client behavior.

Type registry (27 types mapped):

- 500=scroll, 501=potion, 502=food, 503=gem socket, 504=star stone, 505=skill book, 506=creature book
- 507=pet func, 508/509/550=quest item (delegates to award→giftBox→petBag), 512/513=pet equip
- 516=formula, 520=target item
- Phase 4 stubs (510,511,515,517,518,519,521,523,524,527,551,552): return "chưa được hỗ trợ"

Award table types: 12=pet, 19=equipment, 29=item, 30=currency (silver/gold/honor), 31=exp, 32=buff.

Gift box flow: `useItem` -> `itemMultitoSel` callback -> client opens MultiItemPanel -> user selects -> `selMultiItemByIdx` RPC -> server grants reward -> returns remaining count (0 = done).

Special item RPCs: `changeNameByCard`, `changeCharSex`, `useGoodCard`, `useWeddingBag`, `useRedBag`, `useIntimacyItem`.

Temp bag rewards: effect handlers can set `TempBagItems` in result, dispatched as `warnTemporaryBag` callback.

Research: `docs/research/2026-04-08_01_USEITEM_HYBRID_ARCHITECTURE_RESEARCH.md`


## FIX_33 Notes (2026-12-19)
- `internal/application/item/expiry.go` (`ComputeTemplateExpiryValue`, `ParseInstanceExpiryMs`, `IsTimedReusableItem`, `ResolveItemExpiryMs`, `populateItemProperties`, `UseOrConsumePreferredItem`): template `t` is minutes (e.g. `10080` = 7 days) while instance `Properties["t"]` is Unix ms string (`"-1"` for permanent).
- `handlers/gamedata/{helpers,package_client}.go` no longer overwrite instance `t` with template `t`.
- Timed reusable passes (`t > 0 && stack_max <= 1`, e.g. `1515`) are NOT consumed on use before expiry; expired passes emit `onDelCharactorSlot`.
- `effect_award.go` now supports `awardTypeFairy = 86` via `FairyGranter` (`fairyService.Adopt`), emitting `onAddFairy` via `reward_callbacks.go` (15 fairy boxes fixed in `zzz_fix33_fairy_wing_boxes_and_stat_features.sql`).

## FIX_34 Notes (2026-12-19)
- `UseOrConsumePreferredItem` (`internal/application/item/expiry.go`) now sorts bag items deterministically by `(SlotIndex, ID)` ascending before checking timed reusable passes and deleting expired instances, eliminating random map-iteration ordering.
- `internal/infrastructure/adminhttp/send_item.go` now reuses `appitem.ComputeTemplateExpiryValue(..., gametime.Now())` and validates `RawProperties["t"]` via `normalizeAdminItemExpiry` so GM-sent timed items (e.g. `1515`) always receive a valid future ICT Unix ms timestamp and never `0` or raw minutes (`10080`), while permanent items stay `"-1"`. Timed items (`TemplateT > 0`) are excluded from stack merging.
- `internal/infrastructure/adminhttp/player_action_inventory.go` (`executeUpdateItem`) now emits `BuildClientItemDTO(targetItem)` when `templateProvider` implements `itemDTOBuilder`.

## FIX_43 Notes (2026-12-23)
- Gift box contents are generated by `scripts/gen_gift_box_awards/` (seed `zzz_fix43_gift_boxes_auto_match.sql`, report `docs/reports/FIX_43_GIFT_BOX_AUDIT.md`). Never hand-edit the seed; change the tool and rerun it. Generated award rows start at id 300000.
- `data_tbl_item_award.payload` keys: `guaranteed`, `choose` (MultiItemPanel), `chance` (independent roll, 10000 = 100%), `group` (uniform group, then uniform row), `min`/`max` (count range), `expire_minutes` (equipment lifetime), `class_id`.
- Award quality to colour: 0 white, 1 green, 6 blue, 11 purple, 16 orange. Character wings (`kind = 13`) send this 0-based colour in `Properties["color"]`; other equipment sends `ColorCode - 1`. Level 4 materials and diamonds are quality 11.
- Paid packages: the price is parsed from "Cần dùng N Vàng để mở" (`PackageOpenCost`), never from "giá gốc". Fixed content: `usePackageByMoney` callback -> `onUsePackageByMoney(sid)`. Choice content: charged in `selMultiItemByIdx`, so closing the panel is free. Both push `onMinusMoney`.
- `gamedata.Cache.GetItemAwardsByItemID` uses a per-box index ordered by row id. The choose panel relies on that order, since the client sends back a line index.
- Tests read the committed seed through `internal/testsupport/giftseed`.

## FIX_44 Notes (2026-12-23)
- Boxes 845, 996, 997, 1068, 1069, 1106-1110 are owned by `zzz_fix44_newbie_and_equip_gift_boxes.sql` (row ids 290000-290999) and locked in `scripts/gen_gift_box_awards/scope.go`.
- Equipment quality `q` follows the client: colour `ceil(q/5)`, prefix `((q-1)%5)+1`. 15 = purple Trác Việt, 16..20 = orange Bình Thường..Trác Việt. Use payload `tier_weights` for equipment; it takes the quest reward path (right colour, rolled stats, holes). The plain `quality` column is one colour step low for equipment and rolls no stats: quality 16 shows as purple. FIX_43 rows still have that problem.
- New payload keys: `tier_weights` (q -> weight, one roll per piece), `class_only` (refuse a classless character with `ErrClassRequired`), `notice` (message).
- Kim Phiếu = `goldBind` = award type 30, award_id 4.
- A "level N set" is the ten-level tier (belt x5 ... weapon x0), 12 pieces, positions 1-12, `makable = 1`, `t = -1`. Shared jewellery: `main_prop1 = 4` for classes 1, 5, 6 and `5` for classes 2, 3, 4.
- Books 1140 / 329 / 2056 start buffs 762 / 314 / 1365 for one hour (`effect_levelling_book.go`); time stacks. Buff props 24/25 are battle experience, not HP/MP, so `IsLevellingBookBuff` keeps them out of stat aggregation. Sibling books of other durations still do nothing.

## FIX_45 Notes (2026-12-24)
- Skill book keys 1578 (plant, 5 books) and 1564 (dragon, 17 books) and shard 4724 (100 Anh Linh = `pvePoint`, award type 35, id 238) are owned by `zzz_fix45_skill_keys_and_spirit_shard.sql` (row ids 291000-291999).
- `usage_hint.go`: items that only explain themselves and are never consumed (7329, 7280, and 4059 when no battle starter is wired).
- 4059 Triệu Hồn Thạch starts a battle with creature 591 (`handlers/item/summon_stone.go`). The id is inferred from the name "Quái Vật Thần Bí"; no data names it.
- `ErrCannotUseItem` and `ErrInBattle` answer 400 with a text, not an internal error.
- Still wrong: 4591, 4592, 5307, 5907 and 4167-4171 promise Anh Linh points but give materials.

## FIX_46 Notes (2026-12-24)
- 41 boxes (1186-1188, 1206-1211, 1308, 1327, 3712-3718, 4084, 4793, 4803-4805, 6247, 6492, 6632, 6635, 6636, 6719, 6813, 6995, 6999, 7009, 7017, 7018, 7031, 7032, 7052, 7222, 7292, 7298) are owned by `zzz_fix46_gift_boxes_specific_fixes.sql` (row ids 292000-292999) and locked in `scripts/gen_gift_box_awards/scope.go`.
- Award type 97 = mount skin (`data_tbl_mount_dress` id). `payload.expire_minutes` is added to the time left; a permanently owned skin returns `ErrMountPermanent` and keeps the box. Client push: `onUpdateDressList(1, dressId, expiryMs)`.
- `payload.group_weight` weighs a pool group (default 1, so older groups stay uniform). `payload.display_color` sets the 0-based colour of an equipment row without changing quality or stats; the Flash tooltip shows the template colour, so only templates with `color = 4` look orange.
- Mount state: `dressData` carries the real expiry in ms (1 = permanent), expired skins are not owned, renewing extends the time left, and every load-save takes the per-character lock in `mount/dress_time.go`.
- Mount dress 6 is 魔晶之主, named "Ma Tinh Chi Vương" in the database and both clients (it was "Bông Gòn", still the name of a flight item and a fashion).
- Inferred, not stated by any data: 4084 draws one of the 7 timed mounts; the small material boxes 1206 / 1209 give level 2.
- Item descriptions and mount names live in the client files, not on the wire: change the database, then add the edit to `scripts/patch_item_text` (patches `ChFields.swf` = `frontend/s/res/73d7c51b...`, the main Flash file `frontend/s/sv/6a41a5ba...`, the H5 tables, their `.gz` and the `index.xml` hash). `/s/res/` is cached for a year. These files are tracked in git although `.gitignore` lists them, so `bb-update` pulls them with the code; new files there need `git add -f`.
- The user calls the purple wing box "Túi Cánh Tím" = 3377, and "Heo Nhỏ" = Burin (box 6492).
- `bb-update` runs each seed file once and skips it when its checksum changed later. Never put new content into a seed that was already pushed; write a new seed file.
- `gen_gift_box_awards` reads pet names only when the text has a pet word, so rewording a description can drop pets.
- Still wrong: an expired one-hour box can still be opened; 6660 gives 3 boxes plus a choice although it is a choose-one box; 3682 only gives the small item 1851, its text also names 1849.

## FIX_51 Notes (2026-12-24)

- `application/item/ledger.go` (`OpenLedger`, `Take`, `Room`, `Give`, `Undo`) is the way to consume and grant items in one step; `utils/ledger_push.go` pushes its result with correct `sid`s. `Bench` adds money, gold and spirit points for application services.
- In-memory repositories for tests: `internal/testsupport/memrepo` (`FailNext(n)` breaks the n-th write).

## FIX_88 Notes (2026-12-29)

- Added 12 items to `usageHints` (`internal/application/item/usage_hint.go`): 11 Chân Hồn items (`5303`, `5304`, `5305`, `5342`, `5351`, `6187`, `6196`, `6201`, `6295`, `6527`, `6528`, spent via `app/prs/forms.go ActiveShowSpe`) and `1540` (Chìa Khóa Long Hồn, temporarily locked and disabled at shop slot `2000745`). Item `5351` carries its own 30-shard Pasar hint.
- Added `hasUsageHint` guards to `PackageOpenCost`, `IsChoicePackage` (`package_cost.go`), and `UseItemOnTarget` (`service.go`) so direct/target/paid/choice item paths cannot bypass `usageHints` and consume those 12 items.
- Warning: automatic name-matching in legacy gift-box generation previously confused `"Chân Hồn"` with creature `"Chấn Hồn"` (`797`). Seed `supabase/seeds/zzz_fix88_wrong_pet_gifts.sql` fixes `1169` (`455 → 367`), `1444` (`331 → 32`), deletes the bad `type = 12` rows for `1540` and the 11 Chân Hồn items, replaces `6983` (Trứng Bạch Kim) with 7 guaranteed `type = 29` item rows (`357001..357007`), disables shop slot `2000745`, and corrects creature `2074` name to `Ma Nhãn`.

## FIX_89 Notes: Mat Dao Teleport Scrolls (128, 2137) (2026-12-29)

- Scrolls `128` (*Sách Dịch Chuyển Mật Đạo*, `60m`) and `2137` (*Sách Dịch Chuyển Mật Đạo 4 Giờ*, `240m`) are intercepted in `handlers/item/use.go` via `useTunnelScroll` (`handlers/item/tunnel_scroll.go`) **before** `itemService.UseItem`, wired in `cmd/gameserver/main.go` via `itemHandler.SetTunnelScrollRunner(npcHandler)`.
- Refused without consuming when: in a group (active or AFK), in battle, under level `10`, or already in an active dungeon run (including Mật Đạo). Consumes 1 unit from the exact clicked bag slot via `Ledger`, rolls back and refreshes bag slots if `EnterMatDaoByScroll` fails, and emits `EmitItemUsed` on success.
- Works at any hour without the 20 gold fee and without consuming NPC `61`'s daily quota (`-140106`).
- Legacy `app/item/effect_scroll.go` no longer teleports or matches `"mật đạo"` by name; calling it for `128` or `2137` returns `ErrCannotUseItem` without consuming the item.
