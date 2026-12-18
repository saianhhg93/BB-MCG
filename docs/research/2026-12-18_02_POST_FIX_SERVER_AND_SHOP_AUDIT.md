# Báo Cáo Tái Kiểm Toán Toàn Server & Điều Tra Lỗi Trống Shop (Post-Fix `FIX_18`→`FIX_22` / `FIX_23`)

> **Ngày kiểm toán:** 2026-12-18  
> **Phạm vi:** Rà soát xuyên suốt 4 tầng (**Postgres DB & Seeds**, **H5 Static XML & JS Bundle**, **Go Backend / RTMP / WebSocket AMF0**, **Flash AS3 Client**) cho toàn bộ hệ thống Shop và tái kiểm toán toàn diện server Go sau 5 đợt sửa lỗi (`FIX_18`–`FIX_22`).

---

## Phần 1: Kiểm Tra Chuyên Sâu Hệ Thống Shop (Flash Client & H5 Client)

### 1.1. Bảng Trạng Thái Từng Loại Shop Trên 2 Client

| Loại Shop | Kênh / RPC chính | Nguyên nhân trống trước `FIX_23` | Trạng thái Flash Client (AS3) | Trạng thái H5 Client (Cocos / WS AMF0) | Kết quả kiểm chứng sau `FIX_23` |
|---|---|---|---|---|---|
| **Shop Vàng — 8 Tab chính (`35,36,65,66,67,81,88,89`)** | `getShopConfig` → `onShopTables` + `onGetShopConfig` | H5 `ShopCatalog.ingest()` không đọc `shop.xml`/`shop_slot.xml` mà chỉ nạp từ server push `onShopTables`; H5 `applyConfig()` bỏ qua slot mới `id >= 2000000`; cả DB lẫn H5 XML thiếu slot đặc biệt `st=1/2/3/4` | ✅ Đã sửa (`4,837` slot `st=0`, đủ `23` slot `xmlPet` `< 2000000`) | ✅ Đã sửa (`onShopTables` gửi `121` shop / `7,091` slot + `onGetShopConfig` `5,239` entries) | **PASS E2E WS** (`onShopTables`: `121` shop / `7,091` slot; `onGetShopConfig`: `14` batch / `5,239` entries) |
| **Shop Vàng — Tab Đặc Biệt (`Hot st=1`, `Discount st=2`, `LimitTime st=3`, `New st=4`)** | `getLimitTimeShop` + `onShopTables`/`onGetShopConfig` | Toàn bộ `4,879` slot `>= 2000000` trong `zz_test_gold_shop.sql` đều mang `st=0`, khiến `LimitTime` trả `{}` và fallback sang `Hot` cũng rỗng; `GetLimitTimeShop` còn trả `tid = itemId` thay vì `19/29`, gửi `time.Now()` Unix-ms và không sắp xếp | ✅ Đã sửa (`16` Hot, `16` Discount `sale=1`, `8` LimitTime `amount=99`, `16` New; `tid=19/29`, Unix-sec ICT) | ✅ Đã sửa (khớp `templates.get(ae(tid), itemId)` và đồng hồ Unix giây) | **PASS DB & E2E WS** (`getLimitTimeShop` trả `8` mục cho 8 tab, `tid=29`, `startTime`/`endTime` Unix seconds) |
| **Shop Mua Hàng (`buySystemItem`, `buySystemItemClient`, `buySystemItemMulti`)** | `buySystemItem*` + `onUPP` / `onAddItem` / `onAddCharactorSlot` | `BuySystemItemMulti` chưa ép `Gt == 1` mua bằng Vàng (`Gold`) và gán nhầm `slot.Type == 19` vào túi tiêu hao thay vì `ItemTypeEquipment` | ✅ Đã sửa (`Gt==1` → `Gold`, `Type==19` → `ItemTypeEquipment`) | ✅ Đã sửa (đã gỡ khỏi `ws_notify_rpcs.go` từ `FIX_20`) | **PASS Unit/Race Test** (`shop_fix23_test.go`) |
| **Shop VIP (`sid=99`, Tab 0 xoay vòng 4h + Tab 1 Danh sách VIP)** | `getVipShopConfig`, `getVipShopCharConfig`, `buyVipShopItem` | Trên H5, `VipShopPanel.parseVipConfig` tra `shops.slot(Number(H.id))` (Tab 0) và `shops.slotsOf(99)` (Tab 1); khi thiếu `onShopTables`, cả 2 tab rỗng hoàn toàn. Ngoài ra `BuyVIPShopItem` thiếu rollback khi `RecordPurchase` lỗi | ✅ Hoạt động (`71` slot `sid=99`, Responder trả `vipShop` + `shopDynamic`) | ✅ Đã sửa (nhận đủ `71` slot `sid=99` từ `onShopTables` ngay khi chọn nhân vật & `getShopConfig`) | **PASS Unit/Race Test** (bao gồm `rollbackVIPPurchase` khi `RecordPurchase` lỗi/trùng) |
| **Shop NPC (`clickShop`, `buyItem`, `sellItem`)** | `clickShop` → `onOpenShop(shopID)`, `buyItem`, `sellItem` | Trên H5, `ShopPanel.open(shopId)` kiểm tra `shops.shop(shopId)` từ `ShopCatalog`; thiếu `onShopTables` nên panel NPC không mở được dù nhận `onOpenShop`. `clickShop` là notify-only đúng hợp đồng H5 | ✅ Hoạt động (`onOpenShop` + `TBL_SHOP_SLOT`) | ✅ Đã sửa (`onShopTables` chứa đủ `121` shop NPC/hệ thống; `clickShop(1)` đẩy `onOpenShop(1)`) | **PASS E2E WS** (`clickShop(1)` → `onOpenShop=true`) |
| **Shop Điểm / Dũng Khí (`openShopById`, `exchangeItem`, `getUpdateLimit`, `getShopAwardStr`)** | `npc_script.go` (`openShopById`) + `exchangeItem` (`data_tbl_credit`, `255` dòng) | Trên H5 `NpcShopPanel` dùng `credit.xml` (`255` dòng, khớp `100%` với `data.data_tbl_credit`); `GetUpdateLimit` trả map giới hạn rỗng và `GetShopAwardStr` trả `""` (hợp đồng rỗng hợp lệ giúp mở & đổi điểm bình thường) | ✅ Hoạt động (`255` dòng `data_tbl_credit` nạp đủ) | ✅ Hoạt động (`credit.xml` `255` dòng, `exchangeItem` không nằm trong `ws_notify_rpcs.go`) | **PASS** (đối chiếu code & DB `255/255`) |
| **Shop Giới Hạn / Groupon / Maze** | `buyLimitTimeItem`, `getGrouponInfo`, `sendCombineBuy`, `getMazeShopItem` | `BuySpecialGoldItem`, `ExchangeAwardToGoldBind`, `PMJewelExchange` thiếu kẹp cận trên & rollback khi trừ ví/giao đồ; `PMCertExchange` chưa tính mốc bằng `gametime.Now()` ICT | ✅ Đã sửa (thêm cap `maxShopPurchaseAmount`, `<= 120` ở `PMCertExchange`, rollback đầy đủ) | ✅ Đã sửa (dùng chung service & payload AMF0 chuẩn) | **PASS Unit/Race Test** (`shop_fix23_test.go`) |

