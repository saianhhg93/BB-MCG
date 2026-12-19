# Kế Hoạch Sửa Lỗi Tổng Thể Theo `GAME_LOGIC_AUDIT.md` (`FIX_18` → `FIX_22`)

> **Ngày khởi tạo:** 2026-12-18  
> **Căn cứ:** [`docs/reports/GAME_LOGIC_AUDIT.md`](file:///d:/MCG/docs/reports/GAME_LOGIC_AUDIT.md) và [`docs/research/2026-12-18_01_GAME_LOGIC_AUDIT_VERIFICATION.md`](file:///d:/MCG/docs/research/2026-12-18_01_GAME_LOGIC_AUDIT_VERIFICATION.md)  
> **Nguyên tắc bất biến:**
> - Giữ nguyên cơ chế write-behind của `CachedCharacterRepository.Update()` (không ghi thẳng DB ở mọi lượt cập nhật).
> - Giữ nguyên 5 mục `Verified OK` (`BasicCurrencyGold=1` vs `CurrencyArenaPoint=1`, `/voice/` 32-hex, tư chất `/1000` `float64`, `"data": stoneSealData`, `zz_excel_gift_boxes_override.sql` + `zz_fix15_complete_boxes_and_medals.sql`).
> - Không sửa `docs/client/*.as`; không viết inline comment trong `.go`; build bắt buộc `GOARCH=amd64 go build -o bin/gameserver.exe ./cmd/gameserver`; không `git push`.

---

## Bảng theo dõi tổng thể 5 Đợt

| Đợt | Tên đợt | Trạng thái | Local Commit | Hồ sơ xuất ra | Ghi chú |
|---|---|---|---|---|---|
| **Đợt 1 (`FIX_18`)** | P0 Bảo mật, Chống Dupe & Chống Mất Dữ Liệu | `[x]` Đã hoàn thành & Verify | `a33e5df` | `docs/FIX_18_SECURITY_ANTI_DUPE_AND_SHUTDOWN.md`, `logs/build_test_fix18_20261218.log` | Dừng chờ duyệt trước Đợt 2 |
| **Đợt 2 (`FIX_19`)** | P0 Combat, World Boss & Pet/Skill Cốt Lõi | `[x]` Đã hoàn thành & Verify | `83498a7` | `docs/FIX_19_COMBAT_WORLDBOSS_AND_PET_SKILLS.md`, `logs/build_test_fix19_20261218.log` | Seed `zzz_flash_asset_compat`, `turn_executor`, `detectBossKills`, `finalizeTimedOutBattle` |
| **Đợt 3 (`FIX_20`)** | P1 Protocol Parity Flash/H5, Dispatcher, Cache Pet & Stats | `[x]` Đã hoàn thành & Verify | `ea27e84` | `docs/FIX_20_PROTOCOL_PARITY_PET_CACHE_AND_STATS.md`, `logs/build_test_fix20_20261218.log` | 7 duplicate RPC + 43 stub `backlog_panels`, `ws_notify_rpcs`, `send_item`, `CachedPetRepository`, Skill Gem `"on"`, H5 XML (`4934` skills), `23` `xmlPet` |
| **Đợt 4 (`FIX_21`)** | P1/P2 Múi giờ ICT, Persistence RAM-only & Schedulers | `[x]` Đã hoàn thành & Verify | `25c6e44` | `docs/FIX_21_ICT_TIMEZONE_PERSISTENCE_AND_SCHEDULERS.md`, `logs/build_test_fix21_20261218.log` | `pkg/gametime` ICT, persist `sendCombineBuy`/`rewardStates`/`findBackStates`, schedulers, seed `84/85` (`supabase db diff` `[x]` `FIX_34`) |
| **Đợt 5 (`FIX_22`)** | P2 Hoàn thiện Tính năng Mở rộng & Lỗi nhẹ | `[x]` Đã hoàn thành (`2` `[~]`) | `aeb45ba` | `docs/FIX_22_EXTENDED_FEATURES_AND_P2_POLISH.md`, `logs/build_test_fix22_20261218.log` | Achievement, DailyAct, Title, Guild, Marriage, Pet Guard/PVE, QuestLoop, `phase4Stubs`, MysteryTreasure, GiftCode, Ranking, Tutor, Star/Instance, Trade Pet, Heiyaoshi, `1.21` |
| **Hậu-Plan (`FIX_23`)** | Sửa trống Shop (Flash + H5) & Tái kiểm toán toàn server | `[x]` Đã hoàn thành & Verify | `HEAD` (xem `git log`) | `docs/research/2026-12-18_02_POST_FIX_SERVER_AND_SHOP_AUDIT.md`, `docs/FIX_23_SHOP_EMPTY_AND_REAUDIT_FIXES.md`, `logs/build_test_fix23_20261218.log` | `onShopTables` WS, DB `st=1..4` & RLS, XML `shop_slot`, `GetLimitTimeShop` (`tid`/Unix-sec), 10 nhóm lỗi tái kiểm toán |

---

## Chi tiết từng đợt

### Đợt 1 — `FIX_18`: P0 Bảo mật, Chống Dupe & Chống Mất Dữ Liệu `[x]`
1. `[x]` **1.1 Tách cổng Admin HTTP & bảo mật WebSocket:** Tách Admin mux (`:8081`) khỏi Public WS/Voice (`:8080`); bọc auth **fail-closed** cho toàn bộ 5 route `/api/admin/*` (từ chối secret rỗng hoặc `"admin"` ở production); thêm `ReadHeaderTimeout`; kiểm tra `Origin` allowlist ở WS upgrade; cập nhật `docker-compose.yml` và thêm header auth ở `dashboard/src/app/api/activities/route.ts`.
2. `[x]` **1.2 Chặn số âm/overflow & sửa live-pointer `PlayerCache`:** Chặn `<= 0` & tràn `int64` ở `contribMoney` và `Shop`; tạo `Character.Clone()` và clone ở `PlayerData.GetCharacter()`/`SetCharacter()` (vẫn giữ write-behind); pre-check & rollback ở `Shop`, `send_combine_buy`, `AddGuild`; sửa `BBGoldRelive` trừ `Gold`.
3. `[x]` **1.3 An toàn giao dịch (`Mail`, `Auction`, `Trade`):** Pre-check đủ slot túi ở `TakeMail` + rollback split-stack khi lỗi; rollback khi `CreateAuction`/`Buyout`/`CancelAuction` thất bại + kiểm tra lỗi `SendSystemMail`; bọc `executeTrade` bằng per-character lock + rollback.
4. `[x]` **1.4 Graceful shutdown hoàn chỉnh:** Drain RTMP connections + gọi `RemoveConnection` đồng bộ (`LoadAndDelete`) -> tắt `adminServer` -> `FlushAndStopAllHotStates` -> `centerService.Stop()` chặn đợi `SaveAllDirty` hoàn tất trước khi đóng Redis/Postgres.
5. `[x]` **1.5 Vá exploit Events & Minigames:** Chặn tin tưởng `itemID`/`cost`/`goldCost`/`win` từ client và thiếu `paid`/`claimed`/`pendingStop` ở `phase6events`, `floppass.Reborn`, `pk/room_service`, `sth`, `maze`, `minigame`.

### Đợt 2 — `FIX_19`: P0 Combat, World Boss & Pet/Skill Cốt Lõi `[x]`
- `[x]` Sửa `scripts/sync_pet_xml/main.go`, `zz_pet_skills_stats_sync.sql`, đổi `zz_flash_asset_compat.sql` -> `zzz_flash_asset_compat.sql`; sửa `curatedPetAliasTargetIDs` (`pet_gift_catalog.go`, ưu tiên khi `Tier > 2`).
- `[x]` Sửa `turn_executor.go`, `turn_processor.go`, `npc_ai.go`, `skill_adapter.go`, `skill_books.go`.
- `[x]` Sửa `detectBossKills`, `dispatchScheduleBossKills`, nạp Schedule Boss từ `data_tbl_npc_creature` với `BossCtx` (`BuildNPCTemplatesForCharacter` cho solo & party).
- `[x]` Sửa `finalizeTimedOutBattle`, re-arm deadline, bỏ trùng `onBattlePlayList`, thêm `battleService.Stop()`, sửa `HandleCharacterDisconnect` party và `shouldAutoDefendEmptyPing`.

### Đợt 3 — `FIX_20`: P1 Protocol Parity Flash/H5, Dispatcher, Cache Pet & Stats `[x]`
- `[x]` Dọn 7 duplicate RPC + 43 stub `backlog_panels.go` + 4 mock `shop/service.go`; bật panic khi trùng RPC ở `dispatcher.go`; sửa `onlinecompat/handler_test.go`.
- `[x]` Sửa `UpMedal`/`BreakMedal`, gỡ 10 RPC khỏi `ws_notify_rpcs.go`, đồng bộ `adminhttp/send_item.go` với `display_contract.go`.
- `[x]` Chuẩn hóa Stats + `EnrichPet` + `CachedPetRepository` + Skill Gem `"on"` & xóa sách + helper `SendOnAddPet` preload + `SWFSafeSkillID` + `parseExactPetQuality` (`cấm` vs `cam`) + `isPetItem` (`506`) + `zz_test_gold_shop.sql` (23 slot) + `frontend/h5/data/{skill,creature_handbook,creature_skill}.xml(.gz)` & dọn seed mồ côi (`zzz_fix20_pet_skill_data_cleanup.sql`).

### Đợt 4 — `FIX_21`: P1/P2 Múi giờ ICT, Persistence RAM-only & Schedulers `[x]`
- `[x]` Tạo `pkg/gametime` (`UTC+7` ICT) & `GameTimezone = gametime.ICT` cho 35+ service/handler; persist `sendCombineBuy`, `rewardStates` (fix mutex + `BuildClientItemDTO`), `findBackStates`, `worldboss` theo ngày ICT (`EventDate`) & hydrate DB.
- `[x]` Reset ngày ICT + đủ `5` công thức `Astrology`, reset Chủ Nhật `24:00 ICT` + `persistWithRollback` ở `MagicCrystal`, khóa có năm VIP + `case 24`, cap `16` lượt & reset ở `BossDailyFinishByCard`, lock & deduct-before-record ở VIP Shop, sweeper `Auction` hết hạn (`5` phút).
- `[x]` Lifecycle Schedulers (`WorldBoss`, `BloodyBattle` + hook Map `110`, `MagicKing` + tổng kết hạng, `Sunken` team `3..5` + `Cleared` + timeout `120` phút, `events/lifecycle_scheduler.go`); `data_tbl_activity` ID `84/85` (`supabase/seeds/zzz_fix21_activity_84_85.sql`, đã capture trong `supabase/migrations/20261219163613_fix21_fix33_schema.sql` ở `FIX_34`), `Feast.At` & `npc_time.go` `|12-20`.

### Đợt 5 — `FIX_22`: P2 Hoàn thiện Tính năng Mở rộng & Lỗi nhẹ `[x]` (`[~]` 2 mục hạ tầng ngoài repo)
- `[x]` SQL Schema/Functions & Backfill (`supabase/seeds/zzz_fix22_schema_and_data.sql` áp dụng lên `supabase-db`): `add_character_daily_act_online_seconds`, `upsert_guild_skill` (3 tham số) & `guilds.buildings`, `marriage` RPCs, `ppve_challenge_next_floor`, `list_character_rankings`, `transfer_character_pet`, `player.gift_codes` + `redeem_gift_code_v2`, backfill `47` `data.data_tbl_achievement`.
- `[x]` Nhóm A (`Title`, `DailyAct`, `Achievement`, `Guild`): `AddCharacterBonusProvider(titleService)`, `sessionStarts` + `OnDisconnect` + task `"33"`, `EventBus` listeners/emitters (`combat/battle`, `quest/lifecycle`, `item/{use,star}`), guild skill level & `buildings` JSONB.
- `[x]` Nhóm B (`QuestLoop`, `Marriage`, `Pet Guard`, `Pet PVE`, `phase4Stubs`, `MysteryTreasure`/`Exchange`): `14001..14012` + integer round EXP scaling, `getCoupleRank` & `UseIntimacyItem`, `PetGuard` lv30/`costType=1`, `PPVE` pet power + 20/ngày cap, `515/517/525` + `TBL_RECYCLING` + `onAddMoney`/`onDelCharactorSlot`.
- `[x]` Nhóm C (`Tutor`, `Ranking`, `Star`/`StarInstance`, `Trade Pet`, `GiftCode`, `Login cData`, `Heiyaoshi`): hoàn thiện toàn bộ + khóa per-char `Heiyaoshi` + rollback, `RemovePetWithoutDelete` giữ write-behind, `phase5ItemAdapter` + wiring đầy đủ trong `cmd/gameserver/main.go`.
- `[x]` Nhóm `1.21`: sửa `boss_daily`, `LoopBossSummon` (`v`/evict/clamp), `SelMultiItemByIdx` atomic lock+race test, `ActivatePSV`/`ChangePSVVisible` (`SID`/refund/cap), `adminhttp` `update_pet` (clamp + 3-arg `onUpdatePet`); giữ nguyên overkill `hHp` theo `BattleCreatureView.as:1363-1370`.
- `[~]` H5 media proxy fallback (`docker/nginx/rtmp.conf`): đã ưu tiên `/h5$uri` trước `/h5/media$uri`, nhưng tài nguyên media chưa gom cục bộ vẫn giữ fallback `@h5_assets_upstream` ngoài CDN.
- `[x]` Migration snapshot (`supabase db diff`): đã capture toàn bộ DDL `FIX_21`–`FIX_33` vào `supabase/migrations/20261219163613_fix21_fix33_schema.sql` (ở `FIX_34`) và đánh dấu `applied` trên compose DB qua `supabase migration repair`.

### Hậu-Plan — `FIX_23`: Sửa Trống Shop (Flash + H5) & Tái Kiểm Toán Toàn Server `[x]`
- `[x]` DB & H5 XML Shop: `supabase/seeds/zzz_fix23_shop_tabs_and_security.sql` bổ sung tab đặc biệt `st=1..4` (`16/16/8/16`) trên 8 tab Shop Vàng, giữ `71` VIP `sid=99` & `255` `credit`; `scripts/sync_h5_xml` xuất `shop.xml*` (`121`) và `shop_slot.xml*` (`7,091`).
- `[x]` Go Shop & `onShopTables` WS: `gamedata.GetAllShops`/`GetAllShopSlots`, `appshop.BuildShopTablesPayload`, đẩy `onShopTables` chỉ cho WS ở `login_callbacks.go` & `shop/config.go`; sửa `GetLimitTimeShop` (`tid`, Unix-sec ICT, sort); siết `BuySystemItemMulti`, `BuyVIPShopItem` rollback, `ExchangeAwardToGoldBind`/`BuySpecialGoldItem`/`PMJewelExchange`/`PMCertExchange`.
- `[x]` Tái kiểm toán server & bảo mật DB: sửa `TakeNewGift` `claiming`, `TakeSPGift` ICT persistence, `worldboss` lock/bounds/award order, `CanEnterWbMap` IDOR, `DXDGetIn`/`DotaGetPanelData`/`BossDailyFinishByCard`, `Trade`/`ClaimPetExp` `EnrichPet`, `DeleteMail` rollback, `MagicEstate` ICT, gỡ `"hp"` `ws_notify_rpcs.go`, bật RLS `player.gift_codes` + thu hồi quyền `PUBLIC`/`anon`/`authenticated` cho `11` function `FIX_22`.
