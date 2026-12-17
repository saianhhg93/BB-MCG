# FEAT_08C — Phase 6C: Flop Pass, Sự Kiện, Vòng Quay, Phúc Lợi & Gỡ Sạch Compat/Stub (93 RPC)

- **Ngày hoàn thành:** 2026-12-17
- **Phạm vi:** Phase 6C trong [Master Plan 6 Phase](plans/2026-12-16_02_FULL_FEATURES_IMPLEMENTATION_PLAN.md)
- **Tổng số RPC chuyển sang logic thật:** **93 RPC** (`90` từ `onlinecompat/events_lottery.go` đã xóa + `3` từ `stub/handler.go`: `product`, `getDailyOnlineAct`, `getActivityInfo`)
- **Migration DB mới:** [`supabase/migrations/20261216172927_feat_08c_events_lottery_floppass.sql`](../supabase/migrations/20261216172927_feat_08c_events_lottery_floppass.sql)
- **Log kiểm thử, build & audit:** [`logs/build_test_phase6c_20261216.log`](../logs/build_test_phase6c_20261216.log)
- **Memory notes liên quan:** [`docs/memory/events-lottery-floppass.md`](memory/events-lottery-floppass.md), [`docs/memory/online-rpc-compat.md`](memory/online-rpc-compat.md)

---

## 1. Tóm Tắt Thực Hiện

Phase 6C hoàn tất đợt cuối cùng của lộ trình 6 Phase, chuyển toàn bộ **90 RPC** còn lại trong `onlinecompat/events_lottery.go` cùng **3 RPC** cuối trong `stub/handler.go` sang logic server-side thật, đưa cả hai package **`onlinecompat/` và `stub/` về `0` RPC còn lại** (có unit test `TestOnlineCompatAndStubEmpty` & `TestNoDuplicateRPCRegistrationsAcrossHandlers` kiểm chứng tự động).

Tất cả dữ liệu động được lưu bền vững qua `statfeature` (`FeatureFlopPass`, `FeatureEventsPhase6C`) kết hợp 4 bảng PostgreSQL mới (`player.flop_pass_rankings`, `player.event_wishes`, `player.event_broadcast_logs`, `player.wawa_global_limits` cùng `9` hàm `SET search_path TO ''`) và bảng tĩnh `data_tbl_feast` (`32`), `data_tbl_mytc_suit` (`9`), `data_tbl_mytc_detail` (`90`), `data_tbl_plan` (`32,584`), `data_tbl_activity` (`84`).

---

## 2. Danh Sách 93 RPC Đã Chuyển Sang Logic Thật

