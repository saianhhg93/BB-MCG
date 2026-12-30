# RESULT `FIX_85`: đấu giá — ra giá, mua ngay, `gdc` tổng hợp và bảo toàn món

**Trạng thái:** **HOÀN TẤT `A → E` — CHỜ CLAUDE REVIEW**
Làm trong `D:\MCG\MCG-Copy`, nhánh `sandbox/fix85`, nền `b592708a`.
**Không** `git push`, không `--amend`, không stage `.handoff/` hoặc `bin/`, không sửa `.as`/SWF/bundle H5/`quietMethods`.

---

## 1. Năm commit cục bộ (`b592708a..HEAD`)

| Phần | Commit | Nội dung chính |
|---|---|---|
| **A** | `d598a401` | `fix(auction): A - DTO fields, myAuctionList, onDelAuction, synthetic gdc instance` |
| **B** | `f0df017e` | `fix(auction,mail): B - preserve item type, color, star, enchant, durability, expiry` |
| **C** | `41d0a8bf` | `feat(auction): C - atomic SQL bidding, buyout, D1-D10 rules, and rate limits` |
| **D** | `9e74bbe4` | `fix(auction): D - atomic cancel D6 guard and startup/periodic expired sweeper` |
| **E** | `d0ad93ed` | `docs(auction): E - info-level refusal logging audit, memory, and changelog` |

---

## 2. Migration & DB

- **Migration:** `supabase/migrations/20261228122042_fix_85_auction_bid_settle.sql`
  - Chỉ chứa `player.place_auction_bid`, `player.settle_auction` (`SECURITY INVOKER`, `SET search_path TO ''`, schema-qualify đầy đủ, `p_sender_id = null::bigint` cho `player.insert_mail`) và `REVOKE`/`GRANT EXECUTE` cho `service_role`.
  - Không có `INSERT` dữ liệu tĩnh.
  - Chuẩn hóa ký tự UTF-8 tiếng Việt (`Hệ Thống`) qua `docker cp` + `psql -f` trước khi `supabase db diff`.
- **Ghi chú minh bạch về CRLF hotcopy:** lần chạy `supabase db diff` đầu tiên phát hiện 6 function có sẵn (`consume_item_daily_use`, `refund_item_daily_use`, `account_exists_by_username`, `get_account_by_username`, `list_gift_boxes`, `verify_account_password`) chứa byte `\r` trong `pg_proc.prosrc` của DB hotcopy khiến `pg-delta` in lại cả 6 function dù không đổi logic. Đã xóa bản diff đó, bỏ `\r` trong 6 function để khớp migration gốc, áp lại và chạy `supabase db diff` → chỉ còn đúng 2 function `FIX_85`. Sau `supabase db push`, chạy lại `supabase db diff` trả **`No schema changes found`**.

---

## 3. Bằng chứng RED → GREEN

- **Commit A** (đỏ do chưa có ký hiệu mới):
  - `TestSyntheticItemIDBounds`, `TestFIX85A_DTOFieldsAndSingleNameLookup`, `TestFIX85A_CancelCallbacksAndDoubleOnAddAuction`, `TestFIX85A2_GDCAndPackageClientAuctionInstance`, `TestFIX85A_NpcFuncClickAuctionSendsMyAuctionList` — **build failed** trước khi cài đặt → **PASS** sau khi cài đặt.
- **Commit B** (đỏ hành vi thật trên nền cũ):
  - `TestFIX85B_AuctionPreservesEquipmentAndOverlappingID`: `buyout_to_bag` ra `"Dược Thủy Tân Thủ"` thay vì `"Thanh Đồng Khôi"`; `cancel_via_mail` và `expire_via_mail` mất sạch metadata.
  - `TestFIX85B_MailPreservesEquipStatsExpiryAndStack`: `stats lost: color=1 star=0 enchant=0`.
  - Sau cài đặt `transfer_grant.go` + nối auction/mail/mailToDTO → **PASS**.
- **Commit C** (đỏ do chưa có `PlaceBid`/`AuctionBid`/`AuctionBidMax` + rate limit `auctionBid` fail hành vi):
  - `TestPhase1To6RateLimitsEnforced` fail: `rapid second Dispatch("auctionBid") should be rate-limited`.
  - `TestFIX85C_ListingFeeAndExchangeReject`, `TestFIX85C_BidOutbidSelfRaiseAndNoBuyout`, `TestFIX85C_DeltaRefundPreservesConcurrentCharacterChanges`, `TestFIX85C_BidAndExchangeHandlerContracts`, `TestBuyout_CommitFailureRestoresBuyerCurrency` → **PASS**.
  - DB thật: `TestFIX85C_RealDB_Concurrent8BiddersInvariant` (8 goroutine đấu giá cùng lúc, tổng trừ − tổng hoàn thư == `current_bid`), `TestFIX85CD_RealDB_RaceBidBuyoutExpireAndAtomicCancel` → **PASS**.
- **Commit D:**
  - `TestFIX85D_CancelAndSweepAllBranches` (D6, hết giờ có/không bid, double sweep, 1 món lỗi vẫn quét tiếp món khác) → **PASS**.
  - DB thật: `TestFIX85D_RealDB_MailFailureRollsBackAuctionStatus` (trigger tạm trên `player.mails` ném lỗi → `player.settle_auction` rollback, `status` giữ nguyên `0`) → **PASS**.

---

## 4. Cơ chế giao hàng khi Mua ngay (túi vs thư) và rủi ro còn lại

