# FEAT_11 — Tích Hợp Client H5 (`mch5` v0.16.7 / Cocos Creator 4.0)

- **Ngày hoàn thành:** 2026-12-17
- **URL truy cập người chơi:** `http://localhost:8888/h5/` (cũng liên kết từ trang chủ `/` qua nút **Chơi bản H5 (Trình duyệt)**)
- **Log kiểm chứng:** [`logs/build_test_h5_integration_20261217.log`](../logs/build_test_h5_integration_20261217.log)

---

## 1. Kiến Trúc Giao Thức & Kết Nối

Phân tích trực tiếp bundle `index.0323b.js` cho thấy client H5 `mch5` v0.16.7 không dùng RTMP thô qua WebSocket mà trao đổi **AMF0 RPC frame trực tiếp trên WebSocket** với subprotocol `Sec-WebSocket-Protocol: mcgame.amf0`:

- **Định dạng frame nhị phân (`chunks:///_virtual/frame.js` & `rpc.js`):**
  - Client → Server: `[method (string), txid (number), null, ...args]`
  - `_connect`: `["_connect", 1, null, [mode, username, password, "", "false", versionHashOrLineID, (optional charID)]]`
  - Server → Client response: `["_result", txid, null, result]` hoặc `["_error", txid, null, errObj]`
  - Server → Client push: `[method, 0, null, ...args]`
- **Hai kênh WebSocket (`chunks:///_virtual/Login_Model.js`):**
  - `/tcn` (`appName = "tcn"`): kết nối global/gateway, xử lý `onConnectAuth`, `getLineInfo`, `getShopConfig`, `getLimitShopConfig`, `getRemainShopConfig`.
  - `/scene` (`appName = "scene"`): kết nối game line, đẩy `onLogin`, xử lý `setLocale`, `icl` (`onIcl`), `newChar`, `chooseCharactor`, `sceneLogin` và toàn bộ RPC in-game.
- **Bảo toàn hoàn toàn Flash RTMP (`1935`):** TCP port `1935` với `proxy_protocol on` cho `cmd/launcher` và Flash Player vẫn chạy độc lập; WebSocket transport implement cùng interface `rtmp.Transport` và tái sử dụng toàn bộ `rtmp.Connection` + `RPCDispatcher` + `SceneManager`.

---

## 2. Những Thay Đổi Đã Thực Hiện

### 2.1. Tài nguyên H5 (`frontend/h5/`)
- Tổng cộng **`581` tệp (`85.31 MB`)** trong [`frontend/h5/`](../frontend/h5/index.html) gồm:
  - Bootstrap & engine Cocos Creator 4.0: `index.html` (đã gỡ Cloudflare beacon, nạp `./local-config.js`), `style.fd43d.css`, `favicon.ico`, `cocos-logo.1142a.png`, `index.7efbb.js`, `application.50dad.js`, `src/` (`polyfills.bundle.bdb19.js`, `system.bundle.f0a99.js`, `import-map.fe2ef.json`, `settings.d751d.json`, `chunks/bundle.41d1b.js`, `effect.bin`), `cocos-js/` (`cc.c96ec.js`, `spine.asm-C9zb5Vfw.js`, `spine.js-ByRF9x6s.js`, `assets/spine.js.mem-pbmhlDdv.bin`).
  - Asset bundles `assets/internal` (`4` font TTF chuẩn thư mục `<uuid>.<ver>/<Font>.ttf` + pack JSON), `assets/main` (`index.0323d.js`, `config.0323d.json` + `3` import JSON), `assets/resources` (`462` native PNG/JPG/TTF + pack JSON).
  - Pre-compress `.gz` mức tối đa (`zlib` level 9) cho toàn bộ `99` tệp tĩnh `>= 1024 B` (`.js`, `.json`, `.xml`, `.css`, `.html`), giảm tổng kích thước truyền tải từ **`44.90 MB` → `6.64 MB` (`-85.2%`)** nhờ Nginx `gzip_static on`.
  - Dữ liệu XML tự host tại `frontend/h5/data/`: `index.xml` + `86` bảng `<name>.xml` đối khớp byte-size từ nguồn online.