### 1.2. Đối Chiếu Dữ Liệu Tĩnh (`data.data_tbl_*` ↔ `frontend/h5/data/*.xml`)

- `supabase/seeds/zzz_fix23_shop_tabs_and_security.sql` đã nạp sạch vào `supabase-db` (`ON_ERROR_STOP=1`):
  - Phân bố cột `st` trong `data.data_tbl_shop_slot` cho 8 tab Shop Vàng (`sid IN (35,36,65,66,67,81,88,89)`): `st=0` (`4,837`), `st=1` (`16`), `st=2` (`16`, `sale=1`), `st=3` (`8`, `amount=99`), `st=4` (`16`), `st=5` (`346`, các slot `< 2000000` đã ẩn hợp lệ).
  - `data.data_tbl_shop`: `121` dòng (trước đây `frontend/h5/data/shop.xml` chỉ có `120` dòng).
  - `data.data_tbl_shop_slot`: `7,091` dòng hợp lệ được xuất sang `frontend/h5/data/shop_slot.xml` + `.xml.gz` (trước đây `shop_slot.xml` chỉ có `2,063` dòng, hoàn toàn thiếu dải sandbox `>= 2000000` và thiếu cập nhật `st=1..4`).
  - `data.data_tbl_credit`: `255` dòng, khớp `100%` với `frontend/h5/data/credit.xml` (`255` dòng).
- Kết hợp server push **`onShopTables`** qua WebSocket (`auth/login_callbacks.go` ngay trước `onChooseCharactor` và `shop/config.go` khi nhận `getShopConfig` từ WS scene connection) để bảo đảm H5 luôn có đủ `121` shop + `7,091` slot ngay cả khi client H5 bỏ qua XML local. Kết nối Flash RTMP (`!IsWebSocket()`) hoàn toàn không nhận `onShopTables` để tránh phình băng thông không cần thiết.

