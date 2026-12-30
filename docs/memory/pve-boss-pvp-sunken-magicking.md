# PvE, Boss, PvP, Sunken City & Magic King (`FEAT_07`)

> Sunken City was rebuilt in `FIX_82`: read [sunken-city.md](sunken-city.md). Everything below about `sunken` describes the old version.

- **Report**: [FEAT_07_PVE_BOSS_PVP_SUNKEN_MAGICKING.md](../FEAT_07_PVE_BOSS_PVP_SUNKEN_MAGICKING.md)
- **Migration**: [20261216164650_feat_07_pve_boss_pvp_sunken_magicking.sql](../../supabase/migrations/20261216164650_feat_07_pve_boss_pvp_sunken_magicking.sql)

## Domain, DB & Application Layout
- **Domain**: `internal/domain/combat/phase5.go`, `internal/domain/pk/phase5.go`, 9 hằng số trong `internal/domain/statfeature/statfeature.go` (`FeatureBloodBag`, `FeatureTrials`, `FeatureNineFloor`, `FeatureHMTXLS`, `FeatureDXD`, `FeatureCrossContention`, `FeatureCrossPK`, `FeatureSunken`).
- **Postgres Repositories**: `phase5_{pve,pvp,sunken_magicking}_repository.go` gọi 18 function `player.*` (`SET search_path TO ''`, có `player.list_pvp_rankings_safe` chống SQLi).
- **Services & Handlers**: `worldboss`, `bloodybattle`, `instance` (`trials_nine`, `dxd`), `pk/room_{service,ranks}.go` + `handlers/pk/room.go`, `crosspk/service.go` (Viễn Chinh nằm riêng ở [`expedition`](expedition.md)), `sunken`, `magicking/{service,practice}.go`, `buff/cover.go`, `combat/{phase5_combat,phase5_stub_misc}.go`.

## Critical Wire Contracts & Client Quirks
- **Blood Bag (`ep`)**: `bloodBagInfo` bắt buộc trả `{prices: {"3": 30, "7": 60, "30": 200}, maxDays: 365}`. `buyBloodBag` hỗ trợ cả `{bt, days}` của H5 (lưu unix-ms `>= 1e11`) và `{bt, bn}` của AS3 (tích điểm). `login_payload.go` đọc `"ep"` thật từ `statFeatureService.GetBloodBagEP`.
- **Bloody Battle (`getBBPersonalScore`)**: Trả giá trị số **scalar** (`float64`), tuyệt đối không trả object map (client AS3 & H5 ép `String(res)`).
- **Trials (`5` RPC)**: Tất cả đều là `net.call` trên H5 (`trialsStart`, `trialsOut`, `trialsAwardTake`, `trialsFirstKillAwardTake`, `trialsTimerAward`), phải luôn trả `_result`.
- **HMT (`getHMTAward`)**: Cả AS3 & H5 bật nút nhận thưởng bằng `hasOwnProperty("awd")` -> phải **lược bỏ hoàn toàn key `awd`** khỏi `onHMTXLSData` khi đã nhận.
- **Cross Contention `members`**: Phải mã hóa dạng danh sách liên kết `{head: {obj, cname, level, iconCode, next}, tail: null, len}` thay vì slice thông thường. Các RPC claim award (`Get{FirstOccupy,Score,Time}Award`) trả `{flag, data}` trực tiếp trên `_result`, không double-push.
- **Team Cross PK & Magic King Awards**: H5 chỉ lắng nghe push `onGetFinalAward({flag}, awardIdx)` và `onMagicKingAward({flag})` -> phải đồng thời emit callback lẫn trả `_result`.
- **Magic King Formation (`magicKingSaveFormation`)**: Client suy `swapped` từ vị trí `pos === 10` trong `data.seats` -> luôn chèn `fightPid` tại `pos=10` khi `swapped=true` hoặc `pos=15` khi `swapped=false`.
- **Sunken (`sunkenEnter`)**: Trả `{f: true}` hoặc `{f: false, e: "SUNKEN_ERR_*"}` (khác giả định cũ `{in, key}`), chuyển map `621` và đẩy `onSunkenState`.
- **F02 Currencies**: 3v3 PVP Room cấp `CurrencyThreePvpPoint` (`threePvpPnt`); CrossBattle/TeamCrossPK cấp `CurrencyAchillesMedal` (`cbM`); TeamCrossPK cấp `CurrencyGroupPvpMedal` (`act`); Cross Contention cấp Điểm Anh Linh (`pvePoint`); Sunken cấp `CurrencyMCBeans` (`mcbeans`).
- **`FIX_18` (2026-12-18)**: `pk.RoomService.ToggleReadyOrStart` không còn gọi `GrantThreePVPCompletion` khi bật hàng chờ; chỉ `GrantThreePVPCompletion` khi kết thúc trận mới cộng `threePvpPnt`. `BBGoldRelive` (`handlers/combat/recovery.go`) trừ đúng `char.Gold` (100 Vàng) thay vì `char.MoneyBind`.
- **`FIX_21` Schedulers & Lifecycle (`internal/application/events/lifecycle_scheduler.go`, `2026-12-18`)**:
  - **WorldBoss**: `progressDate` rollover lúc 00:00 ICT + hydrate từ `ListWorldBossRanks`; scheduler `Tick` tự mở `20:00–20:30 ICT` và đóng khi hết giờ hoặc `bossHP <= 0`.
  - **BloodyBattle**: `Tick` tự mở `19:30–20:00 ICT`, `GetInfo` tính `state` `1..5` theo giờ ICT, và `combat.Service.EndBattle` gọi `OnMap110BattleEnd` khi `MapID == 110`.
  - **MagicKing**: `GetData` cố định mốc tuần ICT (`T6 20:00/20:30`, `T7 19:30/20:30`, `CN 19:30/20:30`), `Enroll` chặn sau `state > 1`, `Tick` tổng kết hạng `AwardTier` `1..5` sau chung kết Chủ Nhật 20:30 ICT.
  - **Sunken**: `Enter` siết tổ đội `3..5` người, `DXDGetIn` đọc đúng `res["f"]`, `TakeTopAward` yêu cầu `r.Cleared` (từ `CompleteRun`), và `ExpireTimedOutRuns` thu hồi phòng quá 120 phút về map `67`.
