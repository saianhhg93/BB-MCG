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
