# FEAT_03 — Phase 1: Kinh tế, Giao dịch & Túi/Kho Cốt Lõi (35 RPC)

- **Ngày hoàn thành:** 2026-12-16
- **Phạm vi:** Phase 1 trong [Master Plan 6 Phase](plans/2026-12-16_02_FULL_FEATURES_IMPLEMENTATION_PLAN.md)
- **Tổng số RPC chuyển sang logic thật:** **35 RPC** (`29` từ `onlinecompat/mail_auction_bank.go` + `6` từ `stub/handler.go`)
- **Log kiểm thử & build:** [`logs/build_test_phase1_20261216.log`](../logs/build_test_phase1_20261216.log)
- **Memory note liên quan:** [`docs/memory/economy-mail-auction-bank.md`](memory/economy-mail-auction-bank.md)

---

## 1. Tóm Tắt Thực Hiện

Phase 1 thay thế hoàn toàn các handler compat/stub thuộc nhóm **Kinh tế, Giao dịch, Hòm thư, Đấu giá, Ngân hàng/Túi tạm & Shop giới hạn/Đổi thưởng** bằng logic server-side đầy đủ kèm persistence xuống PostgreSQL, bảo vệ đồng thời bằng transaction `SELECT ... FOR UPDATE`, cập nhật tiền tệ qua `Character.AddBasicCurrency` / `DeductBasicCurrency`, và quản lý vật phẩm qua `item.Service`.

Gói compat còn lại:
- `internal/presentation/rtmp/handlers/onlinecompat/`: còn **363 RPC** (`29` RPC của `mail_auction_bank.go` đã tách và xóa file).
- `internal/presentation/rtmp/handlers/stub/handler.go`: còn **17 RPC** (`6` RPC gồm `addMail`, `getMail`, `auctionSearch`, `closeAuction`, `shopClosePanel`, `getLimitTimeShop` đã gỡ khỏi `stub`).

---

## 2. Danh Sách 35 RPC Đã Chuyển Sang Logic Thật

### 2.1. Hòm Thư — `internal/presentation/rtmp/handlers/mail` (9 RPC)

| RPC | Nguồn cũ | Handler method | Service (`internal/application/mail`) | Persistence |
|---|---|---|---|---|
| `showMailP` | `onlinecompat` | `ShowMailP` | `ListMails` | `player.list_character_mails`, `player.list_mail_attachments` |
| `addMail` | `stub` | `AddMail` | `SendMail` | `player.insert_mail`, `player.insert_mail_attachment`, `itemService.DropItem` |
| `getMail` | `stub` | `GetMail` | `GetMail` | `player.get_mail_for_recipient` |
| `checkMailReceiver` | `onlinecompat` | `CheckMailReceiver` | `CheckReceiver` | `charRepo.FindByName`, `player.count_character_mails` |
| `closeMail` | `onlinecompat` | `CloseMail` | — | No-op hợp lệ |
| `delMail` | `onlinecompat` | `DelMail` | `DeleteMail` | `player.claim_mail_for_update` + `player.delete_mail_for_recipient` |
| `delMails` | `onlinecompat` | `DelMails` | `DeleteMails` | Lặp `DeleteMail` |
| `setReadDate` | `onlinecompat` | `SetReadDate` | `MarkRead` | `player.mark_mail_read` |
| `takeMail` | `onlinecompat` | `TakeMail` | `TakeMail` | `player.claim_mail_for_update` (`FOR UPDATE`), `UpdateItemProperties`, COD system mail |

### 2.2. Đấu Giá — `internal/presentation/rtmp/handlers/auction` (6 RPC)

| RPC | Nguồn cũ | Handler method | Service (`internal/application/auction`) | Persistence |
|---|---|---|---|---|
| `auctionSearch` | `stub` | `AuctionSearch` | `Search` | `player.list_active_auctions`, `player.get_character_names` |
| `addAuction` | `onlinecompat` | `AddAuction` | `CreateAuction` | `player.insert_auction`, `itemService.DropItem` |
| `addAuctionMoreByPM` | `onlinecompat` | `AddAuctionMoreByPM` | `CreateAuction` | Chia sẻ luồng tạo phiên đấu giá |
| `cancelAuction` | `onlinecompat` | `CancelAuction` | `CancelAuction` | `player.lock_active_auction` + `update_auction_status` + `SendSystemMail` |
| `auctionExchange` | `onlinecompat` | `AuctionExchange` | `Buyout` | `player.lock_active_auction` + `update_auction_status` + `UpdateItemProperties` |
| `closeAuction` | `stub` | `CloseAuction` | — | Trả `nil` hợp lệ (panel close) |

