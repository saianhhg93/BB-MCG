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