---

## Phần 2: Kết Quả Tái Kiểm Toán Toàn Bộ Server (Post-Fix Re-Audit)

### 2.1. Hạng Mục Đã Xác Minh Sạch (Không Có Regression)

1. **Dispatcher & Tầng RPC:**
   - `0` RPC đăng ký trùng trong `cmd/gameserver/main.go` và toàn bộ `internal/presentation/rtmp/handlers/` (`RPCDispatcher.Register()` panic ngay khi trùng, và `onlinecompat/handler_test.go` quét tĩnh toàn cây `handlers/`).
   - `0` RPC còn sót trong `onlinecompat/handler.go` và `stub/handler.go`; `backlog_panels.go` chỉ giữ `getStartingActList` và `getWorldCupGoldPoint`.
   - `ws_notify_rpcs.go`: Đã rà soát toàn bộ `~440` tên RPC đối chiếu `frontend/h5/assets/main/index.0323e.js`, xác nhận `0` RPC Responder/Dual-mode bị chặn nhầm `_result`, đồng thời xóa mục `"hp"` chết không có handler.
2. **Bảo mật HTTP/WS & Kiến Trúc Dữ Liệu:**
   - Admin HTTP (`:8081`) tách biệt hoàn toàn khỏi Public WS/Voice (`:8080`), fail-closed theo `ADMIN_DASHBOARD_SECRET`, WS kiểm tra `Origin` allowlist khớp hostname (`TestWebSocket_OriginAllowlist` + kiểm chứng thực tế `403 Forbidden` khi `Host != Origin`).
   - Shutdown thứ tự chuẩn (`rtmpServer.Stop()` drain -> `adminServer.Shutdown()` -> `FlushAndStopAllHotStates()` -> `battleService.Stop()` -> `centerService.Stop()` -> đóng DB/Redis).
   - Chuỗi seed SQL (`supabase/seeds/*.sql`) chạy tuần tự theo alphabet không xung đột dòng hay ghi đè sai asset Flash (`2331/2332`, `7059..7080`, `xmlPet` 23/23 slot).
   - Combat, Skill Books, Pet `CachedPetRepository`, `Heiyaoshi`, `Auction`, `ExchangeItem`, `EnrichPet` đều sạch regression.

### 2.2. Các Lỗi Phát Hiện Trong Tái Kiểm Toán & Đã Sửa Ngay Trong `FIX_23`

