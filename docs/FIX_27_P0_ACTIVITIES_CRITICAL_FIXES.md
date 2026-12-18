# `FIX_27` — Đợt 1 (P0): Sửa Chữa Lỗi Chí Mạng Hoạt Động & Sự Kiện (`ACTIVITIES_AUDIT.md`)

> **Ngày hoàn tất:** 2026-12-18  
> **Phạm vi:** `19` mục P0 từ [`ACTIVITIES_AUDIT.md`](reports/ACTIVITIES_AUDIT.md) (bao gồm `15` mục sửa trực tiếp trong `FIX_27` và `4` phần việc đã có nền tảng ở `FIX_26` được đối chiếu & hợp nhất kiểm chứng).  
> **Build & Test Log:** [`logs/build_test_fix27_20261218.log`](../logs/build_test_fix27_20261218.log)  
> **Rà soát `PRODUCTION_DESIGN.md`:** File `docs/PRODUCTION_DESIGN.md` không tồn tại trong repository hiện tại; đã đối chiếu với `FEAT_10_PERFORMANCE_AND_STORAGE_OPTIMIZATION.md` và `docs/memory/cache-write-behind.md` — không phát sinh thêm goroutine/ticker rò rỉ hay ghi DB đồng bộ ngoài cơ chế `PlayerCache` write-behind và `charLocks` per-character, nên không cần điều chỉnh cấu trúc chịu tải.

---

## 1. Hiện tượng

Qua đối chiếu [`ACTIVITIES_AUDIT.md`](reports/ACTIVITIES_AUDIT.md) với Flash client (`docs/client/*.as`) và H5 client (`frontend/h5/assets/main/index.*.js`), Đợt 1 (P0) ghi nhận `4` nhóm lỗi nghiêm trọng gây crash `#1069` trên Flash, mất thưởng, khai thác kinh tế (free item/gold), hoặc gãy gameplay lõi:

1. **P0.1 — Sai callback chuyển cảnh (`onChangeScene`) & routing sai (`ID 17, 22, 27, 31, 41, 43, 44, 55, 60, 84, 85`):**
   - `8` handler cũ gọi `onChangeScene` thay vì `SceneTransporter` / `onSceneEnter`, làm client Flash/H5 không đồng bộ được nhân vật và map khi vào/ra PvP Room, Maze, CrossPK, Hula, TripleTown, BloodyBattle, MagicKing và Sunken.
   - `dxdGetIn` (*Giác Đấu Đông Huyền*, `ID 17`) bị đặt nhầm trong `handlers/sunken/handler.go` và ủy quyền nhầm vào `SunkenEnter`.
2. **P0.2 — Starter stub đè init, split-store & tranh chấp `getFLottData` (`ID 13, 33, 43, 79, 80, 81, 82, 83`):**
   - `handlers/activity/icon_panels.go` chứa stub rỗng cho `getXCDSData`, `XCDSGetRank`, `getMCZDData`, `getMYTCDataView`, `getTXKCData` che khuất handler thật.
   - `ID 79` (`XCDS`): `XCDSEndThisRound` kiểm tra `state == 2` sau khi nước đi về `0` làm mất thưởng cuối ván; thiếu `XCDSOpenShop` (`127`).
   - `ID 80` (`TXKC`): Thiếu `GetTXKCData` và `OpenTXKCShop` (`132`).
   - `ID 13` (`NineFloor`): `initNineFloorPanel` nằm ở `phase6events` (split-store khác với `FeatureNineFloor` của `instance`).
   - `ID 33` (`DoubleEleven`): `getFLottData` bị đăng ký ở `handlers/maze/handler.go` thay vì `handlers/lotto`.
   - `ID 82` (`MYTC`): `ActiveMYTCItem`/`UpdateMYTCItem` chưa kiểm tra `3` thời trang vĩnh viễn + trừ `599` vàng / nguyên liệu `6874`, và thiếu `BonusProvider` cho bộ `data_tbl_mytc_suit`.