- **Cấu hình động không hardcode domain/localhost:**
  - Tạo [`frontend/h5/local-config.js`](../frontend/h5/local-config.js) đọc `window.location` để sinh động `wsBase` (`ws:`/`wss:` + `location.host`), `siteBase` (`origin/`), `resBase` (`origin/assets/`), `dataBase` (`origin/h5/data/`), `proto: 'amf0'`, `disableBuiltSocial: true`, đồng thời đặt mặc định `mc.lang = 'vi'` khi chưa có `?lang=` hoặc `localStorage`.
  - Gắn các hook gọn trong `frontend/h5/assets/main/index.0323d.js` (kèm cache-bust `main` bundle → `0323d` trong `settings.d751d.json`): `AppEnv` (`__MC_LOCAL_CONFIG__`), mặc định `proto='amf0'`, tắt built-in remote Supabase (`disableBuiltSocial`), để trống mặc định `email`/`token` trên form đăng nhập, mở tab **Register** & nối thẳng `POST /api/register` dùng chung `public.accounts` với Flash, và hash MD5 mật khẩu local ở `Flow.signIn` khi chưa ở dạng 32-hex MD5.

### 2.2. WebSocket `mcgame.amf0` Transport trên `mcgame-server` (Go)
- [`internal/infrastructure/rtmp/ws_conn.go`](../internal/infrastructure/rtmp/ws_conn.go): RFC 6455 pure stdlib (upgrade handshake `101 Switching Protocols`, đàm phán `Sec-WebSocket-Protocol: mcgame.amf0`, đọc frame có mask + continuation + ping/pong/close, ghi frame nhị phân `0x82`).
- [`internal/infrastructure/rtmp/ws_transport.go`](../internal/infrastructure/rtmp/ws_transport.go): `WSTransport` triển khai `rtmp.Transport` và `(s *Server) ServeWebSocket(w, r, appName)` đấu nối thẳng vào `AllocateConnection()`, `OnConnect()`, `OnUnknownCommandMessage()` và `defer OnClose()`.
- [`internal/presentation/rtmp/handlers/auth/misc.go`](../internal/presentation/rtmp/handlers/auth/misc.go) & [`handler.go`](../internal/presentation/rtmp/handlers/auth/handler.go): Bổ sung và đăng ký RPC `setLocale` cho H5 `Login_Model.syncLocale`.
- [`internal/infrastructure/adminhttp/server.go`](../internal/infrastructure/adminhttp/server.go) & [`cmd/gameserver/main.go`](../cmd/gameserver/main.go): Đăng ký `/tcn` và `/scene` trên `:8080`, nối `adminServer.SetWebSocketHandler(rtmpServer)`.
- [`internal/infrastructure/rtmp/ws_transport_test.go`](../internal/infrastructure/rtmp/ws_transport_test.go): 3 unit test (`TestWebSocket_TCNConnectAndGetLineInfo`, `TestWebSocket_ConnectAuthErrorAndFragmentation`, `TestWebSocket_SceneConnectOnLoginAndCleanup`) kiểm tra handshake, RPC `_connect` / `getLineInfo` / `setLocale`, lỗi `ERR_LOGIN_FAILED`, phân mảnh frame, ping/pong và dọn session khi đóng.

### 2.3. Nginx Edge, Docker Compose & Portal (`rtmp-edge` + `frontend/index.html`)
- [`docker/docker-compose.yml`](../docker/docker-compose.yml): Mount `- ../frontend/h5:/usr/share/nginx/html/h5:ro` vào `rtmp-edge`.
- [`docker/nginx/rtmp.conf`](../docker/nginx/rtmp.conf):
  - Bổ sung `application/wasm` vào `gzip_types` và `map $http_upgrade $connection_upgrade`.
  - Proxy WebSocket `/tcn` và `/scene` sang `http://mcgame-server:8080` (`proxy_http_version 1.1`, `Upgrade`/`Connection`).
  - Phục vụ `/h5/` (`no-cache` cho `index.html`, `local-config.js`, `settings.d751d.json`; `3600s` cho `/h5/data/` kèm fallback `/h5/data/(en|zh|vi)/*` → `/h5/data/*`; `1y immutable` cho asset có hash 5-hex; alias `/h5/settings.d751d.json` → `src/settings.d751d.json`).
  - Thêm `location /assets/` (ưu tiên local `/h5/media$uri`, fallback reverse proxy tới `https://mcgame.beyonderluu.com$request_uri` kèm **`proxy_cache h5_assets_cache`** 512MB / 30 ngày, `proxy_ignore_headers Cache-Control Expires Set-Cookie`, `X-Cache-Status`, và `Access-Control-Allow-Origin: *`).
