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
| Đợt 1 — **P0** | `FIX_27` | 19 | `onChangeScene` → `onSceneEnter`, tách `dxdGetIn`, gỡ stub `icon_panels.go`, sửa split-store & `getFLottData`, vá kinh tế (Lotto/Rebate/StoneToGold/PetArena/MYTC), Double Exp, Sunken `CompleteRun` | `DONE` (`FIX_27`) | [`FIX_27_P0_ACTIVITIES_CRITICAL_FIXES.md`](../FIX_27_P0_ACTIVITIES_CRITICAL_FIXES.md) |
| Đợt 2 — **P1** | `FIX_28` | 21 | Hợp nhất key mismatch (ID 42/50/53/62/69), nâng cấp hoạt động đang bật & hệ thống độc lập (`#4,#5,#8,#9,#11,#12`) | `PENDING` | — |
| Đợt 3 — **P2** | `FIX_29` | 22 | Hoàn thiện backend nhóm sự kiện mùa đang `enable=false` (giữ `enable=false` cho GM chủ động bật) | `PENDING` | — |
| Đợt 4 — **P3** | `FIX_30` | 1 | Kiểm tra Áp Tiêu / Hộ Tống (`Độc lập #10`) trên Flash & H5 | `PENDING` | — |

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
- [ ] **ID 42** (`Return Reward`): Thống nhất key `st["return"]` / `st["return_"+role]` & kiểm tra điều kiện offline >= N ngày.
- [ ] **ID 50** (`WaWa`): Đồng bộ `InitPlayerWaWaData` đọc đúng field `ensureWaWa` (`v, coin, fr, exp, l, d1..d4`).
- [ ] **ID 53** (`ManJiuJian`): Hợp nhất key `st["manjiujian"]` ở `InitManJiuJianPanelData` & áp coupon `cpStr` trong `BuyManJiuJianItem`.
- [ ] **ID 62** (`HappyFrontLine`): Hợp nhất key `st["happyFrontLine"]` & thêm logic tính dòng/cột Bingo thưởng mốc.
- [ ] **ID 69** (`MoJin`): Hợp nhất `InitMoJinActData` dùng `ensureMoJin(st)` + `mojinStatePayload(mj)` & nối nguồn tích điểm `interNum`.

### Nhóm P1.2 — Nâng Cấp Hiển Thị & Logic Hoạt Động Đang Bật
- [ ] **ID 0** (`DailyAct`): Nối thêm `RecordTask` hook EventBus cho các task còn thiếu trong `data_tbl_diary` & badge thật ở `GetDailyPanelAwardState`.
- [ ] **ID 9** (`NewServerAct`): Nối `GetActAwardInfo`/`TakeActRankAward`/`TakeSectionAward` với rank/cấp/lực chiến thật & ngày mở server.
- [ ] **ID 15** (`WorldBoss`): Bổ sung rương item thưởng top 1/2/3/class trong `worldboss/service.go` & tùy chọn gate `IsActive()` qua config.
- [ ] **ID 16** (`Answer`): Chỉnh DB `id=16` (`type=0, flag=1`) hoặc scheduler đẩy `updateActivityState` theo giờ đố vui.
- [ ] **ID 17** (`Đông Huyền`): Bổ sung scheduler/vòng đấu Võ Đài Đông Huyền & cập nhật DB visibility.
- [ ] **ID 22** (`3v3 Matchmaker`): Viết matchmaker ghép 2 đội `Queued` vào trận PvP 3v3 thật trong `pk/room_service.go`.
- [ ] **ID 25** (`SmallGame`): Đổi DB `id=25` `type=0, flag=1` (hoặc cấu hình hiển thị sạch).
- [ ] **ID 32** (`TeamCrossPK`): Chặn `ClaimTeamAward` khi chưa đăng ký/thi đấu & cập nhật scheduler/state.
- [ ] **ID 34** (`CrossContention`): Nối `FightContentionPoint` vào `combat.Service` (hoặc mô phỏng trận thật) & cập nhật DB visibility.
- [ ] **ID 38** (`Kho Báu Huyễn Cảnh`): Đối chiếu `CallBack.as` cho `canEnterTreasureHunt`, gửi callback/chuyển panel hoặc map thật.
- [ ] **ID 41** (`Hula`): Chỉnh DB `id=41` & hoàn thiện tương tác map `76`.
- [ ] **ID 44** (`Dota`): Gom `dotaGetPanelData`/`dotaGetRankAward` từ `bloodybattle` về `instance/handler.go` & phát quà thật có chống trùng.
- [ ] **ID 55** (`TripleTown`): Chỉnh DB `id=55` & mở rộng luật ghép 3 trên map `87`.
- [ ] **ID 63** (`ASI`): Kiểm tra `dayIdx` khớp ngày hiện tại trong `ASISignIn` (`anniversary_signin.go`).
- [ ] **ID 75** (`Pet PVE`): Nâng cấp mô phỏng từng hiệp Pet PVE có lưu `battleLog` thật cho `replayPetPVEFight`.

