# FIX_18 — Bảo Mật Admin HTTP, Chống Dupe Kinh Tế/Sự Kiện & An Toàn Shutdown (Đợt 1)

**Ngày thực hiện:** 2026-12-18  
**Phạm vi:** `cmd/gameserver`, `internal/infrastructure/{config,adminhttp,rtmp,cache}`, `internal/domain/character`, `internal/application/{shop,mail,auction,trade,center,phase6events,floppass,pk,sth,maze,minigame}`, `internal/presentation/rtmp/handlers/{guild,activity,combat}`, `dashboard/src/app/api/activities/route.ts`, `docker/docker-compose.yml`

---

## 1. Hiện tượng / Vấn đề
1. **Lỗ hổng bảo mật Admin HTTP nội bộ & WebSocket Origin:**
   - Toàn bộ 5 route quản trị `/api/admin/*` dùng chung listener/mux `0.0.0.0:8080` với các route public (`/tcn`, `/scene`, `/voice/`).
   - `4/5` route (`/api/admin/players/sessions`, `send-item`, `action`, `activities/broadcast`) không kiểm tra xác thực; `/api/admin/gamedata/reload` bị **fail-open** khi `Secret == ""`; thiếu `ReadHeaderTimeout` trên `*http.Server`; `dashboard/src/app/api/activities/route.ts` gọi broadcast không gửi secret; nâng cấp WebSocket (`upgradeWebSocket`) không kiểm tra `Origin`.
2. **Lỗi bơm tiền âm / overflow & con trỏ sống `PlayerCache`:**
   - `guild.ContribMoney` không chặn số âm (`silver < 0 || gold < 0`) → truyền số âm tự cộng tiền; thiếu kiểm tra tràn `int64`.
   - `shop.BuyItem`, `BuySystemItem`, `BuySystemItemMulti` không chặn `amount <= 0` hoặc tràn `int64` khi nhân đơn giá.
   - `PlayerData.GetCharacter()` trả con trỏ `*Character` sống trực tiếp → nếu step sau lỗi (túi đầy, lỗi đính kèm, lỗi tạo guild, lỗi gửi món 2 ở `send_combine_buy`), tiền bị trừ trên RAM vẫn bị flush xuống DB. `BBGoldRelive` trừ nhầm `char.MoneyBind` thay vì `char.Gold`.
3. **Lỗ hổng tách Transaction ở Mail, Auction, Trade:**
   - `mail.TakeMail` có thể cộng tiền/item từng phần ngoài transaction khi túi không đủ chỗ cho toàn bộ đính kèm hoặc commit DB thất bại.
   - `auction.Buyout` / `CancelAuction` / `CreateAuction` thiếu hoàn tiền/đồ khi lỗi ghi DB hoặc bỏ qua lỗi `SendSystemMail`.
   - `trade.executeTrade` không có khóa theo cặp nhân vật và không hoàn nguyên item đã xóa bên initiator nếu bước xóa của target hoặc `charRepo.Update` thất bại.
4. **Mất dữ liệu dirty cache khi shutdown:**
   - `center.Service.Stop()` đóng `stopChan` rồi return ngay không chờ `SaveAllDirty`; `rtmp.Server.Stop()` không chờ `RemoveConnection`/`SaveAndEvict` xong; `hotStates` không được flush trước khi đóng Redis/Postgres.
5. **Khai thác tạo đồ & nhận thưởng vô hạn ở Events & Minigames:**
   - `phase6events` (`GetAnniTurnTableAward`, `ExchangeWaWaItem`, `BuyMonthWelfareItem`, `BuyManJiuJianItem`, `AddDragonBallNum`, `FreshCharTreasureBowl`...), `floppass.Reborn`, `pk.ToggleReadyOrStart` (bật hàng chờ đã thưởng 3v3), `sth.ResolveStop` (không cần tung xúc xắc), `maze` (`ConfirmStep`/`LotteryDraw`/`AnswerQuestion`), `minigame` (`SmallGame`, `Monopoly`, `Duiduipeng`/`Sudoku`, `TripleTown`, `XCDS`).

---

## 2. Nguyên nhân gốc rễ
- `adminhttp.Server` khởi tạo 1 `http.ServeMux` duy nhất cho cả Nginx public proxy (`:8080`) và dashboard nội bộ; `authorizeAdminRequest` trả `true` khi `secret == ""`.
- `PlayerData` chia sẻ cùng pointer `*character.Character` và giữ chung map reference (`GuideLog`, `PMProcessData`, `PetGuardData`, `BossDaily`) giữa caller, cache và background dirty-flusher.
- Một số dịch vụ kinh tế thực hiện trừ tiền / cộng vật phẩm đa bước không kiểm tra trước dung lượng túi hoặc không snapshot để rollback khi bước sau lỗi.
- Chuỗi `Stop()` thiếu đồng bộ (`WaitGroup` / `doneChan`) và thứ tự `defer` khiến kết nối Redis/DB bị đóng trong khi worker flush cuối cùng còn đang chạy.
- Các handler sự kiện/minigame P6B–P6C tin tham số `itemID`/`cost` từ client hoặc thiếu cờ tiêu thụ 1 lần (`pendingStop`, `pendingAward`, `claimedScore`, `paid`).

---