- [`frontend/index.html`](../frontend/index.html): Thêm nút **Chơi bản H5 (Trình duyệt)** dẫn tới `/h5/`.

---

## 3. Kết Quả Kiểm Chứng

- **Tuân thủ `/CLAUDE.md`:** Toàn bộ 6 file Go tạo/sửa đều `<= 345` dòng và `0` inline comment sau `package`.
- **Go (`GOARCH=amd64`):** `go vet ./...` (`exit=0`), `go build -o bin/gameserver.exe ./cmd/gameserver` (`exit=0`), `go test -p 4 -count=1 ./...` (**100% PASS**, `exit=0`).
- **Docker & Nginx:** `mcgame-rtmp-edge` (`nginx -t` OK, `mime.types` có `application/wasm wasm;`) & `mcgame-server` (`92` bảng / `179,810` bản ghi) đều `Up`.
- **HTTP / Gzip / MIME / Cache (`curl.exe` trên `localhost:8888`):**
  - `/h5/` → `200 OK`, `text/html`, `gzip`, `no-cache, must-revalidate`
  - `/h5/settings.d751d.json` & `/h5/src/settings.d751d.json` → `200 OK`, `application/json`, `gzip`, `no-cache`
  - `/h5/local-config.js` → `200 OK`, `application/javascript`, `no-cache`
  - `/h5/assets/main/index.0323d.js` (`2.47 MB` `.gz`) & `/h5/assets/resources/import/0f/0f97dcd3c.5769d.json` (`1.18 MB` `.gz`) & `/h5/cocos-js/cc.c96ec.js` (`631 KB` `.gz`) → `200 OK`, `gzip`, `immutable`
  - `/h5/data/en/index.xml` → `200 OK`, `text/xml`, `gzip`, `max-age=3600` (hết lỗi 404 locale)
  - `/assets/creature/EQUIP_FC1_000001/new/model.json` → `200 OK`, `X-Cache-Status: HIT`, `gzip`
  - `POST /api/register` → `400 INVALID_USERNAME` JSON chuẩn tiếng Việt (nối trực tiếp từ màn hình Register in-game H5)
  - `/` chứa liên kết `href="/h5/"`; `/register` `200 OK`; `/s/sv/profile/info.html` `200 OK`; `/voice/<id>.mp3` `404` từ backend Go.
- **WebSocket & Flash RTMP E2E:**
  - `ws://localhost:8888/tcn` (`Sec-WebSocket-Protocol: mcgame.amf0`): `_connect` nhận `_result NetConnection.Connect.Success`; `getLineInfo` nhận danh sách 3 channel thật từ PostgreSQL (`Channel 1..3`, `LIVE_E2E_WS_PASS=1`).
  - TCP `127.0.0.1:1935`: kết nối thông suốt (`Flash RTMP listener active`).

---

## 4. Vá Live H5 (`cb` & 4 RPC Anniversary Sign-In — 473/473 H5 RPC)

- **Nguyên nhân popup `[Connection] method not found` trên Map 3:** Client H5 gọi định kỳ `net.notify('cb', [])` (~2.2s/lần khi đứng yên trên map qua `sendStill()`), gây ra toàn bộ `102/102` lỗi `Method not found` trong log `mcgame-server`; rà soát thêm toàn bộ `473` lời gọi RPC của `index.0323d.js` còn thiếu `4` RPC Anniversary Sign-In (`getASIInfo`, `ASISignIn`, `ASIReSignIn`, `getASIBigAward`).
- **Thay đổi:**
  - [`internal/presentation/rtmp/handlers/combat/encounters.go`](../internal/presentation/rtmp/handlers/combat/encounters.go), [`handler.go`](../internal/presentation/rtmp/handlers/combat/handler.go), [`internal/infrastructure/rtmp/dispatcher.go`](../internal/infrastructure/rtmp/dispatcher.go): Tách helper `runRandomEncounterCheck` dùng chung với `cbom`, bổ sung `CheckBattle` (`cb`) dùng tọa độ nhân vật `PosX/PosY`, trả `nil, nil` (tránh spam `scene result for unknown txid`) và cấu hình rate limit `1000ms` + `silentDropOnRateLimit` + `quietMethods`.
  - [`internal/application/phase6events/anniversary_signin.go`](../internal/application/phase6events/anniversary_signin.go), [`internal/presentation/rtmp/handlers/phase6events/anniversary_signin.go`](../internal/presentation/rtmp/handlers/phase6events/anniversary_signin.go), [`handler.go`](../internal/presentation/rtmp/handlers/phase6events/handler.go): Triển khai `getASIInfo`, `ASISignIn` (tặng item `7247`), `ASIReSignIn` (trừ `100` Gold qua `deductGold` + tặng item `7247`), `getASIBigAward` (tặng item `7242`), trả chuẩn `{today, date, isGetBigAward}` theo `asiState`.
  - Unit tests: [`encounters_cb_test.go`](../internal/presentation/rtmp/handlers/combat/encounters_cb_test.go), [`dispatcher_test.go`](../internal/infrastructure/rtmp/dispatcher_test.go), [`anniversary_signin_test.go`](../internal/application/phase6events/anniversary_signin_test.go), [`handler_test.go`](../internal/presentation/rtmp/handlers/phase6events/handler_test.go).