### Nhóm P1.3 — Các Hệ Thống Độc Lập P1
- [ ] **Độc lập #4** (`JXHD`): Lọc `GetJXHDList` theo `enable=true` trong DB & trả preview quà thật trong `GetJXHDAward`.
- [ ] **Độc lập #5** (`Feast`): Hỗ trợ lịch âm / cập nhật lịch lễ hội năm 2026+ cho `data_tbl_feast`.
- [ ] **Độc lập #8** (`Guild War`): Lưu `player.guild_war_ranks` / nối rank thật thay mock ở `GetGuildWarRank` (`progress.go:100`).
- [ ] **Độc lập #9** (`Marriage`): Đăng ký RPC ly hôn/nâng nhẫn vào `handlers/marriage/handler.go` & controller sảnh tiệc cưới theo giờ ICT.
- [ ] **Độc lập #11** (`Achievement`): Backfill phần thưởng từ cột `desc` cho các thành tựu còn thiếu + hỗ trợ thưởng EXP + mở rộng EventBus listener.
- [ ] **Độc lập #12** (`Quest Loop`): Persist `LoopBossSummon` vào Redis/DB chống mất khi restart.

---

## ĐỢT 3 — P2: SỰ KIỆN MÙA (`FIX_29` — 22 Mục, Giữ `enable=false` Trong DB)

- [ ] **ID 1** (`BtnMonthAct`): Thống nhất/đồng bộ với ID 56, dùng dữ liệu item sạch.
- [ ] **ID 4** (`Tích Lũy Tiêu Phí`): Ghi nhận tích lũy tiêu vàng vào `character_feature_states`, đọc mốc thưởng cấu hình & kiểm tra ngưỡng thật ở `TakeConsumeAward`.
- [ ] **ID 5** (`BtnDailyGiftAct`): Giữ `enable=false` (dùng chung backend với ID 65).
- [ ] **ID 11** (`ManagePlan`): Bổ sung `getManagePlanInfo`, tính `leftTime1..3` theo ngày mua ICT.
- [ ] **ID 31** (`CrossPK` giải đấu): Bổ sung bảng đấu nội server cho CrossPK.
- [ ] **ID 36** (`Tụ Bảo Bồn`): Bổ sung RPC mua/rút vật phẩm từ Tụ Bảo Bồn theo `TreasureBowlPanel.as`.
- [ ] **ID 37** (`Lật Chữ`): Kiểm tra đủ bộ chữ/mốc trước khi phát thưởng & reset chu kỳ ICT.
- [ ] **ID 40** (`FlopPass` rank): Thêm `ListFlopPassRankings` thật vào `InitFlopPassData`/`LoadFlopRank`.
- [ ] **ID 45** (`Groupon`): Bổ sung danh mục gói Đoàn Mua, RPC mua gói & đếm người mua toàn server.
- [ ] **ID 46** (`SummerGames`): Rà soát smoke-test/unit-test 6 trò mùa hè (giữ `enable=false` tới khi GM bật).
- [ ] **ID 47** (`WorldCup`): Kiểm tra & triển khai các RPC WorldCup còn thiếu theo `WorldCupPanel.as`.
- [ ] **ID 48** (`BtnAutoTaskActNew`): Giữ `enable=false` (chia sẻ backend ID 20).
- [ ] **ID 52** (`JuHuaSuan`): Hỗ trợ cấu hình catalog theo mùa (giữ `enable=false`).
- [ ] **ID 56** (`MonthWelfare`): Gắn hook cộng `totalCost` khi tiêu vàng trong tháng.
- [ ] **ID 60** (`BloodyBattle` gameplay): Tính countdown thật trong `GetInfo`, gate `IsActive()` khi vào đấu, phát quà tổng kết qua `SendSystemMail` trong `EndEvent`.
- [ ] **ID 70** (`Lao Động`): Kế thừa `ASISignIn` đã sửa ngày ở P1.
- [ ] **ID 73** (`SummerGames II`): Kế thừa `ASISignIn` đã sửa ngày ở P1.
- [ ] **ID 74** (`ShowTime`): Đối chiếu `ShowTimePanel.as`, triển khai RPC & lưu state `statfeature`.
- [ ] **ID 78** (`ConsumeNotice`): Đọc cấu hình thông báo/mốc tiêu phí từ `runtime_config` / DB.
- [ ] **ID 83** (`MCZD` combat & replay): Nối `petarena.BattleSimulator` cho `StartFightMCZD` & lưu battle log cho `ReplayMCZDFight`.
- [ ] *(Cũng kiểm tra các ID bổ sung từ P1/P2 như `ID 13` NineFloor combat & rank thật, `ID 43` Trials boss combat 558..562)*: Tách rõ phần còn lại sang `FIX_29` nếu tách khỏi P0/P1.

---

## ĐỢT 4 — P3: KIỂM TRA THÊM (`FIX_30` — 1 Mục)

- [ ] **Độc lập #10** (`Guard / Escort — Áp Tiêu / Hộ Tống`): Quét toàn bộ `docs/client/` (`Language.as`, `CallBack.as`, panel `.as`) và `frontend/h5/`. Nếu không có UI/RPC → đánh dấu `NOT_APPLICABLE` kèm bằng chứng tìm kiếm; nếu có → thiết kế theo Clean Architecture.
