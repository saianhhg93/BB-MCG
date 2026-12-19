# Master Plan — Sửa Chữa Toàn Bộ Hoạt Động & Sự Kiện (`ACTIVITIES_AUDIT.md`: P0 → P3)

> **Ngày lập kế hoạch:** 2026-12-18  
> **Tài liệu nguồn:** [`ACTIVITIES_AUDIT.md`](../reports/ACTIVITIES_AUDIT.md) (`102` mục: `33` Hoàn hảo, `54` Một phần, `15` Không thể hoạt động → **`63` mục cần xử lý / kiểm tra**).  
> **Chuỗi mã `FIX` liên tiếp sau `FIX_26` (`docs/CHANGELOG_FIXES.md`):**
> - **Đợt 1 (P0):** `FIX_27` — `19` mục lỗi chí mạng, `#1069`, stub đè init, lỗ hổng kinh tế & gameplay lõi.
> - **Đợt 2 (P1):** `FIX_28` — `21` mục nâng cấp tính năng đang bật & sửa key mismatch.
> - **Đợt 3 (P2):** `FIX_29` — `22` mục sự kiện mùa đang `enable=false` trong DB.
> - **Đợt 4 (P3):** `FIX_30` — `1` mục kiểm tra Áp Tiêu / Hộ Tống (`Độc lập #10`).
>
> **Ký hiệu trạng thái:** `[ ]` Chưa làm · `[~]` Dở dang / Có giới hạn ngoài repo · `[x]` Đã hoàn thành & qua Quality Gate · `ALREADY_FIXED` Đã sửa ở `FIX_26` trước đó · `NOT_APPLICABLE` Không có hỗ trợ client.

---

## Bảng Tổng Thể 4 Đợt (`63` Mục)

| Đợt | Mã `FIX` | Số mục | Trọng tâm | Trạng thái | Commit cục bộ |
|---|---|---|---|---|---|
| Đợt 1 — **P0** | `FIX_27` | 19 | `onChangeScene` → `onSceneEnter`, tách `dxdGetIn`, gỡ stub `icon_panels.go`, sửa split-store & `getFLottData`, vá kinh tế (Lotto/Rebate/StoneToGold/PetArena/MYTC), Double Exp, Sunken `CompleteRun` | `DONE` (`FIX_27`) | `ae4aba06` ([`FIX_27`](../FIX_27_P0_ACTIVITIES_CRITICAL_FIXES.md)) |
| Đợt 2 — **P1** | `FIX_28` | 21 | Hợp nhất key mismatch (ID 42/50/53/62/69), nâng cấp hoạt động đang bật & hệ thống độc lập (`#4,#5,#8,#9,#11,#12`) | `DONE` (`FIX_28`) | `b70b463d` ([`FIX_28`](../FIX_28_P1_ACTIVITIES_UPGRADES.md)) |
| Đợt 3 — **P2** | `FIX_29` | 22 | Hoàn thiện backend nhóm sự kiện mùa đang `enable=false` (giữ `enable=false` cho GM chủ động bật) | `DONE` (`FIX_29`) | `e19b1684` ([`FIX_29`](../FIX_29_P2_SEASONAL_ACTIVITIES.md)) |
| Đợt 4 — **P3** | `FIX_30` | 1 | Kiểm tra Áp Tiêu / Hộ Tống (`Độc lập #10`) trên Flash & H5 | `DONE` (`NOT_APPLICABLE`) | [`FIX_30_P3_GUARD_ESCORT_AUDIT.md`](../FIX_30_P3_GUARD_ESCORT_AUDIT.md) |

---

## ĐỢT 1 — P0: SỬA NGAY (`FIX_27` — 19 Mục)