- **`FIX_23` Security, Concurrency & H5 Panel Parity (2026-12-18):**
  - `scene/world.go` (`CanEnterWbMap`): Luôn đọc `ctx.CharacterID` để kiểm tra điều kiện cấp `>= 30`, bỏ qua tham số `args[0]` do client truyền (vá IDOR).
  - `worldboss/service.go`: `StrongBattle` & `TakeAward` dùng khóa per-character `charLocks` (`sync.Map`), kiểm bounds `worldBossStrongBuffIDs[newLv-1]` và persist `AwardClaimed=true` trước khi cộng currency/EXP.
  - `sunken/handler.go` (`DXDGetIn`): Ủy quyền `SunkenEnter` thay vì chỉ cập nhật state. `bloodybattle/handler.go` (`DotaGetPanelData`): Đẩy callback `onDataGetPanelData` (khớp tên trong H5). `activity/boss_daily.go` (`BossDailyFinishByCard`): Đẩy `onOpenBossDailyPanel` sau khi hoàn tất bằng thẻ.
- **`FIX_24` WorldBoss Map Entry & `TakeWbAward` EXP (2026-12-18):**
  - `canEnterWbMap` chuyển từ `handlers/scene` sang `handlers/worldboss/handler.go`, dùng `worldboss.Service.EnterMap` (min Lv50, IDOR-safe luôn đọc `ctx.CharacterID`), dịch chuyển người chơi tới map `2015` `(1460, 220)` qua `SceneTransporter` / `onSceneEnter` **trước khi** đẩy `initWbView` 10 tham số với `leftSec > 0` (`1800` mặc định ngoài khung `20:00-20:30` để Flash `WbAutoBattleCanva` và H5 `wbAuto`/`wbRank` hiển thị bình thường).
  - `wbLeaveMap` dùng `SceneTransporter` / `onSceneEnter(9, 1200, 900, -1)` thay cho `onChangeScene`; `takeWbAward` gửi `"exp": char.CumulativeExpCapped()`.
