# FIX_21 — Chuẩn Hóa Múi Giờ ICT (`UTC+7`), Persistence Trạng Thái RAM & Event Lifecycle Schedulers

**Ngày thực hiện:** 2026-12-18  
**Phạm vi:** Đợt 4 (`FIX_21.1` → `FIX_21.4`) theo [`docs/plans/2026-12-18_01_GAME_LOGIC_AUDIT_FIX_PLAN.md`](plans/2026-12-18_01_GAME_LOGIC_AUDIT_FIX_PLAN.md).

---

## 1. Hiện tượng

1. **Lệch múi giờ reset ngày/tuần/tháng (`UTC` / local host vs `UTC+7` ICT):** Nhiều service và handler dùng `time.Now().UTC().Format("2006-01-02")`, `time.Now().Weekday()`, hoặc giờ local của host container khiến reset ngày diễn ra lúc `07:00` sáng Việt Nam thay vì `00:00 ICT`.
2. **Mất trạng thái khi restart, race condition & lỗi format DTO:**
   - `sendCombineBuy`, `rewardStates` (quà online), `findBackStates`, và `worldboss.progress`/`bossHP` lưu trên RAM bị mất sau restart; `PlayerRewardState` thiếu mutex bảo vệ truy cập đồng thời và `TakeNewGift`/`TakeSPGift`/`sendCombineBuy` trả raw item payload thay vì `BuildClientItemDTO`.
   - `FindBack` chưa chặn nhận lại hay kiểm tra đủ tiền trước khi ghi EXP.
3. **Reset chu kỳ & thiếu bảo vệ nghiệp vụ:**
   - `Astrology` không reset công thức theo ngày và chỉ hiển thị thiếu so với đủ `5` công thức.
   - `MagicCrystal` reset lệch Chủ Nhật `24:00 ICT`, chuỗi đếm ngược cứng và có thể lệch khi lưu `char` thất bại.
   - `VIP Shop` / `PM Operation` dùng khóa tháng/ngày không gắn năm (lặp khóa qua năm mới), thiếu `case 24` Findback, và `BuyVIPShopItem` thiếu lock từng người chơi / ghi quota mua trước khi kiểm tra đủ vàng.
   - `BossDailyFinishByCard` không kiểm tra giới hạn `16` lượt/ngày và không reset lượt khi sang ngày mới.
   - `Auction` không có job thu hồi các phiên đấu giá quá hạn (`StatusActive` treo vĩnh viễn).
4. **Thiếu vòng đời sự kiện tự động & sai lệch dữ liệu thời gian:**
   - `WorldBoss` (`20:00–20:30 ICT`), `BloodyBattle` (`19:30–20:00 ICT` + Map `110` kill/score), `MagicKing` (lịch Thứ 6/7/CN hàng tuần + tổng kết hạng `AwardTier` `1..5`), và `Sunken City` (kiểm tra tổ đội `3..5`, `DXDGetIn` đọc sai map trả về, nhận `TakeTopAward` khi chưa `Cleared`, và không thu hồi phòng quá `120` phút) thiếu scheduler vận hành đồng nhất.
   - Bảng `data.data_tbl_activity` mới mở đến ID `83` (thiếu `84` MagicKing và `85` Sunken), `startedActList` gửi `84` bản ghi.
   - `checkEventDateRange` (`npc_time.go`) dùng `SplitN(dateRange, "-", 2)` bị hỏng với chuỗi có hậu tố `|12-20` hoặc `|anniversaryActive` và fail-open trả `true`; `TakeFeastGift` / `GetCurrentFeast` chưa lọc theo `Feast.At`.

---

## 2. Nguyên nhân gốc rễ

- Chưa có package chuẩn hóa múi giờ game (`ICT UTC+7`), nên mỗi package tự gọi `time.Now()` hoặc `.UTC()`.
- Một số tính năng hoạt động (`sendCombineBuy`, `rewardStates`, `findBackStates`) chưa đấu nối vào `statfeature.Repository` (`player.character_feature_states`), hoặc chỉ giữ state trong `sync.Map`/map cục bộ.
- `ShopService.BuyVIPShopItem` gọi `RecordPurchase` hoặc sửa state không theo thứ tự atomic kèm rollback khi `charRepo.Update` lỗi; `BossDailyFinishByCard` bỏ qua hàm kiểm tra `16` lượt dùng chung.
- Bảng `data.data_tbl_activity` có CHECK constraint `"data_tbl_activity_id_range" CHECK (id >= 0 AND id <= 83)` chặn ID `84..85`.
- Không có scheduler chung định kỳ gọi `Tick` cho các sự kiện theo khung giờ ICT.

---

## 3. Giải pháp

1. **Chuẩn hóa múi giờ `pkg/gametime` (`UTC+7` ICT):**
   - Tạo `pkg/gametime/gametime.go` (`ICT`, `Now`, `InICT`, `DayKey`, `CompactDayKey`, `MonthKey`, `ISOWeekKey`, `StartOfDay`, `StartOfWeekMonday`, `NextWeekMonday`, `CycleDayMDW`) và chuyển `models.GameTimezone = gametime.ICT`.
   - Đồng bộ toàn bộ 35+ service/handler về ICT.