## 3. Giải pháp đã áp dụng
1. **Tách listener Admin & bảo mật HTTP/WS (`FIX_18.1`):**
   - `config.AdminHTTPConfig` bổ sung `AdminHost` (`127.0.0.1`), `AdminPort` (`8081`), `WSAllowedOrigins`; Docker Compose map `8081` nội bộ cho `dashboard` và giữ `8080` chỉ cho `/tcn`, `/scene`, `/voice/`, `/health`.
   - `adminhttp` dùng `requireAdminAuth` bọc toàn bộ 5 route `/api/admin/*`, chuyển `authorizeAdminRequest` sang **fail-closed** (`secret == ""` hoặc `secret == "admin"` trong `production` bị từ chối), đặt `ReadHeaderTimeout = 10s`, cập nhật `dashboard/src/app/api/activities/route.ts` gửi đủ header `X-Admin-Secret` + `Authorization: Bearer`.
   - `rtmp/ws_conn.go` kiểm tra `Origin` (reject `403 Forbidden` nếu sai domain/null).
2. **Bảo vệ Cache Snapshot, Guard Tiền Tệ & `BBGoldRelive` (`FIX_18.2`):**
   - Tạo `Character.Clone()` (`internal/domain/character/clone.go`), cập nhật `PlayerData` (`GetCharacter`/`SetCharacter`/`GetDirtySnapshot`/`UpdateCharacterPosition`/`UpdateCharacterStats`) và `PlayerCache.UpdateCachedCharacter` dùng bản sao sâu, **giữ nguyên hoàn toàn cơ chế write-behind** của `CachedCharacterRepository.Update()`.
   - Chặn số âm/overflow và bổ sung rollback trong `guild.ContribMoney`, `guild.AddGuild`, `shop` (`BuyItem`, `BuySystemItem`, `BuySystemItemMulti`), và `activity.BuySendCombine`.
   - Sửa `BBGoldRelive` (`handlers/combat/recovery.go`) trừ `char.Gold` (`onUPP: {"gold": ...}`).
3. **An toàn Giao dịch & Rollback (`FIX_18.3`):**
   - `mail`: pre-check `GetBagRemainingSlots` đủ số đính kèm, snapshot túi trước khi nhận để rollback mọi stack đã tạo nếu lỗi/commit fail, retry+log COD mail.
   - `auction`: rollback phí đăng/đồ/tiền mua khi DB fail, retry+log mail trả đồ/tiền bán.
   - `trade`: khóa theo cặp `lockCharacterPair(id1, id2)` chống deadlock/race, chặn số âm và hoàn nguyên vật phẩm đã xóa nếu step sau lỗi.
4. **Graceful Shutdown Chuẩn Thứ Tự (`FIX_18.4`):**
   - `HotStateBuffer.StopSync` bọc `sync.Once`; thêm `PlayerCache.FlushAndStopAllHotStates`; `rtmp.Server.RemoveConnection` dùng `LoadAndDelete` và `rtmp.Server.Stop` drain đồng bộ mọi kết nối; `center.Service.Stop` chờ `doneChan` của `SaveAllDirty` (timeout 15s); `cmd/gameserver/main.go` chạy đúng thứ tự `rtmpServer.Stop()` → `adminServer.Stop()` → `playerCache.FlushAndStopAllHotStates()` → `centerService.Stop()` → đóng Redis/DB.
5. **Vá Lỗ Hổng Events & Minigames (`FIX_18.5`):**
   - Chuẩn hóa kiểm tra catalog phía server, kiểm tra `if !paid`, khóa trạng thái `pendingStop`/`pendingAward`/`lotteryPending`/`questionPending`/`pendingRoll`/`pendingStartAward`, kiểm tra daily cap & delta `claimedScore`, và gỡ bỏ thưởng 3v3 sớm ở `pk.ToggleReadyOrStart`.

---

## 4. Cách kiểm tra
Toàn bộ kết quả chi tiết được lưu tại [`logs/build_test_fix18_20261218.log`](../logs/build_test_fix18_20261218.log):
1. **Go Vet & Build (`GOARCH=amd64`):**
   - `go vet ./...` → **PASS (`0` lỗi)**.
   - `go build -o bin/gameserver.exe ./cmd/gameserver` → **PASS (`0` lỗi)**.
2. **Full Unit Test Suite & Race Detector (`GOARCH=amd64`):**
   - `go test -p 4 -count=1 ./...` → **100% PASS** mọi package trong toàn repository (exit code `0`).
   - `CGO_ENABLED=1 go test -race -p 4 -count=1` trên **14/14 package đã sửa** (`cache`, `adminhttp`, `rtmp`, `center`, `shop`, `mail`, `auction`, `trade`, `phase6events`, `floppass`, `pk`, `sth`, `maze`, `minigame`) → **PASS 100%, `0` data race** (exit code `0`).
   - Bao gồm các test hồi quy mới: `auth_isolation_test.go`, `TestWebSocket_OriginAllowlist`, `player_data_test.go`, `shop/service_security_test.go`, `mail/service_rollback_test.go`, `auction/service_rollback_test.go`, `trade/service_rollback_test.go`, `center/service_test.go`, `phase6events/security_test.go`, `floppass/security_test.go`, `pk/room_service_test.go`, `sth/security_test.go`, `maze/service_test.go`, `minigame/security_test.go`.
3. **Dashboard Build & Docker Live Probes:**
   - `docker compose -f docker/docker-compose.yml up -d --build mcgame-server dashboard` → Next.js `pnpm build` (TS + ESLint) & Go build thành công (`239.8s`), `10/10` container Up.
   - `mcgame-server` khởi động sạch lỗi, nạp `92` bảng / `179,810` bản ghi, lắng nghe tách biệt `0.0.0.0:8080` (public) và `0.0.0.0:8081` (internal admin).
   - Probe nội bộ từ `mcgame-dashboard`: `:8080/api/admin/players/sessions` → **`404`**, `:8081` không secret → **`401`**, `:8081` kèm `X-Admin-Secret` → **`200`**.
   - Probe host: `http://localhost:8888/` → **`200`**, `http://localhost:8888/h5/cocos-js/cc.c96ec.js` → **`200`**, `http://localhost:3000/` → **`200`**.