### 2.3. Ngân Hàng & Túi Tạm — `internal/presentation/rtmp/handlers/item` (5 RPC)

| RPC | Nguồn cũ | Handler method | Service (`internal/application/item`) | Persistence |
|---|---|---|---|---|
| `bagToBank` | `onlinecompat` | `BagToBank` | `MoveBetweenBagAndBank` | `itemRepo.MoveItem` |
| `bankSort` | `onlinecompat` | `BankSort` | `SortBank` | `mergeBagSortItems` + `itemRepo.MoveItem` |
| `addSingleItemToBag` | `onlinecompat` | `AddSingleItemToBag` | `MoveTempItemToBag` | `itemRepo.MoveItem` + `updateTempBags` |
| `addAllToBag` | `onlinecompat` | `AddAllToBag` | `MoveAllTempItemsToBag` | `itemRepo.MoveItem` (`slotIndex < 100`) + `updateTempBags` |
| `setTbagDire` | `onlinecompat` | `SetTbagDire` | `settingsRepo.Upsert` | `player.character_interface_settings` (`tbagDire`) |

### 2.4. Shop Giới Hạn, Đổi Thưởng & Vật Phẩm Tiện Ích (15 RPC)

| RPC | Nguồn cũ | Handler package / method | Service | Chi tiết chính |
|---|---|---|---|---|
| `clickShop` | `onlinecompat` | `handlers/shop.ClickShop` | — | Trả `shopID` + push `onOpenShop` |
| `shopClosePanel` | `stub` | `handlers/shop.ShopClosePanel` | — | Đã có sẵn ở `handlers/shop`, gỡ trùng khỏi `stub` |
| `getLimitTimeShop` | `stub` | `handlers/shop.GetLimitTimeShop` | `shop.GetLimitTimeShop` | Lọc slot `St == 3` từ `TBL_SHOP_SLOT` |
| `buyLimitTimeItem` | `onlinecompat` | `handlers/shop.BuyLimitTimeItem` | `shop.BuyLimitTimeItem` | Mua qua `BuySystemItem` |
| `buyTreasureItemSer` | `onlinecompat` | `handlers/shop.BuyTreasureItemSer` | `shop.BuySpecialGoldItem` | Trừ Gold + tạo item + sync slot |
| `buyCritItem` | `onlinecompat` | `handlers/shop.BuyCritItem` | `shop.BuySpecialGoldItem` | Mua đá bạo kích cánh bằng Gold |
| `exchangeAwardToGoldBind` | `onlinecompat` | `handlers/shop.ExchangeAwardToGoldBind` | `shop.ExchangeAwardToGoldBind` | Quy đổi `10` Award Point (`Account.Gold`) = `1` `goldBind` |
| `pmCertExchange` | `onlinecompat` | `handlers/shop.PMCertExchange` | `shop.PMCertExchange` | Gia hạn thẻ PM (`30` ngày/đơn vị, `+1000` `PMExp`, `-10` Gold) |
| `pmJewelExchage` *(giữ typo)* | `onlinecompat` | `handlers/shop.PMJewelExchage` | `shop.PMJewelExchange` | Đổi ngọc cùng `Kind` + giữ typo field `finalNme` |
| `lookFormula` | `onlinecompat` | `handlers/astrology.LookFormula` | `astrology.LookFormula` | Mở xem công thức Chiêm Tinh (`180`/`280`/`380` Gold) |
| `treasureTake` | `onlinecompat` | `handlers/item.TreasureTake` | — | Nhận kho báu từ nút `treasureTake` |
| `useFDJ` | `onlinecompat` | `handlers/item.UseFDJ` | `item.ConsumeItemByTemplateID` | Tiêu vật phẩm hỗ trợ trả lời câu hỏi ID `212` |
| `useXLY` | `onlinecompat` | `handlers/item.UseXLY` | `item.ConsumeItemByTemplateID` | Tiêu vật phẩm hỗ trợ ID `213` |
| `useXYX` | `onlinecompat` | `handlers/item.UseXYX` | `item.ConsumeItemByTemplateID` | Tiêu vật phẩm hỗ trợ ID `214` |
| `onUsePackageByMoney` | `onlinecompat` | `handlers/item.OnUsePackageByMoney` | `item.UseItem` | Trừ Gold mở rương/gói (`tpl.I2` hoặc fallback `50` Gold) |

