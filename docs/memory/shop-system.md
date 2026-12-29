# Shop System

## NPC Direct Shop Callback Routing

Direct NPC template shops (`npc.ShopID > 0`) must always use the standard `onOpenShop` callback path from `internal/presentation/rtmp/handlers/npc/npc_click.go`.

`openShopById` is reserved for explicit special-shop scripts such as the handlers in `npc_script.go`. The Flash client binds those callbacks to different data sources:

- `onOpenShop` -> `TBL_SHOP` / `TBL_SHOP_SLOT`
- `openShopById` -> `TBL_CREDIT` / `ViewManager.NPCSHOP_CONFIG`

Shop IDs overlap between those systems, including low IDs such as `2`, so numeric heuristics like `shopID <= 7` are not valid for direct NPC shop routing. That overlap is what caused normal NPC shops such as `Tiệm Thuốc Ông Vương` to open the courage-shop panel (`NPC_SHOP_PANEL[100]`, "Shop Dũng Khí") instead of the standard shop UI.

## Shop Purchase Bag Slot Sync

Shop purchases can touch more than one bag slot in a single operation. A large buy may both fill an existing stack and create one or more remainder slots.

The Flash client only stays visually correct if the server sends `onAddCharactorSlot` for every changed bag slot, not just the last modified item. `internal/application/shop/purchase_sync.go` now snapshots matching bag items by `templateID`, `itemType`, and `isBound`, then returns `AddedItemDTOs` for every changed slot after `BuyItem`, `BuySystemItem`, and `BuySystemItemMulti`.

This keeps immediate shop updates aligned with later `bagSort` results and preserves the bind-state rule: stack only into slots with the same bound/unbound state, and send separate slot updates when the purchase creates a new remainder stack.

## Dynamic Gold Mall Config (`getShopConfig` / `onGetShopConfig`)

`SystemShopPanel.as` reads `TBL_SHOP_SLOT` from the Flash SWF on startup and merges server-pushed slot definitions sent by `getShopConfig` -> `onGetShopConfig` (`CallBackGlobal.parseAndSetShopSlot`).

- When `data.data_tbl_shop_slot` contains sandbox slots (`id >= 2000000`), `internal/presentation/rtmp/handlers/shop/config.go` (`buildSystemShopConfigEntries`) emits batched `0;obj.id=...;` records (`400` entries per `onGetShopConfig` callback) for the 8 System Gold Mall shop IDs:
  - `35`: Shop Quyển Trục (`Sách`)
  - `36`: Shop Bảo Thạch (`B.thạch`)
  - `65`: Shop Bảo Vật (`Quý`)
  - `66`: Shop Nguyên Liệu (`Ng.liệu`)
  - `67`: Shop Pet (`Pet`)
  - `81`: Shop Sách Kỹ Năng (`Skill`)
  - `88`: Shop Thời Trang (`Thời trang`)
  - `89`: Shop Phi Hành (`Vật phẩm bay`)