2. **Persistence & Concurrency (`FIX_21.2`):**
   - Thêm `FeatureSendCombine`, `FeatureOnlineRewards`, `FeatureFindBack` vào `internal/domain/statfeature/statfeature.go`.
   - Persist `sendCombineBuy`, `rewardStates` (thêm `PlayerRewardState.mu sync.Mutex` + `BuildClientItemDTO`), và `findBackStates` (kiểm tra đã nhận & đủ tiền trước khi mutate).
   - Bổ sung `progressDate` rollover lúc `00:00 ICT` và hydrate DB từ `ListWorldBossRanks` cho `worldboss.Service`.
3. **Sửa chu kỳ Reset, Rollback & Auction Sweeper (`FIX_21.3`):**
   - `astrology`: thêm reset ngày ICT và đầy đủ `5` công thức (`1..5`).
   - `magiccrystal`: reset Chủ Nhật `24:00 ICT` (`ISOWeekKey`), tính countdown `"D|H|M"` thực tế, và `persistWithRollback` (save `char` trước, lỗi rollback tinh thể).
   - `activity`: key VIP có năm (`YYYY-MM`, `"year"` trên progress) + `case 24` Findback; giới hạn `16` lượt và reset ngày ở `BossDailyFinishByCard`.
   - `shop`: thêm `vipBuyLocks` (`sync.Map`) và đảo thứ tự trừ vàng + giao đồ + `charRepo.Update` (có rollback) trước `RecordPurchase`.
   - `auction`: thêm `StatusExpired = 3`, `ListExpiredActiveIDs`, `SweepExpired` và goroutine quét mỗi 5 phút trong `cmd/gameserver/main.go`.
4. **Event Lifecycle Schedulers, `data_tbl_activity` `84/85`, & Lọc `Feast.At`/`npc_time` (`FIX_21.4`):**
   - Thêm `worldboss.Service.{SetBroadcaster,IsActive,StartEvent,EndEvent,Tick}`, `bloodybattle.Service.{SetBroadcaster,IsActive,StartEvent,EndEvent,Tick,OnMap110BattleEnd}` gắn vào `combat.Service.EndBattle` (Map `110`), `magicking.Service.{buildWeeklySchedule,Tick}` + phase gate `Enroll`, `sunken.Service.{CompleteRun,ExpireTimedOutRuns}` + strict team `3..5` + kiểm tra `r.Cleared` trong `TakeTopAward`, và sửa `DXDGetIn` đọc `res["f"]`.
   - Tạo `internal/application/events/lifecycle_scheduler.go` (30s ticker) và wire trong `cmd/gameserver/main.go` (Start + Stop khi shutdown + telemetry chuyển map `67` khi hết hạn Sunken).
   - Mở rộng CHECK constraint `data_tbl_activity_id_range` lên `0..85` và thêm ID `84`/`85` trong `supabase/seeds/zzz_fix21_activity_84_85.sql`; nâng `startedActList` lên `86` trong `login.go` & `backlog_panels.go`. *(Ghi chú vận hành: cần chạy `supabase db diff --db-url "$DB_URL" -f fix21_activity_id_range` trên máy có cài Supabase CLI để capture CHECK constraint vào `supabase/migrations/`).*
   - Xuất khẩu `models.MatchScheduleAt` & `models.IsFeastActiveAt`, sửa `checkEventDateRange` hỗ trợ `|H1-H2` và fail-closed khi sai ngày; cập nhật `TakeFeastGift` & `GetCurrentFeast` lọc theo lễ hội đang active.

---

## 4. Cách kiểm tra

Toàn bộ kết quả kiểm tra được lưu UTF-8 tại `logs/build_test_fix21_20261218.log`:
1. **Static analysis & Build:**
   - `GOARCH=amd64 go vet ./...` — **PASS** (`exit 0`).
   - `GOARCH=amd64 go build -o bin/gameserver.exe ./cmd/gameserver` — **PASS** (`exit 0`).
2. **Full Unit & Regression Test Suite:**
   - `GOARCH=amd64 go test -p 4 -count=1 ./...` — **100% PASS** (`exit 0`).
3. **Race Detector (`-race -p 1`):**
   - `GOARCH=amd64 CGO_ENABLED=1 go test -race -p 1 -count=1` trên tất cả 15 package liên quan (`pkg/gametime`, `internal/gamedata/models`, `internal/application/{worldboss,bloodybattle,magicking,sunken,events,astrology,magiccrystal,activity,shop,auction,phase6events}`, `internal/presentation/rtmp/handlers/{activity,sunken}`) — **15/15 PASS (`RACE_OK`, `exit 0`)**.
4. **Runtime & Database:**
   - `docker compose -f docker/docker-compose.yml up -d --build mcgame-server` thành công (`mcgame-server` & `supabase-db` healthy, nạp `92` bảng / `179,782` bản ghi, `Monolith server started` không lỗi).
   - Truy vấn `data.data_tbl_activity WHERE id IN (84, 85)` trả về đủ 2 bản ghi (`Ma Pháp Chi Vương`, `Thành Phố Chìm Đắm`, `enable=t`).
