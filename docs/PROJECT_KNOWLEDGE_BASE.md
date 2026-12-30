# MCGame Server - Project Knowledge Base

This file is an **index** of per-feature memory documents under `docs/memory/`. Each linked file is the authoritative source for that feature. When new learnings are merged, update or create the matching `docs/memory/<feature>.md` file — never edit this index to hold new content. Add a new bullet here only when you create a brand-new memory file.

> Last reorganized: 2026-05-03 (knowledge base split per feature); index verified & synced: 2026-12-18 (through FIX_26 / FEAT_14).

## Game-Data Tables (full reference)

- [Game-Data Table Index](database/INDEX.md) — master index of **all 133 tables** in `docs/database/game_data/`, grouped by category, each linking to a per-table doc in `docs/database/details/<TBL>.md` documenting every key/column (type + function). Recovered from the Flash client (`docs/client/`) + JSON dumps. Gold-standard format: [TBL_MAP](database/details/TBL_MAP.md). The per-feature bullets below link individual table docs where relevant.
- [Vietnamese Data & Asset Deep Sync](memory/vietnamese-data-sync.md) — `fetch_vi_xml.go` / `import_vi_xml.go` full UPSERT pipeline from `mcgame.beyonderluu.com`, `z_vietnamese_deep_sync.sql` seed ordering, and Vietnamese priority rules.

## Architecture & Protocol

- [Architecture & Protocol](memory/architecture-protocol.md) — RTMP/AMF0, channel isolation, creature hierarchy, RTMPE v6 fixes.
- [Login & Auth Flow](memory/login-auth-flow.md) — deployment modes, connection handling, character list, chooseCharactor, force-login, dual-device, kick, secondary password; Flash & H5 case-insensitive ID/Email login (`FIX_25`).
- [Handler Package Structure](memory/handler-package-structure.md) — feature directory layout under `internal/presentation/rtmp/handlers/`.
- [Application Services](memory/application-services.md) — full list of `internal/application/*` services and responsibilities.
- [RPC Reference](memory/rpc-reference.md) — rate limits, settings RPC, pet element payloads.
- [Online RPC Compatibility](memory/online-rpc-compat.md) — `onlinecompat` & `stub` now at **`0` remaining RPCs** after completing `FEAT_03`–`FEAT_08C` (all 415 compat/stub RPCs migrated to real server-side handlers, enforced by `handler_test.go`).
- [JSON Naming Convention](memory/json-naming.md) — camelCase rules for Flash compatibility.
- [Docker & Nginx Edge Infrastructure](memory/docker-nginx-infra.md) — compose log rotation, stdout logging, Nginx CORS/cache headers, Windows `bin\game.exe` lifecycle.
- [RTMP Bugfixes, Secondary Password Security & Launcher](memory/rtmp-bugfixes-security.md) — F4 secondary password hardening, 4 RTMP callback/wireID fixes, `GOARCH=amd64` host build note, and `cmd/launcher`.
- [Player Portal & Vietnamese Admin Dashboard](memory/portal-and-vi-dashboard.md) — `verify_account_password` RPC, `/register` & `/change-password` Nginx proxy, `/dashboard/accounts`, and Vietnamese Dashboard shell.

## Battle, Combat & Skills

- [Battle & Combat System](memory/battle-combat.md) — turn flow, command handling, skill backend, animation effects, BattleService worker, damage formula, encounter balance, revive, solo-vs-pet, client protocol alignment.
- [Class Passive Skills](memory/class-passive-skills.md) — `FIX_63` (Batch 1 + 2 complete): 13 families / 112 single-class passive IDs, `code_name` dedup + active override, local prop `15`/`16`, `Q1–Q6` decisions, unified `debuffLandsOn` (*Thần Hựu* active), `3423` `+45%` chain, *Phát Hỷ Thuật*, `MaxComboChance = 0.30`, and pet passives.
- [PvP / APVP Gating](memory/pvp-apvp.md) — minimap PK toggle, PVPStartClient, target opt-in, 25s deadline.
- [PvE, Boss, PvP, Sunken & Magic King](memory/pve-boss-pvp-sunken-magicking.md) — `FEAT_07` 85 RPCs (`BloodBag ep`, World Boss, Bloody Battle scalar score, Dota/Trials/NineFloor/HMT/DXD/Watch, 3v3 PVP Room, Cross PK, Cross Contention linked-list DTO, Sunken City `{f, e}`, Magic King `pos=10` swap & F02 currency sources); `FIX_21` ICT event schedulers (`WorldBoss`, `BloodyBattle`, `MagicKing`, `Sunken`), `FIX_24` `canEnterWbMap` (`onSceneEnter` + `initWbView`), and `FIX_26` HMT 10-min block rooms & Trials `trialsPanelInit`/`onSceneEnter`.
- [Cross-Server Battle Flow](memory/cross-server-battle.md) — original-server vs battle-server routing.
- [Movement & Position](memory/movement-position.md) — udcp speed validation.
- [Group / Party System](memory/group-party.md) — invite/join/leave, leader transfer, AFK, transport follow-through, mList rules.

## Items, Equipment & Crafting