- Trong `Buyout` (`internal/application/auction/settle.go`):
  1. Giữ `LockCharacter(buyerID)` trước, trừ phần tiền còn thiếu (D3), `SavePlayer` xuống DB ngay.
  2. Gọi `GetBagRemainingSlots(ctx, buyerID)` **trước** khi chốt: nếu còn ô trống thì `DeliverItemByMail = false`, nếu đầy hoặc lỗi đọc ô thì `DeliverItemByMail = true`.
  3. Gọi `player.settle_auction` nguyên tử (đổi trạng thái, hoàn tiền người dẫn đầu cũ nếu khác, trả 95% cho người bán, và tạo thư hàng kèm metadata nếu `DeliverItemByMail = true`).
  4. Khi `DeliverItemByMail = false`, sau khi SQL commit thành công thì gọi `GrantTransferredItem` vào túi; nếu thêm túi lỗi (vd túi vừa đầy trong tích tắc) thì fallback gửi thư hệ thống ngay (retry 2 lần + log Error nếu vẫn lỗi).
- **Rủi ro còn lại (cửa sổ crash nhỏ):** nếu tiến trình server sập **đúng sau khi** `player.settle_auction` đã commit với `DeliverItemByMail = false` và **trước khi** `GrantTransferredItem` (hoặc fallback `SendSystemMail`) chạy xong, người mua có thể mất món (tiền người bán và hoàn tiền người cũ vẫn đúng). Lưu ý `LockCharacter` chỉ ngăn các thao tác cùng dùng khóa này trên cùng nhân vật (như các thao tác đấu giá); cửa hàng, giao dịch và `TakeMail` hiện chưa dùng `LockCharacter`, nên vẫn cần xử lý giao dở phần còn thiếu qua thư (`FIX_85_R1`).

---

## 5. Kết quả kiểm chứng thực tế (mục 4)

- **`gofmt -l`** (mọi file `.go` đổi so với `b592708a`): rỗng (`0` file lệch).
- **`go vet ./...`**: `VET_EXIT=0`.
- **`go build -o bin/gameserver ./cmd/gameserver`**: `BUILD_EXIT=0`.
- **`git diff --name-only b592708a` lọc `.as` / `.swf` / `frontend/h5/` / `.handoff/` / `bin/`**: rỗng (`0` file cấm).
- **`supabase db diff --db-url "$DB_URL"`**: `No schema changes found` (`diff: ""`).
- **Tách file & comment:** tất cả file Go mới/tách (`service.go` 233, `helpers.go` 202, `create.go` 142, `bid.go` 120, `settle.go` 250, `transfer_grant.go` 201, `synthetic_id.go` 27, `transfer_meta.go` 185, `auction/handler.go` 305, `auction/bid.go` 129, `gamedata/auction_instance.go` 74) đều `<= 400` dòng và `0` inline comment trong thân hàm.
- **`GOARCH=amd64 go test -count=1 ./...` (với `MCGAME_TEST_DB_URL` trỏ DB sandbox `mcgame-copy`):**
  - Toàn bộ package liên quan và mọi test `TestFIX7*` / `TestFIX8*` (gồm `TestFIX85C_RealDB_Concurrent8BiddersInvariant`, `TestFIX85CD_RealDB_RaceBidBuyoutExpireAndAtomicCancel`, `TestFIX85D_RealDB_MailFailureRollsBackAuctionStatus`) đều **chạy thật và PASS**.
  - Duy nhất **1 test có sẵn không liên quan** fail trên DB sandbox: `TestGuildRepository_LiveScanGuild1` (`internal/infrastructure/persistence/postgres/guild_repository_test.go:120`):
    `unexpected live guild 1 state: id=1 name="Test" buildings=map[int]int{4:5, 10:2}` (test cũ giả định guild `id=1` có `len(buildings) == 0`, trong khi DB sandbox hotcopy có sẵn guild Test đã xây công trình `4:5, 10:2`; **không sửa** vì ngoài phạm vi `FIX_85`).
- **`CGO_ENABLED=1 GOARCH=amd64 go test -race -count=1`:**
  - PASS (`0` data race) trên: `domain/auction`, `domain/item`, `application/auction`, `application/mail`, `handlers/auction`, `handlers/gamedata`, `handlers/npc`, `handlers/mail`, `infrastructure/rtmp`, và `infrastructure/persistence/postgres -run TestFIX85` (`RACE_PG_FIX85_EXIT=0`).
  - Trong `postgres` full `-race`, vẫn chỉ có duy nhất test cũ `TestGuildRepository_LiveScanGuild1` fail như trên.

---

## 6. Trạng thái container `mcgame-server`

- Rebuild thành công từ `D:\MCG\MCG-Copy` (`docker compose --env-file docker/.env -f docker/docker-compose.yml up -d --build mcgame-server`, exit `0`).
- Container: `mcgame-server` (`Up 9 seconds`, `127.0.0.1:2112->2112/tcp`).
- Log khởi động sạch (không lỗi):
  - `Game data loaded {"tables": 92, "total_records": 177232}`
  - `Loaded active dungeon runs on startup {"count": 0}`
  - `Monolith server started {"rtmp_address": "0.0.0.0:1935", "public_http_address": "0.0.0.0:8080", "admin_http_address": "0.0.0.0:8081"}`
  - `RTMP server started {"address": "0.0.0.0:1935", "max_connections": 1000, "proxy_protocol": true}`
  - `Public HTTP/WebSocket server starting {"addr": "0.0.0.0:8080"}`
  - `Internal Admin HTTP server starting {"addr": "0.0.0.0:8081"}`
  - Không có lỗi khi chạy lượt `SweepExpired` lúc khởi động.

**Git status cuối:** chỉ có `?? .handoff/` chưa stage. Sẵn sàng chờ Claude review.