- **Kiểm chứng:** `go vet ./...`, `go build -o bin/gameserver.exe ./cmd/gameserver`, `go test -p 4 -count=1 ./...` **100% PASS** (`exit=0`); rebuild `mcgame-server` (`Up`, `92` bảng / `179,810` bản ghi, RTMP `1935` + HTTP/WS `8080` sạch lỗi).

---

## 5. Vá Live H5 (`cb` Đứng Yên Tự Vào Battle & `udcw` Walk Report)

- **Nguyên nhân:**
  1. Client H5 (`encounter.js`) gửi `net.notify('cb', [])` mỗi ~`2.2s` trên mọi map không an toàn kể cả khi nhân vật không có LongBuff `1203` (`MEET_BATTLE_ON_STILL_BID` — *Gặp Địch Tại Chỗ Thông Thường*), khiến đứng yên ở Map 3 (`Vân Đài`, `safe_flag=0`) liên tục tự vào battle.
  2. Khi di chuyển, client H5 (`move.js`) gọi `net.notify('udcw', [x, y, cx, cy, dir])` mỗi `1s` gây popup `[Connection] method not found` (`txid 124`).
- **Thay đổi:**
  - [`internal/presentation/rtmp/handlers/combat/{handler,encounters}.go`](../internal/presentation/rtmp/handlers/combat/encounters.go), [`cmd/gameserver/main.go`](../cmd/gameserver/main.go): Nối `buffService` (`buffLister`) vào `combatHandler`, yêu cầu `cb` chỉ kiểm tra gặp quái khi nhân vật đang có LongBuff `1203`, đồng thời tôn trọng buff `313` (*Không Gặp Địch*) trong `runRandomEncounterCheck`.
  - [`internal/presentation/rtmp/handlers/scene/{walk_report,handler}.go`](../internal/presentation/rtmp/handlers/scene/walk_report.go), [`internal/infrastructure/rtmp/dispatcher.go`](../internal/infrastructure/rtmp/dispatcher.go): Bổ sung `UpdatePositionWalk` (`udcw`) cập nhật vị trí nhân vật im lặng và thêm `udcw` vào `silentDropOnRateLimit`, `quietMethods`, `rateLimits` (`600ms`).
  - Unit tests: [`encounters_cb_test.go`](../internal/presentation/rtmp/handlers/combat/encounters_cb_test.go), [`walk_report_test.go`](../internal/presentation/rtmp/handlers/scene/walk_report_test.go), [`dispatcher_test.go`](../internal/infrastructure/rtmp/dispatcher_test.go).
- **Kiểm chứng (`FEAT_11C`):** `go vet ./...`, `go build -o bin/gameserver.exe ./cmd/gameserver`, `go test -p 4 -count=1 ./...` **100% PASS** (`exit=0`); rebuild `mcgame-server` (`Up`, `92` bảng / `179,810` bản ghi, RTMP `1935` + HTTP/WS `8080` sạch lỗi).

---

## 6. Sửa Chuyển Map (`sceneChange` — Cổng `757` & 66 Cổng Thiếu `from`)