- **`FIX_26` HMT & Trials (2026-12-18):**
  - **HMT (`Phòng Tu Luyện Ảo Ma`):** Gỡ stub `getHMTXLSData`/`enterPubRoom` ở `handlers/activity/icon_panels.go` (`"Normal"` / `time.Now()`), chuyển về `handlers/instance/hmt.go` + `application/instance/hmt_rooms.go`. Khi chưa tu luyện (`roomType=0`) **lược bỏ `nmldata`**, `lev` = tầng tháp cao nhất / 100 (cap `4`, đổi ở `FIX_83`), `st` tính bằng `nowMs` (có fallback `stMs <= 0 -> nowMs`), `iconCode` lấy từ `PortraitResolver` (`gameDataManager.GetClass`), `EnterHMTAdvRoom` không gắn sẵn `hasAward=true`, và `EndHMTRoom` tính thưởng theo số block `10` phút tròn (pub max `54`, adv max `36`).
  - **Trials (`Vùng Đất Rèn Luyện`):** Chuyển `trialsPanelInit` từ `phase6events` sang `handlers/instance/trials.go` + `application/instance/trials_panel.go` đọc đúng `FeatureTrials`, reset `n` theo tuần (`TrialsWeekKey`), kẹp `nf` vào `1..5` (tránh `#1069 trialsBtn00`), và **không push `onUpdateTrialsCharData` bên trong `trialsPanelInit`** (tránh loop refresh trên H5). `TrialsStart`/`TrialsOut`/`DotaGotoMap` dùng `scene_transport.go` (`SceneTransporter` / `onSceneEnter`) thay cho `onChangeScene`.
- **`FIX_27` Scene Transport, `dxdGetIn`, `NineFloor` & `Sunken` Combat Hook (2026-12-18):**
  - `rtmputils.TransportToScene` (`internal/presentation/rtmp/utils/scene_transport.go`) thay thế toàn bộ `onChangeScene` tại `handlers/pk/room.go`, `handlers/maze/handler.go`, `handlers/crosspk/handler.go`, `handlers/minigame/tripletown_quiz.go`, `handlers/bloodybattle/handler.go` (`EnterArena` cập nhật thêm `MapID/PosX/PosY`), `handlers/magicking/handler.go`, `handlers/sunken/handler.go` và `SetOnSunkenExit` ở `cmd/gameserver/main.go`.
  - **`dxdGetIn` (ID 17):** Tách khỏi `handlers/sunken/handler.go` sang `handlers/instance/handler.go` + `application/instance/dxd.go` (`DXDMapID = 59`, kiểm tra `registeredDay == todayICT`).
  - **`initNineFloorPanel` (ID 13):** Chuyển từ `phase6events` sang `handlers/instance/handler.go` + `application/instance/trials_nine.go` đọc `FeatureNineFloor`.
  - **`Sunken` (ID 85):** `combat.Service.EndBattle` tại map `621..645` gọi `sunken.Service.OnSunkenBattleEnd` cập nhật `Lives`/`Stage`/`Floor` và tự động gọi `CompleteRun` (đánh dấu `"cleared_"+weekKey` cho cả tổ đội) khi thắng map `645`.
- **`FIX_28` P1 Upgrades (`2026-12-18`):**
  - **WorldBoss (`ID 15`):** `SetStrictWindowProvider` (`game_tuning.worldboss_strict_window`), `SetItemGranter` (`BuildAwardItems` top 1/2/3/class/participation), `BattleCheck` kết liễu `bossHP=0` -> `EndEvent` + đẩy `onUpdateWbResult`.
  - **DXD (`ID 17`):** `application/instance/dxd_lifecycle.go` chạy trên `LifecycleScheduler` (`19:30–20:00` mở đăng ký `flag=1` + `onStartDXDRegister(true)`, `20:00–20:30` thi đấu `flag=2`).
  - **3v3 Matchmaker (`ID 22`):** `pk/room_matchmaker.go` ghép 2 phòng `Queued` qua `StartTeamPVPBattle` (`MaxParticipants=20`), `OnTeamPVPBattleEnd` kết toán ELO + `threePvpPoint`.
  - **TeamCrossPK & CrossContention (`ID 32, 34`):** `crosspk/team_bet.go`, chặn `ClaimTeamAward` khi chưa thi đấu, mời đội `onTeamCrossPKAskMember`; CrossContention từ `FIX_95` là trận đánh thật, xem [`expedition.md`](expedition.md).
  - **Dota (`ID 44`, đã thay bằng [`FIX_100`](asura-arena.md)):** Gom `dotaGetPanelData`/`dotaGetRankAward` về `handlers/instance/dota.go`, thêm `dotaGetWinAward`/`dotaGetLossAward` & thực thể `npcsA/B`, `towersA/B`, `centersA/B`.
  - **STH (`ID 38`):** `CanEnterTreasureHunt` đẩy `onSTHShowPanel`.