- [TBL_ITEM_TEMPLATE](database/details/TBL_ITEM_TEMPLATE.md) — 6468-row item catalog: type/kind/bindType/useType/propType/i1-i3/n1-n3 crafting pairs, jewel upgrade chains, duration field `t` semantics.
- [TBL_ITEM_INSTANCE](database/details/TBL_ITEM_INSTANCE.md) — runtime item-in-bag instances (empty static export); instance fields confirmed from AS client (tid, t expiry, color, binded, f, sid, stackNum, slotData short fields).
- [TBL_RECYCLING](database/details/TBL_RECYCLING.md) — Mystery Furnace recycle-value rules; type=1 rows keyed by itemId+color, type 2-18 rows are score-currency entries.
- [Item & Inventory System](memory/item-inventory.md) — item kinds, SID boundaries, flag fields, mixing, quality/prefix, display contract, item handler RPCs, potion healing, UseItem registry.
- [Equipment Tooltip Subsystems](memory/equipment-tooltip.md) — TipEquip, soul activation, stat bonuses, signature set, suit/jewels/sublimation/Ky Linh/pet stones, hole sockets, equip/unequip flow.
- [Equipment Modifications](memory/equipment-modifications.md) — change soul, change bind, disassemble (equResolve), star upgrade, change-level tier upgrade.
- [Crafting System](memory/crafting-system.md) — getMakeColor preview, quality tiers, custom material rates, prefix rules, maker signature, random elements, change-prefix, orange notice.
- [Bag/Bank Tab Routing](memory/bag-bank-tabs.md) — `moveItemToPage` for PAGE_TYPE_BAG / PAGE_TYPE_BANK.
- [Magic Weapon (Thần Khí)](memory/magic-weapon.md) — main + sub MW, slots 15-20, properties JSONB, stage tier, skills, two-phase reset, succinct, trans, resolve, repair.
- [HP/MP Bulk Recovery Targeting](memory/recovery-targeting.md) — fullHpRecoverByItem / fullMpRecoverByItem.
- [Economy, Mail, Auction & Bank/TempBag](memory/economy-mail-auction-bank.md) — `FEAT_03` real persistence & concurrency-safe logic for 35 RPCs (Mail 9, Auction 6, Bank/TempBag 5, Limited Shop/Exchange/Quiz 15).
- [Advanced Equipment & Stat Feature Bonuses](memory/equip-advanced-and-stat-bonuses.md) — `FEAT_04` Sublimation/Restrain/QiLing/ChongZhu (`8` RPCs), `bonus_ready=1` (`monster_heart`/`stone_seal`/`stars`), Deco Show (`5` RPCs), Monster Heart upgrades (`5` RPCs), and `soultrain`/`employe`/`prabuff` batch RPCs (`6` RPCs).
- [Wing & Feather System](memory/wing-and-feather.md) — `FEAT_05` Wing fusion/senior fusion, prefix/bind/hole/star upgrades, feather socketing/upgrade/mix, wing evolution, and dyeing (`19` RPCs).
- [PSV & Skill Gems](memory/psv-and-skill-gems.md) — `FEAT_05` Pet Special View (`activatePSV`/`changePSVVisible`), dynamic 66-book Skill Gems catalog (`skillGemInit`/`skillGemSet`/`skillGemRemove`), and Stone Seal unlock / H5 `data` contract.

## Pets

- [Pet System](memory/pet-system.md) — leveling, attribute points, life meter, cache read order, client-state contract, slot opening, follow scene, skill slot opening, pet guard, skill book, eligibility, equipment, bind/skill-delete, bag summon, `FIX_24` top-level `pi`/`soulInfo` (`PetSoulPanel` `#1009`), and `FIX_25` Chân Hồn Pet (`PRS` 13 RPCs + combat pet bonus aggregation).
- [Pet Guard](memory/pet-guard.md) — 5×5 slot grid, `upGuardSid` gold-cost upgrade flow, petguardout token follow-up.
- [Pet PVE](memory/pet_ppve.md) — Không Gian Điêu Khắc tower: login wire (petPVEData/petTalentInfo/petStoneBag populated from state), 6 panel RPCs, tiered gold + KP exchanges, two-marker daily reset, deferrals, `FIX_22` pet power check & `ExchangeKPByGold` 20/day cap, `FIX_26` `normalizePPVEParts` (`p.s0..p.s7`) preventing `PET_PVE_PANEL[13]`.
- [Pet Arena](memory/pet-arena.md) — Đấu Pet seasons, regions, formations, prices, season award, duel engine and replay wiring.

## Progression & Systems