### Nhóm P0.1 — Thay `onChangeScene` → `SceneTransporter`/`onSceneEnter` & Sửa Routing Sai
- [x] **ID 17** (`dxdGetIn`): Tách `dxdGetIn` khỏi `handlers/sunken/handler.go` về `handlers/instance/handler.go` + `application/instance/hmt_dota_dxd.go` (`EnterDXD`), kiểm tra `registeredDay` ICT, chuyển map `59` (*Giác Đấu Đông Huyền*) qua `onSceneEnter`.
- [x] **ID 22** (`LeavePVPRoom`): Thay `onChangeScene` bằng `rtmputils.TransportToScene` (`SceneTransporter` / `onSceneEnter`) tại `handlers/pk/room.go` + nối `SetSceneTransporter` ở `cmd/gameserver/main.go`.
- [x] **ID 27** (`EnterMaze` / `MazeLeave`): Thay `onChangeScene` bằng `rtmputils.TransportToScene` tại `handlers/maze/handler.go` + nối `SetSceneTransporter`.
- [x] **ID 31** (`CrossPKTransport`): Thay `onChangeScene` bằng `rtmputils.TransportToScene` tại `handlers/crosspk/handler.go` + nối `SetSceneTransporter`.
- [x] **ID 41 & 55** (`HulaEntraHole` / `TripleTownEnter`): Thay `onChangeScene` bằng `rtmputils.TransportToScene` tại `handlers/minigame/tripletown_quiz.go` + nối `SetSceneTransporter`.
- [x] **ID 43** (`TrialsStart` / `TrialsOut`): `ALREADY_FIXED` (`FIX_26` — đã dùng `scene_transport.go` / `onSceneEnter`; phần boss combat map 558..562 theo dõi ở P1).
- [x] **ID 44** (`DotaGotoMap`): `ALREADY_FIXED` (`FIX_26` — đã dùng `scene_transport.go` / `onSceneEnter`; phần gom `dotaGetPanelData`/`dotaGetRankAward` + quà thật theo dõi ở P1).
- [x] **ID 60** (`EnterBloodyBattle` / `BBLeaveScene` / `BBTransToSafe`): Thay `onChangeScene` bằng `rtmputils.TransportToScene` + cập nhật DB position tại `EnterArena` (`application/bloodybattle/service.go`, `handlers/bloodybattle/handler.go`).
- [x] **ID 84** (`MagicKingTransport` `onChangeScene`): Thay `onChangeScene` bằng `rtmputils.TransportToScene` tại `handlers/magicking/handler.go` + nối `SetSceneTransporter`.
- [x] **ID 85** (`SunkenEnter` / `SunkenLeave` / `SetOnSunkenExit`): Thay `onChangeScene` bằng `rtmputils.TransportToScene` tại `handlers/sunken/handler.go` và `sceneHandler.TransportPlayer` / `onSceneEnter` tại `cmd/gameserver/main.go`.