- **`FIX_29` P2 Upgrades (`2026-12-19`):**
  - **BloodyBattle (`ID 60`):** `secondsUntilNextBBPhase` tính `lastTime` thật tới `19:20/19:30/19:55/20:00` ICT; `EnterArena` kiểm tra `strictWindowFn`; `EndEvent` gửi thư `SendSystemMail` (`StackCount`) cho top `1..20`.
  - **CrossPK (`ID 31`):** `GetBetData` ghép cặp tứ kết `bracket` từ `ListCrossPKVotes`.
- **`FIX_31A` In-Game Fixes (`2026-12-19`):**
  - **WorldBoss (`ID 15`):** Giữ nguyên `WorldBossMapID = 2015` (*Chiến Trường Vĩnh Dạ*) — giống *Vĩnh Dạ Cảng* (`67`) vì dùng chung `resCode="1015015000066"`.
  - **PK Room (`ID 22`):** Gỡ `closePVPShadePanel` khỏi `LeavePVPRoom` (phương thức UI của `PVPShadePanel.as`, không phải callback trên `CallBack`).
  - **PetArena (`ID 77`):** Đăng ký 5 RPC `*Activity` (`getPetArenaRankActivity`, `getPetRankAwardActivity`, `getPetArenaSysMsgActivity`, `getPetArenaConfActivity`, `getLastPetArenaRankActivity`), trả untyped `nil` khi chưa báo danh, đổi `ErrNotFound`/`ErrInvalidInput` sang `onSystemMidMsg` thân thiện.
  - **Achievement & Activity:** Đổi `updateAchieveLog` -> `onUpdateAchieve(1, aid, {"done": ts})`; sửa Mojibake `public.gm_settings` (`headline`, `repeat_sys_msgs`); tắt trùng lặp `PANEL_ANNIVERSARY` ở `ID 70, 73` (giữ `ID 63`).
- **`FIX_31B` Dota & CrossTeamFight (`2026-12-19`):**
  - **Dota (`ID 44`, đã thay bằng [`FIX_100`](asura-arena.md)):** `buildDotaTowerState()` trả `{"now": 1000000, "max": 1000000}` cho `A10..B31`; `rank` đổi sang `map[string]interface{}{}`.
  - **CrossTeamFight (`ID 32`):** `awardMap` trả `[]interface{}{1, 3, 4, 9}` (4 map ID hợp lệ), `group` trả `"A"` (map cũ lưu tại `groupVotes`), `betAwardsItems` trả cặp `[threshold, itemId]`, `awards` trả 8 map `{itemIdStr: 1}`.
- **`FIX_31C` CrossFight 5v5 XML (`2026-12-19`):** Thêm 4 file XML tĩnh `frontend/s/sv/profile/pk/{5v5,5v5charactor,vs,pkconfig}.txt` (`<type>0</type>` để `onGetLastScore` bật `CrossFightPanel.visible = true` cho `ID 31`).
- **`FIX_36` Classic Instances, Corridor & Quest Callback Arity (`2026-12-20`):**
  - Removed 0-arg `SendCallback("onUpdateAchieve")` and `SendCallback("onUpdateSafeBattleMid")` from `handlers/quest/lifecycle.go` (fixed Flash `#1063` disconnect).
  - Added NPC `199` (*Sứ Giả Quản Lý Phụ Bản*) menu & ticket-gated entry for all 7 classic instances (`2003`, `515`, `500`, `505`, `517`, `510`, `69`) in `handlers/npc/classic_instances.go`.
  - Removed `"Tính năng đang phát triển"` stubs on Hành Lang Vô Tận (`2301..2308` combat + `2293..2300` floor advance) and seeded `32` rows into `data.data_tbl_npc_creature` via `zzz_fix36_monster_heart_boxes_and_corridor.sql`.