- [TBL_ACHIEVEMENT](database/details/TBL_ACHIEVEMENT.md) — 604 achievement definitions; kind/type dual-index, color tiers, isAward claim state, enable gate.
- [TBL_ACHIEVEMENT_REQUIRE](database/details/TBL_ACHIEVEMENT_REQUIRE.md) — 739 completion conditions per achievement; showType (hidden/enum/progress), aid→TBL_ACHIEVEMENT FK.
- [TBL_GUIDE](database/details/TBL_GUIDE.md) — 46 new-player tutorial steps; type-sequence engine in Core.as, saveGuideLog RPC, promptType bubble/alert.
- [TBL_DIARY](database/details/TBL_DIARY.md) — 44 daily activity tasks; act points, max daily cap, linkType NPC/panel shortcut, updateDiaryData push.
- [TBL_FEAST](database/details/TBL_FEAST.md) — 32 seasonal festival events; na/inf/aw/at fields; getCurrentFeast + takeFeastGift RPC pair.
- [TBL_PM_RIGHT](database/details/TBL_PM_RIGHT.md) — 35 VIP privilege rows; value1-9 per tier, vip1-9 enable flags, type 1/2/3/4, countConfig daily cap.
- [TBL_BUILDING](database/details/TBL_BUILDING.md) — 18 guild/estate building templates; codeName level-chain, pre/postBuilding prereqs, prop1-4 stat grants, funcScript embedded AS.

## Quests, NPCs & Achievements