- **Nguyên nhân:** Cổng dịch chuyển `757` (*Xuất Vân Thôn* trên Map 3 *Vân Đài*) và `66/154` cổng trong `data.data_tbl_sceneitem_instance` có `"from" = 0` hoặc `NULL`; `GetTeleportDestination` trả `(nil, nil)` khiến `SceneChange` trả `ErrInvalidArgs` (`[Connection] invalid arguments`).
- **Thay đổi:**
  - [`internal/application/scene/teleport_fallback.go`](../internal/application/scene/teleport_fallback.go), [`service.go`](../internal/application/scene/service.go): Bổ sung bảng fallback đủ `66` cặp `[gateID → targetMapID]` đối chiếu từ asset H5 (`0f97dcd3c.5769d.json`) và fallback khớp tên map (`GetAllMaps`), lấy tọa độ đáp `SafeX/SafeY` từ `data_tbl_map`.
  - [`internal/presentation/rtmp/handlers/scene/login.go`](../internal/presentation/rtmp/handlers/scene/login.go): Cho phép `SceneChange` nhận thêm `int64` và `string` cho `gateID`.
  - [`supabase/seeds/zz_scene_gates_fix.sql`](../supabase/seeds/zz_scene_gates_fix.sql): Khôi phục `"from"` cho `10` cặp cổng hai chiều (`20` dòng `UPDATE`) trong PostgreSQL.
  - Unit tests: [`teleport_fallback_test.go`](../internal/application/scene/teleport_fallback_test.go), [`walk_report_test.go`](../internal/presentation/rtmp/handlers/scene/walk_report_test.go).
- **Kiểm chứng (`FEAT_11D`):** `20/20` `UPDATE` DB OK, `go vet`/`build`/`test -p 4 -count=1` **100% PASS** (`exit=0`), rebuild `mcgame-server` (`Up`, `92` bảng / `179,810` bản ghi, RTMP `1935` + WS `8080` sạch lỗi).

---

## 7. Sửa Spam `[Hệ thống]` Trống Ở Khung Chat H5 (`onRepNotice` & Preload `onSay`)

- **Nguyên nhân:**
  1. `gm_settings.repeat_sys_msgs` và `config/store` trả cấu trúc `{"msg":..., "interval":300}`, trong khi H5 `repNotice.js` đọc `info`, `t` (giây), `end`. Thiếu `info`/`t` làm `info=""`, `delay=0`, khiến H5 lặp vô hạn `sysMsg("")` mỗi `16ms` → spam `[Hệ thống]` trống liên tục.
  2. `PreloadCreatureTemplates` gửi `onSay` (`channelId=4`, `msg=""`) để ép Flash SWF nạp creature `> 2330`, thừa trên H5 (`session.Protocol == "ws"` đã đọc `creature.xml`).
  3. Log `scene result for unknown txid ...` trong DevTools **không phải lỗi**: xảy ra khi H5 gọi RPC fire-and-forget bằng `net.notify(...)` (không giữ `txid` trong `pending`) nhưng Go vẫn trả `_result` để tương thích Flash.
- **Thay đổi:**
  - [`internal/infrastructure/config/store/{types,store}.go`](../internal/infrastructure/config/store/types.go), [`internal/presentation/rtmp/handlers/chat/moderation.go`](../internal/presentation/rtmp/handlers/chat/moderation.go), [`supabase/seeds/zz_phase6_default_gm_announcements.sql`](../supabase/seeds/zz_phase6_default_gm_announcements.sql): Chuẩn hóa `repeat_sys_msgs`/`onRepNotice` phát đầy đủ `{info, t, end, msg, interval}` và lọc bỏ mục rỗng; cập nhật `public.gm_settings`.
  - [`internal/infrastructure/rtmp/connection_creature_cache.go`](../internal/infrastructure/rtmp/connection_creature_cache.go): Bỏ qua `PreloadCreatureTemplates` khi `session.Protocol == "ws"`.
  - Unit tests: [`moderation_test.go`](../internal/presentation/rtmp/handlers/chat/moderation_test.go), [`connection_creature_cache_test.go`](../internal/infrastructure/rtmp/connection_creature_cache_test.go), [`encounters_cb_test.go`](../internal/presentation/rtmp/handlers/combat/encounters_cb_test.go).
- **Kiểm chứng (`FEAT_11E`):** `go vet`/`build`/`test -p 4 -count=1` **100% PASS** (`exit=0`), rebuild `mcgame-server` (`Up`, `92` bảng / `179,810` bản ghi, RTMP `1935` + WS `8080` sạch lỗi).