---

## 3. Database & Migration

Migration đã tạo qua `supabase db diff`: [`supabase/migrations/20261216142703_feat_03_mail_auction_functions.sql`](../supabase/migrations/20261216142703_feat_03_mail_auction_functions.sql).

Bổ sung **14 PostgreSQL functions** trong schema `player` (`SET search_path TO ''`, hoàn toàn tương thích RLS/Supabase):
- **Mail (8 hàm):**
  - `player.list_character_mails(p_recipient_id)`
  - `player.get_mail_for_recipient(p_mail_id, p_recipient_id)`
  - `player.list_mail_attachments(p_mail_ids)`
  - `player.count_character_mails(p_recipient_id)`
  - `player.mark_mail_read(p_mail_id, p_recipient_id)`
  - `player.insert_mail(...)` & `player.insert_mail_attachment(...)`
  - `player.claim_mail_for_update(p_mail_id, p_recipient_id)` — khóa hàng `player.mails` bằng `SELECT ... FOR UPDATE`, kiểm tra `attachments_claimed = false`, cập nhật đã nhận ngay trong transaction trước khi cộng tiền/vật phẩm.
  - `player.delete_mail_for_recipient(p_mail_id, p_recipient_id)`
- **Auction & Helper (6 hàm):**
  - `player.list_active_auctions(p_limit)`
  - `player.insert_auction(...)`
  - `player.lock_active_auction(p_auction_id)` — khóa hàng `player.auctions` đang `status = 0` bằng `SELECT ... FOR UPDATE`.
  - `player.update_auction_status(p_auction_id, p_expected_status, p_new_status)`
  - `player.get_character_names(p_ids)`

*(Cũng đồng thời ghi nhận trong file diff của Supabase CLI hàm `public.list_gift_boxes` vốn đã tồn tại trên DB từ `FEAT_01C`.)*

---

## 4. Đảm Bảo Đồng Thời (Concurrency) & Bảo Mật

1. **Chống nhân đôi vật phẩm/tiền trong Mail (`TakeMail` & `DeleteMail`):**
   - `TakeMail` chạy trong transaction `MailRepository.ClaimWithLock` (`player.claim_mail_for_update` với `SELECT ... FOR UPDATE`). Nếu hai request đến đồng thời, chỉ 1 transaction lock thành công và nhận tiền/vật phẩm; request còn lại bị từ chối.
   - `DeleteMail` nếu phát hiện thư người chơi chưa nhận vật phẩm/tiền cũng gọi `ClaimWithLock` trước khi gửi thư hoàn trả cho người gửi, tránh tình trạng vừa nhấn nhận (`TakeMail`) vừa xóa (`DelMail`) làm nhân đôi tài sản.
2. **Chống mua đè / hủy trùng trong Đấu Giá (`Buyout` & `CancelAuction`):**
   - Dùng `AuctionRepository.ExecuteLocked` (`player.lock_active_auction` với `SELECT ... FOR UPDATE`) và kiểm tra `seller_id != buyer_id`, hạn đấu giá, rồi cập nhật trạng thái (`StatusSold` / `StatusCancelled`) trước khi commit.
   - Phí sàn **5%** được trừ trước khi gửi tiền bán đấu giá qua thư hệ thống (`SendSystemMail`). Nếu túi người mua đầy, vật phẩm được gửi an toàn qua thư hệ thống.