### Nhóm P0.2 — Gỡ Starter Stub Đè Init, Sửa Split-Store & Tranh Chấp `getFLottData`
- [x] **ID 13** (`initNineFloorPanel` split-store): Chuyển `initNineFloorPanel` từ `phase6events` sang `handlers/instance/handler.go` + `application/instance/trials_nine.go` đọc `FeatureNineFloor` với ICT daily reset.
- [x] **ID 33** (`getFLottData` DoubleEleven vs Maze): Gỡ `getFLottData` khỏi `handlers/maze/handler.go`, chuyển về `handlers/lotto/phase6c_draws.go` + `application/lotto/phase6c_draws.go` trả đúng cấu trúc DoubleEleven (`lp/sp/sk/chanceCount/lotteryAward/hAwardLott`).
- [x] **ID 43** (`trialsPanelInit` split-store): `ALREADY_FIXED` (`FIX_26` — đã chuyển sang `handlers/instance/trials.go` đọc `FeatureTrials`).
- [x] **ID 79** (`XCDS`): Gỡ `getXCDSData`/`XCDSGetRank` stub ở `handlers/activity/icon_panels.go`, chuyển về `minigame` đọc state/rank thật (`r/sn/s`), sửa `XCDSEndThisRound` dùng cờ `roundSettled` thay `state==2` để không mất thưởng khi hết nước đi, nối `XCDSOpenShop` mở shop `127`.
- [x] **ID 80** (`TXKC`): Gỡ `getTXKCData` stub ở `icon_panels.go`, chuyển về `phase6events` đọc `ensureTXKC`, nối `OpenTXKCShop` mở shop `132`.
- [x] **ID 81** (`HMT` `getHMTXLSData`/`enterPubRoom`): `ALREADY_FIXED` (`FIX_26` — đã chuyển sang `handlers/instance/hmt.go` + `application/instance/hmt_rooms.go`).
- [x] **ID 82** (`MYTC` init + vật liệu + bonus): Gỡ `getMYTCDataView` stub ở `icon_panels.go`, chuyển về `phase6events`; kiểm tra 3 thời trang vĩnh viễn + trừ 599 Vàng ở `ActiveMYTCItem`; trừ `6874` theo `data_tbl_mytc_detail.cost` ở `UpdateMYTCItem`; đăng ký `applyMYTCBonus` vào `statfeature/character.go`.
- [x] **ID 83** (`MCZD` `getMCZDData`): Gỡ `getMCZDData` stub ở `icon_panels.go`, chuyển về `phase6events` đọc state/lượt thật của `ensureMCZD`.

### Nhóm P0.3 — Vá Lỗ Hổng Kinh Tế & Mất Vàng Oan
- [x] **ID 21 & 23** (`Lotto` pre-check túi): Đảo kiểm tra `len(*bag)+spins > lottoBagCap` lên trước khi trừ Vàng trong `application/lotto/phase6c_draws.go` kèm khóa theo nhân vật.
- [x] **ID 54** (`RebateEveryday`): Whitelist catalog + giá server-side trong `BuyRebateEverydayItem` (không tin `iid` thô từ client) + đồng bộ `conf.iInfo` trong `InitRebateEverydayPanelData`.
- [x] **ID 67** (`StoneToGold`): Trừ 50 Vàng thật trước khi phát thưởng, thêm `dayKey` reset theo ngày ICT, đồng nhất payload `InitStoneToGoldActData` và `GetStoneToGoldAward`.
- [x] **ID 77** (`PetArena`): Trừ Vàng thật ở `AddPetFightNum`/`AddPetFightNumActivity` (bỏ tin `args[0]`, server tính `(curMax-19)*5`, cap 30), trừ 100 Vàng ở `ClearArenaCD`/`ClearArenaCDActivity`, cộng Gold/EXP thật ở `ClaimSeasonReward`.

### Nhóm P0.4 — Lỗi Gameplay Lõi Đang Bật
- [x] **Độc lập #3** (`Double Exp` 18:00–22:00 ICT): Nhân `2.0x` trong `combat/service.go::expMultiplier()` khi giờ ICT nằm trong `[18, 22)`.
- [x] **ID 84 & 85** (Lọc Flash `ActivityCanvas` ID `> 83`): `ALREADY_FIXED` (`FIX_26` — `callback_activity_flash.go`).
- [x] **ID 85** (`Sunken` `CompleteRun` hook): Nối `combat.Service.EndBattle` map `621..645` gọi `sunkenService.OnSunkenBattleEnd` cập nhật stage/lives và gọi `CompleteRun` tại map `645`.

---

## ĐỢT 2 — P1: NÊN SỬA (`FIX_28` — 21 Mục)