### Cập nhật `FEAT_11F` (2026-12-17): Sửa lỗi không click được quái trong Battle & Chặn `_result` cho RPC `net.notify` trên WebSocket
- **Vấn đề 1 — Không click được quái trong battle trên H5 (đặc biệt trên trình duyệt bảo mật như Brave / thiết bị touch):**
  - **Nguyên nhân:** `CreatureModel.readAlpha` gọi `gl.readPixels` để kiểm tra alpha pixel khi click vào quái trong battle. Trên Brave Browser (Shields / chống fingerprint) hoặc GPU chặn texture readback, `gl.readPixels` trả mảng toàn `0` thay vì ném lỗi; `readAlpha` lưu cache `{w, a: [0,0,...]}` làm `opaque()` trả `false` cho mọi pixel. Đồng thời `BattleCreatureView` chưa bật `hitWholeAnim = true` (khác với NPC ngoài map), khiến quái nhỏ khó bấm trên màn hình cảm ứng.
  - **Xử lý:** Xuất bản bundle `frontend/h5/assets/main/index.0323e.js` (+ `.gz`, `config.0323e.json`, cập nhật `src/settings.d751d.json` + `.gz`, xóa `index.0323d.js*`):
    - Guard `CreatureModel.readAlpha` trả `null` nếu buffer đọc từ `readPixels` không chứa bất kỳ byte alpha nào `> 0x10`, giữ cơ chế fallback hộp chữ nhật (`opaque` / `hitWholeAnim`).
    - Bật `this['cv']['hitWholeAnim'] = true` trong `BattleCreatureView` để click trúng toàn bộ khung animation của quái.
- **Vấn đề 2 — Log `[flow] scene result for unknown txid ...` trên DevTools H5:**
  - **Nguyên nhân:** `RpcClient.notify()` (và `game.send()`, wrapper của `net.notify`) trên H5 vẫn gửi `TransactionID > 0` trên wire AMF0 nhưng không lưu vào `this.pending`. Phía Go (`connection_rpc.go:207`) luôn trả `_result` khi `TransactionID > 0 && result != nil`.
  - **Xử lý:** Tạo `internal/infrastructure/rtmp/ws_notify_rpcs.go` (`shouldSuppressWSResult(session, method)`) liệt kê chính xác **454** RPC chỉ gọi qua `net.notify`/`game.send` trên H5 (loại trừ toàn bộ **15** RPC gọi kép gồm `autoTaskCompleteByGold`, `battlePlayEnd`, `getLoopQuestStartTime`, `groupAdd`, `groupInvite`, `reliveUseItem`, `setNpcState`, `sureChangeBind`, `sureChangeElement`, `sureChangePrefix`, `sureChangeSoul`, `sureChangeWingBind`, `sureChangeWingPrefix`, `toSafe`, `unlockMoney`) và nối vào `connection_rpc.go` **chỉ khi `session.Protocol == "ws"`**. Flash RTMP (`1935`) giữ nguyên 100% hành vi trả `_result`.
  - **Unit Tests:** `internal/infrastructure/rtmp/ws_notify_rpcs_test.go` kiểm tra `ws`, dual-mode RPC, `rtmp`/`nil` session, và end-to-end `OnUnknownCommandMessage`.
- **Kiểm chứng (`FEAT_11F`):**
  - `node --check frontend/h5/assets/main/index.0323e.js` OK; `curl` `index.0323e.js` (`200 OK`, `Content-Encoding: gzip`) & `config.0323e.json` (`200 OK`) & `settings.d751d.json` (`0323e`).
  - `go vet ./...`, `go build -o bin/gameserver.exe ./cmd/gameserver`, `go test -p 4 -count=1 ./...` **100% PASS**; rebuild `mcgame-server` (`Up`, `92` bảng / `179,810` bản ghi).
  - Kiểm thử trực tiếp bằng Headless Chrome CDP (giả lập `gl.readPixels` điền toàn `0` như Brave Shields): `hitWholeAnim: true`, `BattleRound.press` chọn trúng quái (`Nấm Lục`) cho cả Nhân vật và Pet, nhận `onBattlePlayList`, và **`TOTAL UNKNOWN TXID LOGS: 0`**.
