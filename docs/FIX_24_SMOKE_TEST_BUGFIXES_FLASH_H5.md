# FIX_24 — Sửa 6 Lỗi In-Game Smoke Test Trên Flash Client & H5 Client

> **Ngày hoàn thành:** 2026-12-18  
> **Phạm vi:** Điều tra trực tiếp mã AS3 (`docs/client/*.as`), H5 bundle (`frontend/h5/assets/main/index.0323e.js`), `ws_notify_rpcs.go` và mã nguồn Go cho 6 lỗi phát hiện khi smoke test thực tế trên Flash & H5.

---

## 1. Hiện tượng

1. **Lỗi 1 — Thẻ bài pha lê (`CardGamePoker`):** Phát bài và đổi bài (tốn 5 vàng) hoạt động nhưng bấm **"Nhận thưởng"** không nhận được thưởng; Flash chỉ hiện 4/5 lá (khuyết lá thứ 4) và điểm Pha lê (`630`) không khớp bảng loại bài (`1 đôi: 2723`).
2. **Lỗi 2 — Túi Mệnh Hồn (`PetSoulPanel`):** Mở Túi Mệnh Hồn gây crash Flash `TypeError: Error #1009` tại `PetSoulPanel/updatePetSoulBagView()` ← `changeView()` ← `__v2_click()`.
3. **Lỗi 3 — Nút "Trở thành VIP" ở Shop VIP:** Bấm nút gây crash Flash `ReferenceError: Error #1069: Property onInitPmData not found on com.qeedoo.game.system.CallBack`.
4. **Lỗi 4 — Mua VIP:** Bấm mua VIP gây crash Flash `ReferenceError: Error #1069: Property onBuyPm not found on com.qeedoo.game.system.CallBack`.
5. **Lỗi 5 — Không mở được Boss Thế Giới & Năng Lượng Tự Nhiên:** Bấm icon/nút **Boss Thế Giới** (`Activity 15`) và **Năng Lượng Tự Nhiên** (`Activity 28`) đều không mở được panel.
6. **Lỗi 6 — Nhận thưởng Sự kiện Server Mới làm tụt Level (`150 → 11 → 13`):** Nhân vật đang Lv150 (`Experience = 0`) nhận thưởng Sự kiện Server Mới lập tức tụt xuống Lv11 trên client; nhận tiếp lần 2 nhảy sang Lv13.

---

## 2. Nguyên nhân gốc rễ

1. **Lỗi 1 (`CardGamePoker`):**
   - 5 RPC của Thẻ bài pha lê bị xé lẻ sang **3 package & 3 state store khác nhau**: `initCardPlayPanel` (`phase6events` trả sai `{day, time, max: 3}` thiếu `flag`/`now`), `startGame` (`minigame` quay random **`1..10`** thay vì `1..6` trong khi Flash `_cardImage[0..6]` & H5 `CARD_RES` chỉ có 6 mặt lá bài → lá `7..10` bị trống ô + mặc định `maxTime=10`), `changeCard` (`social` không reset `changeTime` khi mở ván mới & trả `{"changeTime": 0}` thay vì `nil` khi lỗi), `getCardAward` (`phase6events` khóa theo `cardAwardDay` mỗi ngày chỉ nhận 1 lần, gán cứng `cardAwardTable[4]`, cộng nhầm `moneyBind`/`exp` thay vì `soulPnt` và không đẩy `onAddMoney`), `addPlayTime` (`phase6events` bắt đầu từ `10` & thiếu cap VIP `10 + pmLevel * 5`).
