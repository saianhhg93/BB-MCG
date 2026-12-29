# Events, Lottery, Welfare & Flop Pass (`FEAT_08C`)

- **Report:** [FEAT_08C_EVENTS_LOTTERY_WELFARE.md](../FEAT_08C_EVENTS_LOTTERY_WELFARE.md)
- **Migration:** `supabase/migrations/20261216172927_feat_08c_events_lottery_floppass.sql` (`player.flop_pass_rankings`, `player.event_wishes`, `player.event_broadcast_logs`, `player.wawa_global_limits`, `9` `SET search_path TO ''` functions)
- **Stat Features:** `FeatureFlopPass`, `FeatureEventsPhase6C` in `internal/domain/statfeature/statfeature.go`
- **Static Getters:** `internal/gamedata/phase6c_getters.go` (`GetFeast`/`ListFeasts`, `GetMytcSuit`/`ListMytcSuits`, `GetMytcDetail`/`ListMytcDetails`)

## Key Packages (93 RPCs -> 0 onlinecompat, 0 stub)
1. **`application/lotto/phase6c_draws.go` + `handlers/lotto/phase6c_draws.go` (`6`):** `fLotteryByClient`, `lotteryByClient`, `luckDrawByClient`, `lotteryResultBoast`, `luckDrawResultBoast`, `getDialkey` (reusing `BagLottery` / `BagLuckDraw` + `TBL_PLAN`).
2. **`application/floppass` + `handlers/floppass` (`6`):** Flop Pass boss-flip stages (`1..9`), milestone items, rank award claims.
3. **`application/phase6events` + `handlers/phase6events` (`81`):** WaWa Game, Anniversary turntable, JuHuaSuan, ManagePlan, ManJiuJian, MonthWelfare (`updateMonthWelfareBag`), RebateEveryday (`CurrencyRebatePoint`), MoJin, Groupon, Qx/VDAY Wishes, MYTC, TXKC (`CurrencyShowTime2`), MCZD (`onUpdataMCZDConf` with `args[1]` payload), Seasonal/TreasureBowl/ExtractCard (`onEextractCardActivityExtract`), HappyFrontLine, PPCHES, DragonBall, and the final 3 stub replacements (`getDailyOnlineAct`, `getActivityInfo`, `product`).

## `FIX_18` Exploit Guards (2026-12-18)
- `phase6events`: `ExchangeWaWaItem`, `BuyMonthWelfareItem`, `BuyJuHuaSuanOne`, `GetJuHuaSuanOne`, `BuyManJiuJianItem`, `GetPPCHESItem`, `AddDragonBallNum`, `OnAddNeedDragonBall` validate against server-side catalogs/prices/daily caps and ignore forged client `itemID`/`cost` (`cpStr` ignored). `GetAnniTurnTableAward` requires & clears `pendingAward`; `TakeManagePlanAward` requires `isBuy && !takeN`; `FreshCharTreasureBowl` rejects when `!paid`; `GetCardAward` enforces once-per-day guard.
- `floppass`: `Reborn` aborts without resetting `db`/`dbd` when `deductGold` returns `paid=false`.

## `FIX_21` Timezone ICT, Persistence & Feast Filtering (2026-12-18)
- **Múi giờ chuẩn `pkg/gametime` (`UTC+7` ICT):** Mọi daily/weekly/monthly reset (`astrology`, `magiccrystal`, `activity`, `worldboss`, `bloodybattle`, `magicking`, `sunken`, `phase6events`, `floppass`, `minigame`, `quest`, v.v.) và `models.GameTimezone` dùng thống nhất `gametime.ICT`.
- **Persist RAM states & khóa concurrency:** `FeatureSendCombine`, `FeatureOnlineRewards` (`PlayerRewardState.mu` + `BuildClientItemDTO`), `FeatureFindBack` (chặn double-claim & thiếu tiền trước khi mutate/cộng EXP), `FeatureBossDaily` (cap 10 lượt — cập nhật từ 16 tại `FIX_88`, nguồn VPT `6127` — & ICT rollover ở `BossDailyFinishByCard`), VIP Shop `pmOperationProgress` thêm `"year"` + `case 24` Findback.
- **Lọc `Feast.At` & `npc_time`:** `models.MatchScheduleAt` / `models.IsFeastActiveAt` lọc qua `new|start-end|H1-H2` (fail-closed khi sai định dạng hoặc ngoài khung giờ); `TakeFeastGift` & `GetCurrentFeast` trả kết quả từ các lễ hội thực sự đang hoạt động.
- **`data_tbl_activity` `84/85`:** `supabase/seeds/zzz_fix21_activity_84_85.sql` mở CHECK `id <= 85`, thêm slot `84` (`magicking`) và `85` (`sunken`); `defaultStartedActivityCount` / `legacyStartedActivityCount` nâng lên `86`.

