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