### Nhóm P1.1 — Sửa Key/Field Mismatch ở Các Panel Sự Kiện
- [x] **ID 42** (`Return Reward`): Thống nhất key `st["return"]` (`returner`/`inviter`), ghi `prevLastActive` lúc login (`>= 7d` offline), đẩy `initReturnRewardConf` + `onGetReturnRewardInfo` & kiểm tra điều kiện.
- [x] **ID 50** (`WaWa`): Sửa `d1..d4["tid"]` (`4921..4924`), `UnixMilli()`, `tt: 2`, `fr` trước vàng, bỏ push thừa `onUpdateWaWaData` trong `InitPlayerWaWaData`.
- [x] **ID 53** (`ManJiuJian`): Hợp nhất key `st["manjiujian"]` & áp/trừ coupon `cpStr` (`min(p_k, sum(cp*qty))*10`) trong `BuyManJiuJianItem`.
- [x] **ID 62** (`HappyFrontLine`): Tách `happy_frontline.go`, hợp nhất `st["happyFrontLine"]`, `6` mode chơi + 5 hàng/5 cột Bingo + giải 25 ô `lltItem`.
- [x] **ID 69** (`MoJin`): Hợp nhất `st["mojin"]`, `conf.luckybox` `[100, 200, 300]`, trừ `interNum` ở `GetMoJinLuckyBox`, đổi chip lấy Gold & `RecordGoldSpend`.

### Nhóm P1.2 — Nâng Cấp Hiển Thị & Logic Hoạt Động Đang Bật
- [x] **ID 0** (`DailyAct`): Sửa `daily_act_events.go`, delta tick `"33"`, gắn `DailyTaskRecorder` cho `boss_daily`, `ppve_panel`, `instance`, `petarena`, `maze`, `minigame`, `astrology` & badge thật `GetDailyPanelAwardState`.
- [x] **ID 9** (`NewServerAct`): `GetStartingActList` trả Map `{"0": true..}`; `GetActAwardInfo`/`TakeActRankAward`/`TakeSectionAward` nối `RankingProvider`, `DailyActivityProvider`, `ServerOpenDate()`.
- [x] **ID 15** (`WorldBoss`): Bổ sung rương thưởng top 1/2/3/class, `SetStrictWindowProvider` (`game_tuning.worldboss_strict_window`), `BattleCheck` -> `EndEvent` + `onUpdateWbResult`.
- [x] **ID 16** (`Answer`): Chỉnh DB `id=16` (`type=0, flag=1`) + sửa `canQuest` (`handlers/quest/manager.go`) khi `len(args)==1 && questID==characterID`.
- [x] **ID 17** (`Đông Huyền`): Thêm `DXDLifecycle` (`19:30–20:30` ICT) vào `LifecycleScheduler` & `id=17` (`type=3, flag=1`) trong DB.
- [x] **ID 22** (`3v3 Matchmaker`): `room_matchmaker.go` ghép 2 phòng `Queued` vào trận `Combat` thật (`StartTeamPVPBattle`) + `OnTeamPVPBattleEnd` & DB `id=22` (`type=0, flag=1`).
- [x] **ID 25** (`SmallGame`): Đổi DB `id=25` (`type=0, flag=1`) trong `zzz_fix28_p1_activities.sql`.
- [x] **ID 32** (`TeamCrossPK`): `crosspk/team_bet.go`, chặn `ClaimTeamAward` khi chưa thi đấu, mời đội `onTeamCrossPKAskMember` & DB `id=32` (`type=0, flag=1`).
- [x] **ID 34** (`CrossContention`): Nối `FightContentionPoint` đánh thật + `battleLogs`, thêm `getCrossContentionServerState`/`getCrossContentionMyState` & DB `id=34` (`type=0, flag=1`).
- [x] **ID 38** (`Kho Báu Huyễn Cảnh`): `CanEnterTreasureHunt` đẩy `onSTHShowPanel` & DB `id=38` (`type=0, flag=1`).
- [x] **ID 41** (`Hula`): Hoàn thiện `hulaAskBattle`/`hulaChangeColor`/`hulaNpcAward` & DB `id=41` (`type=0, flag=1`).
- [x] **ID 44** (`Dota`): Chuyển `dotaGetPanelData`/`dotaGetRankAward` về `handlers/instance/dota.go`, thêm `dotaGetWinAward`/`dotaGetLossAward` & thực thể `npcsA/B`/`towersA/B`/`centersA/B` + DB `id=44`.
- [x] **ID 55** (`TripleTown`): Hoàn thiện `tripleTownNpcBattle`/`tripleTownNpcSwap` & DB `id=55` (`type=0, flag=1`).
- [x] **ID 63** (`ASI`): Kiểm tra `asiDateList` ICT & yearly reset trong `ASISignIn`/`ASIReSignIn`.
- [x] **ID 75** (`Pet PVE`): `ppve_replay.go` mô phỏng từng hiệp + cache 500 replay cho `replayPetPVEFight`, bù chỉ số khi thiếu `CreatureData`, chỉ lên tầng khi thắng.