- [Instance feature gates](memory/instance-runs.md) — blocked empty maps and teleport source checks.
- [Dungeon runs](memory/dungeon-runs.md) — persistent party-isolated dungeon sessions, the declarative `DungeonSpec` framework, daily final rewards, and Kho Báu Đại Mạc (500–504), Lục Tiên Cảnh (505–509), Thám Hiểm Di Tích (582–588), Mê Huyễn Động (2003, 2004), Trở Về Lang Huyệt (510–514), Liệt Diễm Thâm Uyên (517–520), Quỷ Hút Máu (69).
- [Ảo Ma Tháp](memory/ao-ma-thap.md) — `FIX_83` one guardian per floor up to 400, challenge form, floor 252 shortcut, weekly ranking and reset, cultivation bonus, M43 numbers.
- [Sunken City](memory/sunken-city.md) — Thành Phố Chìm Đắm as a five-stage dungeon run: 24 floor mechanics, the Sea King, weekly attempt, curse, ranking, M42 numbers and `SUNKEN_TEST_ROUTE`.
- [Stage runs](memory/stage-runs.md) — `FIX_79` shared `app/stagerun` framework, K1a/K1b/K2 boss tables, Endless Corridor (79–86), Nine Floor Boss (1823–1831), Trials (K6 maps 561/559/558/560/576), D9 `v=2`, and `zzz_fix79_stage_rewards.sql`.
- [Fairy (Tinh Linh)](memory/fairy-system.md) — levels and attribute formula, feeding, cultivation, skills, looks, guarding, battle skills, pushes.
- [NPC & Quest System](memory/npc-quest-system.md) — NPC types, healing, quest templates, objective types, visibility filter, questLog injection.
- [Quest Battle Rules](memory/quest-battle-rules.md) — type 20 vs type 10 NPC quest battles, tracker name fix, accept-time handoff items.
- [Quest Start Grants](memory/quest-start-grants.md) — `data_tbl_quest.start_grant_item` catalog-driven accept-time item grants.
- [Class-Rank Promotion](memory/class-rank-promotion.md) — `cl ∈ {0..5}` Kiến Tập→Tông Sư progression, class-quest auto-bump, skill `req_c_l` gate, `onUPP({cl})` toast.
- [Tết Event (Đinh Mùi 2027)](memory/tet-event.md) — `FIX_86` year-round lock on 12 quests (`1686–1693`, `1762–1765`), single-file config (`app/festival/config.go`), wild-encounter drops, NPC 243 menu, negative daily-use counters (`-1686`/`-1691`/`-1762`), and reopening checklist.
- [Achievement System](memory/achievement-system.md) — login snapshot, getAchieveAward claim flow, title-style rewards.
- [TBL_QUEST](database/details/TBL_QUEST.md) — 5530 quest templates; type/subType enum, lifecycle (pre→require→award), level/class/rebirth gates, moneyType reward currency, at award-mode.
- [TBL_QUEST_AWARD](database/details/TBL_QUEST_AWARD.md) — 1437 award rows keyed by qid; kind (item/pet/skill), type (table ref), q (quality gate), b (bound flag).
- [TBL_QUEST_REQUIRE](database/details/TBL_QUEST_REQUIRE.md) — 4765 objective rows keyed by qid; kind (collect/kill/pet), type (table ref), q (quality constraint).
- [TBL_QUEST_PRE](database/details/TBL_QUEST_PRE.md) — 2007 prerequisite rows; kind (item/prior quest), preQuestType AND/OR logic in TBL_QUEST.
- [TBL_QUEST_LOOP](database/details/TBL_QUEST_LOOP.md) — 11 repeatable loop-quest series; nid NPC, num rounds, refresh cooldown, team composition, server-side scriptGet/scriptGiveUp.
- [Quest Loop System](memory/quest-loop-system.md) — TBL_QUEST_LOOP + type=7 "Nhiệm Vụ Vòng" repeatable series, takeLoop/cancelLoop/loopRepaire RPCs, type-1 cancel guard, type-6 daily re-take gating, Trị An/Trừ Ma loop-boss summon.
- [Maze, Secret Treasure Hunt & Auto Task](memory/maze-sth-autotask.md) — `FIX_83` Mê Trận rewrite (14 cells, battles, chest, M44 numbers), `FEAT_08A` 44 RPCs (`maze*`, `STH` board + `player.sth_rankings`, `autoTask*`, `taskSweep*`), `FIX_18` anti-dupe step guards, `FIX_26` `sthPlayIsInGroup` object (`{openflag, group}`).
- [Thi Câu Cá](memory/fishing-contest.md) — cuộc thi Chủ nhật 14–15h, mồi, điểm, xếp hạng và nhận thưởng bù (`FIX_91`).
- [Chu Ma Điện](memory/demon-hall.md) — sảnh chung 13–14h mỗi ngày ở kênh BB MCG 1, Thống Lĩnh, Chu Ma Vương, rương và số tự đặt (`FIX_92`).
- [Thế Giới Số](memory/digital-world.md) — phụ bản cấp 151 từ 2 người (578–580), Tiểu Q, 25 cổng chân lý, Ác Ma Thú, trưởng phiên cố định và số tự đặt (`FIX_93`).
- [Không Gian Ma Chiến](memory/war-space.md) — map 47, cửa 175 vàng, boss Ma Chiến và cổng miễn phí, Thiếu Dưỡng Khí, lắp ráp Dê Con II và số tự đặt (`FIX_94`).
- [Viễn Chinh Vô Ưu](memory/expedition.md) — hoạt động 34, 12:00 thứ sáu đến hết thứ bảy, chiếm thành bằng trận thật, BOSS khu, lượt và chỉnh đốn, ba giải sau sự kiện và số tự đặt (`FIX_95`).
- [Bang Hội Chiến](memory/guild-war.md) — báo danh thứ tư–thứ năm, 20:00 thứ sáu ở map 54, điểm hành động, phân thắng bại, rương, thưởng an ủi, danh hiệu tháng và số tự đặt (`FIX_96`).
- [Đoạt Bảo Kỳ Binh](memory/treasure-hunt.md) — thứ bảy 19:00–20:10 ở map 101, hai đội Đỏ và Xanh, Thủ Hộ Thú, ghép cặp, đào kho báu, hoàn phí và số tự đặt (`FIX_97`).
- [Ảo Cảnh Tầm Bảo](memory/mirage-maze.md) — chủ nhật cách tuần 15:00–17:00, 20 tầng ở map 538–557, chìa khóa, bùa, rương, bảng hạng và số tự đặt (`FIX_98`).
- [Trận Chiến Achilles](memory/achilles-arena.md) — thứ bảy 19:00–22:00 ở map 60, ghép cặp mỗi 2 phút, truy sát bằng Gai Achilles, Anh Hùng Bảng (`FIX_99`).
- [Đấu Trường Tu La](memory/asura-arena.md) — thứ bảy 15:30–18:00 ở map 78, hai phe, ba đường, phá tháp và thành, túi quà theo phe và theo hạng (`FIX_100`).
- [Đại Tiệc Pháp Thuật](memory/magic-party.md) — Nông Trại, Cân Đá, Khối Ma Thuật mỗi ngày một lần, xếp hạng ngày và tuần, Shop Chu Niên (`FIX_101`).
- [Sào Huyệt Cương Thi](memory/zombie-lair.md) — phụ bản Vu Lan 1 người (2010–2012), 10 cương thi cùng mẫu 1927, Cổ Đồng đổi EXP, Vua Cương Thi 1431, bảng M52 và lịch mở (`FIX_102`).
- [Thiên Sứ Hạ Phàm](memory/angel-blessing.md) — nhiệm vụ kỳ ngộ loại `12` (`9000`–`9091`), 2% gặp khi thắng quái dã ngoại, 3 lượt/ngày (`-9000`), thưởng động M53 trả bạc khoá, menu Thiên Sứ Eva sau trận (`FIX_103`).
- [Mini-Games System](memory/minigames.md) — `FEAT_08B` 52 RPCs (`Duiduipeng`, `Sudoku`, `SmallGame`, `HorseRace`, `Monopoly`, `Diabetes`, `Wasteland`, `XCDS`, `TripleTown`, `Hula`, `Quiz/Tickets/MQDT`, `CardGamePoker` incl. `FIX_24` `CardGamePoker` 5-RPC flow & anti-dupe).
- [Events, Lottery, Welfare & Flop Pass](memory/events-lottery-floppass.md) — `FEAT_08C` 93 RPCs (`lotto`, `floppass`, `phase6events` incl. WaWa, Anniversary, Commercial/Welfare, MYTC, TXKC, MCZD, Seasonal, and final 3 stubs -> `0` compat / `0` stub remaining).
- [TBL_ANSWER](database/details/TBL_ANSWER.md) — 3627 quiz questions; t/a/b/c/d/r fields for Maze and Answer panel events.
- [TBL_CHARACTOR_QUEST](database/details/TBL_CHARACTOR_QUEST.md) — runtime per-character active quest state (empty static export); fields confirmed from AS client.
- [TBL_CHARACTOR_QUEST_KILL](database/details/TBL_CHARACTOR_QUEST_KILL.md) — runtime per-character kill-progress counters (empty static export); charactorQuestId + num fields confirmed.

## Titles

- [Title System](memory/title-system.md) — `data_tbl_title` schema, title→buff `bd` payload, catalog wiring.

## Social Relationships

