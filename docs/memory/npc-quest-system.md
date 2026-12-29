# NPC & Quest System

## NPC & Boss System

NPC handlers are in their own `npc` package (`internal/presentation/rtmp/handlers/npc/`) with dedicated files: `handler.go`, `npc_click.go`, `npc_interaction.go`, `npc_script.go`, `npc_func_other.go`.

NPC Classification (4 legacy types): NPCTypeNormal=1 (attackable), NPCTypeShop=2 (shop), NPCTypeQuest=3 (quest giver), NPCTypeBoss=4 (boss). Full NPCType enum has 29 types (see `architecture-protocol.md`).

Spawn Mechanisms: Static spawn (loaded from `player.npcs` table at map entry, sent via `createNpcs`). Dynamic spawn (boss by respawn timer, creatures by spawn rate from `TBL_MAP_CREATURE`).

MapCreatureTemplate fields: ID, Mid (map ID), Cid (creature ID), Level, BossFlag (1=boss), StartRate/EndRate (spawn percentage range), Exp, ExpMulti, BattleMode, UniqueFlag, QLevel.

CreatureTemplate fields: ID, Name, ClassID, QLevel, UseLv, attributes, aptitudes, combat properties, Skills (pipe-delimited), Catchable, GrowBase, Life, visual codes.

Combat Flow: Click NPC (`clickNpc` RPC) -> server checks type -> `hitNpc` RPC -> server creates battle -> turn-based processing -> rewards on victory.

## NPC Handler RPCs

`clickNpc`, `npcScript`, `npcFuncClick`, `npcFuncOther`. NPC handlers were separated from the combat package into their own `npc` package.

## NPC Healing System

Implemented `npcFuncOther` RPC handler for NPC type 8 (Heal).

Flow: Player clicks NPC -> `clickNpc` -> server sends `npcFuncInit` with `npcType: 8` -> client opens NpcFuncOther panel with options: ID 1=Heal character, ID 2=Heal pet (stub), ID 3=Heal both -> player confirms -> `npcFuncOther(npcId, funcId)` -> server validates, calculates cost, deducts money, restores HP/MP.

Cost Formula: `costMultiplier = min(BASIC_GET_MONEY[level] / 70000, 1)`, `healCost = ceil((missingHP + missingMP * 1.3) * costMultiplier)`. Uses `moneyBind` (ngan phieu) as default currency.

## Quest System

QuestTemplate fields: ID, Name, Type (1=main, 2=daily, 3=loop/class, 9=callboard), MinLevel, MaxLevel, StartNPC, FinishNPC, PreQuestType, Info, AwardExpRe, MoneyNum, MoneyType.

Objective Types (server `internal/domain/quest/objective.go`): KillMonster=1, CollectItem=2, TalkToNPC=3, ReachLevel=4, ExploreArea=5, UseItem=6, WinBattle=7, **SubmitPet=8**.

Server objective IDs intentionally differ from Flash `QUEST_REQUIRE_*` kinds (1=item / 2=creature / 3=pet). `GetInitialObjectives` maps TBL_QUEST_REQUIRE `kind` to the server enum and stores the row's `type` (TBL_ITEM_TEMPLATE=29 or TBL_EQUIPT_TEMPLATE=19) on `Objective.ItemTableType` and `q` on `Objective.Quality`. `Objective.ClientKind()` / `ClientTableType()` recover the Flash-side values for DTOs. See `internal/domain/quest/objective.go`.

Quest Flow: Click quest NPC -> GetNPCInteraction -> takeQuest RPC -> create QuestProgress. Progress updates: OnMonsterKilled, OnItemCollected, OnNPCInteracted. Completion: finishQuest RPC -> check all objectives -> give rewards.

Class Quest (type=3) dynamic rewards:

```text
completionIdx = completionCount % 10
EXP   = round((BASIC_GET_EXP[playerLevel] * CLASS_QUEST_MONEY_EXP_NUM[completionIdx] * 10) / 31.5)
Money = round((BASIC_GET_MONEY[playerLevel] * CLASS_QUEST_MONEY_EXP_NUM[completionIdx] * 3) / 31.5)
```