### Nhóm P1.3 — Các Hệ Thống Độc Lập P1
- [x] **Độc lập #4** (`JXHD`): `GetJXHDList` lọc theo `enable=true`; `GetJXHDAward` trả cặp `"i"`/`"ii"` (`"t": 29`).
- [x] **Độc lập #5** (`Feast`): `models/feast_lunar.go` (`SolarToLunarICT`) hỗ trợ lịch âm Việt Nam UTC+7 & weekday động năm 2026+, ưu tiên override `new|...`.
- [x] [~] **Độc lập #8** (`Guild War`): Bảng `player.guild_war_ranks` + functions SQL, `postgres.GuildWarRepository`, `GetGuildWarRank` trả Array `[]map[string]interface{}` (H5 `B.map` an toàn). *(`[~]` áp dụng DB qua seed idempotent `supabase/seeds/zzz_fix28_p1_activities.sql`, chờ capture migration `supabase db diff` khi có CLI).*
- [x] **Độc lập #9** (`Marriage`): `maleName`/`femaleName` ở `GetCoupleRank`, `changeRing` đồng thuận 2 bên (`onBeginWeddingFly`), `handlers/npc/marriage.go` cho NPC `852`/`1281`/`1282`.
- [x] **Độc lập #11** (`Achievement`): Sửa `progression.go` (`type=8` login ngày ICT, `1001..1004` level guard, `1/16` quest, `20/25/26/42` trận, `OnItemUsed` `type=9`), `rewards.go` `case 5` EXP, backfill `51/51` dòng thưởng.
- [x] **Độc lập #12** (`Quest Loop`): Persist `LoopBossSummon` vào `FeatureLoopBossSummon` (`statfeature`), bỏ `ClearLoopBossSummon` khi disconnect ở `cmd/gameserver/main.go`.

---

## ĐỢT 3 — P2: SỰ KIỆN MÙA (`FIX_29` — 22 Mục, Giữ `enable=false` Trong DB)