- [Social Relationships](memory/social-relationships.md) — `player.friends.type` column, `get_typed_relationships` DB function, tutor handler follow-up.
- [Social, Brotherhood, Wedding & Voice](memory/social-brotherhood-wedding-voice.md) — `FEAT_06` 48 RPCs (Brotherhood, Teacher/Student, Wedding/Proposals, Voice Join/Leave/Upload + `/voice/<id>.mp3`, SQLi-safe `search_guilds_safe`, chat moderation, custom title `211`, character actions & fly sync).

## Guild

- [Guild System](memory/guild-system.md) — domain layout, DB schema, 18-key wire shape (M5 parity), skillData flow, stubs/open questions for iconCode/daliyCost/etc.

## Magic Crystal

- [Magic Crystal](memory/magic-crystal.md) — Pháp Tinh 4-slot panel persisted via stat-feature JSONB (`feature_key='magic_crystal'`).

## Hắc Diệu Thạch

- [Heiyaoshi (Hắc Diệu Thạch)](memory/heiyaoshi.md) — 20-figure two-stage progression panel, two pools (`heiyaoshiPoint`/`heiyaoshiPoint2`), state-blob `feature_key='heiyaoshi'`, topology extracted via `cmd/extract-heiyaoshi`.

## Chiến Hồn Bạo Nộ

- [War Sprite (Chiến Hồn)](memory/warsprite.md) — 8-slot × 2-tab progression panel, two stones (`warSprite`/`battleSprite`), `feature_key='war_sprite'`, no new schema (reuses `character_stat_features`).

## Ma Vật Tâm

- [Monster Heart (Ma Vật Tâm)](memory/monster-heart.md) — 5-box × 7-hole panel; `monsterHeartSet`/`monsterHeartReMove` RPCs; `feature_key='monster_heart'`; pushes `onInitViewProp` + `updateMonsterHeartPanel`.

## Marriage

- [Marriage System](memory/marriage-system.md) — `player.marriages` schema, request/respond flow, `marriage_audit_log`, divorce/wedding-scheduling follow-ups.

## Star (Cung Hoàng Đạo)

- [Star System](memory/star-system.md) — 12 zodiac × 12 levels, Begin/Finish/Cancel lifecycle, stat-feature `feature_key='stars'` JSONB.
- [Star Instance System](memory/star-instance-system.md) — Tinh Giới Thập Nhị Cung 12×12 PvE grid, daily attempts, lifetime scores, starPnt awards.
- [Astrology System](memory/astrology-system.md) — 12-cung pick/refresh panel (getAstrologicData/refreshStars/pickStar), `feature_key='magic_array'` JSONB, formula award eval.
- [Mystery Treasure (Mật Bảo)](memory/mystery-treasure.md) — bag fetch RPCs (onGetMysBookData/onGetMysMakeData/onGetMysBagData/onGetChipBagData/getMysTreBuffByKind/getMysTreBuffSimpleData), `feature_key='mystery_treasure'` JSONB, shared BagToWire encoder, updateMysTreBag outbound helper.

## Stats, Aptitude & Buffs

- [Unified Stat Formula](memory/unified-stat-formula.md) — `stats.BuildBaseStats(Profile)`, shared coefficients, character/pet/creature/boss inputs, life multiplier.
- [Aptitude Stats System](memory/aptitude-stats.md) — base/aptitude/evolution/final stat layers.
- [Stat Feature Foundation](memory/stat-feature-foundation.md) — `data_tbl_stat_feature` catalog, character/pet feature state tables, awakening/soul/mount/etc.
- [Buff System](memory/buff-system.md) — `player.character_buffs`, initLongBuff/upLongBuff/delBuff, PM right 3 wiring.
- [EXP & Level-Up](memory/exp-leveling.md) — SendExpAndLevelUpCallbacks, BuildUPPPayload, /stat command, slot semantics, gold int4→bigint fix.

## Element, Dress & Appearance

- [Element System](memory/element-system.md) — 0-6 enum, character ee/en/ef, change-element flow, star progression placeholders.
- [Dress System](memory/dress-system.md) — recipes, chips, makeAllChips, dressInfo seeding, fake/hide costume resolution, transform suppression, dress-book stat bonuses, recieveGoods.
- [Chat Link Formatter](memory/chat-link-formatter.md) — EQ/IT anchor rebuild, tokenized link expansion.

## Creatures & Combat

- [TBL_CREATURE](database/details/TBL_CREATURE.md) — monster/pet template; classId/classIds, element, aptitude growth, capture difficulty, combat props, and asset codes.
- [TBL_CREATURE_SKILL](database/details/TBL_CREATURE_SKILL.md) — creature-to-skill loadout mapping; indexed by cid, links TBL_CREATURE → TBL_SKILL.
- [TBL_CREATURE_LOOT](database/details/TBL_CREATURE_LOOT.md) — creature drop table; per-item rate (1/10 000), quest gate, bind-on-drop flag.
- [TBL_CREATURE_HANDBOOK](database/details/TBL_CREATURE_HANDBOOK.md) — pet compendium entries; collection threshold, stat bonus, habitat map, evolution chain, handbook skills.
- [TBL_CRE_POINT](database/details/TBL_CRE_POINT.md) — creature point accumulation (empty static export); runtime/instance-scoped, LINK_TYPE="EL".

