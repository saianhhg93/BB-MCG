# RESULT `FIX_85_R1`: sửa các phát hiện review `R1–R5` và `N1–N2`

**Trạng thái:** **HOÀN TẤT — CHỜ CLAUDE REVIEW LẠI**
Làm trong `D:\MCG\MCG-Copy`, nhánh `sandbox/fix85`, nền `d0ad93ed`.
**Commit cục bộ mới (1 commit, không `--amend`, không `git push`):**
`8d9cb47d fix(auction,mail): FIX_85_R1 - resolve R1-R5 and N1-N2 review findings`
Không tạo migration mới. Không sửa `.as`, SWF, bundle H5, `quietMethods`. Không stage `.handoff/` hoặc `bin/`.

---

## 1. Tóm tắt sửa lỗi (`R1–R5`, `N1`, `N2`)

| Mã | Đã sửa ở đâu | Giải pháp |
|---|---|---|
| **R1** | `internal/application/item/transfer_grant.go`, `internal/application/auction/settle.go`, `internal/application/mail/service.go` | `GrantTransferredItem` trả `(lastItem, totalAdded, err)` cả khi lỗi giữa chừng. `deliverBoughtItem` tính `missing = wantQty - added` và chỉ gửi thư phần còn thiếu (`StackCount: missing`). `TakeMail` giữ nguyên rollback bằng `beforeBag`. |
| **R2** | `internal/application/item/transfer_grant.go` | Trước khi gộp chồng, so `ResolveItemExpiryMs(it, itemTpl) == incomingExpiry`; khác hạn (cả hai chiều) thì tạo ô mới. Không sửa `SortBag`/`MoveItem`. |
| **R3** | `internal/application/auction/{helpers,bid,settle}.go` | Khi `sqlErr != nil`: chỉ hoàn tiền ngay khi lỗi là `*pgconn.PgError` hoặc `pgconn.SafeToRetry(err)`. Lỗi không chắc chắn thì đọc lại tối đa 3 lần (`recheckAuctionByID`); vẫn không đọc được (hoặc trạng thái mơ hồ) thì **không hoàn**, log `Error` đủ `char_id`, `auction_id`, `currency`, `amount` và trả `pending_reconciliation` (tiếng Việt). |
| **R4** | `internal/application/auction/{create,helpers}.go`, `internal/application/mail/service.go` | `CreateAuction`: chụp danh sách phiên của người bán trước khi ghi; mã vượt dải gọi `Settle(mode="cancel")` thay vì trả túi; lỗi không chắc chắn thì đọc lại `recheckSellerAuctions` tối đa 3 lần (không đọc được thì không trả đồ/không hoàn phí, log `Error`); lỗi `RestoreItemAtSlot` fallback gửi thư hệ thống kèm metadata (cả ở `auction` lẫn `mail/service.go`). |
| **R5** | `internal/infrastructure/persistence/postgres/fix85_auction_db_test.go` + dọn DB | Đã dọn 20 dòng `fix85_*` cũ trong DB sandbox. `seedFIX85Chars` gộp cleanup theo cả batch đúng thứ tự FK (`player.mails` → `player.auctions` với `seller_id` hoặc `bidder_id` → `player.characters` → `public.accounts`) và gọi `t.Errorf` nếu lỗi xóa. |
| **N1** | `internal/application/item/transfer_grant.go`, `internal/application/auction/settle.go`, `internal/application/mail/service.go` | Thêm `HasStarLevel`, `HasEnchantLevel` vào `TransferredItemSpec`. `populateTransferredItem` chỉ ghi đè `upgradeNum`, `endureLeft`, `endureMax` khi metadata tương ứng có thật — thư cũ không metadata giữ nguyên giá trị thuộc tính gốc. |
| **N2** | `internal/application/item/transfer_grant.go` | Bỏ qua cánh (`equipTpl.Kind == 13`) ở bước ghi thuộc tính `color` của trang bị thường. |

Đồng thời đã sửa lại câu mô tả `LockCharacter` trong mục 4 của `.handoff/RESULT_FIX85.md` cho chính xác (chỉ các thao tác cùng dùng khóa này như đấu giá mới bị chặn nhau).

---

## 2. Bằng chứng RED → GREEN