3. **P0.3 — Lỗ hổng kinh tế & mất vàng oan (`ID 21, 23, 54, 67, 77`):**
   - **Lotto (`ID 21, 23`):** Trừ vàng trước rồi mới kiểm tra đầy túi `lottoBagCap` → người chơi bị trừ vàng oan khi túi đầy.
   - **RebateEveryday (`ID 54`):** Tin `iid` thô từ client trong `BuyRebateEverydayItem`; `InitRebateEverydayPanelData` lệch key `conf.iInfo`.
   - **StoneToGold (`ID 67`):** Không trừ `50` vàng trước khi phát thưởng và thiếu `dayKey` ICT reset.
   - **PetArena (`ID 77`):** `AddPetFightNum*` tin `args[0]` của client mà không trừ vàng, `ClearArenaCD*` không trừ `100` vàng, `ClaimSeasonReward` không cộng vàng/EXP thật.
4. **P0.4 — Lỗi gameplay lõi đang bật (`Độc lập #3`, `ID 84, 85`):**
   - **Double Exp (`Độc lập #3`):** Khung giờ `18:00–22:00` ICT chưa nhân `2.0x` EXP thật trong `combat/service.go`.
   - **Sunken (`ID 85`):** Hạ boss các map `621..645` không nối vào `sunkenService.CompleteRun`, khiến người chơi không hoàn thành ải để nhận thưởng cuối tuần.

---

## 2. Nguyên nhân gốc rễ

1. **Legacy RPC callbacks & stub migration chưa hoàn tất:** Khi tách domain handlers mới (`minigame`, `phase6events`, `instance`, `lotto`), các stub cũ trong `handlers/activity/icon_panels.go`, `handlers/maze/handler.go`, `handlers/sunken/handler.go` chưa được gỡ hoặc còn giữ `onChangeScene` thay vì gọi `sceneHandler.TransportPlayer` qua interface `rtmputils.SceneTransporter`.
2. **Thiếu pre-validation kinh tế & server-side catalog:** Các endpoint mua/quay/đổi không kiểm tra giới hạn túi/kho và bảng giá server trước khi trừ hoặc phát tài nguyên, hoặc tin trực tiếp ID/chi phí từ tham số client.
3. **Thiếu cầu nối liên-domain:** `combat.Service` chưa giữ cổng callback tới `sunken.Service` khi kết thúc trận tại map `621..645`; `statfeature.Service` chưa đọc trạng thái bộ `FeatureMYTC`; `petarena.Service` thiếu `CharacterRepository.Update` để ghi trừ/cộng vàng thật.

---

## 3. Giải pháp đã triển khai