`CLASS_QUEST_MONEY_EXP_NUM`: `[0.6, 0.7, 0.8, 0.9, 1, 1.1, 1.2, 1.3, 1.4, 1.5]`.

Callboard Quest (type=9) reward multiplier from `CALLBOARD_AWARD_NUM = [1, 2, 8, 12, 20]`: Color index 0=1x, 1=2x, 2=8x, 3=12x, 4=20x. `exp = template.awardExp * CALLBOARD_AWARD_NUM[color]`, `money = template.moneyNum * CALLBOARD_AWARD_NUM[color]`.

Money type mapping: case 0=Money (default), case 1=MoneyBind, case 2=Money, case 3=Gold, case 4=GoldBind.

Quest visibility filter (`CanAcceptQuestWithSnapshot`) mirrors Flash `Player.canTakeQuest` (Player.as:1824–1911):
1. Skip if active or already completed.
2. Effective level uses `RebirthLvl` when quest `is_rebirth > 0`, else `Level`. Reject outside `[min_level, max_level]`.
3. Quest `gender` uses Flash `GamePredef`: `0`=MALE, `1`=FEMALE, `2`=NONE. Reject only when `gender != 2` and `char.Gender != gender` — every seed row currently has `gender=2`, so an inverted check (e.g. `gender > 0 && char.Gender != gender`) silently filters every quest and a brand-new character sees no NPC quest icons or NPC dialog quests.
4. Reject if `req_class` (pipe-delimited) is set and excludes `char.ClassID`.
5. Walk `data_tbl_quest_pre`:
   - `kind=1` (item): require `CountCarriedItemsByTemplateID >= num` (always AND).
   - `kind=2` (quest): branch on `pre_quest_type` — `==1` requires every prereq quest finished (AND); `==2` requires at least one finished (OR). Any other value (including `0`) ignores `kind=2` rows entirely, mirroring the Flash client switch which only handles 1 and 2.