- [x] **ID 1** (`BtnMonthAct`): Đồng bộ theo dõi tiêu vàng `monthWelfare.totalCost` qua `deductGold` → `RecordGoldSpend` (giữ `enable=false`).
- [x] **ID 4** (`Tích Lũy Tiêu Phí`): Ghi tích lũy `consume.total` theo ngày ICT, check ngưỡng `TakeConsumeAward` (`>=100`) & `TakeStageConsumeAward` (`[100..10000]`), nối `ConsumeTotalProvider` vào `GetConsumeAwardList`/`GetStageConsumeAwardList`.
- [x] **ID 5** (`BtnDailyGiftAct`): Giữ `enable=false` (dùng chung backend ID 65).
- [x] **ID 11** (`ManagePlan`): Thêm `getManagePlanInfo`, lưu `buyAt`, tính `leftTime1..3` thật & chặn nhận sớm mốc 2/3.
- [x] **ID 31** (`CrossPK` giải đấu): Bổ sung ghép cặp tứ kết `bracket` từ `ListCrossPKVotes` trong `GetBetData`.
- [x] **ID 36** (`Tụ Bảo Bồn`): Bổ sung `BuyTreasureBowl` / RPC `buyTreasureBowl` (20 vàng, log broadcast 10 tham số).
- [x] **ID 37** (`Lật Chữ`): Thêm ICT `dayKey` reset & yêu cầu `drawn >= lvl` trước khi nhận thưởng ở `ExtractCardActivityGetAward`.
- [x] **ID 40** (`FlopPass` rank): Thêm `RankLister` + `GetRankings` nối `flopPassRankAdapter` vào `InitFlopPassData`/`LoadFlopRank`.
- [x] **ID 45** (`Groupon`): Thêm `grouponCatalog` (`1..3`), `grouponCounts` toàn server & RPC `buyGroupon`.
- [x] **ID 46** (`SummerGames`): Smoke-test xanh cả 6 trò trong `summer_games_fix29_test.go` (giữ `enable=false`).
- [x] **ID 47** (`WorldCup`): Triển khai đủ `6` RPC (`worldcup.go`) + thêm vào `ws_notify_rpcs.go`.
- [x] **ID 48** (`BtnAutoTaskActNew`): Giữ `enable=false` (chia sẻ backend ID 20).
- [x] **ID 52** (`JuHuaSuan`): Hỗ trợ cấu hình catalog theo mùa (giữ `enable=false`).
- [x] **ID 56** (`MonthWelfare`): Gắn hook cộng `totalCost` theo tháng ICT trong `deductGold` → `RecordGoldSpend`.
- [x] **ID 60** (`BloodyBattle` gameplay): Tính `lastTime` thật tới mốc ICT, thêm `strictWindowFn` gate `EnterArena`, gửi mail top `1..20` qua `SendSystemMail` trong `EndEvent`.
- [x] **ID 70** (`Lao Động`): Kế thừa `ASISignIn` đã sửa ngày ở `FIX_28`.
- [x] **ID 73** (`SummerGames II`): Kế thừa `ASISignIn` đã sửa ngày ở `FIX_28`.
- [x] **ID 74** (`ShowTime`): Nối `ShowTimeProvider` (`social.Service.GetShowTimeEntries`) đọc phiếu bầu thật từ Postgres ở `GetShowTimeInfo`.
- [x] **ID 78** (`ConsumeNotice`): Nối `ConsumeTotalProvider` trả tổng tiêu phí & danh sách mốc `it` thật ở `GetConsumeNoticeData`.
- [x] **ID 83** (`MCZD` combat & replay): Thêm `mczd_replay.go` mô phỏng 5 trận qua `petarena.NewBattleSimulator()`, cache FIFO `200` bản ghi, phát `onBattleReplay` → `onBattlePlayList` → `onWatchEnd`.
- [x] *(Bổ sung `ID 13` NineFloor rank & `ID 43` Trials)*: Nối `NineBossRankProvider` (`nineBossRankAdapter`) thay mock `"Player1"/"CrossPlayer1"` ở `GetNineBossRankByClient`.

---

## ĐỢT 4 — P3: KIỂM TRA THÊM (`FIX_30` — 1 Mục)

- **`NOT_APPLICABLE`** **Độc lập #10** (`Guard / Escort — Áp Tiêu / Hộ Tống`): Đã quét toàn bộ `docs/client/**/*.as`, `frontend/h5/assets/main/index.*.js`, `frontend/h5/data/*.xml`, `supabase/seeds/{data_tbl_activity,data_tbl_quest_loop,data_tbl_npc}.sql` và `internal/**/*.go` → **`NO_CLIENT_SUPPORT`** (`0` match thực; chỉ có `PANEL_PETGUARD` *Chiến Thú Hộ Vệ*, lời thoại quest `3303` ở `quest.xml:1724`, và 2 substring `tiêu trừ` của match-3). Xem [`FIX_30_P3_GUARD_ESCORT_AUDIT.md`](../FIX_30_P3_GUARD_ESCORT_AUDIT.md).