### Nhóm P0.1 — `SceneTransporter` (`onSceneEnter`) & `dxdGetIn`
- **Tạo helper dùng chung [`scene_transport.go`](../internal/presentation/rtmp/utils/scene_transport.go):** Định nghĩa `SceneTransporter` và `rtmputils.TransportToScene(ctx, transporter, mapID, x, y, direction)` luôn ưu tiên `sceneHandler.TransportPlayer` rồi fallback `onSceneEnter(mapID, x, y, direction)`.
- **Thay thế toàn bộ `onChangeScene` (`0` lời gọi còn lại ngoài test):**
  - `ID 22`: [`handlers/pk/room.go`](../internal/presentation/rtmp/handlers/pk/room.go) (`LeavePVPRoom`) + [`handlers/pk/handler.go`](../internal/presentation/rtmp/handlers/pk/handler.go).
  - `ID 27`: [`handlers/maze/handler.go`](../internal/presentation/rtmp/handlers/maze/handler.go) (`EnterMaze`, `MazeLeave`).
  - `ID 31`: [`handlers/crosspk/handler.go`](../internal/presentation/rtmp/handlers/crosspk/handler.go) (`CrossPKTransport`).
  - `ID 41 & 55`: [`handlers/minigame/tripletown_quiz.go`](../internal/presentation/rtmp/handlers/minigame/tripletown_quiz.go) (`HulaEntraHole`, `TripleTownEnter`) + [`handlers/minigame/handler.go`](../internal/presentation/rtmp/handlers/minigame/handler.go).
  - `ID 60`: [`handlers/bloodybattle/handler.go`](../internal/presentation/rtmp/handlers/bloodybattle/handler.go) (`EnterBloodyBattle`, `BBLeaveScene`, `BBTransToSafe`) + [`application/bloodybattle/service.go`](../internal/application/bloodybattle/service.go) (`EnterArena` cập nhật `MapID/PosX/PosY`).
  - `ID 84`: [`handlers/magicking/handler.go`](../internal/presentation/rtmp/handlers/magicking/handler.go) (`MagicKingTransport`).
  - `ID 85`: [`handlers/sunken/handler.go`](../internal/presentation/rtmp/handlers/sunken/handler.go) (`SunkenEnter`, `SunkenLeave`) + [`cmd/gameserver/main.go`](../cmd/gameserver/main.go) (`SetSceneTransporter` cho 7 handler và `SetOnSunkenExit` gọi `onSunkenState(nil)` + `TransportPlayer`).
- **Tách `dxdGetIn` (`ID 17`):** Gỡ `dxdGetIn` khỏi [`handlers/sunken/handler.go`](../internal/presentation/rtmp/handlers/sunken/handler.go), chuyển sang [`application/instance/hmt_dota_dxd.go`](../internal/application/instance/hmt_dota_dxd.go) (`DXDMapID = 59`, `EnterDXD` kiểm tra `registeredDay == todayICT`) và [`handlers/instance/handler.go`](../internal/presentation/rtmp/handlers/instance/handler.go) (`DXDGetIn` qua `TransportToScene`).

### Nhóm P0.2 — Gỡ Stub `icon_panels.go`, Split-Store & `getFLottData`
- **Gỡ stub rỗng:** Xóa `GetXCDSData`, `XCDSGetRank`, `GetMCZDData`, `GetMYTCDataView`, `GetTXKCData` khỏi [`handlers/activity/icon_panels.go`](../internal/presentation/rtmp/handlers/activity/icon_panels.go) và [`handlers/activity/handler.go`](../internal/presentation/rtmp/handlers/activity/handler.go).
- **`ID 13` (`NineFloor`):** Gỡ `InitNineFloorPanel` khỏi `phase6events` ([`application/phase6events/panel_inits.go`](../internal/application/phase6events/panel_inits.go), [`handlers/phase6events/panel_inits.go`](../internal/presentation/rtmp/handlers/phase6events/panel_inits.go)); triển khai thật tại [`application/instance/trials_nine.go`](../internal/application/instance/trials_nine.go) + [`handlers/instance/handler.go`](../internal/presentation/rtmp/handlers/instance/handler.go) đọc `FeatureNineFloor` với ICT daily reset.
- **`ID 33` (`getFLottData`):** Gỡ khỏi [`handlers/maze/handler.go`](../internal/presentation/rtmp/handlers/maze/handler.go); triển khai `GetFLottData` tại [`application/lotto/phase6c_draws.go`](../internal/application/lotto/phase6c_draws.go) & [`handlers/lotto/phase6c_draws.go`](../internal/presentation/rtmp/handlers/lotto/phase6c_draws.go).
- **`ID 79` (`XCDS`):** Triển khai `XCDSGetData`, `XCDSGetRank` (`r/rank/cid/sn/name/s/score` theo `seasonKey()`), sửa `XCDSEndThisRound` dùng cờ `roundSettled` thay `state == 2` tại [`application/minigame/xcds.go`](../internal/application/minigame/xcds.go), và đăng ký `XCDSOpenShop` (`onOpenShop(127)`) tại [`handlers/minigame/summer_xcds.go`](../internal/presentation/rtmp/handlers/minigame/summer_xcds.go).
- **`ID 80` (`TXKC`):** Triển khai `GetTXKCData` tại [`application/phase6events/mytc_txkc_mczd.go`](../internal/application/phase6events/mytc_txkc_mczd.go) và đăng ký `GetTXKCData` + `OpenTXKCShop` (`onOpenShop(132)`) tại [`handlers/phase6events/mytc_txkc_mczd.go`](../internal/presentation/rtmp/handlers/phase6events/mytc_txkc_mczd.go).
- **`ID 82` (`MYTC`):** Thêm interface `ItemConsumer` (`HasPermanentEquip`, `ConsumeItemByTemplate`) trong [`application/phase6events/service.go`](../internal/application/phase6events/service.go) (implement trên `phase5ItemAdapter` tại [`cmd/gameserver/main.go`](../cmd/gameserver/main.go)); triển khai `GetMYTCDataView`, `ActiveMYTCItem` (`3` trang bị vĩnh viễn + `599` vàng), `UpdateMYTCItem` (tiêu hao `6874` theo `data_tbl_mytc_detail.cost`), và cộng chỉ số bộ `data_tbl_mytc_suit` qua [`statfeature/mytc_bonus.go`](../internal/application/statfeature/mytc_bonus.go) (`applyMYTCBonus`).
- **`ID 83` (`MCZD`):** Triển khai `GetMCZDData` + reset `dayKey` ICT (`todaypnt`, `mytimes`, `allpnt`, `totaltimes`) tại [`application/phase6events/mytc_txkc_mczd.go`](../internal/application/phase6events/mytc_txkc_mczd.go) & [`handlers/phase6events/mytc_txkc_mczd.go`](../internal/presentation/rtmp/handlers/phase6events/mytc_txkc_mczd.go).

