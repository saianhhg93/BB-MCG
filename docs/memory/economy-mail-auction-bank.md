# Economy, Mail, Auction & Bank/TempBag (`FEAT_03`)

- **Migrated RPCs:** `35` (`handlers/mail` 9, `handlers/auction` 6, `handlers/item` bank/tempbag 5 + quiz/package 4, `handlers/shop` 10, `handlers/astrology` 1).
- **Migration:** [`supabase/migrations/20261216142703_feat_03_mail_auction_functions.sql`](../../supabase/migrations/20261216142703_feat_03_mail_auction_functions.sql) (14 `player.*` functions).
- **Report:** [FEAT_03_ECONOMY_MAIL_AUCTION_BANK.md](../FEAT_03_ECONOMY_MAIL_AUCTION_BANK.md).

## Mail Wire Contracts & Gotchas
- Timestamps (`currentTime`, `date`, `readDate`) MUST be Unix milliseconds (`-1` when unread).
- `senderId` = `0` for system mail (`sn` = `"Hệ Thống"`).
- `itemType` in `mailToDTO` is `18` when `gameData.GetEquipment(att.TemplateID) != nil`, `28` otherwise, `-1` when no unclaimed attachment remains.
- `checkMailReceiver` returns `index`: `24` (valid), `4` (not found), `2` (self), `13` (inbox >= 100).
- Concurrency: Both `TakeMail` and `DeleteMail` (when returning unclaimed player attachments/money) use `ClaimWithLock` (`player.claim_mail_for_update`, `SELECT ... FOR UPDATE`) to guarantee single settlement.
- Item `Properties` are persisted after `AddItemWithBind` via `itemService.UpdateItemProperties`.

## Auction Wire Contracts & Gotchas
- `auctionSearch` returns `{"arg": argMap, "version": float64(ver), "list": map[string]interface{}{"<id>": rowDTO}}`.
- Filter enrichment reads `ItemTemplateTemplate.ReqLevel` / `EquiptTemplateTemplate.ReqLevel` (not `ReqLv`).
- `Buyout` & `CancelAuction` lock active rows (`status = 0`) via `ExecuteLocked` (`player.lock_active_auction` `FOR UPDATE`), apply 5% seller tax, and strip `"wants"`/`"colorCode"` metadata via `extractRestoredProps` before restoring item `Properties` + `ColorCode`.

## Bank, TempBag & Limited Shop/Exchange
- `bankSort` merges stackable items using `gameData.GetItem(...).StackMax` and compacts slots from index `0` via temp offset `10000` to avoid unique slot conflicts.
- `addAllToBag` moves only `slotIndex < 100` normal temp bag items; `>= 100` (`mx` overflow) stay in temp bag until individually claimed or handled separately.
- `pmJewelExchage` RPC name and response key `finalNme` intentionally preserve client typos.
- `exchangeAwardToGoldBind` exchanges `10` account `Gold` (`awardPoint`) per `1` `goldBind`.

## `FIX_18` Economy Rollback & Locking (2026-12-18)
- **Shop (`internal/application/shop/service.go`, `purchase_sync.go`):** Guards `1 <= amount <= 99999`, checks `int64` multiplication/addition overflow (`mulInt64Checked`/`addInt64Checked`), and rolls back added/merged bag stacks via `rollbackPurchases` if `BuySystemItemMulti` fails mid-loop or `charRepo.Update` fails.
- **Mail (`internal/application/mail/service.go`):** `SendMail` validates attachment before deducting currency and restores dropped items + sender balance on failure. `TakeMail` pre-checks `GetBagRemainingSlots(ctx, charID) >= len(m.Attachments)` inside `ClaimWithLock`, snapshots pre-claim bag stacks, rolls back split/new items and `origRecipient` on failure/commit error, and retries+logs COD `SendSystemMail`.
- **Auction (`internal/application/auction/service.go`):** `CreateAuction` restores item & listing fee on `repo.Create` error; `Buyout` restores `origBuyer` on commit failure and retries+logs buyer/seller mails; `CancelAuction` retries+returns error if return mail fails.
- **Trade (`internal/application/trade/service.go`, `types.go`):** `executeTrade` acquires canonical dead-lock-free per-character locks (`lockCharacterPair`), rejects negative offers, and restores deleted originals + rolls back created items/currency on partial delete or `charRepo.Update` failure.

## `FIX_21` Sweeper, Rollback & Reset Consistency (2026-12-18)
- **Auction Expired Sweeper:** `domainauction.StatusExpired = 3`, `postgres.AuctionRepository.ListExpiredActiveIDs`, và `auction.Service.SweepExpired(ctx, 50)` chạy mỗi 5 phút trong `cmd/gameserver/main.go` để hoàn vật phẩm qua thư (`SendSystemMail`) và đánh dấu `StatusExpired`.
- **Astrology & MagicCrystal:** `astrology` reset theo ngày ICT và khôi phục đủ `5` công thức (`FormulasClaimed` 1..5); `magiccrystal` reset đúng Chủ Nhật 24:00 ICT (`ISOWeekKey`) kèm `D|H|M` thực và `persistWithRollback` (lưu `char` trước rồi mới lưu tinh thể, lỗi sẽ rollback).

