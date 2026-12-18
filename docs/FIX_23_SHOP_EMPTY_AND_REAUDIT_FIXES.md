# FIX_23 — Sửa Triệt Để Lỗi Trống Shop (Flash + H5) & Tái Kiểm Toán Toàn Server

> **Ngày hoàn thành:** 2026-12-18  
> **Phạm vi:** Điều tra và khắc phục dứt điểm lỗi trống toàn bộ Shop trên Flash + H5, đồng bộ DB/H5 XML, xử lý 10 nhóm lỗi còn sót phát hiện qua tái kiểm toán server sau `FIX_18`→`FIX_22`.  
> **Báo cáo đối chiếu chi tiết:** [`docs/research/2026-12-18_02_POST_FIX_SERVER_AND_SHOP_AUDIT.md`](file:///d:/MCG/docs/research/2026-12-18_02_POST_FIX_SERVER_AND_SHOP_AUDIT.md)

---

## 1. Hiện tượng

1. **Shop trống trên cả H5 Client và Flash Client:**
   - Khi người chơi mở **Shop Vàng** trên H5 (`SystemShopPanel`), **Shop VIP** (`VipShopPanel` cả Tab 0 xoay vòng và Tab 1 danh sách cấp VIP), hoặc **Shop NPC** (`ShopPanel`), giao diện trống trơn không hiển thị vật phẩm hoặc không mở được panel NPC.
   - Trên cả Flash và H5, khi mở Shop Vàng mặc định rơi vào tab *Giới hạn* (`getLimitTimeShop`) hoặc các tab đặc biệt (*Hot*, *Giảm giá*, *Mới*) đều bị rỗng, hoặc item hiển thị lỗi icon/tooltip do sai `tid` và mốc thời gian.
2. **Các điểm sót phát hiện khi tái kiểm toán toàn server:**
   - Một số nhánh mua/đổi đặc biệt trong `shop` (`ExchangeAwardToGoldBind`, `BuySpecialGoldItem`, `PMJewelExchange`, `PMCertExchange`, `BuySystemItemMulti`, `BuyVIPShopItem`) thiếu kẹp giới hạn, rollback khi lỗi hoặc chưa đồng bộ giờ ICT.
   - `TakeNewGift` thiếu cờ chặn concurrent double-claim cùng một bước; `TakeSPGift` giữ mốc nhận ngày `2005` trong RAM làm mất dấu khi restart.
   - `worldboss` (`StrongBattle`/`TakeAward`) thiếu khóa per-character, thiếu kiểm bounds `worldBossStrongBuffIDs` và ghi trạng thái nhận thưởng sau khi cộng tiền.
   - `CanEnterWbMap` tin tham số `args[0]` của client (lỗ hổng IDOR); `DXDGetIn` không chuyển cảnh thật; `DotaGetPanelData` và `BossDailyFinishByCard` thiếu callback H5/cập nhật panel; `Trade`/`ClaimPetExp` chưa chạy `EnrichPet`; `DeleteMail` bỏ qua lỗi khi hoàn trả vật phẩm; `MagicEstate` còn gọi `time.Now()`; `player.gift_codes` chưa bật RLS và 11 Postgres function `FIX_22` còn quyền mặc định `PUBLIC`/`anon`/`authenticated`.

---

## 2. Nguyên nhân gốc rễ

1. **H5 Client chỉ nạp catalog Shop từ server push `onShopTables`, không đọc `shop.xml` / `shop_slot.xml`:**
   - Phân tích bundle `frontend/h5/assets/main/index.0323e.js` cho thấy `ShopCatalog.ingest()` chỉ chạy khi server gửi callback `onShopTables({shop, slot})`, còn `onGetShopConfig` (`ShopCatalog.applyConfig`) chỉ cập nhật các slot đã có trong `ShopCatalog` chứ **không chèn thêm slot mới** (`id >= 2000000`).
   - Do Go server chưa từng gửi `onShopTables`, H5 không có bản ghi `shop`/`slot` nào: `SystemShopPanel` rỗng, `ShopPanel.open(shopId)` kiểm tra `shops.shop(shopId)` trả `undefined`, và `VipShopPanel.parseVipConfig` lọc `shops.slot(Number(H.id))` + `shops.slotsOf(99)` bị rỗng cả hai tab.
2. **Thiếu slot tab đặc biệt `st=1/2/3/4` và sai schema `GetLimitTimeShop`:**
   - Toàn bộ `4,879` dòng sandbox `>= 2000000` trong `zz_test_gold_shop.sql` đều để `st=0`, khiến tab *Giới hạn* (`st=3`) và *Hot* (`st=1`), *Giảm giá* (`st=2`), *Mới* (`st=4`) không có dữ liệu.
   - `appshop.Service.GetLimitTimeShop` trả nhầm `"tid": int(slot.ItemID)` thay vì `int(slot.Type)` (`19`/`29`) và trả Unix **milliseconds** thay vì Unix **seconds**.
   - Ngoài ra `frontend/h5/data/shop.xml` (`120` dòng) và `shop_slot.xml` (`2,063` dòng) bị cũ so với DB (`121` shop, `7,091` slot hợp lệ).
3. **Sót khóa đồng thời, rollback, callback và RLS sau 5 đợt sửa trước:**
   - Các điểm lẻ ở `shop`, `activity`, `worldboss`, `scene`, `sunken`, `bloodybattle`, `trade`, `mail`, `magic_estate_repository.go`, `heiyaoshi/service_test.go`, `ws_notify_rpcs.go`, và RLS/grants trong SQL chưa được phủ hết ở `FIX_18`–`FIX_22`.

---

## 3. Giải pháp

1. **DB Seed & Bảo mật Postgres (`supabase/seeds/zzz_fix23_shop_tabs_and_security.sql`):**
   - Bổ sung dữ liệu đại diện cho 4 tab đặc biệt trên tất cả 8 tab Shop Vàng (`sid IN (35,36,65,66,67,81,88,89)`, `id >= 2000000`): mỗi tab `2` mục `st=1` (*Hot*), `2` mục `st=2, sale=1` (*Giảm giá*), `1` mục `st=3, amount=99` (*Giới hạn*), `2` mục `st=4` (*Mới*); tổng cộng `16` Hot, `16` Discount, `8` LimitTime, `16` New, giữ `4,837` slot `st=0` và `71` slot VIP `sid=99`.
   - Bật `ENABLE ROW LEVEL SECURITY` cho `player.gift_codes`, đồng thời `REVOKE ALL ... FROM PUBLIC, anon, authenticated` và `GRANT ... TO service_role` trên `player.gift_codes` cùng toàn bộ 11 Postgres function của `FIX_22`.
2. **Đồng bộ H5 XML (`scripts/sync_h5_xml/shop_sync.go`, `main.go`, `frontend/h5/data/shop{,_slot}.xml*`):**
   - Bổ sung exporter đồng bộ bảng `data_tbl_shop` (`121` dòng) và `data_tbl_shop_slot` (`7,091` dòng hợp lệ, loại trừ slot `< 2000000` đã ẩn `st=5` trong 8 tab Shop Vàng) ra định dạng XML + `.xml.gz` chuẩn của H5.
3. **Sửa Backend Shop & Giao thức `onShopTables` (`gamedata`, `application/shop`, `handlers/auth`, `handlers/shop`):**
   - Thêm `GetAllShops()` / `GetAllShopSlots()` tại `internal/gamedata/{cache,manager}.go` và `BuildShopTablesPayload(gd)` tại `internal/application/shop/catalog.go`.
   - Wire `authHandler.SetGameDataManager(gameDataManager)` trong `cmd/gameserver/main.go`; đẩy **`onShopTables`** **chỉ cho kết nối WebSocket** ở 2 thời điểm: ngay trước `onChooseCharactor` (`login_callbacks.go`) và ở đầu `GetShopConfig` khi là kết nối WS scene (`shop/config.go`). Giữ nguyên hành vi sạch cho Flash RTMP.
   - Sửa `GetLimitTimeShop` (`internal/application/shop/limit_exchange.go`): dùng `gametime.Now()` (ICT), trả `"tid": int(slot.Type)`, Unix **seconds** cho `startTime`/`endTime`, sắp xếp ổn định theo `sid/id`, đủ trường `num`/`remain`/`limitNu`/`q`/`bind`/`flag`/`point`.
   - Gia cố `BuySystemItemMulti` (ép `Gt==1` → `Gold`, `slot.Type==19` → `ItemTypeEquipment`), `BuyVIPShopItem` (`rollbackVIPPurchase`), `ExchangeAwardToGoldBind` / `BuySpecialGoldItem` / `PMJewelExchange` / `PMCertExchange` (giới hạn số lượng, tránh overflow, rollback khi lỗi, giờ ICT).
4. **Sửa các lỗi phát hiện khi tái kiểm toán:**
   - `activity/{handler,rewards}.go`: thêm cờ `claiming bool` ở `TakeNewGift` và persist `spGiftDate` qua `FeatureOnlineRewards` cho `TakeSPGift`.
   - `worldboss/service.go`: thêm lock per-char ở `StrongBattle`/`TakeAward`, kiểm bounds `worldBossStrongBuffIDs`, ghi `AwardClaimed=true` trước khi cộng thưởng.
   - `scene/world.go`: sửa IDOR tại `CanEnterWbMap` bằng cách luôn đọc `ctx.CharacterID`.
   - `sunken/handler.go`, `bloodybattle/handler.go`, `activity/boss_daily.go`: `DXDGetIn` gọi `SunkenEnter`; `DotaGetPanelData` gửi `onDataGetPanelData`; `BossDailyFinishByCard` gửi lại `onOpenBossDailyPanel`.
   - `trade/{types,service}.go`, `activity/offline_delegation.go`, `cmd/gameserver/main.go`: nối `SetPetEnricher(petService.EnrichPet)` và thêm lock + rollback trong `ClaimPetExp`.
   - `mail/service.go`: dừng `DeleteMail` nếu hoàn trả vật phẩm via `SendSystemMail` thất bại.
   - `magic_estate_repository.go`: thay `time.Now()` bằng `gametime.Now()`.
   - `rtmp/{ws_notify_rpcs,connection}.go` & `heiyaoshi/service_test.go`: bỏ `"hp"` dư thừa, thêm `SetProtocol`, ổn định `TestActivate_ConcurrentSamePointAllowsOnlyOne`.

---

## 4. Cách kiểm tra

1. **Static analysis, Build, Full Unit Tests & Race Detector:**
   - Kiểm tra `git diff --unified=0 -- "*.go"` xác nhận `0` inline comment mới trong các file `.go`.
   - `GOARCH=amd64 go vet ./...` → `exit 0`
   - `GOARCH=amd64 go build -o bin/gameserver.exe ./cmd/gameserver` → `exit 0`
   - `GOARCH=amd64 go test -p 4 -count=1 ./...` → **126/126 package PASS (`exit 0`)**
   - `CGO_ENABLED=1 GOARCH=amd64 go test -race -p 1 -count=1` trên `15` package trọng yếu (`cache`, `shop`, `mail`, `trade`, `auction`, `combat`, `battle`, `pet`, `activity`, `worldboss`, `rtmp`, `handlers/{shop,activity,auth,scene}`) → **15/15 PASS (`0` data race, `exit 0`)**.
   - Full log lưu tại [`logs/build_test_fix23_20261218.log`](file:///d:/MCG/logs/build_test_fix23_20261218.log).
2. **Docker Compose, Postgres DB & Live HTTP/WebSocket E2E:**
   - `docker compose -f docker/docker-compose.yml up -d --build mcgame-server` → container `Up`, nạp đủ `92` bảng / `179,782` bản ghi, log khởi động sạch lỗi.
   - Kiểm tra Postgres: 8 tab Shop Vàng đủ `st=0..4` (`4837/16/16/8/16`), VIP `sid=99` (`71`), `data_tbl_credit` (`255`), `player.gift_codes` có `relrowsecurity = t`.
   - Kiểm tra HTTP: `http://localhost:8888/h5/data/shop.xml` (`200`, `7,101 bytes`) & `shop_slot.xml` (`200`, `1,489,109 bytes`).
   - Probe WebSocket AMF0 thực tế qua `ws://localhost:8888/tcn` & `/scene`:
     - `/tcn` `getLineInfo` → `3` line.
     - `/scene` `_connect` → `getShopConfig` → đẩy **`onShopTables`** (`121` shop, `7,091` slot) + **`onGetShopConfig`** (`14` batch, `5,239` entries).
     - `clickShop(1)` → đẩy `onOpenShop`.
     - `getLimitTimeShop` → `_result` trả đủ `8` mục cho 8 tab (`35,67,65,36,81,66,89,88`), `tid=29`, `startTime`/`endTime` chuẩn Unix seconds.
