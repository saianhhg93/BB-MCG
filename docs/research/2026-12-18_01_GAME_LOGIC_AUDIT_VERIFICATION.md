# Báo Cáo Đối Chiếu Thực Tế `GAME_LOGIC_AUDIT.md` (Bước 0 — Verify-First)

> **Ngày đối chiếu:** 2026-12-18  
> **Nguồn đối chiếu:** [`docs/reports/GAME_LOGIC_AUDIT.md`](file:///d:/MCG/docs/reports/GAME_LOGIC_AUDIT.md) so với mã nguồn Go (`cmd/`, `internal/`), SQL migrations/seeds (`supabase/`), cấu hình Docker (`docker/`), Dashboard (`dashboard/`) và dữ liệu XML/JS client (`frontend/h5/`, `docs/client/`).  
> **Mục tiêu:** Xác nhận thực trạng từng hạng mục trước khi triển khai 5 đợt sửa lỗi (`FIX_18` → `FIX_22`).

---

## 1. Tổng hợp kết quả phân loại

| Nhóm trong `GAME_LOGIC_AUDIT.md` | Tổng số mục | `CONFIRMED` | `PARTIAL` | `ALREADY_FIXED` | `FALSE_POSITIVE` |
|---|---:|---:|---:|---:|---:|
| Mục đã xác minh an toàn (`Verified OK`) | 5 | 0 | 0 | 5 | 0 |
| Bảng 1: Lỗi logic nghiêm trọng (P0 / P1 / P2) | 21 | 20 | 1 | 0 | 0 |
| Bảng 2: Sự kiện & tính năng chưa hoạt động / còn stub | 15 | 13 | 2 | 0 | 0 |
| Bảng 3: Pet / Skill bị lỗi hoặc thiếu dữ liệu | 12 | 12 | 0 | 0 | 0 |
| **Tổng cộng** | **53** | **45** | **3** | **5** | **0** |

> **Lưu ý:** Trong danh sách tổng hợp còn ghi nhận `Heiyaoshi` (`activateHeiyaoshiPoint`) là `PARTIAL` ngoài bảng chính: tính năng đã hoạt động thực tế, chỉ còn thứ tự persist chưa atomic.

---

## 2. Xác minh 5 bất biến `Verified OK` (Bắt buộc giữ nguyên)

| # | Bất biến trong `GAME_LOGIC_AUDIT.md` | Kết quả | Bằng chứng kiểm tra thực tế |
|---|---|---|---|
| V1 | Phân tách `BasicCurrencyGold (1)` vs `CurrencyArenaPoint (1)` | `ALREADY_FIXED` | Toàn bộ `DeductBasicCurrency`/`AddBasicCurrency` dùng đúng loại tiền cơ bản (`Gold=1`); `CurrencyArenaPoint=1` chỉ dùng qua `DeductCurrency`/`AddCurrency`. |
| V2 | Bảo mật `/voice/` | `ALREADY_FIXED` | `internal/infrastructure/adminhttp/voice.go:18-57` & `internal/application/voice/service.go:90-101` lọc regex 32-hex `[0-9a-f]{32}` và đọc từ `player.voice_messages`. |
| V3 | Công thức tư chất `/1000` & `Life` | `ALREADY_FIXED` | `internal/domain/stats/profile.go:80-84` dùng `float64`, giữ chuẩn tách biệt HP quái (`3500/10000`) và `Life` pet. |
| V4 | Skill Gem `"data": stoneSealData` cho H5 | `ALREADY_FIXED` | `internal/application/skillgem/service.go:338-372` trả `"data": stoneSealData` khớp `onGemAnswer` ở H5 (nhưng thiếu `"on"` & gói xóa sách — xem Bảng 3). |
| V5 | Toàn vẹn `zz_excel_gift_boxes_override.sql` & `zz_fix15_complete_boxes_and_medals.sql` | `ALREADY_FIXED` | Không phát hiện sai tham chiếu item/pet/title trong 2 file seed này. |

---

## 3. Đối chiếu Bảng 1: Lỗi logic nghiêm trọng / bất hợp lý (21 mục)

| # | Mức | Hạng mục (rút gọn) | Kết quả | Đợt | Bằng chứng thực tế (`file:line`) |
|---|---|---|---|---|---|
| 1.1 | P0 | 6 RPC đăng ký trùng (`backlog_panels.go`, `dispatcher.go`, `handler_test.go`) | `CONFIRMED` | `FIX_20` | `backlog_panels.go:219-236` ghi đè `stoneSealGetData`/`initPRSPanel` cuối `main.go`; `onlinecompat/handler_test.go:34` dùng `filepath.Dir(".")`. |
| 1.2 | P0 | Bơm Gold/Silver vô hạn (`contribMoney`, `BuyItem`, `BuySystemItem`, `BuySystemItemMulti`) | `CONFIRMED` | `FIX_18` | `handlers/guild/updates.go:340-369` không chặn `silver < 0 \|\| gold < 0`; `shop/service.go:84-263,283-418,612` không chặn `amount <= 0` và thiếu kiểm tra overflow `int64`. |
| 1.3 | P0 | Con trỏ sống `PlayerCache`, mất tiền khi step sau lỗi, `AddGuild`, `BBGoldRelive` | `CONFIRMED` | `FIX_18` | `cached_character_repo.go:25-30` & `player_data.go:89-93` trả pointer sống; `send_combine_buy.go:66-100`, `mail/service.go:132-164`, `guild/membership.go:45-77` trừ tiền trước khi đủ điều kiện; `recovery.go:189` trừ `char.MoneyBind` thay vì `Gold`. |
| 1.4 | P0 | Lỗ hổng tách Transaction (`TakeMail`, `Trade`, `Auction`) | `CONFIRMED` | `FIX_18` | `mail/service.go:251-295` cập nhật DB trong `tx` nhưng cộng item qua cache ngoài `tx`; `trade/service.go:363-451` & `auction/service.go:170-360` không khóa/rollback khi step sau lỗi và bỏ qua lỗi `SendSystemMail`. |
| 1.5 | P0 | Khai thác tạo đồ & nhận thưởng vô hạn (`phase6events`, `floppass`, `pk`, `sth`, `maze`, `minigame`) | `CONFIRMED` | `FIX_18` | `wawa_anni.go`, `month_welfare.go`, `juhuasuan_manage_mjj.go`, `seasonal_events.go`, `treasure_card_frontline.go` tin `itemID`/`cost`/`win` từ client; `floppass/service.go:279-288` bỏ qua `paid`; `pk/room_service.go:260-268` cộng thưởng khi bật ready; `sth/board.go` thiếu `pendingStop`; `maze/service.go` & `minigame/*.go` thiếu `claimed`/daily cap. |
| 1.6 | P0 | `detectBossKills` & `dispatchScheduleBossKills` nhầm `schedule_boss.nid` với `creature.ID` | `CONFIRMED` | `FIX_19` | `combat/service.go:231-242,577-585` & `boss_loot.go:73-96` quét `enemy.EntityID`; `encounter.go:209-266` spawn Schedule Boss qua `map_creature` thành dummy Lv10 300 HP không có `BossCtx`. |
| 1.7 | P0 | `finalizeTimedOutBattle` dead code + lỗi vòng timeout + thiếu `battleService.Stop()` | `CONFIRMED` | `FIX_19` | `battle/service.go:217-337` không gọi `finalizeTimedOutBattle`, không re-arm deadline, gửi trùng `onBattlePlayList`, đảo `type`/`result`; `main.go:337` thiếu `defer battleService.Stop()`. |
| 1.8 | P0 | Disconnect trong party đóng băng hoặc xử thua cả nhóm | `CONFIRMED` | `FIX_19` | `main.go:438-448` gọi `ClearBattleDeadlines` bất kể `battleEnded`; `combat/service.go:346-366` kiểm `CountAlivePlayerCharacters() > 1` khiến party 2 người bị xử thua khi 1 người chết thoát game. |
| 1.9 | P0 | Mất dữ liệu dirty cache khi shutdown | `CONFIRMED` | `FIX_18` | `center/service.go:44-71` chỉ `close(stopChan)` không chờ `SaveAllDirty` hoàn tất; `rtmp/server.go:161-186` không drain `RemoveConnection`; `hotStates` chưa flush khi shutdown trước `defer Close()` DB/Redis. |
| 1.10 | P0 | Lỗ hổng bảo mật Admin HTTP nội bộ & WebSocket Origin | `CONFIRMED` | `FIX_18` | `adminhttp/server.go:234-249` phục vụ chung `0.0.0.0:8080` cho public WS/Voice & `/api/admin/*`; `4/5` route admin không kiểm auth; `gamedata_reload.go:23-27` fail-open khi secret rỗng; `dashboard/src/app/api/activities/route.ts:63-69` gửi broadcast không kèm secret; `ws_conn.go:38-84` không kiểm `Origin`. |
| 1.11 | P0 | Combat biến Buff thành đòn gây sát thương & cho dùng Skill bị động | `CONFIRMED` | `FIX_19` | `turn_executor.go:122-164,218-243` đưa skill `type=6` (Buff) vào `buildDamageActions`; `skill_adapter.go:137-156` cast cả `kind==2` (passive) và regex `x2` bắt nhầm. |
| 1.12 | P0 | Cộng vĩnh viễn skill chủ động & debuff kẻ địch vào chỉ số Pet | `CONFIRMED` | `FIX_19` | `pet/skill_books.go:151-166` gọi `AggregateSkillBonuses` trên toàn bộ `skill1..15` không lọc `Kind == 2`. |
| 1.13 | P0 | Xung đột thứ tự seed phá hỏng asset Pet `2331/2332` & Skill `7059..7080` | `CONFIRMED` | `FIX_19` | `zz_pet_skills_stats_sync.sql:7-8,3289-3290` chạy sau `zz_flash_asset_compat.sql` và bị `sync_pet_xml/main.go:114-115` xuất đè mã 4 chữ số `2292`/`7047`. |
| 1.14 | P1 | Sai chế độ Responder / Callback (`UpMedal`/`BreakMedal`, `ws_notify_rpcs.go`) | `CONFIRMED` | `FIX_20` | `medal/actions.go:70-109` push `onUpMedal`/`onBreakMedal` + trả `nil,nil`; `ws_notify_rpcs.go` chặn `_result` của 10 RPC Responder/Dual-mode. |
| 1.15 | P1 | `send_item.go` lệch 6 điểm so với `display_contract.go` | `CONFIRMED` | `FIX_20` | `adminhttp/send_item.go:323,649-707` khởi tạo `t1..t10 = 0`, ghi `color` string 1-based, thiếu `StarLevel`, bỏ qua `BuildClientItemDTO`. |
| 1.16 | P1 | Sai công thức & đơn vị Stats (Equip, WarSprite, MonsterHeart) | `CONFIRMED` | `FIX_20` | `equip_stats.go:350-478` nhầm `PropDebuffResist` & `FinalAdds[13]`; `statfeature/character.go:207-221` & `monster_heart_bonus.go:11-33` lệch scale `0..1` qua `NormalizeRatePropValue` và `int(...)` ở `encounter.go:61-68`. |
| 1.17 | P1 | `battleUpdateCmd` ping rỗng kích hoạt auto-attack mọi hiệp | `CONFIRMED` | `FIX_19` | `combat/commands.go:82-104,453-469` có fallback `:463-467` trả `true` ở mọi hiệp khi chưa có pending command. |
| 1.18 | P1 | Lỗi múi giờ hệ thống (UTC vs ICT `UTC+7`) ở 20 service | `CONFIRMED` | `FIX_21` | Chỉ `npc_time.go` & `shop/vip*.go` dùng `models.GameTimezone`; 20 service khác dùng `time.Now()`/`UTC()`. |
| 1.19 | P1 | Trạng thái RAM mất khi restart + Data Race + sai DTO (`sendCombineBuy`, `rewards.go`, `findback.go`, `worldboss`) | `PARTIAL` | `FIX_21` *(trừ `sendCombineBuy` & DTO check)* | `getTodayOnlineTime` có đọc/ghi bảng DB (`daily_act_service.go:86-99`), nhưng `rewardStates` tăng `StepIndex++` không khóa + lưu RAM; `sendCombineBuy`, `findBackStates`, `worldboss.progress` mất/kẹt khi restart hoặc qua ngày; `send_combine_buy.go:110` & `rewards.go:173` truyền raw `*Item`. |
| 1.20 | P1 | Mất ghi DB Pet, Data Race & lệch chỉ số Pet (UI ↔ Combat) | `CONFIRMED` | `FIX_20` | `cached_pet_repo.go:46-221` trả sớm ở `ClearFollowing`, ghi dưới `RLock`; `player_data.go:182-196` trả pointer `*pet.Pet` sống; `pet.go:206-285` bỏ qua `p.Apt*`; `combat/service.go:380-393` & `rewards.go:108-119` bỏ qua `EnrichPet` và không lưu HP/MP. |
| 1.21 | P2 | 8 lỗi mức trung bình/nhẹ (overkill `hHp`, `boss_daily`, `LoopBossSummon`, `phase5ItemAdapter`, `SelMultiItemByIdx`, `ActivatePSV`, admin `update_pet`, H5 media proxy) | `CONFIRMED` | `FIX_22` | Xác nhận từng điểm tại `turn_builder.go:138`, `boss_daily.go:118-135`, `loop_boss.go:79-85`, `main.go:1209-1215`, `item/use.go:463-539`, `pet/psv.go:78-91`, `player_action_pets.go:202`, `docker/nginx/rtmp.conf:204-221`. |

---

## 4. Đối chiếu Bảng 2: Sự kiện & tính năng chưa hoạt động / còn stub (15 mục)

| # | Tính năng / RPC | Kết quả | Đợt | Bằng chứng thực tế |
|---|---|---|---|---|
| 2.1 | 44 RPC trong `backlog_panels.go` | `CONFIRMED` | `FIX_20` | `handlers/activity/backlog_panels.go:35-355` trả `false`/`{}` hoặc ghi đè `stoneSealGetData`/`initPRSPanel`. |
| 2.2 | 4 RPC Shop Mock (`SellItem`, `ExchangeItem`, `GetUpdateLimit`, `GetShopAwardStr`) | `CONFIRMED` | `FIX_20` | `shop/service.go:444-509` trả giá trị hardcode `1234567`, `2001`, `{"1":2}`, `""`. |
| 2.3 | Thành Tựu (`Achievement`) | `CONFIRMED` | `FIX_22` | `data_tbl_achievement.sql` thiếu `reward_type/id/qty` (604 dòng `NULL`); `UpsertProgress` chưa nối hook; `OnLogin` rỗng. |
| 2.4 | Độ Năng Động Ngày (`DailyAct`) | `PARTIAL` | `FIX_22` | Task 29 (login) và `daily_act_service.go:86-99` (DB online row) đã chạy, nhưng 43 task còn lại chưa nối hook và `GetTodayOnlineSeconds` tính cả giờ offline. |
| 2.5 | Schedulers (`WorldBoss`, `BloodyBattle`, `MagicKing`, `Sunken`, `Auction` Expiry) | `CONFIRMED` | `FIX_21` | `main.go` chỉ chạy `scheduleboss.Scheduler`; 4 event thiếu ticker ICT; Sunken `:186` cho đi solo; BloodyBattle thiếu hook; Auction không tự hoàn đồ hết hạn. |
| 2.6 | NPC Sự kiện mùa, `Feast` & `data_tbl_activity` (ID 84–85) | `CONFIRMED` | `FIX_21` | `data_tbl_npc.sql` hết hạn & `npc_time.go:59` parse sai `\|12-20`; `TakeFeastGift` không check `Feast.At`; `data_tbl_activity` thiếu dòng `84/85`. |
| 2.7 | Trang bị Danh Hiệu (`SetActiveTitle`) | `CONFIRMED` | `FIX_22` | `title/service.go:122-204` chưa ghi `character_buffs` & chưa có `BonusProvider`; `data_tbl_title.sql` để `buff_id = NULL` (chỉ có cột `b`). |
| 2.8 | Hôn Nhân / Đám Cưới / Độ Thân Mật / Ly Hôn | `CONFIRMED` | `FIX_22` | `UseIntimacyItem` (`handlers/item/special.go:236-281`) xóa item không cộng thân mật; thiếu ly hôn, nâng nhẫn (`RingType=1`), giờ tiệc cưới, phu thê teleport. |
| 2.9 | Bang Hội (`Guild` skills, công trình & cột DB) | `CONFIRMED` | `FIX_22` | `upsert_guild_skill` (`20260514041806_batch3_social_functions.sql:185-188`) làm no-op; `GetGuildSkillData` trả `=1`; `FinishCreate` lưu RAM; thiếu quyền/trừ quỹ/cột DB. |
| 2.10 | Chiêm Tinh (`Astrology`) & Pháp Tinh (`MagicCrystal`) | `CONFIRMED` | `FIX_21` | `astrology/service.go:54-61` & `formulas.go:63` thiếu reset ngày & công thức 3–5; `magiccrystal/service.go:78-328` thiếu reset Chủ Nhật 24:00 và ghi crystal trước khi trừ tiền. |
| 2.11 | VIP Findback (`id=24`), VIP Cycle Keys & VIP Shop | `CONFIRMED` | `FIX_21` | `pm_operation.go:137-263` thiếu `case 24`; `operation.go:176-206` thiếu năm; `shop/vip.go:184-195` ghi đã mua trước khi trừ tiền. |
| 2.12 | Boss Ngày (`BossDaily`) & Nhiệm Vụ Vòng (`QuestLoop`) | `CONFIRMED` | `FIX_21` / `FIX_22` | `boss_daily_service.go:204-238` quên reset ngày & thiếu trần 16 lượt (`FIX_21`); `loop_completion.go:58-235` thiếu `createBoss` & thưởng mốc vòng (`FIX_22`). |
| 2.13 | Pet Guard & Pet PVE (`pet_ppve`) | `CONFIRMED` | `FIX_22` | `pet_guard.go:137-203` chặn `costType=1` & giới hạn cấp 5 (DB có 30); `ppve_service.go:152` auto-win không đánh thật & không đồng bộ `goldClgTime` SQL. |
| 2.14 | `phase4Stubs` (15 loại vật phẩm) & Mật Bảo (`MysteryTreasure`) | `PARTIAL` | `FIX_22` | `onGetMysBookData` đã chạy thật, nhưng `getMysTreBuffByKind`/`SimpleData` (`mysterytreasure/actions.go:132-173`) trả `{}` và `resolve.go`/`exchange.go` dùng tỉ lệ `1:1`; `item/service.go:158-177` chưa xử lý `515/517/525`. |
| 2.15 | Khác (`Tutor`, `Ranking`, `Star`, `StarInstance`, `Trade Pet`, `GiftCode`, `Login cData`) | `CONFIRMED` | `FIX_22` | Đúng tại `npc_func_other.go:390`, `rank_get.go:38-80`, `star/service.go:226`, `trade/service.go:286`, `phase5_stub_misc.go:124`, `login_cdata_blobs.go:133,245`. |

---

## 5. Đối chiếu Bảng 3: Danh sách Pet / Skill bị lỗi hoặc thiếu dữ liệu (12 mục)

| # | Pet / Skill / Hệ thống | Kết quả | Đợt | Bằng chứng thực tế |
|---|---|---|---|---|
| 3.1 | Pet `2331` & `2332` hỏng `icon_code`/`res_code` (`=2292`) & bypass preload | `CONFIRMED` | `FIX_19` / `FIX_20` | `zz_pet_skills_stats_sync.sql:3289` ghi đè thành `2292` (`FIX_19`); `combat/battle.go:457`, `quest/lifecycle.go:323`, `item/use.go:143,408` bypass helper preload/skip WS (`FIX_20`). |
| 3.2 | 19 Skill `7059..7080` & `72005` hỏng `icon_code=7047` + bypass `SWFSafeSkillID` | `CONFIRMED` | `FIX_19` / `FIX_20` | `zz_pet_skills_stats_sync.sql:7-8,3290` (`FIX_19`); `pet.go:507,724` & `fusion.go:212` (`FIX_20`). |
| 3.3 | Pet `1254` (`Chim Ưng`, `creature_handbook id=65`) có `skill_id1=5916` mồ côi | `CONFIRMED` | `FIX_20` | `5916` không có trong `data_tbl_skill` / `skill.xml`. |
| 3.4 | Túi Kim Ngưu (`1169,1178,1806`), Nấm Yêu (`1444`), Dê Con (`2087,2088`) | `CONFIRMED` | `FIX_19` | `pet_gift_catalog.go:129-133` để `bestExact` che mất `curatedPetAliasTargetIDs`, ra boss `455`/mob `331`/`565`. |
| 3.5 | 9 item `xmlPet` (`sid=67`) bị ẩn (`st=5`) & sai slot `>= 2000000` | `CONFIRMED` | `FIX_20` | `scripts/gen_test_gold_shop/main.go:43-48` & `supabase/seeds/zz_test_gold_shop.sql:5-20` thiếu 9 ID từ 23 slot gốc. |
| 3.6 | 12 Skill thiếu trong `frontend/h5/data/skill.xml` (`3391,3392,3427,3428,3430..3437`) | `CONFIRMED` | `FIX_20` | Có trong `data_tbl_skill.sql` (4,934) nhưng thiếu trong `frontend/h5/data/skill.xml` (4,922). |
| 3.7 | 4 Skill lỗi `buff_id` mồ côi (`3155`, `5973`, `5977`, `3741`) | `CONFIRMED` | `FIX_20` | `buff_id` `664/2479/2480/1101` không tồn tại trong `data_tbl_buff` / `buff.xml`. |
| 3.8 | 19 dòng mồ côi trong `data_tbl_creature_skill` | `CONFIRMED` | `FIX_20` | 16 dòng `cid` không tồn tại + 3 dòng `sid` (`152→2654`, `169→2602`, `231→2345`). |
| 3.9 | 22 Skill Pet `icon_code = 0` | `CONFIRMED` | `FIX_20` | Các skill gồm `3158, 3783, 3789..3792, 3795, 4827, 4894, 4896, 5400, 5466..5469, 5730, 5880, 6008, 6041, 6045, 60723, 60724` có `icon_code = 0`. |
| 3.10 | 124 Skill chủ động có `buff_id`, 1,039 passive (`kind=2`), 976+ Buff (`type=6`), regex parse | `CONFIRMED` | `FIX_19` | `skill_books.go`, `turn_executor.go`, `skill_adapter.go` đều xác nhận đúng. |
| 3.11 | Hệ thống Skill Gem thiếu `"on": true`, thiếu gói xóa sách túi, chưa nối combat | `CONFIRMED` | `FIX_20` | `skillgem/service.go:167-169,330-334` thiếu `"on"`; `handlers/skillgem/handler.go:94-113` thiếu `onDelCharactorSlot`/`onUpChaSlotStackNum`. |
| 3.12 | Pet có ngoặc (`bracketSegmentPattern`), màu `"cấm"` vs `"cam"`, `isPetItem` thiếu `type=506`, 27 quái `2340..2366` | `CONFIRMED` | `FIX_20` | Xác nhận tại `pet_bags.go:229`, `pet_gift_catalog.go:395`, `bag.go:376`. |