3. **Bảo toàn thuộc tính vật phẩm & kiểm tra mật khẩu cấp 2:**
   - Thêm `UpdateItemProperties` trong `internal/application/item/bank_tempbag.go` để ghi trực tiếp `Properties` (cường hóa, tẩy luyện, `ColorCode`...) xuống PostgreSQL sau khi tách khỏi `onlinecompat`/mail/đấu giá; khóa phụ `"wants"` và `"colorCode"` được tách qua `extractRestoredProps`.
   - `addMail` và `takeMail` xác thực mật khẩu cấp 2 qua `rtmputils.VerifySecondaryPassword` khi client gửi mã hash.
   - `mailToDTO` phân biệt đúng `itemType = 18` (trang bị) và `itemType = 28` (vật phẩm thường) dựa vào `gameData.GetEquipment`.

---

## 5. Tham Số Cân Bằng & Điểm Cần Lưu Ý

| Hệ thống | Hằng số / Quy tắc hiện tại | Vị trí | Ghi chú tinh chỉnh |
|---|---|---|---|
| Quy đổi điểm thưởng | `10` Award Point (`Account.Gold`) = `1` `goldBind` | `internal/application/shop/limit_exchange.go` | Kiểm tra lại tỷ lệ sự kiện thực tế nếu client online đổi |
| Đổi thẻ PM (`pmCertExchange`) | `+1000` `PMExp`, `+30` ngày, trừ `10` Gold / đơn vị | `internal/application/shop/limit_exchange.go` | Có thể chuyển sang đọc bảng `TBL_PM_RIGHT` nếu cần đa mệnh giá |
| Thuế & phí sàn Đấu giá | Thuế bán `5%`; phí đăng `1%` giá TB Money hoặc `avg * 5` Gold + `10 * hours` | `internal/application/auction/helpers.go` | Điều chỉnh hệ số nếu kinh tế server tăng lạm phát |
| Xem công thức Chiêm Tinh | `fid <= 1`: `180` Gold; `<= 3`: `280` Gold; khác: `380` Gold | `internal/application/astrology/formulas.go` | Phù hợp bảng hiển thị client cũ |
| Mở rương bằng Gold (`onUsePackageByMoney`) | Đọc `tpl.I2`, mặc định fallback `50` Gold | `internal/presentation/rtmp/handlers/item/quiz_package.go` | Nên bổ sung `I2` cụ thể trên từng template rương |
| Shop Vàng đặc biệt (`buyCritItem`) | Fallback template `4201` / giá `10` Gold khi không có giá slot | `internal/presentation/rtmp/handlers/shop/limit_exchange.go` | Phụ thuộc seed shop test `zz_test_gold_shop.sql` |

---

## 6. Kết Quả Kiểm Chứng

- **`go vet ./...` (`GOARCH=amd64`):** `exit 0` (không có cảnh báo).
- **`go build -o bin/gameserver.exe ./cmd/gameserver` (`GOARCH=amd64`):** `exit 0`.
- **Unit & Concurrency Tests các package Phase 1:**
  - `go test -race` không chạy được trên máy host Windows do `go: -race requires cgo` (không cài gcc/CGO). Đã chạy đầy đủ với `-v -count=1` cho cả 9 package Phase 1 (`application/mail`, `application/auction`, `application/item`, `handlers/mail`, `handlers/auction`, `handlers/shop`, `handlers/item`, `handlers/astrology`, `handlers/onlinecompat`): **100% PASS** (`TestTakeMailConcurrentSingleClaim`, `TestDeleteMailReturnsUnclaimedAssetsOnce`, `TestBuyoutAndConcurrentSingleWinner`, v.v.).
  - `go test ./...` toàn repo: tất cả package đều PASS ngoại trừ **2 package lỗi nền có sẵn từ trước** (không liên quan Phase 1, dự kiến xử lý ở Phase 2 theo Master Plan): `internal/application/pet` và `internal/presentation/rtmp/handlers/chat`.
- **Docker `mcgame-server`:**
  - Build & recreate container qua `docker compose -f d:\MCG\docker\docker-compose.yml up -d --build mcgame-server` thành công.
  - `mcgame-server` trạng thái `Up`, nạp thành công **92 bảng / 179,810 bản ghi**, lắng nghe RTMP tại `0.0.0.0:1935` và Admin HTTP tại `0.0.0.0:8080`, không có lỗi khởi động hay trùng lặp RPC.
- **Kiểm tra chuẩn code (`CLAUDE.md`):** Tất cả file `.go` mới/sửa trong Phase 1 đều ≤ 385 dòng và có 0 inline comment.
