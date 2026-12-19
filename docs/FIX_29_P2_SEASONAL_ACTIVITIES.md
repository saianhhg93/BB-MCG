# `FIX_29` — Đợt 3 (P2): Hoàn Thiện `22` Sự Kiện Mùa & Bảng Đấu (`ACTIVITIES_AUDIT.md`)

> **Ngày hoàn tất:** 2026-12-19  
> **Phạm vi:** `22` mục P2 trong [`ACTIVITIES_AUDIT.md`](reports/ACTIVITIES_AUDIT.md) (`ID 1, 4, 5, 11, 13, 31, 36, 37, 40, 43, 45, 46, 47, 48, 52, 56, 60, 70, 73, 74, 78, 83`). **Giữ nguyên `enable=false`** trong `data.data_tbl_activity` cho các sự kiện theo mùa để GM chủ động bật/tắt trên Admin Dashboard.  
> **Build & Test Log:** [`logs/build_test_fix29_20261218.log`](../logs/build_test_fix29_20261218.log)  
> **Rà soát `PRODUCTION_DESIGN.md`:** File `docs/PRODUCTION_DESIGN.md` không tồn tại trong repo; đã đối chiếu với `FEAT_10_PERFORMANCE_AND_STORAGE_OPTIMIZATION.md` và [`cache-write-behind.md`](memory/cache-write-behind.md):
> - `mczdReplayStore` giới hạn cứng `mczdMaxCachedReplays = 200` FIFO có `sync.RWMutex`, không rò RAM.
> - `RecordGoldSpend` gộp chung vào `st["consume"]`, `st["monthWelfare"]`, và `st["mojin"]` trong cùng một lần `loadState/saveState` của `deductGold`, không nhân đôi lượt ghi DB.
> - Không sinh thêm goroutine/ticker nền mới (`BloodyBattle` tiếp tục chạy trên `events.LifecycleScheduler` 30s sẵn có).

---

## 1. Hiện tượng

Nhóm sự kiện mùa (`enable=false`) trong [`ACTIVITIES_AUDIT.md`](reports/ACTIVITIES_AUDIT.md) còn thiếu một số RPC, dữ liệu mock cứng hoặc chưa kiểm tra ngưỡng nhận thưởng:

1. **Tích lũy tiêu phí & phúc lợi tháng (`ID 1, 4, 56, 78`):** `GetConsumeAwardList`/`GetStageConsumeAwardList` trả cứng `750` và `300/1500/2500`; `TakeConsumeAward`/`TakeStageConsumeAward` chưa kiểm tra ngưỡng tiêu vàng; `deductGold` chưa tự cộng dồn `monthWelfare.totalCost` và `consume.total`; `GetConsumeNoticeData` chưa đọc tổng tiêu phí thật.
2. **Panel mùa thiếu RPC / kiểm tra điều kiện (`ID 11, 36, 37, 45, 47, 74`):**
   - `ID 11` (`ManagePlan`): Thiếu `getManagePlanInfo`, `leftTime1..3` trả cứng `0`, chưa chặn nhận sớm mốc ngày 2/3.
   - `ID 36` (`TreasureBowl`): Thiếu RPC `buyTreasureBowl` để mua vật phẩm từ Tụ Bảo Bồn.
   - `ID 37` (`ExtractCard`): Thiếu ICT `dayKey` reset và chưa chặn nhận thưởng khi chưa rút đủ `lvl` lần.
   - `ID 45` (`Groupon`): Thiếu danh mục gói cố định, RPC `buyGroupon`, và bộ đếm người mua toàn server.
   - `ID 47` (`WorldCup`): Thiếu `6` RPC (`initWorldCupPanelData`, `getWorldCupRank`, `getWorldCupFreePoint`, `updateCharWorldCupData`, `updateCharWorldCupDataByGold`, `addWorldCupPointByGold`).
   - `ID 74` (`ShowTime`): `GetShowTimeInfo` trả cứng `{"1":{"v":0},"2":{"v":0}}` thay vì đọc phiếu bầu thật từ `social.Service`.
3. **Gameplay / Bảng xếp hạng / Mail tổng kết (`ID 13, 31, 40, 46, 60, 83`):**
   - `ID 13` (`NineFloor`): `GetNineBossRankByClient` trả mock `"Player1"/"CrossPlayer1"`.
   - `ID 31` (`CrossPK`): `GetBetData` thiếu ghép cặp vòng loại `bracket`.
   - `ID 40` (`FlopPass`): `InitFlopPassData`/`LoadFlopRank` trả cứng `rank: []` và `myRank: -1`.
   - `ID 60` (`BloodyBattle`): `lastTime` trả cứng `600`, `EnterArena` chưa hỗ trợ khóa khung giờ `strictWindow`, `EndEvent` chưa gửi thư phần thưởng top 1..20.
   - `ID 83` (`MCZD`): `StartFightMCZD` hardcode thắng `100%` (`result: 1`) và `ReplayMCZDFight` là no-op rỗng.
   - `ID 5, 43, 46, 48, 52, 70, 73`: Xác nhận smoke-test / chia sẻ backend đã hoàn thiện ở `FIX_26`–`FIX_28`.

---

## 2. Nguyên nhân gốc rễ

1. Khi bổ sung `phase6events` và `bloodybattle` ở `FEAT_07`/`FEAT_08C`, các nhánh tích lũy chi tiêu, bộ đếm toàn server, và gửi mail tổng kết còn để stub an toàn.
2. `social.Service` đã lưu phiếu bầu `ShowTime` vào Postgres (`UpsertShowtimeVote`/`ListShowtimeVotes`), nhưng `activity.Handler.GetShowTimeInfo` chưa có cổng đọc chung (`ShowTimeProvider`).
3. `WorldCupPanel.as` dùng `6` RPC notify-only riêng biệt chưa được đăng ký và chưa được đưa vào `ws_notify_rpcs.go`.

