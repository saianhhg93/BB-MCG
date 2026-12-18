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
- **Persist RAM states & khóa concurrency:** `FeatureSendCombine`, `FeatureOnlineRewards` (`PlayerRewardState.mu` + `BuildClientItemDTO`), `FeatureFindBack` (chặn double-claim & thiếu tiền trước khi mutate/cộng EXP), `FeatureBossDaily` (cap 16 lượt & ICT rollover ở `BossDailyFinishByCard`), VIP Shop `pmOperationProgress` thêm `"year"` + `case 24` Findback.
- **Lọc `Feast.At` & `npc_time`:** `models.MatchScheduleAt` / `models.IsFeastActiveAt` lọc qua `new|start-end|H1-H2` (fail-closed khi sai định dạng hoặc ngoài khung giờ); `TakeFeastGift` & `GetCurrentFeast` trả kết quả từ các lễ hội thực sự đang hoạt động.
- **`data_tbl_activity` `84/85`:** `supabase/seeds/zzz_fix21_activity_84_85.sql` mở CHECK `id <= 85`, thêm slot `84` (`magicking`) và `85` (`sunken`); `defaultStartedActivityCount` / `legacyStartedActivityCount` nâng lên `86`.