## `FIX_85` Auction Bidding, Buyout, Synthetic `gdc` Instance & Item Stat Preservation (2026-12-28)
- **Migration:** `supabase/migrations/20261228122042_fix_85_auction_bid_settle.sql` thêm `player.place_auction_bid` và `player.settle_auction` (`SECURITY INVOKER`, `SET search_path TO ''`, cấp quyền `service_role`, truyền `null::bigint` làm `p_sender_id` cho `player.insert_mail`).
- **Tách service:** `internal/application/auction/` gồm `service.go`, `helpers.go`, `create.go`, `bid.go`, `settle.go` (tất cả `<= 250` dòng).
- **Hợp đồng client (A / A2 / A5):**
  - `rowToDTO` bổ sung `lastTime` (giờ, `ceil`, `>= 0`), `pn` (tên người dẫn đầu lấy cùng lượt `GetCharacterNames`), `type` (`18` trang bị / `28` vật phẩm), `tid`, `color` (dùng bậc màu hiển thị `EquipmentDisplayColorFromColorCode`), `itemId` tổng hợp (`1_000_000_000 + auction.ID`, tối đa `2_147_483_647`).
  - `gdc(18/28, synthID)` / `getDataPackageClient` / `getItemInst_f` kiểm tra nhánh đấu giá **đầu tiên**, không rơi xuống kho bang/túi/DB/template; xóa sạch `sellerId`, `bidderId`, `wn`, `pn`, `wants`, `__mcg_meta_*`.
  - `onInitViewAuctionP` trả `myAuctionList` thật qua `npcHandler.SetAuctionProvider`.
  - `addAuction` phát `onAddAuction` hai lần (mã món gốc trước để H5 xóa ô rao, mã tổng hợp sau).
  - `cancelAuction` thành công phát `onDelAuction(id)`; từ chối (D6) phát `onSystemMidMsgOrNote(câu tiếng Việt)`.
- **Bảo toàn món (B):** `internal/domain/item/transfer_meta.go` đóng gói/tách `__mcg_meta_{item_type,color_code,star_level,enchant_level,durability,max_durability}`; `internal/application/item/transfer_grant.go` (`GrantTransferredItem`, `RestoreItemAtSlot`) giữ đúng loại (chặn nhầm cặp ID trùng `1628/1891`), màu, sao, cường hóa, độ bền, hạn dùng `"t"`, và không ghi đè `Properties` khi gộp chồng. Áp dụng cho cả đấu giá lẫn thư (`SendMail`, `TakeMail`, `mailToDTO`).
- **Ra giá, mua ngay, hủy & quét hết hạn (C / D):**
  - Đăng ký `auctionBid` và `auctionBidMax` (rate limit `1000ms`; gỡ 3 tên sai `buyAuction`, `bidAuction`, `sellAuction`; không thêm vào `ws_notify_rpcs.go`).
  - D1–D10: trừ tiền ngay + hoàn qua thư khi bị vượt; bước giá tối thiểu `10` bạc / `1` vàng; người dẫn đầu nâng giá/mua ngay chỉ trừ phần chênh; không có giá mua ngay thì từ chối mua ngay; đặt giá `>=` giá mua ngay nhắc bấm Mua ngay; đã có bid thì cấm hủy; hết giờ có bid -> `StatusSold` (trừ phí sàn `5%`), không bid -> `StatusExpired`; phí đăng `Math.round(avg * pct / 100 + hrs * 5)` (`0.1%` bạc / `0.2%` vàng, `1..48h`); từ chối đổi đồ loại `3` (`auctionExchange` trả `{flag:false, code:"not_exchange", info}`); vàng `<= MaxInt32`.
  - Khóa `LockCharacter(buyerID)` trước khi gọi DB, gọi `PlayerCache.SavePlayer` trước khi gọi function SQL, lỗi commit thì đọc lại `GetByID` trước khi hoàn tiền theo delta (không ghi đè snapshot cũ).
  - `SweepExpired` chạy ngay lúc khởi động và định kỳ `5` phút/lần; thư đi cùng transaction `player.settle_auction`.
- **R1–R5 & N1–N2 (`FIX_85_R1`, 2026-12-28):**
  - `GrantTransferredItem` trả `(lastItem, added, err)` để `deliverBoughtItem` chỉ gửi thư phần còn thiếu (`missing = wantQty - added`), tránh nhân đôi vật phẩm xếp chồng khi gộp dở rồi lỗi tạo ô mới; `TakeMail` vẫn tự gỡ bằng `beforeBag`.
  - `GrantTransferredItem` so khớp hạn dùng qua `ResolveItemExpiryMs` trước khi gộp chồng (khác hạn thì tạo ô mới).
  - `PlaceBid` / `Buyout` / `CreateAuction` khi lỗi DB: chỉ hoàn tiền/trả món ngay với `*pgconn.PgError` hoặc `pgconn.SafeToRetry`; lỗi không chắc chắn thì đọc lại tối đa 3 lần, vẫn lỗi thì **không hoàn/không trả**, log `Error` đủ thông tin đối soát và trả `pending_reconciliation`.
  - `CreateAuction`: mã vượt dải `EncodeSyntheticItemID` gọi `Settle(mode="cancel")` thay vì trả vào túi; `RestoreItemAtSlot` lỗi (cả `auction` lẫn `mail.SendMail`) fallback gửi thư hệ thống kèm metadata.
  - `populateTransferredItem` chỉ ghi đè `StarLevel`/`EnchantLevel`/`Durability`/`MaxDurability` khi metadata có thật (giữ nguyên thư cũ không metadata) và bỏ qua cánh (`kind == 13`) ở bước ghi thuộc tính `color`.
  - `seedFIX85Chars` dọn `mails` → `auctions (seller_id|bidder_id)` → `characters` → `accounts` theo cả nhóm và báo lỗi nếu dọn thất bại.