## NPCs & Spawns

- [TBL_NPC](database/details/TBL_NPC.md) — all world NPCs; type, position, sprite, shop/quest/transport/script config, availability schedule.
- [TBL_NPC_SKILL](database/details/TBL_NPC_SKILL.md) — NPC-to-skill loadout mapping; indexed by nid, links TBL_NPC → TBL_SKILL.
- [TBL_NPC_CREATURE](database/details/TBL_NPC_CREATURE.md) — creature encounter roster for NPC battle nodes; probability range, boss tier, XP tuning.
- [TBL_MAP_CREATURE](database/details/TBL_MAP_CREATURE.md) — open-world creature spawn table per map; probability range, battleMode, withCloud gate.
- [TBL_NPC_PLAN](database/details/TBL_NPC_PLAN.md) — NPC-to-loot-plan mapping (empty static export); indexed by npcId.
- [TBL_NPC_QUEST](database/details/TBL_NPC_QUEST.md) — NPC-to-quest mapping (empty static export); indexed by nid, server-side join table.

## Mounts & Cosmetics

- [TBL_MOUNT](database/details/TBL_MOUNT.md) — mount dress upgrade-level ladder; type 1=base skin rows, type 2=upgrade steps with exp/itemNum/dressId.
- [TBL_MOUNT_DRESS](database/details/TBL_MOUNT_DRESS.md) — mount costume catalog; name, resCode, iconCode, gold price, effectiveTime, stat bonuses.
- [TBL_DRESS](database/details/TBL_DRESS.md) — fashion wardrobe (costumes + flyers); equiptId visual link, prop1-4 stat grants, activation costs, recipes.
- [TBL_FAIRY_TEMPALTE](database/details/TBL_FAIRY_TEMPALTE.md) — fairy companion species templates; base stats (sta/ste/agi/inte/ener) and per-level growth rates.
- [TBL_FAIRY](database/details/TBL_FAIRY.md) — runtime fairy instances (empty static export); instance fields confirmed from AS client.
- [TBL_DECORATE](database/details/TBL_DECORATE.md) — decorate/rune/mystery-treasure panel (empty static export); server-driven via initDecoratePanel RPC.
- [TBL_SCENEITEM_TEMPLATE](database/details/TBL_SCENEITEM_TEMPLATE.md) — world scene-object templates; type 3=teleport portals (interactive), type 2001=decorative props; resCode drives SWF asset load.
- [TBL_SCENEITEM_INSTANCE](database/details/TBL_SCENEITEM_INSTANCE.md) — 1094 placed scene-object instances; posMapId secondary index; tid→TBL_SCENEITEM_TEMPLATE; posX/posY/layer/posDir placement fields.

## Activity Panels & VIP

- [Activity System](memory/activity-system.md) — Send Combine + Boss Daily buttons, real Send Combine payload, buySendCombine, DB-backed activity list, icon starter RPCs, historical compatibility backlog, live admin broadcast (`updateActivityList`/`updateActivityState`), and `FIX_26` Flash `ActivityCanvas` ID `> 83` filter (`callback_activity_flash.go`).
- [Boss Daily Panel](memory/boss-daily.md) — `bossDailyGetData` + `onOpenBossDailyPanel` payload.
- [Schedule Boss System](memory/schedule-boss.md) — per-channel ground-boss respawn loop with cooldown-based scheduler, kill hook in `combat.EndBattle`, and scene-join dead-boss filter.
- [Boss Loot System](memory/boss-loot.md) — unified `data_tbl_boss_loot` shared by schedule + daily kills, canonical `schedule_boss.nid` key, `BossContext` on `combat.Battle`, kill detection in `combat.EndBattle`. Also covers the box-items-style `type` dispatch (30/31/35) used by both boss_loot AND creature_loot for currency / exp / wallet drops + the admin editor at `/dashboard/boss-loot`.
- [Daily Sign-In](memory/daily-signin.md) — modern `DailySignInPanel` + legacy `SignInPanel`, single per-month ledger, Gold-priced retroactive/crit, `inc` reward pools.
- [Daily Act Panel](memory/daily-act.md) — DailyActPanel diary tasks, vitality points, activity-chest claim, and `updateDiaryData` push.
- [VIP Shop](memory/vip-shop.md) — getVipShopConfig contract, slot fields, activity icon visibility, `FIX_21`/`FIX_23` per-player lock + purchase rollback & H5 `onShopTables` dependency.
- [PM / VIP System](memory/pm-vip-system.md) — VIP persistence, buyPm, daily PM exp, doPmOperation, PM right rewards, `FIX_24` Responder-only `initPmData`/`buyPm` (no `#1069`).
- [PM Reward Binding & Right 13 Transform](memory/pm-reward-binding.md) — bound-policy alignment, daily transform via TBL_CREATURE.

## Shops & Economy