## `FIX_27` P0 Economy, Init & Bonus Fixes (2026-12-18)
- **`Lotto` (`ID 21, 23, 33`):** `application/lotto/phase6c_draws.go` thêm khóa `charLocks` per-character, kiểm tra `len(*bag)+spins > lottoBagCap` **trước khi** trừ vàng; chuyển `getFLottData` từ `handlers/maze/handler.go` về `handlers/lotto/phase6c_draws.go` (`GetFLottData`).
- **`RebateEveryday` (`ID 54`):** Áp bảng giá whitelist `rebateEverydayCatalog` (`4724:100`, `4725:200`, `4753:300`, `4674:150`) và đồng bộ `conf.iInfo` trong `InitRebateEverydayPanelData`.
- **`StoneToGold` (`ID 67`):** Trừ `50` vàng (`stoneToGoldCost`), reset theo `dayKey` ICT (`left = 5`), đồng nhất payload `InitStoneToGoldActData` và `GetStoneToGoldAward`.
- **`TXKC` / `MYTC` / `MCZD` (`ID 80, 82, 83`):** Gỡ stub ở `icon_panels.go`, triển khai `GetTXKCData` + `OpenTXKCShop(132)`, `GetMCZDData` (ICT `dayKey` reset), `GetMYTCDataView`, `ActiveMYTCItem` (`3` trang bị vĩnh viễn qua `ItemConsumer` + `599` vàng), `UpdateMYTCItem` (tiêu hao `6874` theo `data_tbl_mytc_detail.cost`), và `statfeature/mytc_bonus.go::applyMYTCBonus` đọc `data_tbl_mytc_suit`.
- **`initNineFloorPanel` (`ID 13`):** Gỡ khỏi `phase6events`, chuyển về `handlers/instance/handler.go` + `application/instance/trials_nine.go` đọc `FeatureNineFloor`.

## `FIX_28` P1 Key Unification & Panel Logic (`2026-12-18`)
- **`ReturnReward` (`ID 42`):** Thống nhất `st["return"]` (`returner`/`inviter`), lưu `prevLastActive` lúc login (`>= 7d` đánh dấu `isReturner`), đẩy `initReturnRewardConf` + 2 `onGetReturnRewardInfo`.
- **`WaWa` (`ID 50`):** `d1..d4["tid"]` dùng template `4921..4924`, `t = UnixMilli()`, `tt: 2`, tiêu `fr` trước vàng, bỏ `onUpdateWaWaData` 7 tham số khỏi `InitPlayerWaWaData`.
- **`ManJiuJian` (`ID 53`):** Hợp nhất `st["manjiujian"]`, áp/trừ coupon `cpStr` (`min(p_k, sum(cp*qty))*10`) trong `BuyManJiuJianItem`.
- **`HappyFrontLine` (`ID 62`, `happy_frontline.go`):** Hợp nhất `st["happyFrontLine"]`, `6` mode chơi, thưởng 5 hàng + 5 cột Bingo + giải 25 ô `lltItem`.
- **`MoJin` (`ID 69`):** Hợp nhất `st["mojin"]`, `conf.luckybox` `[100, 200, 300]`, trừ `interNum` ở `GetMoJinLuckyBox`, cộng Gold khi đổi chip & `RecordGoldSpend`.
- **`ASI` (`ID 63`):** Kiểm tra `asiDateList` (`0919..0924`) ICT & yearly reset ở `ASISignIn`/`ASIReSignIn`.

