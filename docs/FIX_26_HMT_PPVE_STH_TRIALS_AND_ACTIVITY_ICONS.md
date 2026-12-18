# FIX_26 — Sửa 5 Lỗi In-Game Trên Flash & H5 (Phòng Tu Luyện Ảo Ma, Không Gian Điêu Khắc, Ô Sự Kiện Trống, Thám Hiểm Bí Cảnh, Vùng Đất Rèn Luyện)

> **Ngày hoàn thành:** 2026-12-18  
> **Phạm vi:** Khắc phục triệt để 5 lỗi phát hiện khi smoke test thực tế trên Flash Client và bảo đảm tương thích 100% cho H5 Client (`WebSocket AMF0`).

---

## 1. Hiện tượng

1. **Lỗi 1 — Phòng Tu Luyện Ảo Ma (`HMT` / `XiulianshiPanel`):**
   - Vừa mở bảng đã hiển thị nhân vật đang tu luyện ở ô cuối Phòng Tu Luyện Công Cộng (hiện nút `"Hủy bỏ tu luyện"`), thời gian đếm ngược vô lý (`499334:09:00`), tên hiển thị sai thành `"Normal"`, hình đại diện trống/sai, và vào Phòng Cao Cấp (`enterAdvRoom`) lại bật sẵn nút nhận thưởng mà không cần tích lũy thời gian.
2. **Lỗi 2 — Không Gian Điêu Khắc (`PetPVESystem`):**
   - Mở bảng Không Gian Điêu Khắc hiển thị các tầng nhưng lập tức bật popup thông báo `"Lỗi dữ liệu, vui lòng đóng bảng mở lại"` (`Language.PET_PVE_PANEL[13]`).
3. **Lỗi 3 — Thanh Hoạt động (`ActivityCanvas`) có 2 ô trống:**
   - Trên thanh danh sách sự kiện của Flash Client xuất hiện **2 ô vuông trống 48x48** không có icon hay tên sự kiện.
4. **Lỗi 4 — Thám Hiểm Bí Cảnh (`SecretTreasureHuntPanel` / `STH`):**
   - Khi mở panel gặp crash `#1069: Property openflag not found on Boolean` tại `ifShowPanel()`, đồng thời có thể phát sinh `#1009` tại `SecretTreasureHuntPanel/showPanel()` ở lần mở đầu tiên.
5. **Lỗi 5 — Vùng Đất Rèn Luyện (`TrialsPassMainPanel` / `Trials`):**
   - Khi mở panel gặp crash `#2095` / `#1069: Property trialsBtn00 not found on TrialsPassMainPanel` thông qua callback `onUpdateTrialsCharData`, và khi vào/rời ải phát callback `onChangeScene` không tồn tại trên client.

---

## 2. Nguyên nhân gốc rễ