- [Shop System](memory/shop-system.md) — direct NPC routing, shop purchase bag-slot sync, dynamic Gold Mall config, `FIX_20` 4 mocks replaced & 23 `xmlPet` slots restored, `FIX_23` H5 `onShopTables` push + `st=1..4` tabs + ICT `GetLimitTimeShop`, and `FEAT_14` Tab 7 open/close & timed sale pricing (`pricing.go`, `data.scan_all_shops()`).
- [Currencies (moneyType ↔ DB ↔ DTO)](memory/currencies.md) — KV persistence model, DTO/moneyType key alignment, Flash hasOwnProperty trap, Vietnamese label sources.
- [TBL_SHOP](database/details/TBL_SHOP.md) — 121-row shop directory; type 1=NPC gold/money shops, type 2=event/point shops; sid primary key.
- [TBL_SHOP_SLOT](database/details/TBL_SHOP_SLOT.md) — 2542 purchasable item slots; multi-currency pricing (gold/money/point/pType1-2), amount limits, st visibility flag.
- [TBL_CREDIT](database/details/TBL_CREDIT.md) — 252 NPC score-exchange entries; cType1/cNum1 score currency cost, limitType per-player purchase caps, bind-on-exchange.

## Economy & Loot

- [TBL_PLAN](database/details/TBL_PLAN.md) — 31630 loot/drop plan entries; ti+ii item reference, r drop rate, n quantity, st source-type-id compound index key.
- [TBL_PLAN_KIND](database/details/TBL_PLAN_KIND.md) — plan category table (empty static export); GamePredef id=62.
- [TBL_PLAN_REQUIRE](database/details/TBL_PLAN_REQUIRE.md) — plan prerequisite table (empty static export); pid→TBL_PLAN, GamePredef id=44.
- [TBL_PLAN_AWARD](database/details/TBL_PLAN_AWARD.md) — supplemental award table (empty static export); pid→TBL_PLAN, GamePredef id=43.
- [TBL_AUCTION](database/details/TBL_AUCTION.md) — auction house runtime table (empty static export); ownerId/itemKind/itemType indexes; fields from AuctionPanel.as.
- [TBL_MAIL](database/details/TBL_MAIL.md) — player inbox runtime table (empty static export); receiverId index; fields from MailPanel.as.

## Farm & Life Skill

- [Farm & Life Skill](memory/farm-life-skill.md) — farm domain, vigor model, visual stage overlays, planting one-plot rule, seed gates, life-skill (Trồng Trọt) book learning, upgrade flow, PlantDex sync.

## Database, Cache & Infrastructure

- [Gateway Config & Runtime Config](memory/gateway-config-runtime.md) — `public.gateway_config` + `server_settings` / `game_tuning` / `gm_settings` tables, LISTEN/NOTIFY hot-reload, mode collapse to monolith/line, dashboard CRUD pages, and `FEAT_14` `BB MCG [N]` default channel naming (`public.upsert_gateway_config`, `db_line_provider.go`, `line-form.tsx`, `zzz_fix26_channel_names_bb_mcg.sql`).
- [Database & Infrastructure](memory/database-infrastructure.md) — Supabase deployment, dev compose, Redis cache, giftcode tables, infra layer, migrations, game-data export, seed sync, missing-cell remediation, character table split, DB-function workflow, and `internal/deploytool/dbbootstrap.go` + `scripts/install_server.sh` DB bootstrap & `list_gateway_config()` installer verification.
- [Cache Write-Behind Contract](memory/cache-write-behind.md) — `Cached*Repository.Update` write-behind, quest repo wiring, debug player-data dump flag.
- [Resource Hash Restore Workflow](memory/resource-hash-workflow.md) — `restore_resources`, `crawl-res`, missing-path backfill.

## Admin Dashboard

- [Dashboard](memory/dashboard.md) — fail-closed internal Admin HTTP (`:8081` vs public WS `:8080`, `FIX_18`), send-item, sessions API, box-items weighted picker, `/dashboard/game-editor` 7 Vietnamese tabs (incl. Tab 6 Rates `FEAT_13` & Tab 7 Shop Manager `FEAT_14` with timed sales, `zz_admin_panel_overrides.sql` & atomic hot-reload), visual Player Game Systems editors with live RTMP sync (`player_action_feature_sync.go`), and full Vietnamese Player Management UI.

## Tooling & Roadmap