---

## 3. Giải pháp đã triển khai

- **Consume Tracking & Notice (`ID 1, 4, 56, 78`):** `phase6events.Service.deductGold` tự động gọi `RecordGoldSpend` cộng dồn `monthWelfare.totalCost` (theo tháng ICT), `consume.total`/`stage0..2` (theo ngày ICT), và `mojin.interNum`. `TakeConsumeAward` (`>= 100`) & `TakeStageConsumeAward` (`[100, 500, 1000, 2000, 5000, 10000]`) chặn nhận non (`code=3`). `activity.Handler` đọc tổng thật qua `ConsumeTotalProvider` cho `GetConsumeAwardList`, `GetStageConsumeAwardList`, và `GetConsumeNoticeData`.
- **`ManagePlan` (`ID 11`):** Lưu `buyAt` khi mua, tính `leftTime1..3` thật theo `buyAt + 86400*(n-1)`, chặn nhận sớm mốc 2/3, và đăng ký Responder RPC `getManagePlanInfo`.
- **`TreasureBowl` (`ID 36`) & `ExtractCard` (`ID 37`):** Thêm `BuyTreasureBowl` (giá server `20` vàng, `idx 0..5`, ghi `AddEventBroadcast` đúng `10` tham số); thêm ICT `dayKey` reset và điều kiện `drawn >= lvl` cho `ExtractCard`.
- **`Groupon` (`ID 45`):** Thêm `grouponCatalog` (`1..3`, `100/200/300` vàng), bộ đếm `grouponCounts` toàn server (bảo vệ bằng `memMu`), `BuyGroupon` & Responder RPC `buyGroupon`.
- **`WorldCup` (`ID 47`):** Tạo `application/phase6events/worldcup.go` & `handlers/phase6events/worldcup.go` triển khai đủ `6` RPC khớp `WorldCupPanel.as` (gồm `onInitWorldCupPanelData` 8 tham số, `onGetWorldCupRank`, `onUpdateCharWorldCupData`) và thêm `6` RPC notify-only vào `ws_notify_rpcs.go`.
- **`ShowTime` (`ID 74`):** Thêm `social.Service.GetShowTimeEntries` và nối `ShowTimeProvider` vào `activity.Handler.GetShowTimeInfo` để đọc trực tiếp phiếu bầu thật từ Postgres (tránh split-store).
- **`FlopPass` Rank (`ID 40`):** Thêm `RankLister` & `GetRankings` vào `floppass.Service`, nối `flopPassRankAdapter` tại `cmd/gameserver/main.go`.
- **`BloodyBattle` (`ID 60`):** Tính `lastTime` thật tới mốc `19:20/19:30/19:55/20:00` ICT (`secondsUntilNextBBPhase`), nối `SetStrictWindowProvider(configStore.WorldBossStrictWindow)` cho `EnterArena`, và gửi thư hệ thống (`SendSystemMail` dùng `StackCount`) cho top `1..20` khi `EndEvent`.
- **`MCZD` (`ID 83`):** Tạo `application/phase6events/mczd_replay.go` mô phỏng `5` trận `pos 5..9` qua `petarena.NewBattleSimulator()`, cache FIFO `200` bản ghi, và phát `onBattleReplay` → `onBattlePlayList` → `onWatchEnd` trong `ReplayMCZDFight`.
- **`CrossPK` (`ID 31`) & `NineFloor` Rank (`ID 13`):** Thêm ghép cặp tứ kết `bracket` trong `crosspk.Service.GetBetData`; thay mock `"Player1"/"CrossPlayer1"` ở `GetNineBossRankByClient` bằng `NineBossRankProvider` (`nineBossRankAdapter` tại `cmd/gameserver/main.go`).
- **`SummerGames` (`ID 46`):** Thêm smoke-test `summer_games_fix29_test.go` cho cả 6 trò (`Duiduipeng`, `Sudoku`, `HorseRace`, `Monopoly`, `Diabetes`, `Wasteland`).

---

## 4. Cách kiểm tra (Flash & H5 + Quality Gate)

| Hạng mục kiểm tra | Kết quả |
|---|---|
| Kiểm tra comment Go (`git diff --unified=0 -- "*.go"`) | **0 inline comment mới** |
| `go vet ./...` & `GOARCH=amd64 go build -o bin/gameserver.exe ./cmd/gameserver` | **exit 0** |
| `GOARCH=amd64 go test -p 4 -count=1 ./...` (gồm `onlinecompat/handler_test.go`, `ws_notify_rpcs_fix29_test.go`, 5 bộ test mới `*_fix29_test.go`) | **100% PASS** toàn bộ repository |
| `CGO_ENABLED=1 GOARCH=amd64 go test -race -p 1 -count=1` trên `12` package đã chạm | **`12/12` PASS (`0` data race)** |
| Tương thích Flash vs H5 | `6` RPC WorldCup notify-only bị chặn `_result` trên WS; `5` Responder (`getManagePlanInfo`, `buyGroupon`, `buyTreasureBowl`, `getConsumeNoticeData`, `getConsumeAwardList`) giữ `_result`; `data.data_tbl_activity` giữ `enable=false` cho sự kiện mùa |
| Docker `mcgame-server` rebuild | Xem log chi tiết tại [`logs/build_test_fix29_20261218.log`](../logs/build_test_fix29_20261218.log) |