## `FIX_29` P2 Seasonal Events (`2026-12-19`, Giữ `enable=false`)
- **Consume Tracking (`ID 1, 4, 56, 78`):** `deductGold` → `RecordGoldSpend` cộng dồn `monthWelfare.totalCost` (tháng ICT), `consume.total`/`stage0..2` (ngày ICT), `mojin.interNum`; `TakeConsumeAward` (`>=100`), `TakeStageConsumeAward` (`[100..10000]`), `ConsumeTotalProvider` nối `GetConsumeAwardList`/`GetStageConsumeAwardList`/`GetConsumeNoticeData`.
- **`ManagePlan` (`ID 11`), `TreasureBowl` (`ID 36`), `ExtractCard` (`ID 37`), `Groupon` (`ID 45`):** Thêm `getManagePlanInfo` (`buyAt`, `leftTime1..3`, day gate), `buyTreasureBowl`, ICT reset + `drawn >= lvl`, `grouponCatalog` + `grouponCounts` + `buyGroupon`.
- **`WorldCup` (`ID 47`):** Tạo `phase6events/worldcup.go` (6 RPC notify-only thêm vào `ws_notify_rpcs.go`).
- **`FlopPass` Rank (`ID 40`) & `MCZD` Replay (`ID 83`):** Thêm `RankLister`/`GetRankings` (`flopPassRankAdapter`); `mczd_replay.go` mô phỏng 5 trận qua `petarena.NewBattleSimulator()` (FIFO cache `200`).

## `FIX_31B` Flash/H5 Panel Payload Fixes (`2026-12-19`)
- **`HappyFrontLine` (`ID 62`):** `happyFrontLineUnlitPools()` gán giá trị là vị trí ô `pos` (`1..25`), không phải số bingo `0..99` (tránh `#1069 left85`).
- **`JuHuaSuan` (`ID 52`):** Trả `isRR`, `jhsConf.{end, close, iInfo}`, `jhsData.item1`.
- **`MonthWelfare` (`ID 56`):** Trả `{data (có zk.{XY,JP,CZ}, HadItemArr), conf, zpitem["1".."10"]}`; gỡ push thừa `onGetMonthlyWelfare`.
- **`Groupon` (`ID 45`):** Gỡ push sai `updateGrouponConf`/`updateGrouponStat` khi init; trả `{cf, ocid, conf.{state, version, descript, itemConf, items, counts}, stat.{champ, [ocid].sendStat}}`.
- **`Lotto` (`ID 21, 23, 33`):** `GetFLottData` đặt `hAwardLott: []any{}`; thêm `GetLuckDrawData` (`luckDrawAward[1]` 10 phần tử) & `GetLotteryData` (`lotteryAward[0..1]` 12/12) cho `getLuckDrawData`/`getLotteryData`.

## `FIX_31C` Dead Activity Slots & `ExtractCard` (`2026-12-19`)
- **Dead slots (`enable=false`):** `ID 3, 4, 6, 7, 8, 10, 11` không có `case` trong `ActivityCanvas.as::activityClick` (`ManagePlan` thuộc `ID 1`, Boss Thế Giới thật là `ID 15`).
- **`ExtractCard` (`ID 37`):** `ExtractCardActivityGetData` trả `{date, day, left, freeTime: 1, config, rule (1..18), flag, award (0..3)}`; lượt đầu miễn phí mỗi ngày ICT, trả `gid` `1..18` khớp `rule`; `ExtractCardActivityGetAward` chấp nhận `lvl 0..3`, chặn `drawn < lvl` (`type: 0`) & vượt `limit`.
- **`TreasureBowl` (`ID 36`):** Gỡ push thừa `onFreshCharTreasureBowl` khỏi `InitTreasureBowl`.

## FIX_45 Notes (2026-12-24)
- `lottoBlueMsg` takes one object per reward (`ti, ii, cl, q, n`), built by `lotto.BlueMsgPayloads`. A string raises `#1069` in Flash.