- [Development Roadmap](memory/development-roadmap.md) — 12-phase roadmap status as of 2026-04-04.
- [Full Features Final Audit (FEAT_09)](FEAT_09_FINAL_AUDIT_STUBS_GAMEDATA_AND_E2E.md) — 415/415 online compat+stub RPCs migrated (`0` remaining), 3-way `data_tbl_*` reconciliation, 22 RTMP rate limits, E2E/relogin/mock-clock tests, and Linux `-race` verification.
- [Performance & Storage Optimization (FEAT_10)](FEAT_10_PERFORMANCE_AND_STORAGE_OPTIMIZATION.md) — AMF0 `sync.Pool`, `GOMEMLIMIT=768MiB`, DB TTL cleanup (`idx_voice_messages_created`, `idx_gm_reports_created`, `idx_auctions_cleanup`), Nginx `gzip_static`, `.sql.gz` backups (`-85.4%`), and `scripts/optimize_cleanup.ps1`.
- [H5 Client Integration (FEAT_11)](FEAT_11_H5_CLIENT_INTEGRATION.md) — Cocos Creator 4.0 H5 client (`frontend/h5/`, dynamic `local-config.js`), RFC 6455 `mcgame.amf0` WebSocket transport (`/tcn`, `/scene`) in Go, `setLocale` RPC, Nginx `/h5/` & `/assets/` fallback proxy, preserving Flash RTMP `1935`.
- [Branding, Packaging & Handoff (FEAT_12)](FEAT_12_BRANDING_PACKAGING_AND_HANDOFF.md) — Unified `BB MCG` / `BB MCG Admin` branding, `ID/Email` auth & registration, centralized `.env` + `set_endpoint.ps1`, `_output/{repo,release,tools}` packager (`bb-publish`, `bb-install`, `bb-update`, Linux `.sh` with GDrive → MediaFire → GitHub Releases fallback), and `AI_HANDOFF.md`.
- [Game Rates & Probability Editor Tab (FEAT_13)](FEAT_13_GAME_RATES_EDITOR_TAB.md) — Tab 6 (`6. Tỉ lệ & Xác suất`) on `/dashboard/game-editor`: 25 runtime Go `public.game_tuning` rates + 13 `data.data_tbl_*` rate tables (excluding Tab 2 gift boxes), hot-reload, batch scaling, and override seed persistence.
- [Game Logic Audit & 5-Wave Fix Plan (FIX_18 – FIX_22)](plans/2026-12-18_01_GAME_LOGIC_AUDIT_FIX_PLAN.md) — audit verification ([2026-12-18_01_GAME_LOGIC_AUDIT_VERIFICATION.md](research/2026-12-18_01_GAME_LOGIC_AUDIT_VERIFICATION.md)) & [GAME_LOGIC_AUDIT.md](reports/GAME_LOGIC_AUDIT.md) executed across 5 waves: security/anti-dupe/shutdown (`FIX_18`), combat/boss/pet-skills (`FIX_19`), protocol parity/dispatcher/stats/H5 XML (`FIX_20`), ICT timezone/persistence/schedulers (`FIX_21`), and extended P2 features (`FIX_22`).
- [Post-Fix Shop & Server Re-Audit (FIX_23)](FIX_23_SHOP_EMPTY_AND_REAUDIT_FIXES.md) — Flash/H5 empty shop fix (`onShopTables`, `st=1..4` tabs, `GetLimitTimeShop`) and full server re-audit ([2026-12-18_02_POST_FIX_SERVER_AND_SHOP_AUDIT.md](research/2026-12-18_02_POST_FIX_SERVER_AND_SHOP_AUDIT.md)).
- [Flash & H5 Smoke-Test Fixes (FIX_24 – FIX_26)](FIX_26_HMT_PPVE_STH_TRIALS_AND_ACTIVITY_ICONS.md) — `FIX_24` (CardGamePoker, PetSoulPanel, PM callbacks, WorldBoss/Astrology, NewServer EXP floor), `FIX_25` (Flash ID/Email login & full Pet PRS), and `FIX_26` (HMT rooms, Pet PVE `p.s0..s7`, Flash ActivityCanvas `>83` filter, STH `{openflag,group}`, Trials `trialsPanelInit`/`onSceneEnter`).
- [Activities & Events Full Audit (FEAT_14)](reports/ACTIVITIES_AUDIT.md) — 102-item audit (`86` `data_tbl_activity` slots `0..85` + `16` standalone event systems: `33` full, `54` partial, `15` inactive/broken) alongside Tab 7 Shop Manager, visual Game Systems editors, Vietnamese Player UI, and `BB MCG [N]` channel naming.
- [Animations & Assets Catalog and Diff](research/ANIMATIONS_CATALOG_AND_DIFF.md) — 7,838-entry Flash/H5/CDN animation & icon catalog (`138` CDN-only, `47` `FIX_60` files, PSV `100063..100068`, MD5 rescode rules).
- [Systems, Dungeons, Activities, PvP & Bosses Reference](research/SYSTEMS_DUNGEONS_BOSSES_REFERENCE.md) — cross-verified catalog of `11` dungeons, `103` activities, `16` features, `9` PvP modes, `916` boss entries, and `10` remaining open issues (`PASS WITH NOTES`).
- [Changelog of Fixes](CHANGELOG_FIXES.md) — chronological 6-column log of all `FIX_*` & `FEAT_*` releases through `FIX_26`.

## Monitoring

- [Monitoring](memory/monitoring.md) — Grafana / Prometheus / exporters, app metrics, alerting thresholds.

## Live-Log Wire-Protocol Study


---

## Working with this knowledge base

- After implementing a feature, find the matching `docs/memory/*.md` file and append/update the relevant section.
- If a feature does not have a memory file yet, create a new file under `docs/memory/<feature-name>.md` and add a one-line entry to this index above.
- Do not embed feature notes back into this index file — the index is intentionally short and link-only so it stays scannable.
- Cross-feature notes (e.g. a battle change that also touches pets) should be split: put each feature's part in its own memory file and cross-link with relative paths like `[Pet System](memory/pet-system.md)`.
- Security-sensitive learnings live in `docs/research/2026-05-02_01_SECURITY_EXPLOIT_VALIDATION.md` and `docs/research/2026-05-02_02_FMS_CLIENT_SQLI_EXPLOITS.md`; the rules they encode appear in `CLAUDE.md` / `AGENTS.md`.