2. **Lỗi 2 (`PetSoulPanel #1009`):**
   - Cả Flash (`PetManagerPanel.as:10805-10826, 11407-11426`) lẫn H5 (`PetStore`) khi giải nén `pet.data` đều bỏ qua `"pi"` và `"soulInfo"` rồi `delete pet.data` (kỳ vọng server đặt `"pi"` và `"soulInfo"` ở top-level của wrapper pet DTO). Trong khi đó `(*Pet).ToDTO()` ([`pet.go`](file:///d:/MCG/internal/domain/pet/pet.go)) chỉ đặt 2 key này bên trong `"data"`, làm `selPetData.soulInfo` bị `undefined` → crash `#1009` ở `PetSoulPanel/updatePetSoulBagView()` trên Flash (và H5 phải rơi về giá trị rỗng mặc định).
3. **Lỗi 3 & 4 (`onInitPmData`, `onBuyPm` #1069):**
   - Đối chiếu trực tiếp bytecode SWF `CallBack` (`843` traits), `CallBackGlobal.as` và H5 `index.0323e.js` xác nhận `initPmData` và `buyPm` đều là **Responder RPC** (`net.call` / `game.ask`), **không tồn tại** `onInitPmData` hay `onBuyPm` trên `CallBack`. `InitPmData` và `BuyPm` trong [`panel.go`](file:///d:/MCG/internal/presentation/rtmp/handlers/activity/panel.go) đã gọi `SendCallback` sai chuẩn trước khi trả Responder. (Tất cả callback khác như `onAddPm`, `updateScenePmLevel`, `flushProcesFlag`, `onUPP`, `onAddMoney` đều tồn tại hợp lệ).
4. **Lỗi 5A (`Boss Thế Giới` — `canEnterWbMap` & `wbLeaveMap`):**
   - `canEnterWbMap` là notify RPC trên cả Flash (`ActivityCanvas.as:464-466`) & H5 (`ws_notify_rpcs.go:27`), nhưng handler cũ tại [`scene/world.go`](file:///d:/MCG/internal/presentation/rtmp/handlers/scene/world.go) chỉ trả Responder `{"canEnter": true}` (bị client bỏ qua), không di chuyển nhân vật sang bản đồ Boss (`2015`) qua `onSceneEnter` và không đẩy callback 10 tham số `initWbView` (`WbAutoBattleCanva` ẩn bảng nếu `leftSec <= 0`). Ngoài ra `wbLeaveMap` đẩy sai tên callback `onChangeScene` thay vì `onSceneEnter`.
5. **Lỗi 5B (`Năng Lượng Tự Nhiên` — `AstrologicPanel`, Activity 28):**
   - Nguyên nhân trực tiếp: **Lỗi 6** làm `player.level` trên client tụt xuống Lv11/Lv13, chạm điều kiện ẩn tĩnh `player.level < 70` của `AstrologicPanel` trên cả Flash (`AstrologicPanel.as:1849`) & H5 (`canShow`) nên click bị bỏ qua âm thầm.
   - Sai lệch DB seed: `data.data_tbl_activity` dòng `id=28` đặt `flag = 50` (mở icon từ Lv50) trong khi cả 2 client khóa cứng Lv70.
   - Lỗi phụ khi mở panel: `buildGetAstrologicDataPayload` gửi số lượt **đã dùng** (`0`) thay vì số lượt miễn phí **còn lại** (`12` / `10`), và `parseCharID` thiếu fallback `ctx.Connection.GetCharacterID()`.
6. **Lỗi 6 (Tụt Level `150 → 11 → 13` & Lỗi hệ thống `onUPP` `"exp"`):**
   - Cả Flash (`Charactor.as:89-93`) và H5 (`Player.level` getter) **luôn tính `player.level = expToLevel(player.exp)`** theo bảng `PLAYER_LEVEL_EXP`.
   - `TakeActRankAward` & `TakeSectionAward` cộng thô `c.Experience += 30000` (trên nhân vật Lv150 `Experience = 0`) rồi `phase6events.sendCharUPP` gửi `"exp": c.Experience` (`30,000`) thay vì `c.CumulativeExpCapped()` (`93,402,898,044`), khiến client tính lại `expToLevel(30000) = Lv11` (và lần 2 `= Lv13`). Ngoài ra 2 hàm nhận thưởng Server Mới cũng thiếu khóa idempotency chống nhận trùng.
   - Quét toàn codebase phát hiện **10 handler** gửi thô `char.Experience` trong field `"exp"` và 9 service cộng thô `Experience +=` không qua `GainExperience`.

---

## 3. Giải pháp

1. **Lỗi 1 (`CardGamePoker`):**
   - Gom 5 RPC (`initCardPlayPanel`, `startGame`, `changeCard`, `getCardAward`, `addPlayTime`) về [`internal/application/minigame/card_game.go`](file:///d:/MCG/internal/application/minigame/card_game.go) và [`internal/presentation/rtmp/handlers/minigame/card_game.go`](file:///d:/MCG/internal/presentation/rtmp/handlers/minigame/card_game.go) dùng chung `FeatureMinigame["cardGame"]` + khóa `cardLocks`; gỡ bản trùng ở `phase6events` và `social`.
   - Quay bài chuẩn `1..6` (`cardFaceCount = 6`); chuẩn hóa `initCardPlayPanel` (`flag`, `now`, `max: 5`), đổi bài miễn phí lượt đầu / tốn `changeTime * 5` vàng từ lượt 2 (trả `nil` nếu lỗi), tăng lượt VIP (`10 + pmLevel * 5`, giá `20..40` vàng).
   - `GetCardAward` chống nhận trùng theo **từng ván** (`active`), chấm 9 hạng bài chuẩn Flash/H5, cộng điểm Pha lê `ceil(base * (1 + (level-60)*0.0125) / 2)` vào `char.SoulPoints`, và đẩy `onAddMoney(charID, "soulPnt", award, total)` trước khi trả `true`.
2. **Lỗi 2 (`PetSoulPanel`):**
   - Cập nhật `(*Pet).ToDTO()` ([`pet.go`](file:///d:/MCG/internal/domain/pet/pet.go)) phát `"pi"` và `"soulInfo"` (`data`, `openNum`, `openNum2` không `nil`) ở **cả top-level wrapper lẫn bên trong `data`**, bảo toàn tương thích cho Flash `PetManagerPanel`, `PetGuardPanel`, login `cData` và H5 `PetStore`.
3. **Lỗi 3 & 4 (`PM / VIP`):**
   - Xóa `SendCallback("onInitPmData", ...)` và `SendCallback("onBuyPm", ...)` tại [`handlers/activity/panel.go`](file:///d:/MCG/internal/presentation/rtmp/handlers/activity/panel.go), giữ nguyên Responder return + các callback hợp lệ (`onAddPm`, `onAddMoney`, `onUPP`, `updateScenePmLevel`). Xác nhận `ws_notify_rpcs.go` không chặn `initPmData`/`buyPm`.
4. **Lỗi 5 (`WorldBoss` & `Năng Lượng Tự Nhiên`):**
   - **5A (`WorldBoss`):** Chuyển `canEnterWbMap` về [`handlers/worldboss/handler.go`](file:///d:/MCG/internal/presentation/rtmp/handlers/worldboss/handler.go) qua `worldboss.Service.EnterMap` (`min level = 50`, bảo toàn chống IDOR `ctx.CharacterID`), dịch chuyển người chơi tới map `2015` `(1460, 220)` bằng `SceneTransporter` / `onSceneEnter` **trước khi** đẩy `initWbView` 10 tham số (`leftSec > 0`), sửa `WbLeaveMap` dùng `onSceneEnter(9, 1200, 900, -1)` thay vì `onChangeScene`, nối `worldBossHandler.SetSceneTransporter(sceneHandler)` trong `main.go`.
   - **5B (`Astrology`):** Tạo và áp dụng [`zzz_fix24_activity_astrology_level.sql`](file:///d:/MCG/supabase/seeds/zzz_fix24_activity_astrology_level.sql) đặt `flag = 70` cho `Activity 28`; cập nhật [`astrology/handler.go`](file:///d:/MCG/internal/presentation/rtmp/handlers/astrology/handler.go) trả số lượt miễn phí **còn lại** (`12` / `10`) và fallback `ctx.Connection.GetCharacterID()`.
5. **Lỗi 6 (`Level Drop` & Hệ thống `onUPP` `"exp"`):**
   - Gia cố [`character.go`](file:///d:/MCG/internal/domain/character/character.go): `GainExperience` bỏ qua `amount < 0` (vẫn xử lý EXP tồn đọng khi `amount == 0`) và không bao giờ giảm `Level`; `CumulativeExp()` kẹp `Experience < 0` về `0`.
   - Thêm chống nhận trùng `rankTaken_*` / `taken_*` ở [`seasonal_events.go`](file:///d:/MCG/internal/application/phase6events/seasonal_events.go); chuyển toàn bộ 9 service (`phase6events`, `minigame`, `maze`, `worldboss`, `instance`, `quest`, `sth`, `findback`) sang `GainExperience`.
   - Sửa đồng loạt toàn bộ **10 vị trí handler** gửi `"exp": char.CumulativeExpCapped()` (`phase6events`, `findback`, `instance`, `maze`, `minigame`, `quest/autotask_sweep`, `sth/actions`, `sth/handler`, `worldboss`, `group/requests`).

---

## 4. Cách kiểm tra

1. **Static analysis, Build, Full Test & Race Detector (Flash + H5 parity):**
   - `git diff --unified=0 -- "*.go"` và các file `.go` mới xác nhận `0` inline comment.
   - `GOARCH=amd64 go vet ./...` → `exit 0`
   - `GOARCH=amd64 go build -o bin/gameserver.exe ./cmd/gameserver` → `exit 0`
   - `GOARCH=amd64 go test -p 4 -count=1 ./...` → **126/126 package PASS (`exit 0`)**, bao gồm:
     - `minigame`: 9 hạng bài (`Lv101` 1 đôi = `2723`), phát bài `1..6`, đổi bài, cộng `SoulPoints`, `onAddMoney("soulPnt")`, chống nhận trùng ván, cap VIP (`card_game_fix24_test.go`).
     - `pet`: `ToDTO()` trả đủ top-level `pi` & `soulInfo` (`pet_swf_compat_test.go`).
     - `activity`: `InitPmData` & `BuyPm` không phát `onInitPmData`/`onBuyPm`, giữ nguyên `_result` và callback hợp lệ (`premium_test.go`).
     - `worldboss` & `astrology`: `CanEnterWbMap` chống IDOR Lv10, Lv50+ đẩy `onSceneEnter(2015)` trước 10-arg `initWbView` (`leftSec > 0`), `WbLeaveMap` đẩy `onSceneEnter(9)` (`handler_fix24_test.go`); `GetAstrologicData` trả `pickCount=12`, `refreshCount=10` (`astrology/handler_fix24_test.go`).
     - `character` & `phase6events`: `Lv150, Exp=0` gọi `GainExperience(30000)` / `TakeActRankAward` / `TakeSectionAward` luôn giữ `Level == 150` và `onUPP["exp"] >= 93,402,868,044`, chặn nhận trùng (`exp_fix24_test.go`, `new_server_exp_fix24_test.go`).
     - `rtmp` (`ws_notify_rpcs_test.go`): Xác nhận hành vi WS H5 (`IsWebSocket()==true`) vs Flash (`rtmp`) cho toàn bộ `16` RPC liên quan (`initCardPlayPanel`/`startGame`/`changeCard`/`getCardAward`/`addPlayTime`/`initPmData`/`buyPm`/`getVipShopConfig`/`getVipShopCharConfig`/`buyVipShopItem` trả `_result`; `canEnterWbMap`/`wbLeaveMap`/`getAstrologicData`/`takeActRankAward`/`takeSectionAward`/`doPmOperation` tắt `_result` chống `unknown txid`).
   - `CGO_ENABLED=1 GOARCH=amd64 go test -race -p 1 -count=1` trên `23` package liên quan → **23/23 PASS (`0` data race, `exit 0`)**.
   - Log đầy đủ lưu tại [`logs/build_test_fix24_20261218.log`](file:///d:/MCG/logs/build_test_fix24_20261218.log).
2. **Docker Compose & DB thực tế:**
   - `docker compose -f docker/docker-compose.yml up -d --build mcgame-server` → container `Up`, nạp sạch `92` bảng / `179,782` bản ghi.
   - Truy vấn Postgres `SELECT id, name, enable, type, flag FROM data.data_tbl_activity WHERE id IN (9, 15, 28) ORDER BY id;` xác nhận `id=28` (`Năng lượng tự nhiên`) đã mang `flag=70`.