- Legacy slots with `st = 5` are emitted as `0;obj.id=<id>;obj.sid=<sid>;obj.st=5;` so the client hides overridden entries cleanly without modifying `.as`/`.swf`.
- When no `id >= 2000000` slots exist (production/after `scripts/rollback_test_mode.ps1`), `GetShopConfig` falls back to returning `[]interface{}{}`.
- **Preserving `GameIntroPanel.initPets()` (`FIX_07`):** `GameIntroPanel.as` iterates the static `GameData.d[TBL_SHOP_SLOT]` array checking `st != 5 && sid == 67` for the 19 `xmlPet` entries. Never set `st = 5` on all legacy `sid = 67` slots; keep 1 active legacy slot (`id < 2000000`, `st = 0`) per item and push updated `gold = 1`, `gt = 1` via `onGetShopConfig` (`0;obj.id=<id>;obj.sid=<sid>;obj.gold=1;...;obj.st=0;`).
- **Reorganized Gold Mall & NPC Exclusion (`FIX_08`):** `scripts/gen_test_gold_shop/main.go` accepts `-exclude` to omit NPC/credit shop duplicates (`696` items) while protecting `GameIntroPanel.xmlPet` and all pet gift boxes (`isPetGiftBox`), yielding `4,771` active slots across the 8 tabs (`35`: 399, `36`: 599, `65`: 2910, `66`: 159, `67`: 267, `81`: 146, `88`: 111, `89`: 180).
- **Full Pet Gift Boxes & `MultiItemPanel` Order (`FIX_09`):** `gen_test_gold_shop` accepts `-creatures` so all non-`"pet"`-word pet gift boxes (`3314`, `4599`, `4604`, `6861`, `7035`, `7316`, etc.) are protected and routed to `sid = 67` (`337` items; `4,690` total Gold Shop slots). `itemMultitoSel` serializes `packItemList` as an ordered `[]interface{}` array, `SelMultiItemByIdx` resolves via `ChoicesByIdx`, and template `6050` (`Túi Quà Pet Siêu Cấp`) populates all playable pets not already covered by dedicated pet gift boxes.
- **Pet Bag Accuracy, Non-SWF `onAddPet` Preload & `6050` Monster Exclusion (`FIX_10`):** `pet_gift_catalog.go` matches exact normalized `data_tbl_creature.name` before curated aliases and parses both numeric and color-word qualities (`cam = 2.5`, `tím = 1.9`, `xanh dương/lam = 1.5`, `xanh = 1.4`, `lục = 1.3`). `buildSuperPetChoices()` excludes `TBL_MAP_CREATURE` & `TBL_NPC_CREATURE` and limits `6050` to uncovered `show_able = 1` special pets. For creatures added after the embedded SWF (`tid > 2330`, e.g., `2331 Kim Lan Tinh Trạch`), `sendOnAddPetSafe` preloads `GameData.d[12][tid]` via `onSay` (`type: 12`) + `gdc(12, tid)` sync before sending `onAddPet` so `PetManagerPanel.onAddPet` never hits `TypeError #1009`.
- **Full Pet Materials/Special Skills (`sid=67`), Foreign Item Translation & Gift Box Awards (`FIX_11`):** `scripts/gen_test_gold_shop/main.go` now protects and routes all `type = 550, use_type = 2` special pet skill items (`6859`, `2793`, `5945`, `7325`, etc.), pet skill book boxes (`3239`, `6831`), and pet upgrade/evolution/aptitude materials into `sid = 67` (`691` items; `4,860` total Gold Shop slots). `supabase/seeds/zz_vi_shop_item_fixes.sql` translates all 55 remaining foreign/mojibake items (`0` foreign items left). `zz_flash_asset_compat.sql` + `SWFSafeSkillID` + `PreloadCreatureTemplates` resolve `2331` & `7059..7080` `#1009`/404 crashes.
- **Accurate Gift Box Loot Tables & Category Choose-One Resolver (`FIX_12`):** Replaced `zz_generic_gift_box_awards.sql` with `supabase/seeds/zz_gift_box_loot_accurate.sql` (`60,041` `data_tbl_item_award` rows for `2,710` boxes) sourced from `data.data_tbl_plan` (`846` -> `3-25`, `847`/`4837` -> `3-35`, `192..194` -> `3-19`, `6` -> `3-23`), explicit bundle `guaranteed: true` parsing, and strict theme-matched pools (zero unrelated `Thăng Tinh Thạch`/`Thuốc Pet` leakage). `giftBoxEffectHandler` now excludes random/multi-bundle packs and resolves category choose-one boxes (`3239` -> `3-631` 11 Super Pet Skill books, `6831` -> `3-5417` 6 Basic Pet Skill books, `Tẩy Tủy Đan`, `Bảo Thạch`, `Bí Điển`, `Ma Tâm`, `Cánh`, etc.), with `SelMultiItemByIdx` handling `TableType == 19` as `ItemTypeEquipment`.
- **Special Items, Timed Fashion, UI Array & FindBack (`FIX_13`):** `zz_vi_shop_item_fixes.sql` eliminates all remaining CJK/mojibake items (`0` across `6,568`). `gen_gift_box_awards` + `effect_special_items.go` + `effect_scroll.go` handle timed fashion (`4601` -> `1969/1970`, `5324` -> `2059`, `5334` -> `2069`), title medals (`5349` -> `GrantTitle(362)`), `Ma Tâm` (`monsterHeartGranter.AddHeartToBag` + `updateMonsterHeartPanel`), `Mảnh Dũng Khí` (`CurrencyWarSprite = 229`), `Mảnh vỡ Festival` (`onSystemSay`), and `Sách Mật Đạo` (`teleport_map_id = 140106`). `deco_suit.go` returns `[]interface{}` for `SuitProp`/`ActArr`/`LinkProp` (fixes `#1034`), `activity/findback.go` implements all 8 `FindBackPanel` RPCs, and `scripts/export_items_excel` exports `docs/Bao_Cao_Vat_Pham_Va_Tui_Qua.xlsx`.
- **Excel Gift Box Cross-Check & Sync (`FIX_14`):** `scripts/sync_excel_gift_boxes` audits and converts `docs/Bao_Cao_Vat_Pham_Va_Tui_Qua.xlsx` (`Tui_Qua_Va_Phan_Thuong`, `212` boxes `ID <= 1474`) into `supabase/seeds/zz_excel_gift_boxes_override.sql` (`3,731` rows, preserving all `2,539` boxes `ID > 1474`). Added `BasicCurrencyMoneyBind` (`3` -> `moneyBind`) and `BasicCurrencyGoldBind` (`4` -> `goldBind`) in `currency_keys.go`, `filterAwardsByClass` (`payload.class_id`) in `effect_award.go`, `-include` in `gen_test_gold_shop` (`4,893` slots, all `212` boxes in Gold Shop), and re-exported `Bao_Cao_Vat_Pham_Va_Tui_Qua.xlsx` (`56,319` award rows).
- **Complete Box/Medal Sync, Choose Mode, Portuguese Cleanup & MonsterHeart `#1009` (`FIX_15`):** `scripts/gen_fix15_boxes` generates `supabase/seeds/zz_fix15_complete_boxes_and_medals.sql` (`1,466` rows across `709` boxes, replacing `132` wrongly-typed medals with `type=33` and bringing `data_tbl_item_award` to `3,315` boxes / `55,662` rows without overwriting the `212` Excel-audited boxes). `awardEffectHandler` supports `payload.choose = true` (`MultiItemPanel`), `effect_special_items.go` handles class promotion certs and `Hình Ảnh Bất Ly` (`1311, 2810`), `zz_vi_localization_cleanup.sql` removes all Portuguese strings, and `monsterheart.State` initializes/clamps `HeartBoxLev` to `1..6` while `use.go` avoids pushing `updateMonsterHeartPanel` when the panel is closed.
- **Shop Mocks Replaced & All `23` `xmlPet` Slots Restored (`FIX_20`):** `gamedata.GetCredit` + `application/shop/{service,types}.go` + `handlers/shop/purchase.go` replace the 4 former mock methods (`SellItem`, `ExchangeItem` using item templates from `data_tbl_credit`, `GetUpdateLimit`, `GetShopAwardStr`). `scripts/gen_test_gold_shop/main.go` + `supabase/seeds/zz_test_gold_shop.sql` restore all `23` original `GameIntroPanel.xmlPet` slots (`id < 2000000, sid = 67, st = 0`, including the 9 formerly hidden IDs `1178, 1310, 1326, 1398, 1529, 1532, 1877, 2019, 2085`) and remove their `>= 2000000` duplicates.
- **VIP Shop Per-Player Lock & Deduct-Before-Record (`FIX_21`):** `shopService.BuyVIPShopItem` dùng `vipBuyLocks` (`sync.Map`) tránh double-buy race, trừ vàng và giao đồ + `charRepo.Update` xong trước khi gọi `RecordPurchase` (có rollback vàng/đồ nếu lưu `char` thất bại), không còn mất slot mua khi giao dịch lỗi.
- **H5 `onShopTables` Push, Tab Đặc Biệt `st=1..4` & `GetLimitTimeShop` (`FIX_23`):**
  - H5 `ShopCatalog.ingest()` không đọc `shop.xml`/`shop_slot.xml` mà chỉ nạp từ `onShopTables` (còn `onGetShopConfig` chỉ patch slot đã tồn tại). `auth/login_callbacks.go` (trước `onChooseCharactor`) và `handlers/shop/config.go` (`GetShopConfig`) phải đẩy `onShopTables` (`appshop.BuildShopTablesPayload` dùng `GetAllShops`/`GetAllShopSlots`, lọc bỏ slot `st=5` trong 8 tab Shop Vàng) **riêng cho kết nối WebSocket (`IsWebSocket()`)**.
  - `supabase/seeds/zzz_fix23_shop_tabs_and_security.sql` phân bổ mỗi tab Shop Vàng `2` mục `st=1` (Hot), `2` mục `st=2, sale=1` (Giảm giá), `1` mục `st=3, amount=99` (Giới hạn), `2` mục `st=4` (Mới); đồng bộ `frontend/h5/data/shop.xml` (`121`) + `shop_slot.xml` (`7,091`) qua `scripts/sync_h5_xml`.
  - `GetLimitTimeShop` (`limit_exchange.go`) dùng `gametime.Now()` (ICT), trả `"tid": int(slot.Type)` (`19`/`29`), Unix **seconds** cho `startTime`/`endTime` và sắp xếp ổn định; `BuySystemItemMulti` ép `Gt==1` → `Gold` và `slot.Type==19` → `ItemTypeEquipment`; các nhánh `ExchangeAwardToGoldBind`/`BuySpecialGoldItem`/`PMJewelExchange`/`PMCertExchange` có cap số lượng, rollback và giờ ICT.