### Nhóm P0.3 — Vá Lỗ Hổng Kinh Tế & Mất Vàng Oan
- **`ID 21 & 23` (`Lotto`):** Thêm khóa per-character `charLocks` ([`application/lotto/service.go`](../internal/application/lotto/service.go)) và đảo kiểm tra `len(*bag)+spins > lottoBagCap` lên trước khi `DeductBasicCurrency` trong [`application/lotto/phase6c_draws.go`](../internal/application/lotto/phase6c_draws.go).
- **`ID 54` (`RebateEveryday`):** Áp dụng `rebateEverydayCatalog` (`4724:100`, `4725:200`, `4753:300`, `4674:150`) trong [`application/phase6events/rebate_mojin_groupon_wishes.go`](../internal/application/phase6events/rebate_mojin_groupon_wishes.go) từ chối `iid` giả mạo; đồng bộ `conf.iInfo`/`data`/`exp` trong [`application/phase6events/panel_inits.go`](../internal/application/phase6events/panel_inits.go).
- **`ID 67` (`StoneToGold`):** Trừ `50` vàng (`stoneToGoldCost`), thêm `dayKey` ICT reset (`left = 5`), đồng nhất payload tại [`application/phase6events/seasonal_events.go`](../internal/application/phase6events/seasonal_events.go) & [`application/phase6events/panel_inits.go`](../internal/application/phase6events/panel_inits.go).
- **`ID 77` (`PetArena`):** Mở rộng `CharacterRepository.Update`; triển khai `BuyExtraFight` (bỏ qua `args[0]`, tính phí `(curMax-19)*5`, trần `30`), `ClearCooldown` trừ `100` vàng, và `ClaimSeasonReward` cộng vàng + EXP thật tại [`application/petarena/service.go`](../internal/application/petarena/service.go) + [`handlers/petarena/{handler,fights,data}.go`](../internal/presentation/rtmp/handlers/petarena/handler.go).