| # | Phân hệ / File | Lỗi phát hiện | Cách khắc phục trong `FIX_23` |
|---|---|---|---|
| 1 | `Shop` (`limit_exchange.go`, `service.go`, `vip.go`) | Thiếu cap/overflow check & rollback ở `ExchangeAwardToGoldBind`, `BuySpecialGoldItem`, `PMJewelExchange`, `PMCertExchange` (còn dùng `time.Now()` thay ICT); `BuySystemItemMulti` chưa ép `Gt==1` & equip `Type==19`; `BuyVIPShopItem` thiếu rollback khi `RecordPurchase` lỗi | Thêm `maxShopPurchaseAmount`, rollback đầy đủ (`rollbackVIPPurchase`, hoàn Gold/Award), dùng `gametime.Now()` ICT, ép `Gt==1` + `ItemTypeEquipment` |
| 2 | `Activity` (`handlers/activity/{handler,rewards}.go`) | `TakeNewGift` thiếu cờ `claiming` chặn concurrent double-claim cùng bước; `TakeSPGift` giữ `SPGiftClaimedDate` trong RAM và rollback/persist thiếu nhất quán → có thể nhận lại item `2005` sau restart | Thêm `claiming bool` dưới `state.mu.Lock()`, lưu & nạp `spGiftDate` qua `FeatureOnlineRewards`, thêm unit test `-race` (`rewards_fix23_test.go`) |
| 3 | `WorldBoss` (`application/worldboss/service.go`) | `StrongBattle` & `TakeAward` thiếu lock per-character; chưa kiểm bounds `worldBossStrongBuffIDs[newLv-1]`; `TakeAward` cộng tiền trước khi set `AwardClaimed=true` | Thêm `charLocks sync.Map`, kiểm bounds `newLv`, ghi `AwardClaimed=true` & kiểm lỗi repo trước khi cộng phần thưởng |
| 4 | `Scene` (`handlers/scene/world.go`) | `CanEnterWbMap` kiểm tra level theo `args[0]` của client (lỗ hổng IDOR vượt cổng cấp 30) | Luôn parse `ctx.CharacterID`, bỏ qua `args[0]`, kiểm chứng qua `TestCanEnterWbMap_IgnoresClientCharacterIDArg` |
| 5 | `Sunken` / `BloodyBattle` / `BossDaily` (`handlers/{sunken,bloodybattle,activity}`) | `DXDGetIn` không di chuyển map thực; `DotaGetPanelData` không đẩy `onDataGetPanelData` cho H5; `BossDailyFinishByCard` không push `onOpenBossDailyPanel` sau khi xong | `DXDGetIn` ủy quyền `SunkenEnter`; `DotaGetPanelData` gửi `onDataGetPanelData`; `BossDailyFinishByCard` đẩy `onOpenBossDailyPanel` cập nhật |
| 6 | `Trade` & `OfflineDelegation` (`application/trade/*`, `application/activity/offline_delegation.go`, `cmd/gameserver/main.go`) | Pet sau giao dịch hoặc nhận EXP offline chưa gọi `EnrichPet` tính lại chỉ số; `ClaimPetExp` thiếu lock per-character & rollback nếu save pet lỗi | Thêm `SetPetEnricher(petService.EnrichPet)` cho cả 2 service; thêm `claimLocks` + rollback trong `ClaimPetExp` |
| 7 | `Mail` (`application/mail/service.go`) | `DeleteMail` bỏ qua lỗi `SendSystemMail` khi hoàn trả vật phẩm đính kèm chưa nhận | Chặn `Delete` và trả lỗi nếu `SendSystemMail` hoàn trả thất bại (`service_rollback_test.go`) |
| 8 | `MagicEstate` (`persistence/postgres/magic_estate_repository.go`) | Dùng `time.Now()` UTC/local thay vì `gametime.Now()` (ICT) | Chuyển sang `gametime.Now()` |
| 9 | `Supabase Security` (`supabase/seeds/zzz_fix23_shop_tabs_and_security.sql`) | Bảng `player.gift_codes` chưa bật RLS; `gift_codes` và 11 Postgres functions mới từ `FIX_22` còn mặc định quyền `PUBLIC`/`anon`/`authenticated` | Bật `ENABLE ROW LEVEL SECURITY` trên `player.gift_codes`; `REVOKE ALL FROM PUBLIC, anon, authenticated` và `GRANT ... TO service_role` trên DB thực tế |
| 10 | `RTMP` (`ws_notify_rpcs.go`, `connection.go`) & `Heiyaoshi` test | `"hp"` là mục chết trong `ws_notify_rpcs.go`; thiếu `SetProtocol` helper; `TestActivate_ConcurrentSamePointAllowsOnlyOne` flaky do duyệt map ngẫu nhiên | Gỡ `"hp"`; thêm `SetProtocol`; cố định `targetPt := 2` ở `heiyaoshi/service_test.go` |

### 2.3. Các Mục Thấp Hơn / Có Chủ Đích Được Ghi Nhận Minh Bạch

- `GetUpdateLimit` (`handlers/shop/purchase.go`) trả map giới hạn rỗng `{}` và `GetShopAwardStr` trả `""` — hợp đồng hợp lệ cho phép `NpcShopPanel` mở và đổi điểm `data_tbl_credit` (`255` dòng) bình thường.
- Các RPC khởi tạo UI sự kiện phụ (`handlers/activity/icon_panels.go`: 9 RPC; `handlers/activity/awards.go`: 5 RPC; `GetJXHDAward` tại `handlers/activity/panel.go`) trả dữ liệu khởi đầu rỗng hợp lệ (chưa bật sự kiện theo mùa) thay vì lỗi `#1009`/`#1069`.
- `internal/application/item/effect_stub.go` chỉ còn giữ nhóm tiêu hao phụ Phase 4 không ảnh hưởng túi quà, trang bị, pet hay shop.
- `login_payload.go` phát `lottoBag` cấu hình cơ bản cố định khi login; và 5 notify RPC nhỏ (`getPetArenaActivityInfo`, `replayPetFight`, `replayPetPVEFight`, `XCDSOpenShop`, `searchGameGift`) chưa phát callback riêng (không gây treo UI hoặc `unknown txid`).
- `[~]` **Supabase CLI `db diff`:** Schema/function `FIX_21`–`FIX_23` đã được áp dụng trực tiếp trên `supabase-db` qua seed SQL có điều kiện (`zzz_fix22_schema_and_data.sql`, `zzz_fix23_shop_tabs_and_security.sql`), đang chờ máy chủ cài Supabase CLI để chạy `supabase db diff --db-url "$DB_URL" -f fix21_fix23_schema`.