- **Lotto / Lottery / LuckDraw / Dialkey (`6` RPC — `application/lotto/phase6c_draws.go`, `handlers/lotto/phase6c_draws.go`):** `fLotteryByClient`, `lotteryByClient`, `luckDrawByClient` (quay `data_tbl_plan`, lưu thưởng trực tiếp vào `BagLottery`/`BagLuckDraw`), `lotteryResultBoast` (`lotteryBlueMsg`), `luckDrawResultBoast` (`luckDrawBlueMsg`), `getDialkey` (`onGetDialkey`).
- **Flop Pass (`6` RPC mới từ `mch5` — `application/floppass`, `handlers/floppass`):** `getFlopPassConf`, `flopCard` (`onPassCard`), `flopDelBoss` (`onFlopDelBossClient`), `flopReborn` (`onFlopRestart`), `freshCharFlopPassItemByClient`, `takeFlopRankAward` (nhận thưởng BXH từ `player.flop_pass_rankings` + `onTakeFlopRankAward`).
- **WaWa Game, Anniversary, Card/Login/LuckyTime (`12` RPC — `phase6events/wawa_anni.go`):** `buyWaWaGameCoin`, `playWaWaGame`, `exchangeWaWaItem` (`player.wawa_global_limits`), `getWaWaAward`, `resetWaWaGameItem`, `getLimitData`, `initAnniTablePanelData`, `playAnniTurnTable`, `getAnniTurnTableAward`, `getCardAward`, `getLoginAward`, `checkLuckyTime`.
- **JuHuaSuan (`3`), ManagePlan (`2`), ManJiuJian (`4`) (`9` RPC — `phase6events/juhuasuan_manage_mjj.go`):** `buyJuHuaSuanAll`, `buyJuHuaSuanOne`, `getJuHuaSuanOne`, `buyManagePlan`, `takeManagePlanAward`, `buyManJiuJianItem`, `buyManJiuJianSpecialItem`, `playManJiuJianTurnTableAll`, `playManJiuJianTurnTableOne`.
- **MonthWelfare (`9`), RebateEveryday (`2`), MoJin (`3`), Groupon (`2`), Wishes (`4`) (`20` RPC — `phase6events/{month_welfare,rebate_mojin_groupon_wishes}.go`):** `buyMonthWelfareItem`, `gainMonthlyWelfare` (status code `0`/`2`), `getAllMonthWelfareItem`, `getMonthWelfareBag`, `getMonthWelfareZK`, `getSingleMonthWelfareItem`, `monthWelfareBagSort`, `playMonthWelfareTurnTableAll`, `playMonthWelfareTurnTableOne`, `buyRebateEverydayItem` (`CurrencyRebatePoint`), `getRebateEveryday`, `exchangeMoJinChip`, `exchangeMoJinChipGroup`, `getMoJinLuckyBox`, `getAllGrouponGift`, `getGrouponMoney`, `addQxWish`, `checkEmptyBagNumWhenQxWish`, `getQxWishes`, `getVDAYWishes` (`player.event_wishes`).
- **MYTC (`3`), TXKC (`7`), MCZD (`5`) (`15` RPC — `phase6events/mytc_txkc_mczd.go`):** `activeMYTCItem`, `buyMYyanliao`, `updateMYTCItem`, `buyTXKCEXP`, `openTXKCAdvanceCourse`, `openTXKCShop`, `takeTXKCAdvanAward`, `takeTXKCDailyQuest`, `takeTXKCFreeAward`, `TXKCGetProgressEXP` (`CurrencyShowTime2`), `getMCZDConf`, `updateMCZDConf` (`onUpdataMCZDConf`), `startFightMCZD`, `replayMCZDFight`, `MCZDAddMoreTime`.
- **Sự kiện mùa vụ, TreasureBowl, ExtractCard, HappyFrontLine, PPCHES, DragonBall, PlayTime (`22` RPC) & 3 Stub cuối (`3` RPC):** `takeConsumeAward`, `takeStageConsumeAward`, `takeFeastGift` (`ListFeasts`), `takeActRankAward`, `takeSectionAward`, `getActAwardInfo`, `getGameGift`, `getRedEnvelope`, `getReturnGift`, `getReturnReward`, `getStoneToGoldAward`, `freshCharTreasureBowl`, `initTreasureBowlMsgArr`, `initTreasureBowlWithList`, `extractCardActivityExtract` (`onEextractCardActivityExtract`), `extractCardActivityGetAward`, `playHappyFrontLine`, `initPPCHESData`, `getPPCHESItem`, `addDragonBallNum`, `onAddNeedDragonBall`, `addPlayTime`, `getDailyOnlineAct`, `getActivityInfo` (`StartedActivityService`), `product`.

---

## 3. DB Schema, Kiểm Chứng & Runtime

- **Migration:** `supabase/migrations/20261216172927_feat_08c_events_lottery_floppass.sql` (`8,147` bytes, `DROP_COUNT=0`), gồm `4` bảng `player.*` và `9` Postgres functions (`SET search_path TO ''`).
- **Kiểm tra 27 file Go Phase 6C:** **PASS** (`AUDIT_FILES=27 AUDIT_FAIL=0`, toàn bộ `<= 350` dòng, `0` inline comment sau `package`), `TARGET_6C=93 FOUND_EXACT_1=93 ISSUES=0`.
- `go vet ./...`: **PASS** (`VET_EXIT=0`).
- `go build -o bin/gameserver.exe ./cmd/gameserver`: **PASS** (`BUILD_EXIT=0`).
- `go test -p 4 -count=1 ./...` (gồm `floppass`, `phase6events`, `lotto`, `onlinecompat` xác nhận `0` RPC thừa và `0` trùng tên trên toàn codebase): **100% PASS** (`TEST_EXIT=0`).
- Docker `mcgame-server`: Rebuild & khởi động sạch (`DOCKER_EXIT=0`, `Up`, nạp `92` bảng / `179,810` bản ghi, RTMP `0.0.0.0:1935`, Admin HTTP `0.0.0.0:8080`).