1. **Phòng Tu Luyện Ảo Ma (`HMT`):**
   - `getHMTXLSData` và `enterPubRoom` trong [`internal/presentation/rtmp/handlers/activity/icon_panels.go`](file:///d:/MCG/internal/presentation/rtmp/handlers/activity/icon_panels.go) (đăng ký ở [`activity/handler.go`](file:///d:/MCG/internal/presentation/rtmp/handlers/activity/handler.go)) là hai stub cũ luôn đẩy `nmldata: {"name": "Normal"}` thiếu `st`/`iconCode`, trả `lev = char.Level` thô thay vì `level / 100` (cap `4`), trong khi logic thật lại nằm ở [`internal/application/instance/`](file:///d:/MCG/internal/application/instance/service.go) và [`handlers/instance/`](file:///d:/MCG/internal/presentation/rtmp/handlers/instance/handler.go).
   - Ở logic `instance` trước đây: chưa có hàm `EnterHMTPubRoom`, `BuildHMTData` gán `iconCode: 0`, đọc `startSec` thiếu fallback khi bản ghi cũ có `roomType = 1` nhưng `startMs <= 0` (gây lệch đồng hồ đếm ngược ~499334 giờ), `EndHMTRoom` cộng thưởng cố định bất kể thời gian, và `EnterHMTAdvRoom` bật sẵn `hasAward = true` ngay khi vừa ngồi vào ghế.
2. **Không Gian Điêu Khắc (`Pet PVE`):**
   - Cả Flash (`PetPVESystem.as::updatePPVEPanel` & `pppeClick`) và H5 đều đọc `ppveData.p["s" + index]` (với `index` từ `0..7`, mặc định `"s0"`) và báo popup `PET_PVE_PANEL[13]` nếu nhánh này bị thiếu (`undefined`/`null`).
   - [`PPVEService.PPVEData`](file:///d:/MCG/internal/application/pet/ppve_panel.go) trả `p: {}` rỗng cho nhân vật chưa khắc văn lần nào.
3. **2 ô sự kiện trống trên `ActivityCanvas`:**
   - Trong `ActivityCanvas.as:172`, mảng `ACTIVITY_STYLE_ARR` trên Flash chỉ định nghĩa style cho ID `0..83`. Hai hoạt động H5 mới bật từ `FIX_21` (`84` *Ma Pháp Chi Vương*, `85` *Thành Phố Chìm Đắm*) vượt quá biên mảng nên `styleName = undefined`, tạo nút trống 48x48 trên Flash.
4. **Thám Hiểm Bí Cảnh (`STH`):**
   - Cả Flash (`SecretTreasureHuntPanel.as::ifShowPanel`) và H5 đều đọc `obj.openflag` và `obj.group` (`true` = được phép vào) từ kết quả Responder của `sthPlayIsInGroup`, nhưng [`STHHandler.STHPlayIsInGroup`](file:///d:/MCG/internal/presentation/rtmp/handlers/sth/handler.go) lại trả một giá trị `bool` thuần (`#1069 Property openflag not found on Boolean`) và đảo ngược ngữ nghĩa (`inGroup && len > 1`).
   - Riêng `#1009` tại `SecretTreasureHuntPanel.showPanel()` (dòng `1706–1708` bật `.enabled` cho `secretTreasureHuntPT/XY/Auto`) phát sinh từ thứ tự khởi tạo component Flex deferred bên trong file `.as` read-only của Flash ở lần mở đầu tiên (không thuộc lỗi payload server).
5. **Vùng Đất Rèn Luyện (`Trials`):**
   - `trialsPanelInit` bị đăng ký ở [`handlers/phase6events/panel_inits.go`](file:///d:/MCG/internal/presentation/rtmp/handlers/phase6events/panel_inits.go) và đọc nhầm kho `FeatureEventsPhase6C["trials"]` nên luôn trả `nf = 0` và lại **đẩy thêm `onUpdateTrialsCharData`** ngay trong init. Khi Flash chạy `onTrialsScordUpdate()` sẽ truy cập `this["trialsBtn0" + 0]` → `trialsBtn00` (`#1069`), còn H5 chạy `refresh()` gây lặp vô tận.
   - Kho dữ liệu thật là `FeatureTrials` trong [`internal/application/instance/trials_nine.go`](file:///d:/MCG/internal/application/instance/trials_nine.go) (chưa có `TrialsPanelInit` và chưa reset `n` hàng tuần). Đồng thời `TrialsStart`/`TrialsOut`/`DotaGotoMap` trong [`handlers/instance/handler.go`](file:///d:/MCG/internal/presentation/rtmp/handlers/instance/handler.go) gửi `onChangeScene` thay vì `onSceneEnter`.

---

## 3. Giải pháp

1. **Phòng Tu Luyện Ảo Ma (`HMT`):**
   - Gỡ bỏ `getHMTXLSData`/`enterPubRoom` stub ở `handlers/activity/{handler,icon_panels,icon_panels_test}.go`.
   - Tách nghiệp vụ HMT sang [`internal/application/instance/hmt_rooms.go`](file:///d:/MCG/internal/application/instance/hmt_rooms.go) và handler sang [`internal/presentation/rtmp/handlers/instance/hmt.go`](file:///d:/MCG/internal/presentation/rtmp/handlers/instance/hmt.go), giữ `ws_notify_rpcs.go` tương thích cho cả Flash và H5:
     - `BuildHMTData` chỉ gửi `nmldata` khi `roomType == 1` (với `name: char.Name`, `iconCode` từ `PortraitResolver` theo `classID`/`gender` qua `gameDataManager.GetClass` nối tại [`cmd/gameserver/main.go`](file:///d:/MCG/cmd/gameserver/main.go), và `st` bằng ms kèm fallback `stMs <= 0 -> nowMs`).
     - Thêm `EnterHMTPubRoom` (chặn khi đang có `hasAward` hoặc đang tu luyện); sửa `EnterHMTAdvRoom` không gắn sẵn `hasAward` và điền đúng `IconCode`.
     - Sửa `EndHMTRoom` tích lũy thưởng theo số block **10 phút** tròn (`pub` tối đa `54` block = 9h, `adv` tối đa `36` block = 6h; hủy dưới 10 phút không có `awd`).
2. **Không Gian Điêu Khắc (`Pet PVE`):**
   - Thêm [`internal/application/pet/ppve_parts.go`](file:///d:/MCG/internal/application/pet/ppve_parts.go) (`normalizePPVEParts`) và cập nhật [`ppve_panel.go`](file:///d:/MCG/internal/application/pet/ppve_panel.go) để `PPVEData` luôn trả đủ `p.s0`..`p.s7` với 6 khe `"0".."5"` (mặc định `0`, bảo toàn ID đã khắc dạng map lẫn array cũ).
3. **Lọc Icon Hoạt Động Flash (`ActivityCanvas`):**
   - Thêm [`internal/infrastructure/rtmp/callback_activity_flash.go`](file:///d:/MCG/internal/infrastructure/rtmp/callback_activity_flash.go) và nối vào `Connection.SendCallback` trong [`connection_callback.go`](file:///d:/MCG/internal/infrastructure/rtmp/connection_callback.go): với kết nối **Flash (`!IsWebSocket()`)**, mọi entry có `id > 83` (`84`, `85`...) trong `onChooseCharactor.startedActList`, `updateActivityList` (`flag: false`) và `updateActivityState` (`flag: 0`) được ẩn để `ActivityCanvas` gọi `deleteActivity`; với kết nối **H5 WebSocket**, giữ nguyên toàn bộ danh sách.
4. **Thám Hiểm Bí Cảnh (`STH`):**
   - Sửa [`STHHandler.STHPlayIsInGroup`](file:///d:/MCG/internal/presentation/rtmp/handlers/sth/handler.go) trả `{"openflag": true, "group": !inTeam}` (hoặc `{"openflag": false, "group": false}` khi chưa có nhân vật hợp lệ), khớp Responder của cả Flash và H5.
   - Ghi nhận `#1009` tại `SecretTreasureHuntPanel.showPanel()` phát sinh ở `.as` read-only của Flash (không sửa file `.as`).
5. **Vùng Đất Rèn Luyện (`Trials`):**
   - Gỡ `trialsPanelInit` khỏi `phase6events` và triển khai [`internal/application/instance/trials_panel.go`](file:///d:/MCG/internal/application/instance/trials_panel.go) + [`internal/presentation/rtmp/handlers/instance/trials.go`](file:///d:/MCG/internal/presentation/rtmp/handlers/instance/trials.go): đọc đúng `FeatureTrials`, reset số lượt `n` theo tuần (`TrialsWeekKey`) ở cả `TrialsPanelInit` lẫn `TrialsStart`, kẹp `nf` vào `1..5` (`ClampTrialsFloor`, mặc định `1`), đảm bảo `kt`/`a`/`sc` non-nil và **không** push `onUpdateTrialsCharData` trong `TrialsPanelInit`.
   - Thêm [`internal/presentation/rtmp/handlers/instance/scene_transport.go`](file:///d:/MCG/internal/presentation/rtmp/handlers/instance/scene_transport.go), nối `instanceHandler.SetSceneTransporter(sceneHandler)` trong [`cmd/gameserver/main.go`](file:///d:/MCG/cmd/gameserver/main.go), và chuyển `TrialsStart`, `TrialsOut`, `DotaGotoMap` sang `transportTo` (`onSceneEnter`) thay cho `onChangeScene`.

---

## 4. Cách kiểm tra

1. **Kiểm tra Go style, vet & build (`logs/build_test_fix26_20261218.log`):**
   - Kiểm tra `git diff --unified=0 -- "*.go"` và các file `.go` mới: `0` inline comment mới bên dưới `package`.
   - `GOARCH=amd64 go vet ./...` → **PASS (`exit 0`)**.
   - `GOARCH=amd64 go build -o bin/gameserver.exe ./cmd/gameserver` → **PASS (`exit 0`)**.
2. **Kiểm thử đơn vị & Concurrency (`-race`) cho cả Flash và H5:**
   - `GOARCH=amd64 go test -p 4 -count=1 ./...` → **`132` package PASS (`0` FAIL)** (`87` package không có test file), gồm các test mới/cập nhật:
     - [`internal/application/instance/fix26_test.go`](file:///d:/MCG/internal/application/instance/fix26_test.go) & [`service_test.go`](file:///d:/MCG/internal/application/instance/service_test.go) (mở bảng HMT trống không có `nmldata` → vào Phòng Công Cộng kiểm tra `name`/`iconCode`/`st` → hết 25 phút hủy tích lũy 2 block → nhận thưởng cộng EXP/Bạc khóa & ẩn `awd`; fallback `startMs`; Trials `nf` kẹp `1..5` & reset tuần).
     - [`internal/presentation/rtmp/handlers/instance/handler_fix26_test.go`](file:///d:/MCG/internal/presentation/rtmp/handlers/instance/handler_fix26_test.go) (kiểm chứng cả `ws=false` Flash và `ws=true` H5 cho `TrialsPanelInit` không push, `TrialsStart`/`TrialsOut` phát `onSceneEnter`, `GetHMTXLSData`/`EnterPubRoom` phát `onHMTXLSData`).
     - [`internal/application/pet/ppve_parts_fix26_test.go`](file:///d:/MCG/internal/application/pet/ppve_parts_fix26_test.go) (đủ `p.s0..p.s7` với `"0".."5"` cho state mới, state array cũ và sau `InitPanel`/`ExchangeKPFree`/`IncreaseChallengeTime`).
     - [`internal/infrastructure/rtmp/callback_activity_flash_test.go`](file:///d:/MCG/internal/infrastructure/rtmp/callback_activity_flash_test.go) (Flash ẩn `id > 83` trong `onChooseCharactor`, `updateActivityList`, `updateActivityState`; H5 WebSocket giữ nguyên).
     - [`internal/presentation/rtmp/handlers/sth/handler_fix26_test.go`](file:///d:/MCG/internal/presentation/rtmp/handlers/sth/handler_fix26_test.go) (`sthPlayIsInGroup` trả `{"openflag": true, "group": true}` cho cả Flash và H5).
   - `CGO_ENABLED=1 GOARCH=amd64 go test -race -p 1 -count=1` trên `8` package (`application/instance`, `handlers/instance`, `handlers/sth`, `application/pet`, `handlers/activity`, `infrastructure/rtmp`, `application/phase6events`, `handlers/phase6events`) → **8/8 PASS (`0` data race)**.
3. **Kiểm tra Docker Compose Live:**
   - Chạy `docker compose -f d:\MCG\docker\docker-compose.yml up -d --build mcgame-server` → `mcgame-server` trạng thái **`Up`**, log khởi động nạp đủ **`92` bảng / `179,782` bản ghi**, `3` line cấu hình từ DB, mở `1935` (RTMP Flash) / `8080` (WS H5) / `8081` (Admin HTTP), không có panic trùng RPC hay lỗi DB.