The Flash QuestManager "Can Take" panel filters quests entirely on the client via `Player.canTakeQuest`, which reads the pipe-delimited `player.questLog`. The server therefore injects `data["questLog"] = "|id1|id2|...|"` into the player UPP in `buildShowCharacterInfoPayload` (auth/characters.go), built from `quest_history` via `questService.GetCompletedQuestIDs`. The earlier `completedIds` field on `initQuestManager` is unused by the client (this field is unrelated to the loop system's newer `"l"` field on the same response, added by [Quest Loop System](quest-loop-system.md)).

M3 (2026-05-29): `questLog` is now also injected into `cData` in `buildOnChooseCharactorPayload` (auth/login.go L536) via `questService.BuildQuestLogString(ctx, charID)` — returns `|id1|id2|...|` (leading+trailing pipe) from completed quests. Without this every completed quest re-appears available at login. Top-level `qn` is now an int scalar (count of active quests) — NOT the `questDTOs` slice; the Flash `Player.qn:int` cannot coerce an array. Active quest DTOs are delivered exclusively by `initQuestManager` (quest/manager.go) which re-fetches them on demand.

M9 (2026-07-04): `GetCompletedQuestIDs` moved out of `service.go` into `internal/application/quest/daily_quest.go` and is no longer a plain passthrough to the repository — it now excludes type-7 loop-child ids always and excludes type-6 daily quests once their latest `quest_history` completion is more than a day old (so dailies re-open after their `character_quests` row is deleted on completion). `BuildQuestLogString` and every other quest-availability check (`CanAcceptQuest`, `GetAvailableQuestsForNpc`, `GetAvailableQuestsForCallBoard`) now call this filtered `Service.GetCompletedQuestIDs` instead of hitting `s.questRepo.GetCompletedQuestIDs` directly, so the date-aware exclusion applies everywhere "completed" gates re-take. See [Quest Loop System](quest-loop-system.md) for the full mechanism (an optional `completionDateRepository` interface, not a `quest.Repository` interface change, so no existing repo fakes needed updating).

## Quest Requirement Catalog (TBL_QUEST_REQUIRE)

Authoritative Flash source: `QuestPanel.checkBag/checkEquipt/checkPet` (`docs/client/view/view/compDragable/QuestPanel.as:975–1247`), `QuestCanvas.as:1040–1123`, `DataManager.as:626–693`, `Basic.colorByGrowRate / getColorByQuality`. Constants in `GamePredef.as:340–358` cap requirement kinds at 3 — no gold / achievement / level rows exist in the schema.

| kind | type | Meaning | Server objective | Active progress sync | Turn-in consumption |
|------|------|---------|------------------|----------------------|---------------------|
| 1 | 29 (TBL_ITEM_TEMPLATE) | Collect consumable / quest item | `ObjectiveCollectItem` + `ItemTableType=29` | `syncCollectObjectives` counts bag + quest-bag by template, optionally filtered by exact color when `q ≥ 0` | `ConsumeCarriedItemsByTemplate` (delete or shrink stack) |
| 1 | 19 (TBL_EQUIPT_TEMPLATE) | Collect equipment instance | `ObjectiveCollectItem` + `ItemTableType=19` + `Quality` | Same as above; equipment color filter is **exact match** `getColorByQuality(q)` per `QuestPanel.as:1104` | Same as above; equipment instances are deleted as stacks of 1 |
| 2 | 12 (TBL_CREATURE) | Kill `num` creatures of template `itemId` | `ObjectiveKillMonster` | Incrementally pushed by `OnMonsterKilled`; `questKill` array reports remaining | Not consumable |
| 3 | 12 (TBL_CREATURE) | Surrender owned pets of template `itemId` | `ObjectiveSubmitPet` + `Quality` | `syncCollectObjectives` walks `petRepo`, requires `pet.TemplateID==itemId AND pet.Name==creatureTemplate.Name AND colorByGrowRate(pet.growRate) ≥ colorByGrowRate(q/10)` | Lowest-`growRate` qualifying pet is deleted via `DeletePet` (moves equipped pet gear back to bag), `onDelPet` callback sent per consumed pet |

`q` semantics:
- Collect objectives (kind=1, both equipment and consumable rows): `q < 0` skips the color filter — most consumable rows use `q=-1`. `q >= 0` requires an **exact** colorCode match equal to `EquipmentColorCodeFromQuality(q)` (= `(q+4)/5`), mirroring Flash `Core.getItemNumByColor` and `QuestPanel.checkEquipt`.
- Pet submit (kind=3): threshold `growRate = q / 10` with a **≥** comparison. Most rows use `q=1` (any pet passes); meaningful tiers exist at `q=12` (≥ blue) and `q=15` (≥ blue/purple cutoff). Mapping table in `internal/domain/pet/quality.go::PetGrowRateBands = [1.1, 1.3, 1.6, 2.0, 2.5]`.
- `syncCollectObjectives` lazily loads the full `petRepo` pet list only when at least one active quest has a SubmitPet objective; cost is bounded by typical pet counts (< 50 per char) and is reused across all pet objectives on the quest.

## Quest Prerequisite Catalog (TBL_QUEST_PRE)

Flash source: `Player.canTakeQuest:1824–1911`. Constants: `QUEST_PRE_ITEM=1`, `QUEST_PRE_QUEST=2`.

| kind | type | Meaning |
|------|------|---------|
| 1 | 29 | Player must **carry** `num` copies of TBL_ITEM_TEMPLATE `itemId`. Server respects `pre.Type` when counting: `CountCarriedItemsByTemplate(charID, itemId, 29, -1)` so an equipment instance with the same id cannot satisfy a consumable prereq. |
| 2 | 45 / -1 | Prerequisite quest gate; quest template's `pre_quest_type` decides AND (`==1`) vs OR (`==2`). Flash switches only on `kind`, so `type=-1` is functionally identical to `type=45`. |

## Quest-Battle, Tracker, and Accept-Time Handoff Rules

See `quest-battle-rules.md`.

## FIX_57 Notes (2026-12-25)
- `onAddChaQuest` needs `{d, qid, st, qn}` with the quest row in `d` and `d.data`; both clients read `d.data`. Build it only with `quest.AddQuestPayload(s)`, which skips quests without a template. A bare DTO gives #1010 on Flash.
- Instance progress is in [dungeon-runs.md](dungeon-runs.md).

## FIX_66 Notes (2026-12-26)
- Shop `checkQuestUpdates` uses `PushCollectQuestNpcStates` (`EvaluateQuestCompleteInMemory`, read-only bag count, per-connection `npcQuestStates` cache cleared on map change/disconnect) — never emits `onAddChaQuest`.
- `AcceptQuest` / `AcceptQuestWithResult` (`accept_fee.go`) enforces `rt=1/2/3/4` fees (refunding on save failure, pushing `onUPP`), blocks the closed-area ticket (`3979`; `50332` opened in `FIX_93`) with `"Khu vực này hiện chưa mở."`, allows the 25 `rt=10` non-type-6 quests free with log (`T1`), and blocks the 27 `rt=10/13` type-6 exchange quests with `"Tính năng này chưa mở."`. Insufficient-funds errors use `"Không đủ {loại tiền}, cần {số}."`.
- `TakeQuest` rejects `type=7` and `type=9` directly; `TakeBuildQuest` accepts object `{"id","nid"}`, drops `parseObjectives`, and returns `nil` on success; `TakeCBQuest` drops `getDefaultObjectives` and cache-miss fallback (`"Bảng treo thưởng đã đổi, hãy mở lại."`), while `LoadCallBoard` persists the filtered snapshot.
- `CompleteQuestWithChoice` (`complete_quest.go`, `complete_rewards.go`) enforces `at=1/2/3` (`at=2` requires exact `s`, `at=3` filters by `ReqClass`), validates templates/bag/pet slots before mutating, consumes collect items via `item.Ledger.Take`, rolls back consumed/granted items + pets + char + quest on any error, deletes submitted pets last, and returns `{"flag": false, "info": "<Vietnamese>"}`.
- Unmasked 9 NPCs for quests: `280`, `421`, `489`, `929` (`quest_spirit_929` split from `auto_spirit_929`), `1227`, `1742` (`KeepQuests: true`), `937`, `2412` (`KeepQuests: true`), `1637`.
- **`FIX_66_R1` Notes (`N5`, `N7`, `N8`, `N10`):**
  - `N5`: On rollback after `ledger.Undo(ctx)`, quest completion wraps errors in `QuestRollbackError` carrying `*item.Ledger`; `FinishQuest` calls `rtmputils.SendLedger` so clients receive new item IDs when `Create` recreates a fully consumed stack.
  - `N7`: Quest `2570` both submits and awards a pet. Because submitted pets are deleted last (after `ContractPetsWithQuality`), the pre-check requires `len(pets) + incomingPets <= char.PetMaxNum` (needs 1 free pet slot) and rejects cleanly with `"Số lượng thú cưng đã đạt tối đa."` when full.
  - `N8`: `complete_quest.go` was split into `complete_precheck.go` and `complete_quest.go` so every new file is `<= 400` lines (`wc -l`).
  - `N10`: `quest.Service` and `AutoTaskSweepService` use their own per-character mutexes rather than `item.Service.LockCharacter` (low risk since each connection processes RPCs sequentially).

## FIX_77 — Treo thưởng, giới hạn `lm`, phí `rt=10`/`rt=13`
- **Trạng thái CallBoard (`FeatureCallboard` = `"callboard"`):** lưu `{day, issued, quests:[{id, color, taken}], refreshes, active:{qid: color}}` trong `player.character_feature_states`; đã tách toàn bộ khỏi `internal/application/quest/service.go` sang `callboard_service.go`, `callboard_colors.go`, `callboard_rewards.go`. Sang ngày mới chỉ reset `day`, `issued`, `quests`, `refreshes`, giữ nguyên `active`.
- **Không tự làm mới miễn phí (`FIX_77_R1` `N2`):** `issued = true` ngay khi đã phát bảng trong ngày (kể cả row cũ cùng ngày có `quests` hoặc `refreshes > 0`). Khi `issued == true`, `LoadCallBoard` chỉ trả các ô còn lại (kể cả danh sách rỗng `[]`), không bao giờ tự tạo bảng miễn phí mới; muốn bảng mới phải dùng cờ (`RefreshCallBoard`) hoặc sang ngày mới.
- **Giới hạn & khoá (`FIX_77_R1` `N4`, `N6`):** tối đa `4` nhiệm vụ treo thưởng đang làm (`MsgCallBoardLimitReached = "Nhiệm vụ nhận đã đạt đến giới hạn!"`), tối đa `4` lần làm mới/ngày. `RefreshCallBoard` kiểm lượt -> chọn nhiệm vụ hợp lệ -> trừ cờ -> lưu (lỗi lưu hoàn cờ). `AbandonQuest` bọc toàn bộ dưới `lockChar`. Khi `AcceptQuest` lưu lỗi thì `revertCallBoardAccepted` xoá `active` và trả lại `Taken = false`. `TakeCBQuest` gửi `RuleErrorMessage(err)` qua `onSystemMidMsg` khi bị từ chối.
- **Thưởng CallBoard (`callboard_rewards.go`, `FIX_77_R1` `N1`, `N6`):** EXP × hệ số màu `1/2/8/12/20`, bạc = `0`, thêm `1 × 1407` (*Lệnh Bài Treo Thưởng*, khoá) + `2` nguyên liệu ngẫu nhiên độc lập trong `[7,18,21..28]` (khoá, `ColorCode = level - 1`). Bốc bằng `rand.Intn` qua `Service.roll` (không dùng `UnixNano() % n`), trước `ledger.Room`. Lỗi ở bước phát `1407`/nguyên liệu hoặc thưởng chính đều hoàn cả EXP pet (`RestorePetState`).
- **Nhận lại theo ngày (B4) & `lm` (B5):** `type=9` xử lý giống `type=6` trong `GetCompletedQuestIDs` và xoá dòng `character_quests` khi trả xong. `CachedQuestRepository.Save` và `Update` huỷ `deletedQuests` và cập nhật thẳng xuống DB khi `coldLoader != nil && redisClient == nil`. `type=6` có `lm` trong `1..10` dùng `player.count_quest_completions_since(char, todayStart)` (các giá trị khác giữ `1`/ngày).
- **Phí nhận `rt=10` (C4) & `rt=13` (D1):**
  - `rt=10` trừ `CurrencyExpBattle` (`242`) cho 25 nhiệm vụ tạm miễn phí + 7 nhiệm vụ `type=6` (`1669, 1670, 1671, 1662, 5191, 5192, 5193`). Giữ đóng `1102`.
  - `rt=13` trừ điểm năng nổ trong ngày (`player.spend_character_daily_act` / `player.refund_character_daily_act`, hoàn về đúng ngày đã trừ khi lỗi lưu nhiệm vụ). Mở 20 nhiệm vụ đổi kim phiếu (`2769–2778`, `3155–3164`).

## FIX_84 — Nhiệm vụ gia tộc (`type=3`) & Dọn 123 dòng mồ côi
- **Trạng thái ngày (`FeatureClassQuest = "class_quest"`):** `{day, n, d, offer}` trong `internal/application/quest/class_quest_state.go` (không nuốt lỗi JSON/DB; từ chối thao tác khi đọc/ghi lỗi). Reset về 0 theo `gametime.DayKey`.
- **Ánh xạ Đạo Sư (`A1`, `Q5`):** `FindClassMasterNPC(gd, classID)` tìm NPC `type=11` có `class_id == char.ClassID` (không viết cứng ID). `EffectiveFinishNPC` quy đổi `finish_npc=-1` thành Đạo Sư của mình ở mọi chỗ so NPC (`npc_interaction`, `notify`, `combat/battle`, `FinishQuest`, `EnrichQuestDTO.pos`/`fName`), nhưng **giữ `data["finishNpc"] = -1`** gửi về client.
- **Nhận nhiệm vụ (`M29`, `M30`, `Q1`, `Q2`, `Q7`):**
  - 10 lượt/ngày (`n` tăng lúc nhận, không hoàn khi bỏ, tối đa 1 nhiệm vụ `type=3` đang giữ).
  - Bốc loại trước với tỉ lệ ngang nhau (`Visit` `6001–6018`, `Herb` `6051–6056`, `Supply` `6101–6184`, `Pet` `6401–6557`, `Patrol` `6701–6714`, `Traitor` `6801–6806`), loại trừ 12 mã `6139, 6174–6184` (`Q7`). Giữ `offer` tới khi nhận hoặc sang ngày (`Q1`).
  - `tryHandleClassMasterClick` + `handleClassQuestOfferScript` (`npc/class_quest_npc.go`) thay `tryHandleNPC489`; giữ nguyên nhiệm vụ loại khác của Đạo Sư; gửi `onClassQuest({flag, data}, npcId)`. Khi `OutOfTurns`, luôn gửi `onSystemMidMsg` kể cả khi Đạo Sư có nhiệm vụ loại khác (`FIX_84_R1` R4).
  - `TakeQuest` / `TakeBuildQuest` kiểm map Đạo Sư và `AcceptQuestWithFeeInfo` bắt buộc khớp `offer`, `n < 10`, không giữ nhiệm vụ `type=3` khác.
- **Trả, thưởng, làm lại theo ngày (`B1–B4`, `Q3`, `Q4`, `Q6`, `FIX_84_R1` R1):**
  - `FinishQuest` kiểm map NPC trả thực tế phía server (chặn trả từ xa cả nhiệm vụ Thăm Hỏi `6001–6018`).
  - `type=3` nằm trong `isDailyResetQuestType`, xoá dòng tiến độ khi trả xong, nhận lại vào ngày hôm sau.
  - Hệ số thưởng lấy từ `min(d, 9)` (số nhiệm vụ đã xong trong ngày, **không** dùng `QuestN`); `CalcClassQuestExp` / `CalcClassQuestMoney` kẹp cấp trên 160 về `160`. `QuestN` vẫn tăng như cũ.
  - `EnrichQuestDTO` gán `clsData.num = min(d, 9)` cho `type=3` (không gọi `lockChar`, lỗi đọc giữ `0` kèm log cảnh báo) để `onAddChaQuest` và `InitQuestManager` hiển thị đúng số lần và mức thưởng (`FIX_84_R1` R1).
- **Dược liệu (`C`, `FIX_84_R1` R3):** `npc/class_herb.go` xử lý 6 NPC `1681–1686 → 3260–3265` với khoá túi chung `itemService.LockCharacter`, phát qua `item.Ledger`, không vượt quá số cần, đẩy `PushCollectQuestNpcStates` khi đủ món.
- **Tuần Tra & Phản Đồ (`D`, `M34`, `FIX_84_R1` R2):** `npc/class_quest_battle.go` mở menu `onList` với script `class_quest_battle_<npc>_<quest>`, đánh 1 con/trận (`min_level / 2`), kiểm lại map/Đạo Sư/nhiệm vụ khi chọn, không nới `bossQuestOverrideIDs`. Áp dụng hệ số giảm M34 bằng hằng số riêng: Tuần Tra (`20%` HP, `15%` Công/Công phép, `25%` Thủ/Thủ phép), Phản Đồ (`20%` HP, `25%` Công/Công phép, `25%` Thủ/Thủ phép); không đụng 23 nhiệm vụ boss `FIX_66`.
- **Dữ liệu (`E1–E2`):** Seed idempotent `supabase/seeds/zzz_fix84_orphan_quest_rows.sql` xoá 123 dòng mồ côi (`120` `quest_require`, `2` `quest_award`, `1` `quest_pre`), đăng ký trong `auto_apply_seeds.txt`. Test canh DB `TestFIX84E_QuestDataIntegrityNoOrphans` (`postgres/fix84_quest_integrity_test.go`).