**Lần chạy RED (`GOARCH=amd64 go test -v ./internal/application/auction ./internal/application/mail -run TestFIX85R1` trước khi sửa code):**
- `TestFIX85R1_R1_PartialMergeSendsOnlyMissingQuantity`: `fallback mail stack = 5, want 2 (total must be 5, got 8)` — **FAIL**.
- `TestFIX85R1_R2_ExpiryAwareStacking/diff_expiry_1h_into_24h`: `expected 2 separate stacks for different expiry, got 1` — **FAIL**.
- `TestFIX85R1_R3_UncertainErrorsDoNotRefundBlindly/place_bid_uncertain_recheck_fails_no_refund`: `refunded money despite unknown commit state: money=5000, want 4800` — **FAIL**.
- `TestFIX85R1_R3_UncertainErrorsDoNotRefundBlindly/buyout_uncertain_recheck_fails_no_refund`: `refunded money despite unknown commit state: money=5000, want 4500` — **FAIL**.
- `TestFIX85R1_R4_CreateAuctionOverflowAndUncertain/synth_overflow_cancels_instead_of_bag_restore`: `expected Settle(cancel) on synth overflow` — **FAIL**.
- `TestFIX85R1_R4_CreateAuctionOverflowAndUncertain/uncertain_create_recheck_fails_no_restore`: `item restored despite uncertain Create state` — **FAIL**.
- `TestFIX85R1_N2_WingColorPropertyUntouched`: `wing color overwritten: got 2, want "3"` — **FAIL**.
- `TestFIX85R1_N1_LegacyMailKeepsUpgradeNumAndEndureLeft`: `upgradeNum overwritten: got 0, want 7` — **FAIL**.
- `TestFIX85R1_R4_SendMailRestoreFailureFallsBackToSystemMail`: `expected 1 fallback return mail to sender when RestoreItemAtSlot fails, got []` — **FAIL**.

**Lần chạy GREEN (sau khi sửa code, bổ sung thêm `TestFIX85R1_R1_ImmediateFailureMailsFullQuantity`, `diff_expiry_24h_into_1h`, `both_no_expiry_merge`):**
- Tất cả test `TestFIX85*` ở `application/auction`, `application/mail`, và `infrastructure/persistence/postgres` đều **PASS**.

---

## 3. Kết quả kiểm chứng đầy đủ (`GOARCH=amd64`)

- **`gofmt -l`** (mọi file `.go` thay đổi so với `b592708a`): rỗng.
- **`go vet ./...`**: `VET_EXIT=0`.
- **`go build -o bin/gameserver ./cmd/gameserver`**: `BUILD_EXIT=0`.
- **Migration diff so với `b592708a`**: chỉ có duy nhất `supabase/migrations/20261228122042_fix_85_auction_bid_settle.sql` (không có migration mới).
- **File cấm trong diff (`.as`, `.swf`, `frontend/h5/`, `.handoff/`, `bin/`)**: rỗng.
- **`go test -count=1 ./...` (không đặt `MCGAME_TEST_DB_URL`)**: `TEST_NO_DB_EXIT=0` (100% PASS).
- **`CGO_ENABLED=1 go test -race -count=1` 10 gói liên quan**: `RACE10_EXIT=0` (`domain/auction`, `domain/item`, `application/auction`, `application/mail`, `application/item`, `handlers/auction`, `handlers/gamedata`, `handlers/npc`, `handlers/mail`, `infrastructure/rtmp`).
- **`CGO_ENABLED=1 go test -race -count=3 -run FIX85 ./internal/infrastructure/persistence/postgres`**: `RACE_DB3_EXIT=0` (9/9 PASS, chạy thật không skip).
- **Chạy test DB `FIX_85` hai lần liên tiếp & kiểm tra DB sạch (R5):**
  - `DB_RUN1_EXIT=0` (`0.904s`)
  - `DB_RUN2_EXIT=0` (`0.879s`)
  - `SELECT count(*) FROM player.characters` → **`2`**
  - `SELECT count(*) FROM public.accounts WHERE username LIKE 'fix85_%'` → **`0`**

---

## 4. Trạng thái `mcgame-server` sau rebuild

- Rebuild: `docker compose --env-file docker/.env -f docker/docker-compose.yml up -d --build mcgame-server` → exit `0`.
- Container: `mcgame-server` (`Up 7 seconds`, `127.0.0.1:2112->2112/tcp`).
- Log khởi động sạch:
  - `Game data loaded {"tables": 92, "total_records": 177232}`
  - `Loaded active dungeon runs on startup {"count": 0}`
  - `Monolith server started {"rtmp_address": "0.0.0.0:1935", "public_http_address": "0.0.0.0:8080", "admin_http_address": "0.0.0.0:8081"}`
  - Không có lỗi khi khởi động hay khi chạy `SweepExpired`.

**Dừng chờ Claude review lại `FIX_85_R1`.**