### Nhóm P0.4 — `Double Exp` & `Sunken` Combat Hook
- **`Độc lập #3` (`Double Exp`):** Thêm `IsDoubleExpWindow` (`18 <= hourICT < 22`) nhân `2.0x` trong `expMultiplier()` tại [`application/combat/service.go`](../internal/application/combat/service.go).
- **`ID 85` (`Sunken`):** Cập nhật `CompleteRun` đánh dấu `"cleared_"+weekKey` cho toàn bộ tổ đội và thêm `OnSunkenBattleEnd` (map `621..645`: trừ `Lives` khi thua, cập nhật `Stage`/`Floor` khi thắng, gọi `CompleteRun` ở map `645`) tại [`application/sunken/service.go`](../internal/application/sunken/service.go); nối `SunkenBattleRecorder` vào `combat.Service.EndBattle` tại [`application/combat/service.go`](../internal/application/combat/service.go) và [`cmd/gameserver/main.go`](../cmd/gameserver/main.go).

### Kiểm chứng song song `ALREADY_FIXED` (từ `FIX_26`)
- **`ID 43` (`trialsPanelInit`, `TrialsStart`/`TrialsOut`):** Đã nằm ở `handlers/instance/trials.go` + `scene_transport.go`.
- **`ID 44` (`DotaGotoMap`):** Đã dùng `scene_transport.go`.
- **`ID 81` (`HMT`):** Đã chuyển sang `handlers/instance/hmt.go` + `application/instance/hmt_rooms.go`.
- **`ID 84 & 85` (Flash `ActivityCanvas` ID `> 83`):** Đã được `callback_activity_flash.go` lọc riêng cho kết nối Flash `!IsWebSocket()`, giữ nguyên cho H5 `IsWebSocket()`.

---

## 4. Cách kiểm tra & Kết quả

### Unit Tests hồi quy mới thêm (`15` file test)
- `handlers/instance/dxd_ninefloor_fix27_test.go`, `handlers/sunken/handler_fix27_test.go`, `application/sunken/combat_hook_fix27_test.go`
- `handlers/pk/room_fix27_test.go`, `handlers/maze/handler_fix27_test.go`, `handlers/crosspk/handler_fix27_test.go`, `handlers/minigame/xcds_transport_fix27_test.go`, `handlers/bloodybattle/handler_fix27_test.go`, `handlers/magicking/handler_fix27_test.go`
- `application/lotto/fix27_test.go`, `application/phase6events/fix27_p0_test.go`, `application/statfeature/mytc_bonus_fix27_test.go`
- `application/petarena/fix27_test.go`, `handlers/petarena/fix27_test.go`, `application/combat/double_exp_fix27_test.go`

### Quality Gate (`logs/build_test_fix27_20261218.log`)
| Hạng mục | Lệnh / Phạm vi | Kết quả |
|---|---|---|
| Kiểm tra `onChangeScene` | Quét toàn bộ `.go` ngoài test trong `internal/`, `cmd/` | `0` lời gọi còn sót |
| Kiểm tra Inline Comment | `git diff` + toàn bộ file `.go` mới | `0` inline comment mới |
| Static Analysis | `GOARCH=amd64 go vet ./...` | Exit `0` |
| Binary Build | `GOARCH=amd64 go build -o bin/gameserver.exe ./cmd/gameserver` | Exit `0` |
| Full Regression Suite | `GOARCH=amd64 go test -p 4 -count=1 ./...` | **`138` package PASS** (gồm `onlinecompat/handler_test.go`) |
| Race Detector | `CGO_ENABLED=1 GOARCH=amd64 go test -race -p 1 -count=1` (`22` package đã chạm) | **`22/22` package PASS (`0` data race)** |
| Docker Live Stack | `docker compose -f docker/docker-compose.yml up -d --build mcgame-server` | Container `Up`, nạp **`92` bảng / `179,782` bản ghi**, `line_count: 3`, `boss_loot=30`, cổng `1935`/`8080`/`8081` sẵn sàng, `0` panic |