## Admin Tab 7 Shop Open/Close & Timed Sale Pricing (`FEAT_14`, 2026-12-18)

- Migration `supabase/migrations/20261218140000_admin_shop_management_and_channel_defaults.sql` adds `data_tbl_shop.is_enabled`, `data_tbl_shop_slot.{is_enabled,sale_price,sale_start_at,sale_end_at}`, `data_tbl_credit.{sale_price,sale_start_at,sale_end_at}`, plus `data.scan_all_shops()`.
- Shared helpers in `internal/application/shop/pricing.go` (`ShopIsEnabled`, `SlotIsEnabled`, `IsSaleActive`, `EffectiveSlotComponents`, `EffectiveSlotPrice`, `EffectiveCreditCost`) govern catalog filtering, pricing calculation, purchase rejection (`ErrShopClosed`/`ErrShopSlotDisabled` -> safe Vietnamese `onSystemMidMsgOrNote` + Responder without `#1069`), and NPC shop opening guards (`handlers/npc/shop_routing.go`).
- Strict currency separation (`BasicCurrencyGold = 1` vs `CurrencyArenaPoint = 1`) is preserved across DB slots, Go pricing/deduction, and Dashboard Shop Slot editor.
- Test Sandbox Gold Shop slot prices remain preserved untouched.

## Purchases Go By Shop Slot Id Only (`FIX_91B`)

- `resolveSystemShopSlot` accepts a `data.data_tbl_shop_slot` id and nothing else. It used to fall back to an item or equipment template id, so 881 items with a template silver price could be bought without being on sale. Flash and H5 always send the slot id.
- `npcSlotTemplateSilver` (`internal/application/shop/resolve.go`) is the only template price left: a slot with `sid > 0` and no gold, silver, points or special currency sells at the item template silver price. The NPC potion, grocery, food and skill-book shops depend on it. Point slots (shop `70`), slots with `sid = 0` and items with a template gold price are refused by `BuyItem`.
- `BuySpecialGoldItem` needs an explicit price from the server. It no longer defaults to 10 gold.
- `buyTreasureItemSer(idx, tid, iid)` must match the Treasure Bowl offer at `idx` (`phase6events.Service.TreasureOffer`, items `4724..4729`, 20 gold). The panel used to show "100 Điểm" (`p = 100`) while 10 gold was charged; `p` is now `0`, so it shows the 20 gold that is charged.
